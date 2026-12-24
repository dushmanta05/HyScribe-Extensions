// SPDX-License-Identifier: AGPL-3.0-or-later

package st

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

// The goldens: WPFront Scroll Top 3.1.0's answers, recorded by
// reference/golden.sh from the PHP plugin.
const goldens = "../tests/golden/oracle.jsonl"

type row struct {
	Kind string `json:"kind"`
	// normalize
	In  json.RawMessage `json:"in"`
	Out json.RawMessage `json:"out"`
	// front
	State   string          `json:"state"`
	Stored  json.RawMessage `json:"stored"`
	Page    any             `json:"page"` // "404" is a number: PHP made the key an int
	Flags   map[string]any  `json:"flags"`
	Enabled bool            `json:"enabled"`
	HTML    string          `json:"html"`
	Assets  []phpAsset      `json:"assets"`
	CSS     string          `json:"css"`
	// rest
	Case   string          `json:"case"`
	User   string          `json:"user"`
	Body   json.RawMessage `json:"body"`
	Status int             `json:"status"`
	Data   json.RawMessage `json:"data"`
}

type phpAsset struct {
	Kind     string `json:"kind"`
	Handle   string `json:"handle"`
	Src      string `json:"src"`
	Ver      string `json:"ver"`
	Strategy string `json:"strategy"`
	Async    bool   `json:"async"`
	Data     string `json:"data"`
	After    []any  `json:"after"`
}

func readGoldens(t *testing.T) []row {
	t.Helper()
	f, err := os.Open(goldens)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []row
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<22)
	for sc.Scan() {
		var r row
		// {plugins} is the plugins URL, which esc_url() would not keep.
		line := bytes.ReplaceAll(sc.Bytes(), []byte("{plugins}"), []byte(pluginsURL))
		if err := json.Unmarshal(line, &r); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, r)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

// same compares two JSON texts as values, numbers by their text, with
// last_updated left out (it is the time of the save).
func same(t *testing.T, a, b string) bool {
	t.Helper()
	decode := func(s string) any {
		d := json.NewDecoder(bytes.NewReader([]byte(s)))
		d.UseNumber()
		var v any
		if err := d.Decode(&v); err != nil {
			t.Fatalf("%v: %s", err, s)
		}
		strip(v)
		return v
	}
	return reflect.DeepEqual(decode(a), decode(b))
}

func strip(v any) {
	if m, ok := v.(map[string]any); ok {
		delete(m, "last_updated")
		for _, x := range m {
			strip(x)
		}
	}
}

func object(t *testing.T, raw json.RawMessage) Object {
	t.Helper()
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	o, ok := ParseObject(string(raw))
	if !ok {
		t.Fatalf("not an object: %s", raw)
	}
	return o
}

func TestGoldens(t *testing.T) {
	rows := readGoldens(t)
	count := map[string]int{}
	for i, r := range rows {
		count[r.Kind]++
		switch r.Kind {
		case "normalize":
			got := Normalize(object(t, r.In)).JSON()
			if !same(t, got, string(r.Out)) {
				t.Errorf("row %d normalize %s:\n got %s\nwant %s", i+1, r.In, got, r.Out)
			}
		case "front":
			checkFront(t, i+1, r)
		case "rest":
			checkRest(t, i+1, r)
		case "sanitize":
			checkSanitize(t, i+1, line(t, i))
		default:
			t.Fatalf("row %d: kind %q", i+1, r.Kind)
		}
	}
	if count["normalize"] == 0 || count["front"] == 0 || count["rest"] == 0 || count["sanitize"] == 0 {
		t.Fatalf("goldens incomplete: %v", count)
	}
	t.Logf("rows: %v", count)
}

func pageOf(r row) Page {
	on := func(name string) bool { b, _ := r.Flags[name].(bool); return b }
	p := Page{
		// show_on_front is "posts", so the posts page is the front page.
		Front: on("is_home"), Home: on("is_home"),
		Category: on("is_category"), Author: on("is_author"), Tag: on("is_tag"),
		Search: on("is_search"), Archive: on("is_archive"),
	}
	if n, ok := r.Flags["post"].(float64); ok {
		p.Post = strconv.Itoa(int(n))
	}
	return p
}

// pluginURL is the PHP plugin's folder; the port's is its own, the only
// difference in the URLs.
const (
	pluginsURL = "http://example.test/wp-content/plugins"
	pluginURL  = pluginsURL + "/wpfront-scroll-top"
)

func checkFront(t *testing.T, n int, r row) {
	s := Load(object(t, r.Stored))
	p := pageOf(r)
	where := fmt.Sprint(r.State, "/", r.Page)
	if got := Enabled(s, p); got != r.Enabled {
		t.Errorf("row %d %s: enabled %v, want %v", n, where, got, r.Enabled)
	}
	if got := Button(s, p, pluginURL); got != r.HTML {
		t.Errorf("row %d %s: html\n got %s\nwant %s", n, where, got, r.HTML)
	}
	if got := CSS(s); got != r.CSS {
		t.Errorf("row %d %s: css\n got %s\nwant %s", n, where, got, r.CSS)
	}
	got := Assets(s, p)
	// PHP enqueues the style first only by its queue's order: scripts and
	// styles are kept apart, so compare each kind in order.
	var want []Asset
	for _, a := range r.Assets {
		if a.Ver != Version {
			t.Errorf("row %d %s: version %q", n, where, a.Ver)
		}
		x := Asset{Script: a.Kind == "script", Handle: a.Handle, Async: a.Async && a.Strategy == "async", Data: a.Data}
		if len(a.After) > 0 {
			if css, ok := a.After[0].(string); ok {
				x.After = css
			}
		}
		if path, ok := cutPrefix(a.Src, pluginURL+"/"); ok {
			x.Path = path
		} else {
			x.URL = a.Src
		}
		want = append(want, x)
	}
	if !sameAssets(got, want) {
		t.Errorf("row %d %s: assets\n got %+v\nwant %+v", n, where, got, want)
	}
}

func cutPrefix(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):], true
	}
	return s, false
}

func sameAssets(a, b []Asset) bool {
	pick := func(list []Asset, script bool) []Asset {
		var out []Asset
		for _, x := range list {
			if x.Script == script {
				out = append(out, x)
			}
		}
		return out
	}
	return reflect.DeepEqual(pick(a, true), pick(b, true)) && reflect.DeepEqual(pick(a, false), pick(b, false))
}

// The option every request of the goldens starts from.
var restStart = `{"enabled":false,"margin_x":11,"image":"3.png"}`

func checkRest(t *testing.T, n int, r row) {
	var got struct {
		status int
		body   string
		stored string
	}
	stored, _ := ParseObject(restStart)
	if r.User != "admin" {
		// The option is left as it was.
		got.status, got.body, got.stored = 403, ForbiddenJSON(), restStart
	} else {
		params := RestSanitize(object(t, r.Body))
		status, body, write := SaveAnswer(params, stored, 1767225600)
		got.status, got.body = status, body
		got.stored = restStart
		if write != nil {
			got.stored = write.JSON()
		}
	}
	if got.status != r.Status {
		t.Errorf("row %d rest %s: status %d, want %d", n, r.Case, got.status, r.Status)
	}
	if !same(t, got.body, string(r.Data)) {
		t.Errorf("row %d rest %s: body\n got %s\nwant %s", n, r.Case, got.body, r.Data)
	}
	if !same(t, got.stored, string(r.Stored)) {
		t.Errorf("row %d rest %s: stored\n got %s\nwant %s", n, r.Case, got.stored, r.Stored)
	}
}

// TestEscURLEmptied is a URL that is empty once its line breaks are gone,
// which the fuzzer found: PHP answers "http://".
func TestEscURLEmptied(t *testing.T) {
	for in, want := range map[string]string{"%0A": "http://", "%0d%0a": "http://", "%0A%0D/x": "/x"} {
		if got := EscURLRaw(in); got != want {
			t.Errorf("EscURLRaw(%q) = %q, want %q", in, got, want)
		}
	}
}

// sanitizeRow is a "sanitize" row; its "in" and "css" are strings, which
// row reads as other kinds' fields.
type sanitizeRow struct {
	In     string `json:"in"`
	EscURL string `json:"esc_url"`
	URLRaw string `json:"url_raw"`
	CSS    string `json:"css"`
	Color  string `json:"color"`
	Text   string `json:"text"`
}

func line(t *testing.T, i int) sanitizeRow {
	t.Helper()
	f, err := os.ReadFile(goldens)
	if err != nil {
		t.Fatal(err)
	}
	var r sanitizeRow
	if err := json.Unmarshal(bytes.Split(f, []byte("\n"))[i], &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func checkSanitize(t *testing.T, n int, r sanitizeRow) {
	in := StrV(r.In)
	for _, c := range []struct{ what, got, want string }{
		{"esc_url", EscURL(r.In), r.EscURL},
		{"url", sanitize("button_action_page_url", in, StrV("")).S, r.URLRaw},
		{"css", sanitize("css_extra_css", in, StrV("")).S, r.CSS},
		{"color", sanitize("svg_icon_color", in, StrV("#000000")).S, r.Color},
		{"text", sanitize("text_button_text", in, StrV("")).S, r.Text},
	} {
		if c.got != c.want {
			t.Errorf("row %d %s of %q: got %q, want %q", n, c.what, r.In, c.got, c.want)
		}
	}
}
