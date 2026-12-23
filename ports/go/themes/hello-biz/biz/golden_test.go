// SPDX-License-Identifier: AGPL-3.0-or-later

package biz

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

// facts are what Hello Biz asked of WordPress on a page, as reference/oracle.php recorded them.
type facts struct {
	Is      map[string]bool `json:"is"`
	Name    string          `json:"name"`
	Tagline string          `json:"tagline"`
	Home    string          `json:"home"`
	Query   string          `json:"query"`
	Found   int64           `json:"found"`
	Pages   int64           `json:"pages"`
	Posts   []struct {
		ID    int64 `json:"id"`
		Tag   bool  `json:"tag"`
		Thumb bool  `json:"thumb"`
	} `json:"posts"`
	Comments *struct {
		Supports bool            `json:"supports"`
		Have     bool            `json:"have"`
		Open     bool            `json:"open"`
		Number   json.RawMessage `json:"number"`
	} `json:"comments"`
	Settings     json.RawMessage            `json:"settings"`
	Thread       json.RawMessage            `json:"thread"`
	Menu1        bool                       `json:"menu1"`
	Menu2        bool                       `json:"menu2"`
	Filters      map[string]json.RawMessage `json:"filters"`
	Excerpt      string                     `json:"excerpt"`
	Stripped     string                     `json:"stripped"`
	ContentWidth json.RawMessage            `json:"content_width"`
	Styles       []string                   `json:"styles"`
	Features     []string                   `json:"features"`
	HTML5        json.RawMessage            `json:"html5"`
	Logo         json.RawMessage            `json:"logo"`
	Locations    json.RawMessage            `json:"locations"`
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
	t       *testing.T
	f       *facts
	post    int
	holes   []string
	styles  []string
	scripts []string
	width   int64
	support map[string]string
	menus   map[string]string
	// unserved answers found_posts as HyScribe 0.2.8 does.
	unserved bool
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

func (h *fake) Filter(hook string, v Value, args ...Value) Value {
	if hook == "hello-plus-theme/display-default-header" || hook == "hello-plus-theme/display-default-footer" {
		var err error
		if v, err = DisplayFilter(h, v); err != nil {
			h.t.Fatal(err)
		}
	}
	if raw, ok := h.f.Filters[hook]; ok {
		return value(raw)
	}
	return v
}

func (h *fake) Fire(string) {}

func (h *fake) current() int {
	if h.post == 0 || h.post > len(h.f.Posts) {
		h.t.Fatalf("no current post (%d of %d)", h.post, len(h.f.Posts))
	}
	return h.post - 1
}

func (h *fake) Is(name string, args ...Value) (bool, error) {
	switch name {
	case "has_tag":
		return h.f.Posts[h.current()].Tag, nil
	case "has_post_thumbnail":
		return h.f.Posts[h.current()].Thumb, nil
	case "post_type_supports":
		return h.f.Comments.Supports, nil
	case "have_comments":
		return h.f.Comments.Have, nil
	case "comments_open":
		return h.f.Comments.Open, nil
	}
	yes, ok := h.f.Is[name]
	if !ok {
		h.t.Fatalf("conditional %s was not recorded", name)
	}
	return yes, nil
}

func (h *fake) Print(name string, args ...Value) (string, error) {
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
	case "get_search_query":
		return h.f.Query, nil
	case "get_post_field":
		return h.f.Excerpt, nil
	case "wp_strip_all_tags":
		return h.f.Stripped, nil
	case "wp_nav_menu":
		if strings.Contains(args[0].S, "menu-1") && !h.f.Menu1 || strings.Contains(args[0].S, "menu-2") && !h.f.Menu2 {
			return "", nil
		}
	}
	return h.hole(name), nil
}

func (h *fake) Get(name string, args ...Value) (Value, error) {
	switch name {
	case "comments_template":
		if h.f.Comments == nil {
			return Value{}, nil
		}
		return T("comments.php"), nil
	case "get_post_type":
		return T("post"), nil
	case "get_comments_number":
		return value(h.f.Comments.Number), nil
	case "max_num_pages":
		return I(h.f.Pages), nil
	case "found_posts":
		if h.unserved {
			return Value{}, errUnserved
		}
		return I(h.f.Found), nil
	case "get_queried_object_id":
		return I(0), nil
	case "get_the_ID":
		return I(h.f.Posts[h.current()].ID), nil
	case "get_search_form":
		return J("[]"), nil
	}
	h.t.Fatalf("get %s is not faked", name)
	return Value{}, nil
}

func (h *fake) Context(name string, args ...Value) (Value, error) { return args[0], nil }

func (h *fake) HavePosts() bool { return h.post < len(h.f.Posts) }
func (h *fake) ThePost()        { h.post++ }
func (h *fake) RewindPosts()    { h.post = 0 }

func (h *fake) Part(kind Part, slug string) string {
	return slug + ".php"
}

func (h *fake) Option(name string) (Value, bool, error) {
	switch name {
	case SettingsOption:
		if string(h.f.Settings) == "null" {
			return Value{}, false, nil
		}
		return value(h.f.Settings), true, nil
	case "thread_comments":
		return value(h.f.Thread), true, nil
	}
	h.t.Fatalf("option %s is not faked", name)
	return Value{}, false, nil
}

func (h *fake) UpdateOption(name string, v Value) error {
	h.t.Fatalf("a visitor's page wrote %s", name)
	return nil
}

func (h *fake) Translate(text, _ string) string { return text }

func (h *fake) Plural(single, plural string, n uint64, _ string) string {
	if n == 1 {
		return single
	}
	return plural
}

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

func (h *fake) EnqueueStyle(handle, _, _ string) error {
	h.styles = append(h.styles, handle)
	return nil
}

func (h *fake) EnqueueScript(handle string) error {
	h.scripts = append(h.scripts, handle)
	return nil
}

type golden struct {
	fixture, state, variant, url string
	facts                        facts
	page                         string
}

func (g golden) String() string { return g.fixture + " " + g.state + " " + g.variant + " " + g.url }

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
			g := golden{fixture: c[0], state: c[1], variant: c[2], url: unescape(c[3]), page: unescape(c[5])}
			if err := json.Unmarshal([]byte(unescape(c[4])), &g.facts); err != nil {
				t.Fatalf("%s: %v", g, err)
			}
			all = append(all, g)
		}
	}
	if len(all) < 90 {
		t.Fatalf("only %d golden pages", len(all))
	}
	return all
}

func newFake(t *testing.T, f *facts) *fake {
	return &fake{t: t, f: f, support: map[string]string{}, menus: map[string]string{}}
}

// pattern turns the theme's output with placeholders into an anchored regexp.
func pattern(out string, holes []string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString(`^`)
	parts := strings.Split(out, "\x00")
	for i, part := range parts {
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
	for _, g := range goldens(t) {
		h := newFake(t, &g.facts)
		out, err := Render(h, "index.php")
		if err != nil {
			t.Fatalf("%s: %v", g, err)
		}
		if g.facts.Is["is_search"] {
			unserved := newFake(t, &g.facts)
			unserved.unserved = true
			again, err := Render(unserved, "index.php")
			if g.facts.Pages > 1 {
				if !errors.Is(err, errUnserved) {
					t.Errorf("%s: without found_posts: %v", g, err)
				}
			} else if again != out {
				t.Errorf("%s: counting the loop differs from found_posts", g)
			}
		}
		if !pattern(out, h.holes).MatchString(g.page) {
			t.Errorf("%s: the page differs: %s", g, firstMiss(out, g.page))
		}
		if g.facts.Comments != nil && g.facts.Comments.Open && g.facts.Comments.Supports && Truthy(value(g.facts.Thread)) &&
			!slices.Contains(h.scripts, "comment-reply") {
			t.Errorf("%s: comment-reply was not enqueued", g)
		}
	}
}

func TestHooksMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		h := newFake(t, &g.facts)
		meta, err := Description(h)
		if err != nil {
			t.Fatal(err)
		}
		has := strings.Contains(g.page, `<meta name="description"`)
		if meta != "" && !strings.Contains(g.page, meta) || meta == "" && has {
			t.Errorf("%s: description %q, PHP's page has one: %v", g, meta, has)
		}
		if err := Styles(h); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(h.styles, g.facts.Styles) && !(len(h.styles) == 0 && len(g.facts.Styles) == 0) {
			t.Errorf("%s: styles %v, PHP's %v", g, h.styles, g.facts.Styles)
		}
		if err := ContentWidth(h); err != nil {
			t.Fatal(err)
		}
		if want := PHPInt(value(g.facts.ContentWidth)); h.width != want {
			t.Errorf("%s: content width %d, PHP's %d", g, h.width, want)
		}
		if !strings.Contains(g.page, ` ehbiz-default"`) {
			t.Errorf("%s: no ehbiz-default body class", g)
		}
		if err := Setup(h); err != nil {
			t.Fatal(err)
		}
		checkSetup(t, g, h)
	}
}

// checkSetup compares the features and menus Setup added with PHP's, less
// core's own and the starter content the port leaves out.
func checkSetup(t *testing.T, g golden, h *fake) {
	var want []string
	for _, f := range g.facts.Features {
		if !slices.Contains([]string{"core-block-patterns", "widgets-block-editor", "block-templates", "menus", "starter-content"}, f) {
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
	if args, ok := h.support["html5"]; ok && "["+args+"]" != string(g.facts.HTML5) {
		t.Errorf("%s: html5 %s, PHP's %s", g, args, g.facts.HTML5)
	}
	if args, ok := h.support["custom-logo"]; ok {
		var mine, php map[string]any
		_ = json.Unmarshal([]byte(args), &mine)
		var list []map[string]any
		_ = json.Unmarshal(g.facts.Logo, &list)
		php = list[0]
		for k, v := range mine {
			if php[k] != v {
				t.Errorf("%s: custom-logo %s is %v, PHP's %v", g, k, v, php[k])
			}
		}
	}
	locations := map[string]string{}
	_ = json.Unmarshal(g.facts.Locations, &locations)
	if len(locations) != len(h.menus) {
		t.Errorf("%s: menus %v, PHP's %s", g, h.menus, g.facts.Locations)
	}
	for k, v := range locations {
		if h.menus[k] != v {
			t.Errorf("%s: menu %s is %q, PHP's %q", g, k, h.menus[k], v)
		}
	}
}

func TestBodyClass(t *testing.T) {
	cases := map[string]string{
		`["home","blog"]`:   `["home","blog","ehbiz-default"]`,
		`[]`:                `["ehbiz-default"]`,
		`{"0":"a","5":"b"}`: `{"0":"a","5":"b","6":"ehbiz-default"}`,
		`{"x":"a"}`:         `{"x":"a","0":"ehbiz-default"}`,
		`not json`:          `not json`,
		`"text"`:            `"text"`,
	}
	for in, want := range cases {
		if got := BodyClass(J(in)); got.S != want {
			t.Errorf("%s: %s, want %s", in, got.S, want)
		}
	}
	if got := BodyClass(T("a")); got != T("a") {
		t.Errorf("text changed: %v", got)
	}
}
