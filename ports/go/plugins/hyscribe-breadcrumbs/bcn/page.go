// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The markup of bcn_admin::admin_page() and adminKit's form, its
// whitespace as PHP prints it.

// EscTextarea is esc_textarea(): htmlspecialchars() with ENT_QUOTES, which
// encodes again and answers "" for invalid UTF-8.
func EscTextarea(s string) string {
	if !utf8.ValidString(s) {
		return ""
	}
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;").Replace(s)
}

// helper is __checked_selected_helper() of checked(), selected() and
// disabled().
func helper(a, b any, kind string) string {
	if Str(a) == Str(b) {
		return " " + kind + "='" + kind + "'"
	}
	return ""
}

func validID(name string) string {
	if name != "" && name[0] >= '0' && name[0] <= '9' {
		return "p" + name
	}
	return name
}

type form struct {
	b *strings.Builder
	a *Admin
}

func (f form) s(parts ...string) {
	for _, p := range parts {
		f.b.WriteString(p)
	}
}

func optName(key string) string { return "bcn_options[" + key + "]" }

func (f form) hidden(key string) {
	f.s(`<input type="hidden" name="`, EscAttr(optName(key)), `" id="`, EscAttr(validID(key[1:])), `" value="`, EscAttr(Str(f.a.value(key))), `" />`)
}

func (f form) label(id, title string) {
	f.s(`<label for="`, EscAttr(id), `">`, EscAttr(title), `</label>`)
}

func (f form) description(text string) {
	if text != "" {
		f.s(`<p class="description">`, EscAttr(text), `</p>`)
	}
}

func (f form) title(key string) string { return f.a.setting(key).Title }

func (f form) text(key, class string, disable bool, description string) {
	id := validID(key[1:])
	f.s("\t\t<tr valign=\"top\">\n\t\t\t<th scope=\"row\">\n\t\t\t\t")
	f.label(id, f.title(key))
	f.s("\t\t\t</th>\n\t\t\t<td>\n\t\t\t\t")
	if disable {
		f.hidden(key)
		class += " disabled"
	}
	f.s(`<input type="text" name="`, EscAttr(optName(key)), `" id="`, EscAttr(id), `" value="`, EscAttr(Str(f.a.value(key))), `" class="`, EscAttr(class), `" `, helper(disable, true, "disabled"), `/><br />`)
	f.description(description)
	f.s("\t\t\t</td>\n\t\t</tr>\n\t")
}

func (f form) textbox(key, height string, disable bool, description, class string) {
	id := validID(key[1:])
	class += " large-text"
	f.s("\t\t<tr valign=\"top\">\n\t\t\t<th scope=\"row\">\n\t\t\t\t")
	f.label(id, f.title(key))
	f.s("\t\t\t</th>\n\t\t\t<td>\n\t\t\t\t")
	if disable {
		f.hidden(key)
		class += " disabled"
	}
	f.s(`<textarea rows="`, EscAttr(height), `" name="`, EscAttr(optName(key)), `" id="`, EscAttr(id), `" class="`, EscAttr(class), `" `, helper(disable, true, "disabled"), `/>`, EscTextarea(Str(f.a.value(key))), `</textarea><br />`)
	f.description(description)
	f.s("\t\t\t</td>\n\t\t</tr>\n\t\t")
}

func (f form) check(key, instruction string, disable bool, description, class string) {
	id := validID(key[1:])
	f.s("\t\t<tr valign=\"top\">\n\t\t\t<th scope=\"row\">\n\t\t\t\t", EscAttr(f.title(key)), "\t\t\t</th>\n\t\t\t<td>\n\t\t\t\t<label for=\"", EscAttr(id), "\">\n\t\t\t\t\t")
	if disable {
		f.hidden(key)
		class += " disabled"
	}
	f.s(`<input type="checkbox" name="`, EscAttr(optName(key)), `" id="`, EscAttr(id), `" value="1" class="`, EscAttr(class), `" `, helper(disable, true, "disabled"), ` `, helper(f.a.value(key), true, "checked"), `/>`)
	f.s(EscAttr(instruction), "\t\t\t\t</label><br />\n\t\t\t\t")
	f.description(description)
	f.s("\t\t\t</td>\n\t\t</tr>\n\t")
}

func (f form) radio(key, value, instruction, class string) {
	class += " togx"
	f.s("\t\t<label>\n\t\t\t")
	f.s(`<input type="radio" name="`, EscAttr(optName(key)), `" id="`, EscAttr(validID(key[1:])), `" value="`, EscAttr(value), `" class="`, EscAttr(class), `" `, helper(false, true, "disabled"), ` `, helper(value, f.a.value(key), "checked"), `/>`)
	f.s(EscAttr(instruction), "\t\t</label><br/>\n\t")
}

func (f form) selectBox(key string, values []string, description string) {
	id := validID(key[1:])
	f.s("\t\t<tr valign=\"top\">\n\t\t\t<th scope=\"row\">\n\t\t\t\t")
	f.label(id, f.title(key))
	f.s("\t\t\t</th>\n\t\t\t<td>\n\t\t\t\t")
	var options strings.Builder
	for _, v := range values {
		options.WriteString(`<option value="` + EscAttr(v) + `" ` + helper(f.a.value(key), v, "selected") + `>` + EscAttr(v) + `</option>`)
	}
	f.s(`<select name="`, EscAttr(optName(key)), `" id="`, EscAttr(id), `" class="" `, helper(false, true, "disabled"), `>`, options.String(), `</select><br />`)
	f.description(description)
	f.s("\t\t\t</td>\n\t\t</tr>\n\t")
}

// dropdownPages is wp_dropdown_pages() with the plugin's arguments: the
// pages as get_pages() keeps them under the front, nested as
// Walker_PageDropdown prints them, nothing for none.
func (f form) dropdownPages(name, id string, selected any) {
	children := map[int64][]PageItem{}
	for _, p := range f.a.site.Pages() {
		children[p.Parent] = append(children[p.Parent], p)
	}
	if len(children[0]) == 0 {
		return
	}
	f.s("<select name='", EscAttr(name), "' id='", EscAttr(id), "'>\n")
	f.s("\t<option value=\"0\">&mdash; Select &mdash;</option>\n")
	var walk func(p PageItem, depth int)
	walk = func(p PageItem, depth int) {
		f.s("\t<option class=\"level-", strconv.Itoa(depth), "\" value=\"", strconv.FormatInt(p.ID, 10), "\"")
		if p.ID == Int(selected) {
			f.s(` selected="selected"`)
		}
		title := p.Title
		if title == "" {
			title = "#" + strconv.FormatInt(p.ID, 10) + " (no title)"
		}
		f.s(">", strings.Repeat("&nbsp;", depth*3), EscAttr(title), "</option>\n")
		for _, c := range children[p.ID] {
			walk(c, depth+1)
		}
	}
	for _, p := range children[0] {
		walk(p, 0)
	}
	f.s("</select>\n")
}

// titleCase is mb_convert_case( $s, MB_CASE_TITLE ).
func titleCase(s string) string {
	var b strings.Builder
	start := true
	for _, r := range s {
		if start {
			b.WriteRune(unicode.ToTitle(r))
		} else {
			b.WriteRune(unicode.ToLower(r))
		}
		start = !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\''
	}
	return b.String()
}

// Page is what bcn_admin::admin_page() prints, after deprecated settings'
// messages.
func (a *Admin) Page() string {
	a.deprecatedWarn()
	var b strings.Builder
	b.WriteString(a.render(a.messages))
	a.messages = nil
	b.WriteString("\t\t<div class=\"wrap\"><h1>" + EscAttr(fullName) + "</h1>\n\t\t")
	if !a.versionCheck(&b) {
		return b.String()
	}
	f := form{&b, a}
	f.s("\t\t<form action=\"", a.site.EscURL(a.site.AdminURL(pagePath)), "\" method=\"post\" id=\"bcn_admin-options\">\n\t\t\t")
	f.s(a.site.SettingsFields("bcn_options"))
	f.s("\t\t\t<div id=\"hasadmintabs\">\n\t\t\t<fieldset id=\"general\" class=\"bcn_options\">\n\t\t\t\t<legend class=\"screen-reader-text\" data-title=\"A collection of settings most likely to be modified are located under this tab.\">General</legend>\n\t\t\t\t<h2>General</h2>\n\t\t\t\t<table class=\"form-table\">\n\t\t\t\t\t")
	f.textbox("hseparator", "2", false, "Placed in between each breadcrumb.", "")
	f.s("\t\t\t\t</table>\n\t\t\t\t<h2>Current Item</h2>\n\t\t\t\t<table class=\"form-table adminkit-enset-top\">\n\t\t\t\t\t")
	f.check("bcurrent_item_linked", "Yes", false, "", "")
	f.check("bpaged_display", "Place the page number breadcrumb in the trail.", false, "Indicates that the user is on a page other than the first of a paginated archive or post.", "adminkit-enset-ctrl adminkit-enset")
	f.textbox("Hpaged_template", "4", false, "The template for paged breadcrumbs.", "adminkit-enset")
	f.s("\t\t\t\t</table>\n\t\t\t\t<h2>Home Breadcrumb</h2>\n\t\t\t\t<table class=\"form-table adminkit-enset-top\">\n\t\t\t\t\t")
	f.check("bhome_display", "Place the home breadcrumb in the trail.", false, "", "adminkit-enset-ctrl adminkit-enset")
	f.textbox("Hhome_template", "6", false, "The template for the home breadcrumb.", "adminkit-enset")
	f.textbox("Hhome_template_no_anchor", "4", false, "The template for the home breadcrumb, used when the breadcrumb is not linked.", "adminkit-enset")
	f.s("\t\t\t\t</table>\n\t\t\t\t<h2>Blog Breadcrumb</h2>\n\t\t\t\t<table class=\"form-table adminkit-enset-top\">\n\t\t\t\t\t")
	noBlog := a.site.Option("show_on_front") != "page" || Int(a.site.Option("page_for_posts")) < 1
	f.check("bblog_display", "Place the blog breadcrumb in the trail.", noBlog, "", "adminkit-enset-ctrl adminkit-enset")
	f.s("\t\t\t\t</table>\n\t\t\t\t<h2>Mainsite Breadcrumb</h2>\n\t\t\t\t<table class=\"form-table adminkit-enset-top\">\n\t\t\t\t\t")
	f.check("bmainsite_display", "Place the main site home breadcrumb in the trail in an multisite setup.", true, "", "adminkit-enset-ctrl adminkit-enset")
	f.textbox("Hmainsite_template", "6", true, "The template for the main site home breadcrumb, used only in multisite environments.", "adminkit-enset")
	f.textbox("Hmainsite_template_no_anchor", "4", true, "The template for the main site home breadcrumb, used only in multisite environments and when the breadcrumb is not linked.", "adminkit-enset")
	f.s("\t\t\t\t</table>\n\t\t\t\t")
	f.s("\t\t\t</fieldset>\n\t\t\t<fieldset id=\"post\" class=\"bcn_options\">\n\t\t\t\t<legend class=\"screen-reader-text\" data-title=\"The settings for all post types (Posts, Pages, and Custom Post Types) are located under this tab.\">Post Types</legend>\n\t\t\t")
	for _, pt := range PostTypes {
		if !pt.Public || a.setting("Hpost_"+pt.Name+"_template") == nil {
			continue
		}
		n, lc := pt.Name, strings.ToLower(pt.Singular)
		f.s("\t\t\t\t<h2>", EscAttr(pt.Singular), "</h2>\n\t\t\t\t<table class=\"form-table adminkit-enset-top\">\n\t\t\t\t\t")
		f.textbox("Hpost_"+n+"_template", "6", false, "The template for "+lc+" breadcrumbs.", "")
		f.textbox("Hpost_"+n+"_template_no_anchor", "4", false, "The template for "+lc+" breadcrumbs, used only when the breadcrumb is not linked.", "")
		if n != "page" && n != "post" {
			id := validID("apost_" + n + "_root")
			f.s("\t\t\t\t\t<tr valign=\"top\">\n\t\t\t\t\t\t<th scope=\"row\">\t\t\t\t\t\t\t<label for=\"", EscAttr(id), "\">", EscAttr(pt.Singular), " Root Page</label>\n\t\t\t\t\t\t</th>\n\t\t\t\t\t\t<td>\n\t\t\t\t\t\t\t")
			f.dropdownPages("bcn_options[apost_"+n+"_root]", id, a.value("apost_"+n+"_root"))
			f.s("\t\t\t\t\t\t</td>\n\t\t\t\t\t</tr>\n\t\t\t\t\t")
			f.check("bpost_"+n+"_archive_display", "Show the breadcrumb for the "+lc+" post type archives in the breadcrumb trail.", !pt.HasArchive, "", "")
		}
		if n == "page" {
			f.hidden("bpost_" + n + "_hierarchy_display")
			f.hidden("bpost_" + n + "_hierarchy_parent_first")
			f.hidden("bpost_" + n + "_taxonomy_referer")
		} else {
			f.check("bpost_"+n+"_hierarchy_display", "Show the hierarchy (specified below) leading to a "+lc+" in the breadcrumb trail.", false, "", "adminkit-enset-ctrl adminkit-enset")
			f.check("bpost_"+n+"_hierarchy_parent_first", "Use the parent of the "+lc+" as the primary hierarchy, falling back to the hierarchy selected below when the parent hierarchy is exhausted.", false, "", "adminkit-enset")
			f.check("bpost_"+n+"_taxonomy_referer", "Allow the referring page to influence the taxonomy selected for the hierarchy.", false, "", "adminkit-enset")
			f.s("\t\t\t\t\t<tr valign=\"top\">\n\t\t\t\t\t\t<th scope=\"row\">\n\t\t\t\t\t\t\t", EscAttr(pt.Singular), " Hierarchy\t\t\t\t\t\t</th>\n\t\t\t\t\t\t<td>\n\t\t\t\t\t\t\t")
			key := "Epost_" + n + "_hierarchy_type"
			f.radio(key, "BCN_POST_PARENT", "Post Parent", "adminkit-enset")
			f.radio(key, "BCN_DATE", "Dates", "adminkit-enset")
			for _, tax := range Taxonomies {
				if tax.Public && contains(tax.ObjectTypes, n) {
					f.radio(key, tax.Name, tax.Singular, "adminkit-enset")
				}
			}
			f.s("\t\t\t\t\t\t\t<p class=\"description\">\n\t\t\t\t\t\t\t")
			if pt.Hierarchical {
				f.s("The hierarchy which the breadcrumb trail will show.")
			} else {
				f.s("The hierarchy which the breadcrumb trail will show. Note that the &quot;Post Parent&quot; option may require an additional plugin to behave as expected since this is a non-hierarchical post type.")
			}
			f.s("\t\t\t\t\t\t\t</p>\n\t\t\t\t\t\t</td>\n\t\t\t\t\t</tr>\n\t\t\t\t\t")
		}
		f.s("\t\t\t\t</table>\n\t\t\t\t")
	}
	f.s("\t\t\t</fieldset>\n\t\t\t<fieldset id=\"tax\" class=\"bcn_options alttab\">\n\t\t\t\t<legend class=\"screen-reader-text\" data-title=\"The settings for all taxonomies (including Categories, Tags, and custom taxonomies) are located under this tab.\">Taxonomies</legend>\n\t\t\t")
	for _, tax := range Taxonomies {
		if !tax.Public || a.setting("Htax_"+tax.Name+"_template") == nil {
			continue
		}
		lc := strings.ToLower(tax.Label)
		f.s("\t\t\t\t<h2>", EscAttr(titleCase(tax.Label)), "</h2>\n\t\t\t\t<table class=\"form-table\">\n\t\t\t\t\t")
		f.textbox("Htax_"+tax.Name+"_template", "6", false, "The template for "+lc+" breadcrumbs.", "")
		f.textbox("Htax_"+tax.Name+"_template_no_anchor", "4", false, "The template for "+lc+" breadcrumbs, used only when the breadcrumb is not linked.", "")
		f.s("\t\t\t\t</table>\n\t\t\t\t")
	}
	f.s("\t\t\t</fieldset>\n\t\t\t<fieldset id=\"miscellaneous\" class=\"bcn_options\">\n\t\t\t\t<legend class=\"screen-reader-text\" data-title=\"The settings for author and date archives, searches, and 404 pages are located under this tab.\">Miscellaneous</legend>\n\t\t\t\t<h2>Author Archives</h2>\n\t\t\t\t<table class=\"form-table\">\n\t\t\t\t\t")
	f.textbox("Hauthor_template", "6", false, "The template for author breadcrumbs.", "")
	f.textbox("Hauthor_template_no_anchor", "4", false, "The template for author breadcrumbs, used only when the breadcrumb is not linked.", "")
	f.selectBox("Eauthor_name", a.setting("Eauthor_name").Values, `display_name uses the name specified in "Display name publicly as" under the user profile the others correspond to options in the user profile.`)
	f.s("\t\t\t\t\t<tr valign=\"top\">\n\t\t\t\t\t\t<th scope=\"row\">\n\t\t\t\t\t\t\t<label for=\"aauthor_root\">Author Root Page</label>\n\t\t\t\t\t\t</th>\n\t\t\t\t\t\t<td>\n\t\t\t\t\t\t\t")
	f.dropdownPages("bcn_options[aauthor_root]", "aauthor_root", a.value("aauthor_root"))
	f.s("\t\t\t\t\t\t</td>\n\t\t\t\t\t</tr>\n\t\t\t\t</table>\n\t\t\t\t<h2>Miscellaneous</h2>\n\t\t\t\t<table class=\"form-table\">\n\t\t\t\t\t")
	f.textbox("Hdate_template", "6", false, "The template for date breadcrumbs.", "")
	f.textbox("Hdate_template_no_anchor", "4", false, "The template for date breadcrumbs, used only when the breadcrumb is not linked.", "")
	f.textbox("Hsearch_template", "6", false, "The anchor template for search breadcrumbs, used only when the search results span several pages.", "")
	f.textbox("Hsearch_template_no_anchor", "4", false, "The anchor template for search breadcrumbs, used only when the search results span several pages and the breadcrumb is not linked.", "")
	f.text("S404_title", "regular-text", false, "")
	f.textbox("H404_template", "4", false, "The template for 404 breadcrumbs.", "")
	f.s("\t\t\t\t</table>\n\t\t\t\t", "\t\t\t</fieldset>\n\t\t\t", "\t\t\t</div>\n\t\t\t<p class=\"submit\"><input type=\"submit\" class=\"button-primary\" name=\"bcn_admin_options\" value=\"Save Changes\" /></p>\n\t\t</form>\n\t\t</div>\n\t\t")
	return b.String()
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// VersionCompare is PHP's version_compare() answering -1, 0 or 1.
func VersionCompare(a, b string) int {
	pa, pb := versionParts(a), versionParts(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		switch {
		case i >= len(pa):
			return -versionPartCompare(pb[i], "")
		case i >= len(pb):
			return versionPartCompare(pa[i], "")
		}
		if c := versionPartCompare(pa[i], pb[i]); c != 0 {
			return c
		}
	}
	return 0
}

func versionParts(v string) []string {
	var parts []string
	cur := ""
	kind := 0
	flush := func() {
		if cur != "" {
			parts = append(parts, cur)
		}
		cur = ""
	}
	for i := 0; i < len(v); i++ {
		c := v[i]
		k := 2
		switch {
		case c >= '0' && c <= '9':
			k = 1
		case c == '.' || c == '-' || c == '_' || c == '+':
			flush()
			kind = 0
			continue
		}
		if kind != 0 && k != kind {
			flush()
		}
		cur += string(c)
		kind = k
	}
	flush()
	return parts
}

// versionPartCompare orders two parts as php_version_compare(): numbers
// by value, special words by their rank, a number above any word but `pl`.
func versionPartCompare(a, b string) int {
	na, ea := strconv.Atoi(a)
	nb, eb := strconv.Atoi(b)
	switch {
	case a != "" && b != "" && ea == nil && eb == nil:
		return sign(na - nb)
	case ea == nil && a != "":
		return sign(versionRank("#") - versionRank(b))
	case eb == nil && b != "":
		return sign(versionRank(a) - versionRank("#"))
	}
	return sign(versionRank(a) - versionRank(b))
}

func versionRank(s string) int {
	switch {
	case s == "":
		return -6
	case strings.HasPrefix(s, "dev"):
		return 0
	case strings.HasPrefix(s, "alpha"), strings.HasPrefix(s, "a"):
		return 1
	case strings.HasPrefix(s, "beta"), strings.HasPrefix(s, "b"):
		return 2
	case strings.HasPrefix(s, "RC"), strings.HasPrefix(s, "rc"):
		return 3
	case s == "#":
		return 4
	case strings.HasPrefix(s, "pl"), strings.HasPrefix(s, "p"):
		return 5
	}
	return -6
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}
