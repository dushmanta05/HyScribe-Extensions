// SPDX-License-Identifier: AGPL-3.0-or-later

package switcher

import (
	"strconv"
	"strings"
)

// Notices are the notices for a result the page was sent back with.
func Notices(q Query) string {
	from, to := q["from_tax"], q["to_tax"]
	class := "error"
	var lines []string
	switch q["ts_result"] {
	case "switched":
		count, _ := strconv.ParseUint(q["count"], 10, 64)
		terms := strconv.FormatUint(count, 10) + " terms"
		if count == 1 {
			terms = "1 term"
		}
		lines = append(lines, "Switching "+terms+" with the taxonomy '"+from+"' to the taxonomy '"+to+"'")
		if parent, only := q["parent"], q["terms"]; parent != "" {
			lines = append(lines, "Limiting the switch by the parent term "+parent)
		} else if only != "" {
			lines = append(lines, "Limiting the switch to these terms: "+strings.ReplaceAll(only, ",", ", "))
		}
		lines = append(lines, "Taxonomies switched for "+terms+"!")
		class = "updated"
	case "none":
		lines = []string{`No terms to be switched. Check if the term exists in your "from" taxonomy.`}
	case "invalid":
		lines = []string{q["message"]}
	case "failed":
		lines = []string{"The database refused the switch."}
	default:
		return ""
	}
	var body strings.Builder
	for _, l := range lines {
		body.WriteString("<p>" + EscHTML(l) + "</p>")
	}
	return `<div id="message" class="` + class + ` notice is-dismissible">` + body.String() + "</div>"
}

func options(list []string, current string) string {
	var b strings.Builder
	for _, name := range list {
		selected := ""
		if name == current {
			selected = " selected='selected'"
		}
		name = EscAttr(name)
		b.WriteString(`<option value="` + name + `"` + selected + `>` + name + "</option>")
	}
	return b.String()
}

// Page is Tools > Taxonomy Switcher: the notices, then the form, sent with
// GET as in PHP, with the nonce and the taxonomies offered.
func Page(list []string, q Query, nonce string) string {
	return `<div id="wds-taxonomy-switcher" class="wrap ` + PageSlug + `"><h2>Taxonomy Switcher</h2>` + Notices(q) +
		`<form method="get">` +
		`<input type="hidden" name="` + nonceName + `" value="` + EscAttr(nonce) + `" />` +
		`<input type="hidden" name="taxonomy_switcher" value="1" />` +
		`<input type="hidden" name="page" value="` + PageSlug + `" />` +
		`<table class="form-table"><tbody>` +
		`<tr><th scope="row"><label for="from_tax">Taxonomy to switch from:</label></th>` +
		`<td><select name="from_tax" id="from_tax">` + options(list, q["from_tax"]) + `</select></td></tr>` +
		`<tr><th scope="row"><label for="to_tax">Taxonomy to switch to:</label></th>` +
		`<td><select name="to_tax" id="to_tax">` + options(list, q["to_tax"]) + `</select></td></tr>` +
		`<tr><th scope="row"><label for="taxonomy-switcher-terms">Comma separated list of term ids to switch</label></th>` +
		`<td><input placeholder="1,2,13" class="regular-text" type="text" id="taxonomy-switcher-terms" name="terms" value="` + EscAttr(q["terms"]) + `" /></td></tr>` +
		`<tr><th scope="row"><label for="taxonomy-switcher-parent">Limit taxonomy switch for child terms of a specific parent. Use term ID or slug.</label></th>` +
		`<td><input class="regular-text" type="text" id="taxonomy-switcher-parent" name="parent" value="` + EscAttr(q["parent"]) + `" placeholder="Parent term ID or slug" /></td></tr>` +
		`</tbody></table>` +
		`<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Switch Taxonomies" /></p>` +
		`</form></div>`
}
