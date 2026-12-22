// SPDX-License-Identifier: AGPL-3.0-or-later

// Package switcher is HyScribe Taxonomy Switcher's logic: reading the form,
// choosing the terms, the statements that move them and the page's markup.
// What it reads and writes goes through Site, which the plugin answers from
// the host and the tests from a fake, so `go test` runs it natively.
package switcher

import (
	"strconv"
	"strings"
	"unicode"
)

// PageSlug is the page's slug, as in PHP.
const PageSlug = "taxonomy-switcher"

// LoadHook is `load-{$page_hook}` of the page under Tools.
const LoadHook = "load-tools_page_taxonomy-switcher"

// NonceAction is the action the form's nonce is made for, and nonceName
// the field that carries it.
const (
	NonceAction = "taxonomy-switcher"
	nonceName   = "taxonomy_switcher_nonce"
)

// corePublic are the taxonomies WordPress registers as public, offered even
// with no terms.
var corePublic = []string{"category", "post_tag", "post_format"}

// internal are the taxonomies WordPress registers as not public: never
// offered.
var internal = []string{
	"nav_menu",
	"link_category",
	"wp_theme",
	"wp_template_part_area",
	"wp_pattern_category",
}

// Request is what the form asks for.
type Request struct {
	Run   bool
	Nonce string
	From  string
	To    string
	// Parent is a term ID or a slug in the "from" taxonomy; empty for none.
	Parent string
	Terms  []uint64
}

// ReadRequest reads the form from `$_GET`.
func ReadRequest(q Query) Request {
	return Request{
		Run:    q["taxonomy_switcher"] == "1",
		Nonce:  q[nonceName],
		From:   SanitizeTaxonomy(q["from_tax"]),
		To:     SanitizeTaxonomy(q["to_tax"]),
		Parent: strings.TrimSpace(q["parent"]),
		Terms:  ParseIDList(q["terms"]),
	}
}

// SanitizeTaxonomy is a taxonomy name as WordPress allows one: lowercase
// letters, digits, `_` and `-`, at most 32 characters.
func SanitizeTaxonomy(raw string) string {
	var b strings.Builder
	n := 0
	for _, c := range strings.TrimSpace(raw) {
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			if n == 32 {
				break
			}
			b.WriteRune(c)
			n++
		}
	}
	return b.String()
}

// parseID is a decimal ID: an optional `+`, then digits only.
func parseID(s string) (uint64, bool) {
	n, err := strconv.ParseUint(strings.TrimPrefix(s, "+"), 10, 64)
	return n, err == nil
}

// ParseIDList is `wp_parse_id_list()`: numbers split on commas and white
// space, each once, zero dropped.
func ParseIDList(raw string) []uint64 {
	seen := map[uint64]bool{}
	var ids []uint64
	parts := strings.FieldsFunc(raw, func(c rune) bool { return c == ',' || unicode.IsSpace(c) })
	for _, part := range parts {
		if id, ok := parseID(strings.TrimSpace(part)); ok && id > 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

// Term is a term of the "from" taxonomy and its parent.
type Term struct{ ID, Parent uint64 }

// SelectTerms are the terms to move: every term of the taxonomy, kept to
// only when given, and to the descendants of parent when it is not zero.
func SelectTerms(all []Term, only []uint64, parent uint64) []uint64 {
	var below map[uint64]bool
	if parent > 0 {
		below = map[uint64]bool{}
		frontier := []uint64{parent}
		for len(frontier) > 0 {
			at := frontier[len(frontier)-1]
			frontier = frontier[:len(frontier)-1]
			for _, t := range all {
				if t.Parent == at && !below[t.ID] {
					below[t.ID] = true
					frontier = append(frontier, t.ID)
				}
			}
		}
	}
	var chosen []uint64
	for _, t := range all {
		if below != nil && !below[t.ID] {
			continue
		}
		if len(only) > 0 && !contains(only, t.ID) {
			continue
		}
		chosen = append(chosen, t.ID)
	}
	return chosen
}

func contains[T comparable](list []T, v T) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// Site is what a switch reads and writes. Query runs one statement,
// `$wpdb->prepare()`'s text and values (each a string or an int64), and
// answers its rows, each value its text ("" for NULL); ok is false when it
// failed.
type Site interface {
	Table(name string) (string, error)
	Query(sql string, args ...any) (rows [][]string, ok bool)
	MetaText(post uint64, key string) (string, error)
	UpdateMeta(post uint64, key, value, previous string) error
}

func field(row []string, i int) uint64 {
	if i >= len(row) {
		return 0
	}
	n, _ := parseID(strings.TrimSpace(row[i]))
	return n
}

// Taxonomies are the ones offered: WordPress's public ones and every other
// one holding terms, but WordPress's internal ones.
func Taxonomies(site Site) ([]string, error) {
	tt, err := site.Table("term_taxonomy")
	if err != nil {
		return nil, err
	}
	rows, _ := site.Query("SELECT DISTINCT taxonomy FROM " + tt + " ORDER BY taxonomy")
	list := append([]string{}, corePublic...)
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		if name := row[0]; !contains(internal, name) && !contains(list, name) {
			list = append(list, name)
		}
	}
	return list, nil
}

// resolveParent is the parent term the form names, by ID or by slug, in
// taxonomy: zero for none, found false when it names a term not there.
func resolveParent(site Site, taxonomy, parent string) (id uint64, found bool, err error) {
	if parent == "" {
		return 0, true, nil
	}
	tt, err := site.Table("term_taxonomy")
	if err != nil {
		return 0, false, err
	}
	var rows [][]string
	if n, ok := parseID(parent); ok {
		rows, _ = site.Query("SELECT term_id FROM "+tt+" WHERE taxonomy = %s AND term_id = %d",
			taxonomy, int64(n))
	} else {
		terms, err := site.Table("terms")
		if err != nil {
			return 0, false, err
		}
		rows, _ = site.Query("SELECT t.term_id FROM "+terms+" t INNER JOIN "+tt+
			" tt ON tt.term_id = t.term_id WHERE tt.taxonomy = %s AND t.slug = %s", taxonomy, parent)
	}
	if len(rows) > 0 {
		id = field(rows[0], 0)
	}
	return id, id > 0, nil
}

// Outcome is what a switch did, for the notices.
type Outcome struct {
	// Result is switched, none, invalid or failed.
	Result  string
	Count   int
	Message string
}

func invalid(message string) Outcome { return Outcome{Result: "invalid", Message: message} }

// marks are `%d, %d, ...` and the IDs as values, for an `IN ( ... )` list.
func marks(ids []uint64, mark string) (string, []any) {
	list := make([]string, len(ids))
	values := make([]any, len(ids))
	for i, id := range ids {
		list[i] = mark
		if mark == "%s" {
			values[i] = strconv.FormatUint(id, 10)
		} else {
			values[i] = int64(id)
		}
	}
	return strings.Join(list, ", "), values
}

// Switch moves the chosen terms, their direct children's parent cleared
// when limited by a parent, and the menu items linking to them.
func Switch(site Site, r Request) (Outcome, error) {
	offered, err := Taxonomies(site)
	if err != nil {
		return Outcome{}, err
	}
	if !contains(offered, r.From) || !contains(offered, r.To) {
		return invalid("Choose taxonomies from the lists."), nil
	}
	if r.From == r.To {
		return invalid("The two taxonomies must differ."), nil
	}
	parent, found, err := resolveParent(site, r.From, r.Parent)
	if err != nil {
		return Outcome{}, err
	}
	if !found {
		return invalid(`The parent term is not in the "from" taxonomy.`), nil
	}

	tt, err := site.Table("term_taxonomy")
	if err != nil {
		return Outcome{}, err
	}
	rows, _ := site.Query("SELECT term_id, parent FROM "+tt+" WHERE taxonomy = %s", r.From)
	all := make([]Term, 0, len(rows))
	for _, row := range rows {
		all = append(all, Term{ID: field(row, 0), Parent: field(row, 1)})
	}
	ids := SelectTerms(all, r.Terms, parent)
	if len(ids) == 0 {
		return Outcome{Result: "none"}, nil
	}

	list, values := marks(ids, "%d")
	if _, ok := site.Query("UPDATE "+tt+" SET taxonomy = %s WHERE taxonomy = %s AND term_id IN ( "+list+" )",
		append([]any{r.To, r.From}, values...)...); !ok {
		return Outcome{Result: "failed"}, nil
	}
	if parent > 0 {
		site.Query("UPDATE "+tt+" SET parent = 0 WHERE parent = %d AND term_id IN ( "+list+" )",
			append([]any{int64(parent)}, values...)...)
	}
	if err := moveMenuItems(site, ids, r.From, r.To); err != nil {
		return Outcome{}, err
	}
	return Outcome{Result: "switched", Count: len(ids)}, nil
}

// moveMenuItems makes menu items of type `taxonomy` that link to a moved
// term name its new taxonomy.
func moveMenuItems(site Site, ids []uint64, from, to string) error {
	postmeta, err := site.Table("postmeta")
	if err != nil {
		return err
	}
	list, values := marks(ids, "%s")
	rows, _ := site.Query("SELECT post_id FROM "+postmeta+
		" WHERE meta_key = '_menu_item_object_id' AND meta_value IN ( "+list+" )", values...)
	for _, row := range rows {
		id := field(row, 0)
		if id == 0 {
			continue
		}
		kind, err := site.MetaText(id, "_menu_item_type")
		if err != nil {
			return err
		}
		object, err := site.MetaText(id, "_menu_item_object")
		if err != nil {
			return err
		}
		if kind != "taxonomy" || object != from {
			continue
		}
		if err := site.UpdateMeta(id, "_menu_item_object", to, from); err != nil {
			return err
		}
	}
	return nil
}

// Encode is `rawurlencode()`.
func Encode(text string) string {
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || strings.IndexByte("-_.~", c) >= 0 {
			b.WriteByte(c)
		} else {
			b.WriteString("%" + strings.ToUpper(strconv.FormatUint(uint64(c)>>4, 16)) +
				strings.ToUpper(strconv.FormatUint(uint64(c)&15, 16)))
		}
	}
	return b.String()
}

// ResultPath is the page's address, relative to the admin, with the result
// to show.
func ResultPath(r Request, o Outcome) string {
	path := "tools.php?page=" + PageSlug + "&ts_result=" + o.Result
	switch o.Result {
	case "switched":
		path += "&count=" + strconv.Itoa(o.Count)
	case "invalid":
		path += "&message=" + Encode(o.Message)
	}
	path += "&from_tax=" + Encode(r.From) + "&to_tax=" + Encode(r.To)
	if r.Parent != "" {
		path += "&parent=" + Encode(r.Parent)
	}
	if len(r.Terms) > 0 {
		list := make([]string, len(r.Terms))
		for i, id := range r.Terms {
			list[i] = strconv.FormatUint(id, 10)
		}
		path += "&terms=" + Encode(strings.Join(list, ","))
	}
	return path
}
