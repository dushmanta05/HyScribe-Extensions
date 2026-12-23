// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	"strconv"
	"strings"
)

// Breadcrumb is bcn_breadcrumb.
type Breadcrumb struct {
	title            string
	template         string
	templateNoAnchor string
	linked           bool
	url              string
	id               any // int64, or nil for none
	types            []string
}

// newBreadcrumb is bcn_breadcrumb's constructor.
func (t *Trail) newBreadcrumb(title, template string, types []string, url string, id any, linked bool) *Breadcrumb {
	b := &Breadcrumb{types: types, id: id}
	b.title = filterString(t.site, "bcn_breadcrumb_title", title, b)
	b.templateNoAnchor = DefaultTemplateNoAnchor
	switch {
	case template == "":
		t.setTemplate(b, DefaultTemplate)
	case linked:
		t.setTemplate(b, template)
	default:
		b.templateNoAnchor = t.kses(filterString(t.site, "bcn_breadcrumb_template_no_anchor", template, b))
		t.setTemplate(b, DefaultTemplate)
	}
	b.url = filterString(t.site, "bcn_breadcrumb_url", strings.Trim(url, " \t\n\r\x00\x0B"), b)
	t.setLinked(b, linked)
	return b
}

func filterString(site Site, hook string, value string, b *Breadcrumb) string {
	return Str(site.Filter(hook, value, b.types, b.id))
}

func (t *Trail) setTemplate(b *Breadcrumb, template string) {
	b.template = t.kses(filterString(t.site, "bcn_breadcrumb_template", template, b))
}

func (t *Trail) setLinked(b *Breadcrumb, linked bool) {
	b.linked = Truthy(t.site.Filter("bcn_breadcrumb_linked", linked, b.types, b.id))
}

func (b *Breadcrumb) addType(kind string) { b.types = append(b.types, kind) }

// Pair is one key of a PHP array whose order matters.
type Pair struct {
	Key   string
	Value string
}

// assemble is bcn_breadcrumb::assemble(): the template's tags replaced one
// after another, as str_replace() with arrays does.
func (t *Trail) assemble(b *Breadcrumb, linked bool, position int, current bool) string {
	aria := ""
	if current {
		aria = `aria-current="page"`
	}
	types := toStrings(t.site.Filter("bcn_breadcrumb_types", b.types, b.id))
	plain := EscAttr(t.site.StripAllTags(b.title))
	replacements := []Pair{
		{"bcn-aria-current", aria},
		{"%link%", t.site.EscURL(b.url)},
		{"%htitle%", t.kses(b.title)},
		{"%type%", EscAttr(strings.Join(types, " "))},
		{"%ftitle%", plain},
		{"%fhtitle%", t.kses(b.title)},
		{"%position%", strconv.Itoa(position)},
		{"%title%", plain},
	}
	if v, ok := t.site.Filter("bcn_template_tags", replacements, b.types, b.id).([]Pair); ok {
		replacements = v
	}
	out := b.templateNoAnchor
	if b.linked && linked {
		out = b.template
	}
	for _, r := range replacements {
		out = strings.ReplaceAll(out, r.Key, r.Value)
	}
	return out
}

// assembleJSONLD is bcn_breadcrumb::assemble_json_ld(), encoded.
func (t *Trail) assembleJSONLD(b *Breadcrumb, position int) string {
	item := `{"@type":"ListItem","position":` + strconv.Itoa(position) +
		`,"item":{"@id":` + jsonString(t.site.EscURL(b.url)) +
		`,"name":` + jsonString(EscAttr(b.title)) + `}}`
	if v, ok := t.site.Filter("bcn_breadcrumb_assembled_json_ld_array", RawJSON(item), b.types, b.id).(RawJSON); ok {
		return string(v)
	}
	return item
}

// RawJSON is a PHP array the host is handed as JSON as it is.
type RawJSON string

func toStrings(v any) []string {
	switch x := v.(type) {
	case []string:
		return x
	case []any:
		out := make([]string, 0, len(x))
		for _, s := range x {
			out = append(out, Str(s))
		}
		return out
	case []Pair:
		out := make([]string, 0, len(x))
		for _, p := range x {
			out = append(out, p.Value)
		}
		return out
	case nil:
		return nil
	}
	return []string{Str(v)}
}
