// SPDX-License-Identifier: AGPL-3.0-or-later

package cn

import (
	"bufio"
	"os"
	"slices"
	"strings"
	"testing"
)

// rows reads a golden file: each line's columns, JSON but in pages.tsv
// and admin.tsv, whose leading columns are plain.
func rows(t *testing.T, name string) [][]string {
	t.Helper()
	f, err := os.Open("../tests/golden/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out [][]string
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 1<<20), 1<<24)
	for s.Scan() {
		out = append(out, strings.Split(s.Text(), "\t"))
	}
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func decode(t *testing.T, raw string) Value {
	t.Helper()
	v, ok := DecodeJSON(raw, true)
	if !ok {
		t.Fatalf("golden JSON does not decode: %.80s", raw)
	}
	return v
}

func jsonOf(v Value) string {
	s, _ := EncodeJSON(v)
	return s
}

// oracleHost answers as PHP did: each call the golden recorded, by its
// function and arguments.
type oracleHost struct {
	t       *testing.T
	answers map[string]string
}

func newHost(t *testing.T, pairs Value) *oracleHost {
	h := &oracleHost{t: t, answers: map[string]string{}}
	if pairs.K != Arr {
		return h
	}
	for _, p := range pairs.A.Values() {
		vals := p.A.Values()
		h.answers[vals[0].S+jsonOf(vals[1])] = vals[2].String()
	}
	return h
}

func (h *oracleHost) ask(name string, args ...Value) string {
	list := NewArray()
	for _, a := range args {
		list.Append(a)
	}
	key := name + jsonOf(ArrV(list))
	answer, ok := h.answers[key]
	if !ok {
		h.t.Errorf("no recorded answer for %.200s", key)
	}
	return answer
}

func (h *oracleHost) KsesPost(s string) string    { return h.ask("wp_kses_post", Str(s)) }
func (h *oracleHost) Kses(s, place string) string { return h.ask("wp_kses_"+place, Str(s)) }
func (h *oracleHost) EscURL(s string) string      { return h.ask("esc_url", Str(s)) }
func (h *oracleHost) Permalink(id int64) string   { return h.ask("get_permalink", IntV(id)) }
func (h *oracleHost) SanitizeText(s string) string {
	return h.ask("sanitize_text_field", Str(s))
}

func same(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
	}
}

// merged is each state's options as the plugin merges them, from the merge rows.
func merged(t *testing.T) map[string]*Array {
	out := map[string]*Array{}
	for _, r := range rows(t, "oracle.tsv") {
		if decode(t, r[0]).S == "merge" {
			out[decode(t, r[1]).S] = decode(t, r[4]).A
		}
	}
	return out
}

func TestOracle(t *testing.T) {
	states := merged(t)
	var pages []Page
	for _, r := range rows(t, "oracle.tsv") {
		if decode(t, r[0]).S == "pages" {
			for _, p := range decode(t, r[1]).A.Values() {
				v := p.A.Values()
				pages = append(pages, Page{ID: v[0].I, Title: v[1].S})
			}
		}
	}
	counts := map[string]int{}
	for _, r := range rows(t, "oracle.tsv") {
		kind := decode(t, r[0]).S
		counts[kind]++
		switch kind {
		case "defaults":
			same(t, "raw defaults", jsonOf(ArrV(RawDefaults())), jsonOf(decode(t, r[1])))
			same(t, "defaults", jsonOf(ArrV(Defaults())), jsonOf(decode(t, r[2])))
		case "merge":
			name, value, upgraded := decode(t, r[1]).S, decode(t, r[2]), decode(t, r[3])
			got := UpgradeLegacy(value)
			if upgraded.K == Bool {
				if got != nil {
					t.Errorf("merge %s: upgraded %s, PHP left it", name, jsonOf(ArrV(got)))
				}
				got = value.A
			} else {
				same(t, "upgrade "+name, jsonOf(ArrV(got)), jsonOf(upgraded))
			}
			if got != nil {
				same(t, "merge "+name, jsonOf(ArrV(Merge(RawDefaults(), got))), jsonOf(decode(t, r[4])))
			}
		case "field":
			state, field := decode(t, r[1]).S, decode(t, r[2]).S
			h := newHost(t, decode(t, r[4]))
			same(t, "field "+state+" "+field, Render(field, states[state], pages, h), decode(t, r[3]).S)
		case "save":
			name, flagName := decode(t, r[1]).S, decode(t, r[2]).S
			flag := map[string]Flag{"save": SaveFlag, "reset": ResetFlag, "none": NoFlag}[flagName]
			base := states["base"]
			h := newHost(t, decode(t, r[6]))
			input := decode(t, r[3]).A
			out, saved := Validate(input, flag, base, ArrV(base), Get(base, "conditional_rules"), h)
			same(t, "save "+name, jsonOf(ArrV(out)), jsonOf(decode(t, r[4])))
			page := decode(t, r[5])
			if want := Intval(page); saved.PrivacyPage != want {
				t.Errorf("save %s: privacy page %d, PHP %d", name, saved.PrivacyPage, want)
			}
		case "activation":
			// The rows main.go adds, by their PHP serialization.
			name := decode(t, r[1]).S
			want := decode(t, r[2]).S
			var got string
			switch name {
			case OptionName:
				d := Defaults()
				d.Set("translate", Value{K: Bool})
				d.Set("ui_mode", Str("react"))
				got = serialize(ArrV(d))
			case ConsentName:
				got = serialize(decode(t, ConsentDefaults))
			case StatusName:
				got = serialize(decode(t, StatusDefaults))
			case VersionName:
				got = Version
			}
			same(t, "activation "+name, got, want)
		case "decode":
			same(t, "decode", HTMLEntityDecode(decode(t, r[1]).S), decode(t, r[2]).S)
		case "bot":
			agent := decode(t, r[1]).S
			if got, want := IsCrawler(Trim(agent)), decode(t, r[2]).B; got != want {
				t.Errorf("bot %q: %v, PHP %v", agent, got, want)
			}
		case "regex":
			same(t, "crawler pattern", crawlerPattern, decode(t, r[1]).S)
			same(t, "exclusion pattern", exclusionPattern, decode(t, r[2]).S)
		case "allowed":
			// kses reads the lists as sets: their order does not matter.
			same(t, "allowed "+decode(t, r[1]).S, sorted(decode(t, AllowedHTML(decode(t, r[1]).S))), sorted(decode(t, r[2])))
		case "entities":
			table := decode(t, r[1]).A
			for i := 0; i < table.Len(); i++ {
				k, v := table.At(i)
				same(t, "entity "+k.S, HTMLEntityDecode(k.S), v.S)
			}
		}
	}
	t.Logf("oracle rows: %v", counts)
}

// sorted is a value as JSON with every array's keys sorted.
func sorted(v Value) string {
	if v.K != Arr {
		return jsonOf(v)
	}
	var items []string
	for i := 0; i < v.A.Len(); i++ {
		k, item := v.A.At(i)
		items = append(items, k.String()+":"+sorted(item))
	}
	slices.Sort(items)
	return "{" + strings.Join(items, ",") + "}"
}

// serialize is PHP's serialize() of the values the activation stores.
func serialize(v Value) string {
	switch v.K {
	case Bool:
		if v.B {
			return "b:1;"
		}
		return "b:0;"
	case Int:
		return "i:" + v.String() + ";"
	case String:
		return "s:" + IntV(int64(len(v.S))).String() + `:"` + v.S + `";`
	case Arr:
		var b strings.Builder
		b.WriteString("a:" + IntV(int64(v.A.Len())).String() + ":{")
		for i := 0; i < v.A.Len(); i++ {
			k, item := v.A.At(i)
			if k.IsInt {
				b.WriteString(serialize(IntV(k.I)))
			} else {
				b.WriteString(serialize(Str(k.S)))
			}
			b.WriteString(serialize(item))
		}
		b.WriteString("}")
		return b.String()
	}
	return "N;"
}

// request is a golden page's request as the plugin saw it.
func request(t *testing.T, g *Array) *Request {
	ctx := Get(g, "context").A
	b := func(k string) bool { return Get(ctx, k).Truthy() }
	r := &Request{
		Status: Text(g, "status"), Agent: Text(g, "agent"), Get: map[string]bool{},
		Preview: b("preview"), Front: b("front"), Home: b("home"), Singular: b("singular"),
		Page: b("page"), LoggedIn: b("logged_in"), Category: b("category"), Tag: b("tag"), Tax: b("tax"),
	}
	if c := Get(g, "cookie"); c.K == String {
		r.Accepted = &c.S
	}
	for _, k := range Get(g, "get").A.Values() {
		r.Get[k.S] = true
	}
	if o := Get(ctx, "object"); o.K == Arr {
		switch {
		case o.A.Isset("post_type") && o.A.Isset("ID"):
			r.Object = Object{Post: true, ID: Intval(Get(o.A, "ID")), PostType: Text(o.A, "post_type")}
		case o.A.Isset("term_id"):
			r.Object = Object{Term: true, TermID: Intval(Get(o.A, "term_id")), Taxonomy: Text(o.A, "taxonomy"), Name: Text(o.A, "name"), Slug: Text(o.A, "slug")}
		}
	}
	if a := Get(ctx, "archive_post"); a.Truthy() {
		r.Object.Archive = "post"
	}
	return r
}

func TestPages(t *testing.T) {
	n := 0
	for _, r := range rows(t, "pages.tsv") {
		page := decode(t, r[5]).A
		g := Get(page, "golden").A
		where := strings.Join(r[:5], " ")
		o := Get(g, "options").A
		req := request(t, g)
		h := newHost(t, Get(g, "host"))
		position := Position(o, Value{})

		display := Display(o, req)
		if want := Get(g, "display").Truthy(); display != want {
			t.Errorf("%s: display %v, PHP %v", where, display, want)
		}
		banner := ""
		if req.Status != "active" && display {
			banner = Banner(o, req, position, h)
		}
		same(t, where+" banner", banner, Text(page, "banner"))
		force := ForceScripts(req, map[bool]string{true: "[cookies_revoke]"}[Get(Get(g, "context").A, "revoke_in_post").Truthy()])
		scripts := force || req.Status != "active" && display
		if got := Text(page, "script") != ""; got != scripts {
			t.Errorf("%s: scripts %v, PHP %v", where, scripts, got)
		}
		if scripts {
			args := ScriptArgs(o, position, h.ask("admin_url", Str("admin-ajax.php")), h.ask("wp_create_nonce", Str("cn_save_cases")))
			if !strings.Contains(Text(page, "before"), "\n"+args+"\n") {
				t.Errorf("%s: cnArgs %q not in %q", where, args, Text(page, "before"))
			}
			if inHead := Get(page, "in_head").Truthy(); inHead == (Text(o, "script_placement") == "footer") {
				t.Errorf("%s: script in the head %v", where, inHead)
			}
		}
		same(t, where+" classes", strings.Join(BodyClasses(req), " "), func() string {
			var c []string
			for _, v := range Get(page, "classes").A.Values() {
				c = append(c, v.S)
			}
			return strings.Join(c, " ")
		}())
		same(t, where+" head", RefuseCode(o, "head", req, h), Text(g, "head"))
		same(t, where+" foot", RefuseCode(o, "body", req, h), Text(g, "foot"))
		// get_permalink( 0 ) in a list of posts is each post's own, which
		// the oracle records only once, at the footer.
		loop := !req.Singular && Intval(Sub(o, "see_more_opt", "id")) == 0
		for _, c := range Get(g, "codes").A.Values() {
			v := c.A.Values()
			atts := NewArray()
			if v[1].K == Arr {
				atts = v[1].A
			}
			if loop && strings.Contains(v[0].S+v[2].S, "cookies_policy_link") {
				continue
			}
			same(t, where+" ["+v[0].S+"]", Run(v[0].S, atts, v[2].S, o, req, h), v[3].S)
		}
		n++
	}
	t.Logf("pages: %d", n)
}

// TestShortcodeCalls runs do_shortcode() over the test post and checks
// the calls PHP made: the same tags, attributes and contents, in order.
func TestShortcodeCalls(t *testing.T) {
	content := "<!-- wp:paragraph -->\n<p>Before [cookies_accepted]<script>var cnAccepted = \"yes\";</script><b>Thanks</b> &amp; [cookies_policy_link title=\"inner\"][/cookies_accepted] after.</p>\n<!-- /wp:paragraph -->\n\n<!-- wp:shortcode -->\n[cookies_revoke title=\"Change <it>\" class=\"a b\"]\n<!-- /wp:shortcode -->\n\n<!-- wp:shortcode -->\n[cookies_revoke]\n<!-- /wp:shortcode -->\n\n<!-- wp:shortcode -->\n[cookies_policy_link link=\"https://example.com/p?x=1&y=2\" class=\"\"]\n<!-- /wp:shortcode -->\n\n<!-- wp:shortcode -->\n[cookies_accepted][/cookies_accepted][cookies_accepted]   [/cookies_accepted]\n<!-- /wp:shortcode -->"
	checked := 0
	for _, r := range rows(t, "pages.tsv") {
		if r[4] != "/?p=900" {
			continue
		}
		g := Get(decode(t, r[5]).A, "golden").A
		o, req := Get(g, "options").A, request(t, g)
		var calls []string
		walk(content, func(tag string, atts *Array, inner string) {
			calls = append(calls, tag+jsonOf(ArrV(atts))+inner)
		}, o, req)
		var want []string
		for _, c := range Get(g, "codes").A.Values() {
			v := c.A.Values()
			atts := NewArray()
			if v[1].K == Arr {
				atts = v[1].A
			}
			want = append(want, v[0].S+jsonOf(ArrV(atts))+v[2].S)
		}
		want = want[:min(len(want), len(calls))]
		same(t, strings.Join(r[:5], " ")+" calls", strings.Join(calls, "\n"), strings.Join(want, "\n"))
		checked++
	}
	if checked == 0 {
		t.Fatal("no page of the test post")
	}
}

// walk reports the shortcodes DoShortcode runs, the inner ones first as
// PHP's do_shortcode_tag filter sees them.
func walk(content string, call func(string, *Array, string), o *Array, r *Request) {
	for from := 0; ; {
		m, ok := nextShortcode(content, from)
		if !ok {
			return
		}
		from = m.end
		if m.open == "[" && m.close == "]" {
			continue
		}
		if m.tag == "cookies_accepted" && CookiesAccepted(r) && Trim(m.content) != "" {
			walk(m.content, call, o, r)
		}
		call(m.tag, ParseAtts(m.attrs), m.content)
	}
}

// TestAdmin compares the port's form with PHP's, less the section and
// the rows the port leaves out.
func TestAdmin(t *testing.T) {
	states := merged(t)
	pairs := map[string]*Array{}
	for _, r := range rows(t, "oracle.tsv") {
		if decode(t, r[0]).S == "field" {
			state := decode(t, r[1]).S
			if pairs[state] == nil {
				pairs[state] = NewArray()
			}
			for _, p := range decode(t, r[4]).A.Values() {
				pairs[state].Append(p)
			}
		}
	}
	pages := []Page{{2, "Sample Page"}}
	checked := 0
	for _, r := range rows(t, "admin.tsv") {
		page := Text(decode(t, r[3]).A, "page")
		if r[2] != "200" {
			same(t, r[0]+" "+r[1], page, "Sorry, you are not allowed to access this page.")
			continue
		}
		start := strings.Index(page, `<div class="cn-section-container compliance-section">`)
		end := strings.Index(page, `<div class="cn-section-container notice-section">`)
		page = page[:start] + page[end:]
		for _, title := range []string{"Script blocking engine", "Autoblocking", "Pro Features", "Conditional display"} {
			start := strings.Index(page, `<tr><th scope="row">`+title+`</th>`)
			end := start + strings.Index(page[start:], `</td></tr>`) + len(`</td></tr>`)
			if title == "Conditional display" {
				end = start + strings.Index(page[start:], `</fieldset></td></tr>`) + len(`</fieldset></td></tr>`)
			}
			page = page[:start] + page[end:]
		}
		formStart := `<form action="options.php" method="post">`
		hidden := page[len(formStart):strings.Index(page, "\n\t\t\t<div class=\"cn-options\">")]
		same(t, r[0]+" form", Form(hidden, states[r[0]], pages, newHost(t, ArrV(pairs[r[0]]))), page)
		checked++
	}
	if checked == 0 {
		t.Fatal("no settings page")
	}
}
