// SPDX-License-Identifier: AGPL-3.0-or-later

package rek

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// facts are what Royal Elementor Kit asked of WordPress on a page, as reference/oracle.php recorded them.
type facts struct {
	Template string          `json:"template"`
	Is       map[string]bool `json:"is"`
	Name     string          `json:"name"`
	Tagline  string          `json:"tagline"`
	Home     string          `json:"home"`
	Theme    struct {
		Name       string `json:"name"`
		Author     string `json:"author"`
		Stylesheet string `json:"stylesheet"`
	} `json:"theme"`
	Posts []struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
		Thumb bool   `json:"thumb"`
		Tags  bool   `json:"tags"`
	} `json:"posts"`
	Open     bool            `json:"open"`
	Number   json.RawMessage `json:"number"`
	Comments *struct {
		Password     bool            `json:"password"`
		Have         bool            `json:"have"`
		Pages        int64           `json:"pages"`
		PageComments json.RawMessage `json:"page_comments"`
	} `json:"comments"`
	Thread       json.RawMessage `json:"thread"`
	DateFormat   string          `json:"date_format"`
	Activation   bool            `json:"activation"`
	ContentWidth json.RawMessage `json:"content_width"`
	Styles       []string        `json:"styles"`
	StyleSrc     string          `json:"style_src"`
	Reply        bool            `json:"reply"`
	Features     []string        `json:"features"`
	HTML5        json.RawMessage `json:"html5"`
	Logo         json.RawMessage `json:"logo"`
	Background   json.RawMessage `json:"background"`
	Locations    json.RawMessage `json:"locations"`
}

// value is a JSON value as the host hands it to an extension.
func value(raw json.RawMessage) Value {
	n, ok := parseJSON(string(raw))
	if !ok {
		return Value{}
	}
	return n.value
}

// fake answers the theme's calls from the facts; the tags whose markup is
// WordPress's own answer a placeholder that matches any text.
type fake struct {
	t        *testing.T
	f        *facts
	post     int
	holes    []string
	calls    []string
	styles   []string
	src      []string
	scripts  []string
	width    int64
	support  map[string]string
	menus    map[string]string
	added    map[string]Value
	refused  map[string]bool
	pagesOut string
}

var errUnserved = errors.New("failed: not served by this host yet")

// The tags that print inside an attribute.
var attrTags = []string{"language_attributes", "body_class", "post_class", "bloginfo"}

func (h *fake) hole(name string) string {
	pattern := `(?s:.*?)`
	if slices.Contains(attrTags, name) {
		pattern = `[^<>]*`
	}
	h.holes = append(h.holes, pattern)
	return "\x00" + strconv.Itoa(len(h.holes)-1) + "\x00"
}

// current is the post the template tags read: the queried one before the loop.
func (h *fake) current() int {
	if len(h.f.Posts) == 0 {
		h.t.Fatalf("no post on this page")
	}
	return max(h.post, 1) - 1
}

func (h *fake) Is(name string, args ...Value) (bool, error) {
	h.calls = append(h.calls, name)
	switch name {
	case "has_post_thumbnail":
		return h.f.Posts[h.current()].Thumb, nil
	case "comments_open":
		return h.f.Open, nil
	case "post_password_required":
		return h.f.Comments.Password, nil
	case "have_comments":
		return h.f.Comments.Have, nil
	case "has_nav_menu":
		if args[0] != T("main") {
			h.t.Fatalf("has_nav_menu(%v)", args)
		}
	}
	yes, ok := h.f.Is[name]
	if !ok {
		h.t.Fatalf("conditional %s was not recorded", name)
	}
	return yes, nil
}

func (h *fake) Print(name string, args ...Value) (string, error) {
	h.calls = append(h.calls, name)
	if h.refused[name] && len(args) > 0 {
		return "", errUnserved
	}
	switch name {
	case "esc_url":
		return strings.NewReplacer("&", "&#038;", "'", "&#039;").Replace(args[0].S), nil
	case "home_url":
		return h.f.Home, nil
	case "get_bloginfo":
		if args[0].S == "name" {
			return h.f.Name, nil
		}
		return h.f.Tagline, nil
	case "wp_link_pages":
		if len(args) == 0 {
			return h.pagesOut, nil
		}
	}
	return h.hole(name), nil
}

func (h *fake) Get(name string, args ...Value) (Value, error) {
	h.calls = append(h.calls, name)
	switch name {
	case "get_the_ID":
		return I(h.f.Posts[h.current()].ID), nil
	case "get_the_title":
		return T(h.f.Posts[h.current()].Title), nil
	case "get_the_category_list":
		return T(h.hole(name)), nil
	case "get_the_tag_list":
		if h.f.Posts[h.current()].Tags {
			return T(h.hole(name)), nil
		}
		return B(false), nil
	case "get_comments_number":
		return value(h.f.Number), nil
	case "comments_template":
		if h.f.Comments == nil {
			return Value{}, nil
		}
		return T("comments.php"), nil
	case "get_comment_pages_count":
		return I(h.f.Comments.Pages), nil
	}
	h.t.Fatalf("get %s is not faked", name)
	return Value{}, nil
}

func (h *fake) Context(name string, args ...Value) (Value, error) {
	h.calls = append(h.calls, name)
	if name != "wp_get_theme" {
		h.t.Fatalf("context %s is not faked", name)
	}
	if h.refused[name] {
		return Value{}, errUnserved
	}
	th := h.f.Theme
	return J(`{"Name":` + Quote(th.Name) + `,"Version":"1.0.152","TextDomain":"royal-elementor-kit","Template":"royal-elementor-kit","Stylesheet":` + Quote(th.Stylesheet) + `}`), nil
}

func (h *fake) HavePosts() bool { return h.post < len(h.f.Posts) }
func (h *fake) ThePost()        { h.post++ }

func (h *fake) Part(kind Part, slug string) string { return slug + ".php" }

func (h *fake) Option(name string) (Value, bool, error) {
	h.calls = append(h.calls, "get_option "+name)
	switch name {
	case "date_format":
		return T(h.f.DateFormat), true, nil
	case "stylesheet":
		return T(h.f.Theme.Stylesheet), true, nil
	case "thread_comments":
		return value(h.f.Thread), true, nil
	case "page_comments":
		return value(h.f.Comments.PageComments), true, nil
	case ActivationOption:
		if v, ok := h.added[name]; ok {
			return v, true, nil
		}
		return T("1766400000"), h.f.Activation, nil
	}
	h.t.Fatalf("option %s is not faked", name)
	return Value{}, false, nil
}

func (h *fake) AddOption(name string, v Value) (bool, error) {
	h.added[name] = v
	return true, nil
}

func (h *fake) Time() (int64, error) { return 1766491200, nil }

func (h *fake) Translate(text, _ string) string { return text }

func (h *fake) AddSupport(feature, args string) error {
	h.support[feature] = args
	return nil
}

func (h *fake) RegisterNavMenu(location, description string) error {
	h.menus[location] = description
	return nil
}

func (h *fake) SetContentWidth(width uint32) error {
	h.width = int64(width)
	return nil
}

func (h *fake) EnqueueStyle(handle, src, _ string) error {
	h.styles = append(h.styles, handle)
	h.src = append(h.src, src)
	return nil
}

func (h *fake) EnqueueScript(handle string) error {
	h.scripts = append(h.scripts, handle)
	return nil
}

type golden struct {
	fixture, variant, url string
	facts                 facts
	page                  string
}

func (g golden) String() string { return g.fixture + " " + g.variant + " " + g.url }

func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		b.WriteByte(map[byte]byte{'n': '\n', 't': '\t', 'r': '\r', '\\': '\\'}[s[i]])
	}
	return b.String()
}

func goldens(t *testing.T) []golden {
	var all []golden
	for _, fixture := range []string{"default", "ttd"} {
		file, err := os.Open("../tests/golden/pages-" + fixture + ".tsv.gz")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		z, err := gzip.NewReader(file)
		if err != nil {
			t.Fatal(err)
		}
		lines := bufio.NewScanner(z)
		lines.Buffer(nil, 1<<24)
		for lines.Scan() {
			c := strings.Split(lines.Text(), "\t")
			g := golden{fixture: c[0], variant: c[1], url: unescape(c[2]), page: unescape(c[4])}
			if err := json.Unmarshal([]byte(unescape(c[3])), &g.facts); err != nil {
				t.Fatalf("%s: %v", g, err)
			}
			all = append(all, g)
		}
	}
	if len(all) < 110 {
		t.Fatalf("only %d golden pages", len(all))
	}
	return all
}

func newFake(t *testing.T, f *facts) *fake {
	return &fake{t: t, f: f, support: map[string]string{}, menus: map[string]string{}, added: map[string]Value{}, refused: map[string]bool{}}
}

// pattern turns the theme's output with placeholders into an anchored regexp.
func pattern(out string, holes []string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString(`^`)
	for i, part := range strings.Split(out, "\x00") {
		if i%2 == 0 {
			b.WriteString(regexp.QuoteMeta(part))
		} else {
			n, _ := strconv.Atoi(part)
			b.WriteString(holes[n])
		}
	}
	b.WriteString(`$`)
	return regexp.MustCompile(b.String())
}

// firstMiss names the first literal piece of the theme's output not found in order in the page.
func firstMiss(out, page string) string {
	at := 0
	for i, part := range strings.Split(out, "\x00") {
		if i%2 == 1 || part == "" {
			continue
		}
		found := strings.Index(page[at:], part)
		if found < 0 {
			end := min(len(page), at+300)
			return fmt.Sprintf("%q not found after %q", part, page[max(0, at-200):end])
		}
		at += found + len(part)
	}
	return "every piece is there; a placeholder's pattern does not fit"
}

func TestPagesMatchPHP(t *testing.T) {
	templates := map[string]int{}
	for _, g := range goldens(t) {
		h := newFake(t, &g.facts)
		templates[g.facts.Template]++
		out, err := Render(h, g.facts.Template)
		if err != nil {
			t.Fatalf("%s: %v", g, err)
		}
		if !pattern(out, h.holes).MatchString(g.page) {
			t.Errorf("%s: the page differs: %s", g, firstMiss(out, g.page))
		}
	}
	for _, file := range []string{"index.php", "single.php", "page.php", "404.php"} {
		if templates[file] == 0 {
			t.Errorf("no golden page of %s", file)
		}
	}
}

// A host that refuses wp_link_pages()'s arguments gets the same page when
// the post has one page, and stops when it has more.
func TestLinkPagesFallback(t *testing.T) {
	for _, g := range goldens(t) {
		if g.facts.Template != "single.php" && g.facts.Template != "page.php" {
			continue
		}
		h := newFake(t, &g.facts)
		want, _ := Render(h, g.facts.Template)
		h = newFake(t, &g.facts)
		h.refused["wp_link_pages"] = true
		got, err := Render(h, g.facts.Template)
		if err != nil {
			t.Fatalf("%s: %v", g, err)
		}
		if strings.Count(got, "\x00") != strings.Count(want, "\x00")-2 {
			t.Errorf("%s: the refused call still printed", g)
		}
		h = newFake(t, &g.facts)
		h.refused["wp_link_pages"] = true
		h.pagesOut = `<p class="post-nav-links">Pages: 1 2</p>`
		if _, err := Render(h, g.facts.Template); err == nil || !strings.HasPrefix(err.Error(), "wp_link_pages: ") {
			t.Errorf("%s: a paginated post's refusal gave %v", g, err)
		}
		return
	}
	t.Fatal("no singular golden page")
}

func TestHooksMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		h := newFake(t, &g.facts)
		if err := Styles(h); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(h.styles, g.facts.Styles) {
			t.Errorf("%s: styles %v, PHP's %v", g, h.styles, g.facts.Styles)
		}
		if !strings.HasSuffix(g.facts.StyleSrc, "/wp-content/themes/"+Slug+"/"+h.src[0]) {
			t.Errorf("%s: style %s, PHP's %s", g, h.src[0], g.facts.StyleSrc)
		}
		if reply := slices.Contains(h.scripts, "comment-reply"); reply != g.facts.Reply {
			t.Errorf("%s: comment-reply %v, PHP's %v", g, reply, g.facts.Reply)
		}
		if err := Setup(h); err != nil {
			t.Fatal(err)
		}
		checkSetup(t, g, h)
		if !g.facts.Activation {
			t.Errorf("%s: PHP kept no %s", g, ActivationOption)
		}
	}
}

// checkSetup compares the features and menus Setup added with PHP's, less core's own.
func checkSetup(t *testing.T, g golden, h *fake) {
	var want []string
	for _, f := range g.facts.Features {
		if !slices.Contains([]string{"core-block-patterns", "widgets-block-editor", "menus"}, f) {
			want = append(want, f)
		}
	}
	var got []string
	for f := range h.support {
		got = append(got, f)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s: features %v, PHP's %v", g, got, want)
	}
	if "["+h.support["html5"]+"]" != string(g.facts.HTML5) {
		t.Errorf("%s: html5 %s, PHP's %s", g, h.support["html5"], g.facts.HTML5)
	}
	for _, s := range []struct {
		feature string
		php     json.RawMessage
	}{{"custom-logo", g.facts.Logo}, {"custom-background", g.facts.Background}} {
		var mine map[string]any
		var php []map[string]any
		_ = json.Unmarshal([]byte(h.support[s.feature]), &mine)
		_ = json.Unmarshal(s.php, &php)
		for k, v := range mine {
			if php[0][k] != v {
				t.Errorf("%s: %s %s is %v, PHP's %v", g, s.feature, k, v, php[0][k])
			}
		}
	}
	locations := map[string]string{}
	_ = json.Unmarshal(g.facts.Locations, &locations)
	if !maps(locations, h.menus) {
		t.Errorf("%s: menus %v, PHP's %s", g, h.menus, g.facts.Locations)
	}
	if want := PHPInt(value(g.facts.ContentWidth)); h.width != want {
		t.Errorf("%s: content width %d, PHP's %d", g, h.width, want)
	}
}

func maps(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func TestFooterCredit(t *testing.T) {
	for _, g := range goldens(t) {
		want := g.facts.Theme.Name + ` Theme by <a href="https://royal-elementor-addons.com/">` + g.facts.Theme.Author + `.</a>`
		if g.facts.Theme.Author != AuthorLink || !strings.Contains(g.page, "\t\t\t\t\t"+want+"\t\t\t\t</div>") {
			t.Errorf("%s: no credit %q", g, want)
		}
	}
}
