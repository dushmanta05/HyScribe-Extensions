// SPDX-License-Identifier: AGPL-3.0-or-later

package gt

import (
	"bufio"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The oracle's site, as ../reference/golden.sh recorded it.
const (
	oracleSite    = "http://127.0.0.1:18077"
	oraclePlugins = oracleSite + "/wp-content/plugins/gtranslate"
)

// escURL stands in for the host's esc_url() over the URLs of the goldens.
func escURL(url string) string {
	url = strings.ReplaceAll(url, " ", "%20")
	keep := regexp.MustCompile(`[^a-zA-Z0-9\-~+_.?#=!&;,/:%@$|*'()\[\]\x80-\xff]`)
	url = keep.ReplaceAllString(url, "")
	url = strings.ReplaceAll(url, "&", "&#038;")
	return strings.ReplaceAll(url, "'", "&#039;")
}

var (
	tagPattern     = regexp.MustCompile(`<[^>]*>`)
	octetPattern   = regexp.MustCompile(`%[a-fA-F0-9]{2}`)
	spacePattern   = regexp.MustCompile(`[\r\n\t ]+`)
	scriptElements = regexp.MustCompile(`(?is)<(script|style)[^>]*?>.*?</(script|style)>`)
)

// sanitizeText stands in for the host's sanitize_text_field(), which its
// own goldens check against PHP.
func sanitizeText(s string) string {
	if strings.Contains(s, "<") {
		s = scriptElements.ReplaceAllString(s, "")
		s = tagPattern.ReplaceAllString(s, "")
		s = strings.ReplaceAll(s, "<", "&lt;")
	}
	s = spacePattern.ReplaceAllString(s, " ")
	for octetPattern.MatchString(s) {
		s = octetPattern.ReplaceAllString(s, "")
	}
	return strings.Trim(s, " ")
}

// ksesPost stands in for the host's wp_kses_post() over the goldens' input.
func ksesPost(s string) string {
	known := map[string]string{
		`<script>alert(1)</script><b>ok</b> a > b "q" 's'`: `<b>ok</b> a &gt; b "q" 's'`,
	}
	if out, ok := known[s]; ok {
		return out
	}
	return s
}

func oracle(option Value) *Site {
	n := int64(0)
	return &Site{
		Option:       option,
		PluginURL:    oraclePlugins,
		SiteURL:      oracleSite,
		HomeURL:      "http://127.0.0.1:8081",
		RequestURI:   "/?p=1",
		Locale:       "en_US",
		AdminURL:     func(path string) string { return oracleSite + "/wp-admin/" + path },
		EscURL:       escURL,
		KsesPost:     ksesPost,
		SanitizeText: sanitizeText,
		AddQueryArg:  func(uri string) string { return uri },
		Rand:         func(min, _ int64) int64 { n++; return min + n },
	}
}

func text(t *testing.T, field string) string {
	t.Helper()
	v, ok := DecodeJSON(field, true)
	if !ok {
		t.Fatalf("not JSON: %.80s", field)
	}
	if v.K == Null {
		return ""
	}
	return v.String()
}

func array(t *testing.T, field string) *Array {
	t.Helper()
	v, ok := DecodeJSON(field, true)
	if !ok {
		t.Fatalf("not JSON: %.80s", field)
	}
	if v.K != Arr {
		return nil
	}
	return v.A
}

func unslashAll(v Value) Value {
	switch v.K {
	case String:
		return Str(Stripslashes(v.S))
	case Arr:
		a := &Array{Object: v.A.Object}
		for i := 0; i < v.A.Len(); i++ {
			k, item := v.A.At(i)
			a.SetKey(k, unslashAll(item))
		}
		return ArrV(a)
	}
	return v
}

func encoded(v Value) string {
	s, _ := EncodeJSON(v)
	return s
}

var settingsScript = regexp.MustCompile(`(window\.gtranslateSettings\['\d+'\] = )(\{.*?\});\n//# sourceURL=[^\n]*\n</script><script src="[^"]*/js/(\w+)\.js`)

// cdnFlags is PHP's output with the SVG flags read from the CDN, the port's
// one intended difference: the flags' images point at the CDN's flags/svg/,
// and a widget that shows SVG flags has no flags_location, so its script
// reads them from its default, the CDN.
func cdnFlags(want string) string {
	want = strings.ReplaceAll(want, oraclePlugins+"/flags/svg/", cdn+"flags/svg/")
	return settingsScript.ReplaceAllStringFunc(want, func(m string) string {
		parts := settingsScript.FindStringSubmatch(m)
		settings, _ := DecodeJSON(parts[2], true)
		if !svgFlags(parts[3], settings.A) {
			return m
		}
		object := regexp.MustCompile(`,"flags_location":"(?:[^"\\]|\\.)*"`).ReplaceAllString(parts[2], "")
		return strings.Replace(m, parts[2], object, 1)
	})
}

func same(t *testing.T, row []string, what, got, want string) {
	t.Helper()
	if row[0] != "page" {
		want = cdnFlags(want)
	}
	if got == want {
		return
	}
	at := 0
	for at < len(got) && at < len(want) && got[at] == want[at] {
		at++
	}
	from := max(0, at-80)
	t.Errorf("%s %s %s: differs at %d\n got: %q\nwant: %q", row[0], row[1], what, at,
		got[from:min(len(got), at+80)], want[from:min(len(want), at+80)])
}

// TestGolden compares every row PHP's GTranslate 5.0.2 answered with the port.
func TestGolden(t *testing.T) {
	f, err := os.Open("../tests/golden/oracle.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<22)
	options := map[string]Value{}
	rows := 0
	for lines.Scan() {
		row := strings.Split(lines.Text(), "\t")
		state := row[1]
		s := oracle(options[state])
		rows++
		switch row[0] {
		case "option":
			switch row[2] {
			case "none":
				options[state] = Value{}
			default:
				v, ok := DecodeJSON(row[3], true)
				if !ok {
					t.Fatalf("option %s: not JSON", state)
				}
				options[state] = v
			}
		case "shortcode", "uri":
			if row[0] == "uri" {
				s.RequestURI = text(t, row[2])
			}
			out := s.Shortcode(array(t, row[2]))
			same(t, row, row[2]+" html", out.HTML, text(t, row[3]))
			same(t, row, row[2]+" scripts", out.Scripts, text(t, row[4]))
		case "block":
			out := s.DoShortcode(`[gtranslate widget_look="` + EscAttr(text(t, row[2])) + `"]`)
			same(t, row, row[2]+" html", out.HTML, text(t, row[3]))
			same(t, row, row[2]+" scripts", out.Scripts, text(t, row[4]))
		case "link":
			atts := array(t, row[2])
			want := array(t, row[3])
			scripts := ""
			for i := 0; i < atts.Len(); i++ {
				_, a := atts.At(i)
				_, w := want.At(i)
				out := s.SingleItem(a.A)
				same(t, row, row[2]+" html", out.HTML, w.String())
				scripts += out.Scripts
			}
			same(t, row, row[2]+" scripts", scripts, text(t, row[4]))
		case "footer":
			out := s.Footer(false)
			same(t, row, "html", out.HTML, text(t, row[2]))
			same(t, row, "scripts", out.Scripts, text(t, row[3]))
		case "menu":
			if !s.WhichHooks(false).Menu {
				t.Errorf("menu %s: hook off", state)
			}
			out := s.MenuItems(`<li class="menu-item">Home</li>`, Str(row[2]))
			same(t, row, row[2]+" html", out.HTML, text(t, row[3]))
			same(t, row, row[2]+" scripts", out.Scripts, text(t, row[4]))
		case "start_el":
			item := array(t, row[2])
			out := s.StartEl(`<a href="#">Item</a>`, get(item, "post_title").String(), get(item, "description").String())
			same(t, row, row[2]+" html", out.HTML, text(t, row[3]))
			same(t, row, row[2]+" scripts", out.Scripts, text(t, row[4]))
		case "head":
			s.HomeURL, s.RequestURI = row[2], row[3]
			same(t, row, row[2], s.Head(HostPort(row[2])), text(t, row[4]))
		case "flag":
			same(t, row, row[2], s.FlagSrc(row[2]), text(t, row[3]))
		case "page":
			s.Option = options[state]
			got := s.OptionsPage("", s.NonceField("%nonce%"))
			same(t, row, "page", got, text(t, row[2]))
		case "links":
			_, link := array(t, row[2]).At(1)
			same(t, row, "link", s.SettingsLink(), link.String())
		case "activate":
			if row[3] != "none" {
				continue
			}
			s.Option, s.Locale = Value{}, row[2]
			same(t, row, row[2], encoded(ArrV(s.Activated())), row[5])
		case "save":
			s.Option = Value{}
			if row[2] != "none" {
				s.Option, _ = DecodeJSON(row[5], true)
			}
			post, _ := DecodeJSON(row[4], true)
			printed, data := s.Save(unslashAll(post).A)
			same(t, row, row[3]+" printed", printed, text(t, row[6]))
			same(t, row, row[3]+" stored", encoded(ArrV(data)), row[7])
		default:
			t.Fatalf("unknown row %s", row[0])
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if rows != 1015 {
		t.Errorf("%d rows, want 1015", rows)
	}
}
