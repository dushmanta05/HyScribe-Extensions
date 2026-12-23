// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The goldens reference/golden.sh records from Breadcrumb NavXT 7.5.2 in
// PHP WordPress: tests/golden for the default install, and the Theme Test
// Data's text in target/bcn-golden, which is not committed (its answers
// in tests/golden are hashes).
const (
	goldenDir = "../tests/golden"
	targetDir = "../../../../../target/bcn-golden"
)

type dumpPost struct {
	Type      string             `json:"type"`
	Status    string             `json:"status"`
	Parent    int64              `json:"parent"`
	Date      string             `json:"date"`
	Title     string             `json:"title"`
	TitleAttr *string            `json:"title_attr"`
	TheTitle  string             `json:"the_title"`
	Link      any                `json:"link"`
	Terms     map[string][]int64 `json:"terms"`
}

type dumpTerm struct {
	Taxonomy string `json:"taxonomy"`
	Name     string `json:"name"`
	Parent   int64  `json:"parent"`
	Link     string `json:"link"`
}

type dump struct {
	Home     string                       `json:"home"`
	Blogname string                       `json:"blogname"`
	Posts    map[string]dumpPost          `json:"posts"`
	Terms    map[string]dumpTerm          `json:"terms"`
	Users    map[string]map[string]string `json:"users"`
}

type facts struct {
	Is      []string                   `json:"is"`
	Object  map[string]any             `json:"object"`
	TheID   any                        `json:"the_id"`
	Options map[string]json.RawMessage `json:"options"`
	Search  string                     `json:"search_link"`
}

// fakeSite answers as PHP did on the recorded page.
type fakeSite struct {
	t       *testing.T
	f       facts
	d       *dump
	vars    url.Values
	fn      map[string]string
	missing map[string]bool
}

func (s *fakeSite) Option(name string) string {
	switch name {
	case "blogname":
		return s.d.Blogname
	case "home":
		return s.d.Home
	}
	var v any
	_ = json.Unmarshal(s.f.Options[name], &v)
	return Str(v)
}

func (s *fakeSite) Is(tag string) bool {
	for _, is := range s.f.Is {
		if is == tag {
			return true
		}
	}
	return false
}

func (s *fakeSite) QueryVar(name string) string { return s.vars.Get(name) }

func (s *fakeSite) Queried() Queried {
	o := s.f.Object
	switch {
	case o == nil:
		return Queried{}
	case o["term_id"] != nil:
		return Queried{"term", Int(o["term_id"]), Str(o["taxonomy"])}
	case o["post_type"] != nil:
		return Queried{"post", Int(o["ID"]), Str(o["post_type"])}
	}
	return Queried{"user", Int(o["ID"]), ""}
}

func (s *fakeSite) CurrentPost() *Post {
	if id := Int(s.f.TheID); id > 0 {
		return s.Post(id)
	}
	return nil
}

func (s *fakeSite) Post(id int64) *Post {
	p, ok := s.d.Posts[strconv.FormatInt(id, 10)]
	if !ok {
		return nil
	}
	return &Post{ID: id, Type: p.Type, Status: p.Status, Parent: p.Parent, Date: p.Date, Title: TitleFrom(p.Title, p.TitleAttr)}
}

func (s *fakeSite) Permalink(id int64) string {
	return Str(s.d.Posts[strconv.FormatInt(id, 10)].Link)
}

func (s *fakeSite) Terms(post int64, taxonomy string) []Term {
	ids := s.d.Posts[strconv.FormatInt(post, 10)].Terms[taxonomy]
	var out []Term
	for _, id := range ids {
		out = append(out, *s.Term(id, taxonomy))
	}
	return out
}

func (s *fakeSite) Term(id int64, taxonomy string) *Term {
	t, ok := s.d.Terms[strconv.FormatInt(id, 10)]
	if !ok || t.Taxonomy != taxonomy {
		return nil
	}
	return &Term{ID: id, Name: t.Name, Taxonomy: t.Taxonomy, Parent: t.Parent}
}

func (s *fakeSite) TermLink(id int64, taxonomy string) string {
	return s.d.Terms[strconv.FormatInt(id, 10)].Link
}

func (s *fakeSite) AuthorMeta(field string, user int64) string {
	return s.d.Users[strconv.FormatInt(user, 10)][field]
}

func (s *fakeSite) AuthorLink(user int64) string {
	return s.d.Users[strconv.FormatInt(user, 10)]["link"]
}

func (s *fakeSite) SearchLink(string) string { return s.f.Search }

func (s *fakeSite) HomeURL() string { return s.d.Home }

func (s *fakeSite) call(name, arg string) string {
	if out, ok := s.fn[name+"\t"+arg]; ok {
		return out
	}
	s.missing[name+"("+arg+")"] = true
	return arg
}

func (s *fakeSite) Kses(html string) string         { return s.call("fn-kses-bcn", html) }
func (s *fakeSite) KsesPost(html string) string     { return s.call("fn-kses-post", html) }
func (s *fakeSite) EscURL(u string) string          { return s.call("fn-esc_url", u) }
func (s *fakeSite) StripAllTags(text string) string { return s.call("fn-wp_strip_all_tags", text) }

func (s *fakeSite) Filter(_ string, value any, _ ...any) any { return value }

func unescapeCell(s string) string {
	return strings.NewReplacer(`\\`, `\`, `\t`, "\t", `\n`, "\n", `\r`, "\r").Replace(s)
}

func readTSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows [][]string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		cols := strings.Split(sc.Text(), "\t")
		for i := range cols {
			cols[i] = unescapeCell(cols[i])
		}
		rows = append(rows, cols)
	}
	return rows
}

func readFn(t *testing.T, path string) map[string]string {
	fn := map[string]string{}
	for _, row := range readTSV(t, path) {
		if len(row) == 3 {
			fn[row[0]+"\t"+row[1]] = row[2]
		}
	}
	return fn
}

func readDump(t *testing.T, dir, fixture, state string) *dump {
	t.Helper()
	path := filepath.Join(dir, "site-"+fixture+"-"+state+".json")
	if _, err := os.Stat(path); err != nil {
		path = filepath.Join(dir, "site-"+fixture+"-db.json")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var d dump
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	return &d
}

// variant is what PHP printed for one row, from a trail over the page.
func variant(t *Trail, name, args string) string {
	switch name {
	case "display", "unlinked", "reverse", "list", "list-unlinked-reverse":
		t.Breadcrumbs = nil
		t.Fill(true)
		template := TemplatePlain
		if strings.HasPrefix(name, "list") {
			template = TemplateList
		}
		return t.Display(name != "unlinked" && name != "list-unlinked-reverse", strings.Contains(name, "reverse"), template)
	case "jsonld", "jsonld-reverse":
		t.Breadcrumbs = nil
		t.Fill(true)
		return t.DisplayJSONLD(name == "jsonld-reverse")
	case "tha":
		t.Fill(false)
		return t.Display(true, false, TemplatePlain)
	}
	return t.RenderBlock(ParseBlockAttrs(args), t.Opt.Bool("bpaged_display"))
}

func runGoldens(t *testing.T, fixture, trailPath, dumpDir string) {
	rows := readTSV(t, trailPath)
	fn := readFn(t, filepath.Join(dumpDir, "fn-"+fixture+".tsv"))
	dumps := map[string]*dump{}
	var site *fakeSite
	var trail *Trail
	checked, failed := 0, 0
	missing := map[string]bool{}
	for _, row := range rows {
		if len(row) != 5 {
			t.Fatalf("row of %d columns: %q", len(row), row)
		}
		state, page, name, args, want := row[0], row[1], row[2], row[3], row[4]
		if name == "facts" {
			var f facts
			if err := json.Unmarshal([]byte(want), &f); err != nil {
				t.Fatal(err)
			}
			if dumps[state] == nil {
				dumps[state] = readDump(t, dumpDir, fixture, state)
			}
			u, _ := url.Parse(page)
			site = &fakeSite{t: t, f: f, d: dumps[state], vars: u.Query(), fn: fn, missing: missing}
			stored := ParseOpts(string(f.Options["bcn_options"]))
			defaults := DefaultOpts(Settings(Int(site.Option("page_on_front")), Int(site.Option("page_for_posts"))))
			trail = NewTrail(site, Load(stored, defaults, site.Option("page_on_front"), site.Option("page_for_posts")))
			continue
		}
		got := variant(trail, name, args)
		if strings.HasPrefix(want, "sha256:") {
			// golden.sh hashes the answer as its cell holds it, escaped.
			sum := sha256.Sum256([]byte(strings.NewReplacer(`\`, `\\`, "\t", `\t`, "\n", `\n`, "\r", `\r`).Replace(got)))
			got = "sha256:" + hex.EncodeToString(sum[:])
		}
		checked++
		if got != want {
			failed++
			if failed <= 12 {
				t.Errorf("%s %s %s %s\n got: %q\nwant: %q", fixture, state, page, name, got, want)
			}
		}
	}
	for call := range missing {
		t.Logf("no recorded answer for %s", call)
	}
	t.Logf("%s: %d rows checked, %d differ", fixture, checked, failed)
	if failed > 0 {
		t.Fail()
	}
}

func TestGoldensDefaultInstall(t *testing.T) {
	runGoldens(t, "default", filepath.Join(goldenDir, "trail-default.tsv"), goldenDir)
}

func TestGoldensThemeTestData(t *testing.T) {
	if _, err := os.Stat(filepath.Join(targetDir, "fn-ttd.tsv")); err != nil {
		t.Skip("the Theme Test Data dumps are not in target/bcn-golden: run reference/golden.sh ttd")
	}
	runGoldens(t, "ttd", filepath.Join(goldenDir, "trail-ttd.tsv"), targetDir)
}

func TestDefaultsMatchPHP(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(goldenDir, "info.json"))
	if err != nil {
		t.Fatal(err)
	}
	var info struct {
		Defaults  json.RawMessage `json:"defaults"`
		TrailOpts json.RawMessage `json:"trail_opt"`
	}
	if err := json.Unmarshal(raw, &info); err != nil {
		t.Fatal(err)
	}
	// bcn_breadcrumb_trail's own options, which a posting settings page
	// starts from.
	trail, _ := json.Marshal(ParseOpts(string(info.TrailOpts)))
	if mine, _ := json.Marshal(ParseOpts(trailOpt)); string(mine) != string(trail) {
		t.Errorf("data/trail-opt.json differs from PHP's:\n got %s\nwant %s", mine, trail)
	}
	want := ParseOpts(string(info.Defaults))
	got := DefaultOpts(Settings(0, 0))
	if fmt.Sprint(got.Keys()) != fmt.Sprint(want.Keys()) {
		t.Fatalf("keys differ:\n got %v\nwant %v", got.Keys(), want.Keys())
	}
	for _, k := range want.Keys() {
		w, _ := want.Get(k)
		g, _ := got.Get(k)
		if Str(w) != Str(g) {
			t.Errorf("%s: got %q, want %q", k, Str(g), Str(w))
		}
	}
}
