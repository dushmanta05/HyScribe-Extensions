// SPDX-License-Identifier: AGPL-3.0-or-later

package switcher

import (
	"reflect"
	"strings"
	"testing"
)

// fakeSite answers each statement with the next of its answers and keeps
// what was run.
type fakeSite struct {
	answers    [][][]string
	failed     map[int]bool
	statements []string
	meta       map[uint64]map[string]string
	updates    []string
}

func (f *fakeSite) Table(name string) (string, error) { return "wp_" + name, nil }

func (f *fakeSite) Query(sql string, args ...any) ([][]string, bool) {
	n := len(f.statements)
	f.statements = append(f.statements, sql)
	if f.failed[n] {
		return nil, false
	}
	if n < len(f.answers) {
		return f.answers[n], true
	}
	return nil, true
}

func (f *fakeSite) MetaText(post uint64, key string) (string, error) {
	return f.meta[post][key], nil
}

func (f *fakeSite) UpdateMeta(post uint64, key, value, previous string) error {
	f.updates = append(f.updates, key+"="+value+" (was "+previous+")")
	return nil
}

func rows(values ...string) [][]string {
	out := make([][]string, len(values))
	for i, v := range values {
		out[i] = strings.Split(v, "|")
	}
	return out
}

func TestReadsTheForm(t *testing.T) {
	q := ParseQuery(`{"taxonomy_switcher":"1","taxonomy_switcher_nonce":"n","from_tax":" Category ",
		"to_tax":"khel<tags>","parent":" news ","terms":"3, 4 4,0,x,5"}`)
	got := ReadRequest(q)
	want := Request{Run: true, Nonce: "n", From: "category", To: "kheltags", Parent: "news", Terms: []uint64{3, 4, 5}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if ReadRequest(ParseQuery("not json")).Run {
		t.Error("not JSON runs a switch")
	}
	if ParseQuery(`{"count":2}`)["count"] != "2" {
		t.Error("a number is not read as text")
	}
}

func TestSelectsAllListedOrDescendantTerms(t *testing.T) {
	// 1 > 2 > 3, 1 > 4, 5 alone
	all := []Term{{1, 0}, {2, 1}, {3, 2}, {4, 1}, {5, 0}}
	for _, c := range []struct {
		only   []uint64
		parent uint64
		want   []uint64
	}{
		{nil, 0, []uint64{1, 2, 3, 4, 5}},
		{[]uint64{5, 3, 9}, 0, []uint64{3, 5}},
		{nil, 1, []uint64{2, 3, 4}},
		{[]uint64{3, 5}, 1, []uint64{3}},
		{nil, 5, nil},
	} {
		if got := SelectTerms(all, c.only, c.parent); !reflect.DeepEqual(got, c.want) {
			t.Errorf("only %v parent %d: got %v, want %v", c.only, c.parent, got, c.want)
		}
	}
}

func TestSwitchMovesTermsAndClearsTheChildrensParent(t *testing.T) {
	site := &fakeSite{answers: [][][]string{
		rows("category", "kheltags", "wp_theme"),
		rows("1"),
		rows("1|0", "2|1", "3|2", "5|0"),
		nil,
		nil,
		rows("40"),
	}, meta: map[uint64]map[string]string{40: {"_menu_item_type": "taxonomy", "_menu_item_object": "category"}}}
	r := Request{Run: true, From: "category", To: "kheltags", Parent: "1"}
	got, err := Switch(site, r)
	if err != nil || got != (Outcome{Result: "switched", Count: 2}) {
		t.Fatalf("got %+v %v", got, err)
	}
	ran := site.statements
	if !strings.Contains(ran[3], "SET taxonomy = %s WHERE taxonomy = %s AND term_id IN ( %d, %d )") {
		t.Errorf("move: %s", ran[3])
	}
	if !strings.Contains(ran[4], "SET parent = 0 WHERE parent = %d AND term_id IN ( %d, %d )") {
		t.Errorf("parent: %s", ran[4])
	}
	if !strings.Contains(ran[5], "meta_value IN ( %s, %s )") {
		t.Errorf("menu items: %s", ran[5])
	}
	if !reflect.DeepEqual(site.updates, []string{"_menu_item_object=kheltags (was category)"}) {
		t.Errorf("menu updates: %v", site.updates)
	}
}

func TestSwitchReportsAFailedMove(t *testing.T) {
	site := &fakeSite{
		answers: [][][]string{rows("category"), rows("7|0")},
		failed:  map[int]bool{2: true},
	}
	got, _ := Switch(site, Request{Run: true, From: "category", To: "post_tag"})
	if got.Result != "failed" {
		t.Fatalf("got %+v", got)
	}
}

func TestSwitchFindsNoTerms(t *testing.T) {
	site := &fakeSite{answers: [][][]string{rows("category"), rows("7|0")}}
	got, _ := Switch(site, Request{Run: true, From: "category", To: "post_tag", Terms: []uint64{9}})
	if got.Result != "none" || len(site.statements) != 2 {
		t.Fatalf("got %+v after %v", got, site.statements)
	}
}

func TestSwitchRefusesUnknownOrEqualTaxonomiesAndMissingParents(t *testing.T) {
	for _, r := range []Request{
		{From: "category", To: "nav_menu"},
		{From: "category", To: "category"},
		{From: "nope", To: "post_tag"},
		{From: "category", To: "post_tag", Parent: "missing-slug"},
	} {
		site := &fakeSite{answers: [][][]string{rows("category", "nav_menu")}}
		if got, _ := Switch(site, r); got.Result != "invalid" {
			t.Errorf("%+v: got %+v", r, got)
		}
	}
}

func TestOffersPublicAndUsedTaxonomiesButNotInternalOnes(t *testing.T) {
	site := &fakeSite{answers: [][][]string{rows("category", "kheltags", "nav_menu", "wp_theme")}}
	got, _ := Taxonomies(site)
	if want := []string{"category", "post_tag", "post_format", "kheltags"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestNoticesAreEscaped(t *testing.T) {
	html := Notices(ParseQuery(`{"ts_result":"switched","count":"1","from_tax":"<b>","to_tax":"x","terms":"3,4"}`))
	for _, want := range []string{"Switching 1 term with the taxonomy &#039;&lt;b&gt;&#039;", "these terms: 3, 4"} {
		if !strings.Contains(html, want) {
			t.Errorf("notice lacks %q: %s", want, html)
		}
	}
	if strings.Contains(html, "<b>") {
		t.Error("markup is not escaped")
	}
	if Notices(Query{}) != "" {
		t.Error("a notice without a result")
	}
}

func TestPageKeepsTheFormsValues(t *testing.T) {
	html := Page([]string{"category", "kheltags"}, Query{"to_tax": "kheltags", "terms": `1,"2`}, "abc")
	for _, want := range []string{
		`name="taxonomy_switcher_nonce" value="abc"`,
		`<option value="kheltags" selected='selected'>kheltags</option>`,
		`name="terms" value="1,&quot;2"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}

func TestResultPathCarriesTheResult(t *testing.T) {
	r := Request{From: "category", To: "kheltags", Terms: []uint64{3, 4}}
	if got := ResultPath(r, Outcome{Result: "switched", Count: 2}); got !=
		"tools.php?page=taxonomy-switcher&ts_result=switched&count=2&from_tax=category&to_tax=kheltags&terms=3%2C4" {
		t.Errorf("got %s", got)
	}
	if got := ResultPath(r, invalid("a b")); !strings.Contains(got, "&message=a%20b&") {
		t.Errorf("got %s", got)
	}
}

func TestEncodesQueryValues(t *testing.T) {
	if got := Encode("a b&c/é"); got != "a%20b%26c%2F%C3%A9" {
		t.Fatalf("got %s", got)
	}
}
