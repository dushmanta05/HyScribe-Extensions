// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	"strconv"
	"strings"
)

// Trail is bcn_breadcrumb_trail: the breadcrumbs in the order they were
// added, the current item first, and the settings.
type Trail struct {
	Breadcrumbs []*Breadcrumb
	Opt         *Opts
	site        Site
	kses_       map[string]string
}

// NewTrail is a trail over site with the settings opt.
func NewTrail(site Site, opt *Opts) *Trail {
	return &Trail{site: site, Opt: opt, kses_: map[string]string{}}
}

// kses is wp_kses() with the plugin's allowed HTML, once per text.
func (t *Trail) kses(html string) string {
	if out, ok := t.kses_[html]; ok {
		return out
	}
	out := t.site.Kses(html)
	t.kses_[html] = out
	return out
}

func (t *Trail) add(b *Breadcrumb) *Breadcrumb {
	t.Breadcrumbs = append(t.Breadcrumbs, b)
	return b
}

func (t *Trail) opt(key string) string { return t.Opt.Str(key) }

func (t *Trail) on(key string) bool { return t.Opt.Bool(key) }

func (t *Trail) frontPage() int64 { return Int(t.site.Option("page_on_front")) }

func (t *Trail) doSearch(search string, paged bool) {
	b := t.add(t.newBreadcrumb(search, t.opt("Hsearch_template_no_anchor"), []string{"search", "current-item"},
		t.site.SearchLink(search), nil, false))
	if t.on("bcurrent_item_linked") || (paged && t.on("bpaged_display")) {
		t.setTemplate(b, t.opt("Hsearch_template"))
		t.setLinked(b, true)
	}
}

func (t *Trail) doAuthor(user int64, paged bool) {
	field := t.opt("Eauthor_name")
	switch field {
	case "display_name", "nickname", "first_name", "last_name":
	default:
		return
	}
	b := t.add(t.newBreadcrumb(t.site.AuthorMeta(field, user), t.opt("Hauthor_template_no_anchor"),
		[]string{"author", "current-item"}, t.site.AuthorLink(user), user, false))
	if t.on("bcurrent_item_linked") || (paged && t.on("bpaged_display")) {
		t.setTemplate(b, t.opt("Hauthor_template"))
		t.setLinked(b, true)
	}
}

// pickPostTerm is pick_post_term(): the deepest of the post's terms that
// form one line of parents, else the first.
func (t *Trail) pickPostTerm(id int64, taxonomy string) *Term {
	terms := t.site.Terms(id, taxonomy)
	if terms == nil {
		return nil
	}
	use := 0
	var potential int64
	for i, term := range terms {
		if term.Parent > 0 && (potential == 0 || term.Parent == potential) {
			use = i
			potential = term.ID
		}
	}
	term := terms[use]
	return &term
}

func isHierarchical(taxonomy string) bool {
	tax := TaxonomyOf(taxonomy)
	return tax != nil && tax.Hierarchical
}

func (t *Trail) postHierarchy(post *Post) {
	if t.on("bpost_" + post.Type + "_hierarchy_display") {
		kind := t.opt("Epost_" + post.Type + "_hierarchy_type")
		switch kind {
		case "BCN_DATE":
			// The titles are the post's date, the links the global post's,
			// as get_the_time() is called with and without the post.
			if d, ok := ParseDate(post.Date); ok {
				link := d
				if global := t.site.CurrentPost(); global != nil {
					if g, ok := ParseDate(global.Date); ok {
						link = g
					}
				}
				t.doDate(d, link, post.Type, false, false, 3)
				t.doDate(d, link, post.Type, false, false, 2)
				t.doDate(d, link, post.Type, false, false, 1)
			}
		case "BCN_POST_PARENT":
			front := t.frontPage()
			if post.Parent > 0 && post.ID != post.Parent && front != post.Parent {
				t.postParents(post.Parent, front)
			}
		default:
			if isHierarchical(kind) {
				term := t.pickPostTerm(post.ID, kind)
				if v, ok := t.site.Filter("bcn_pick_post_term", term, post.ID, post.Type, kind).(*Term); ok {
					term = v
				} else {
					term = nil
				}
				if term != nil {
					t.termParents(term, post.Type)
				}
			} else {
				t.postTerms(post.ID, post.Type, kind)
			}
		}
	}
}

func (t *Trail) postTerms(id int64, postType, taxonomy string) {
	terms := t.site.Terms(id, taxonomy)
	if v, ok := t.site.Filter("bcn_post_terms", terms, taxonomy, id).([]Term); ok {
		terms = v
	} else {
		terms = nil
	}
	if terms == nil {
		return
	}
	if len(terms) == 1 {
		t.termParents(&terms[0], postType)
		return
	}
	var title strings.Builder
	for i, term := range terms {
		if i > 0 {
			title.WriteString(", ")
		}
		link := t.maybeAddPostTypeArg(t.site.TermLink(term.ID, term.Taxonomy), "", term.Taxonomy)
		title.WriteString(strings.NewReplacer("%title%", term.Name, "%link%", link, "%htitle%", term.Name,
			"%type%", term.Taxonomy).Replace(t.opt("Htax_" + term.Taxonomy + "_template")))
	}
	t.add(t.newBreadcrumb(title.String(), "%htitle%", []string{"taxonomy", taxonomy}, "", nil, false))
}

// termParents adds term and its parents; postType is "" for none.
func (t *Trail) termParents(term *Term, postType string) {
	for seen := 0; term != nil && seen < 64; seen++ {
		t.add(t.newBreadcrumb(term.Name, t.opt("Htax_"+term.Taxonomy+"_template"), []string{"taxonomy", term.Taxonomy},
			t.maybeAddPostTypeArg(t.site.TermLink(term.ID, term.Taxonomy), postType, term.Taxonomy), term.ID, true))
		if term.Parent == 0 || term.Parent == term.ID {
			return
		}
		term = t.site.Term(term.Parent, term.Taxonomy)
	}
}

// postParents adds the post id and its parents up to the front page.
func (t *Trail) postParents(id, front int64) {
	for seen := 0; seen < 64; seen++ {
		parent := t.site.Post(id)
		if parent == nil {
			return
		}
		if Truthy(t.site.Filter("bcn_show_post_private", parent.Status != "private", parent.ID)) {
			t.add(t.newBreadcrumb(parent.Title, t.opt("Hpost_"+parent.Type+"_template"),
				[]string{"post", "post-" + parent.Type}, t.site.Permalink(id), id, true))
		}
		if !(parent.Parent > 0 && id != parent.Parent && front != parent.Parent) {
			return
		}
		id = parent.Parent
	}
}

func (t *Trail) doPost(post *Post, forceLink, paged, current bool) {
	if post == nil {
		return
	}
	if current || Truthy(t.site.Filter("bcn_show_post_private", post.Status != "private", post.ID)) {
		b := t.add(t.newBreadcrumb(post.Title, t.opt("Hpost_"+post.Type+"_template_no_anchor"),
			[]string{"post", "post-" + post.Type}, t.site.Permalink(post.ID), post.ID, false))
		if current {
			b.addType("current-item")
		}
		if forceLink || (current && t.on("bcurrent_item_linked")) || (paged && t.on("bpaged_display")) {
			t.setTemplate(b, t.opt("Hpost_"+post.Type+"_template"))
			t.setLinked(b, true)
		}
	}
	front := t.frontPage()
	if t.on("bpost_"+post.Type+"_hierarchy_parent_first") && post.Parent > 0 && post.ID != post.Parent && front != post.Parent {
		t.doPost(t.site.Post(post.Parent), true, false, false)
		return
	}
	t.postHierarchy(post)
}

func (t *Trail) doArchiveByTerm(term *Term, paged bool) {
	if term == nil {
		return
	}
	b := t.add(t.newBreadcrumb(term.Name, t.opt("Htax_"+term.Taxonomy+"_template_no_anchor"),
		[]string{"archive", "taxonomy", term.Taxonomy, "current-item"},
		t.maybeAddPostTypeArg(t.site.TermLink(term.ID, term.Taxonomy), "", term.Taxonomy), term.ID, false))
	if t.on("bcurrent_item_linked") || (paged && t.on("bpaged_display")) {
		t.setTemplate(b, t.opt("Htax_"+term.Taxonomy+"_template"))
		t.setLinked(b, true)
	}
	if term.Parent != 0 {
		t.termParents(t.site.Term(term.Parent, term.Taxonomy), "")
	}
}

var dateTypes = [...]string{"", "date-year", "date-month", "date-day"}

// doDate is do_year(), do_month() or do_day() by level (1, 2, 3): its
// title from d, its link from linked.
func (t *Trail) doDate(d, linked Date, postType string, paged, current bool, level int) {
	var title string
	switch level {
	case 1:
		title = strconv.Itoa(d.Year)
	case 2:
		title = months[d.Month-1]
	default:
		title = zeroise(d.Day, 2)
	}
	link := DateLink(t.site.Option("home"), t.site.Option("permalink_structure"), linked, level)
	b := t.add(t.newBreadcrumb(title, t.opt("Hdate_template_no_anchor"), []string{"archive", dateTypes[level]},
		t.maybeAddPostTypeArg(link, postType, ""), nil, false))
	if current {
		b.addType("current-item")
	}
	if !current || t.on("bcurrent_item_linked") || (paged && t.on("bpaged_display")) {
		t.setTemplate(b, t.opt("Hdate_template"))
		t.setLinked(b, true)
	}
}

func (t *Trail) doHome(forceLink, paged, current bool) {
	if !t.on("bhome_display") {
		return
	}
	b := t.add(t.newBreadcrumb(t.site.Option("blogname"), t.opt("Hhome_template_no_anchor"), []string{"home"},
		t.site.HomeURL(), nil, false))
	if current {
		b.addType("current-item")
	}
	if forceLink || (current && t.on("bcurrent_item_linked")) || (paged && t.on("bpaged_display")) {
		t.setTemplate(b, t.opt("Hhome_template"))
		t.setLinked(b, true)
	}
}

// typeQueryVar is get_type_string_query_var().
func (t *Trail) typeQueryVar(fallback string) string {
	kind := t.site.QueryVar("post_type")
	if kind == "" {
		if post := t.site.CurrentPost(); post != nil {
			kind = post.Type
		} else {
			kind = fallback
		}
	}
	return EscAttr(kind)
}

// maybeAddPostTypeArg adds `post_type` to url unless kind is post or the
// first post type of taxonomy; kind "" is the query's.
func (t *Trail) maybeAddPostTypeArg(url, kind, taxonomy string) string {
	if kind == "" {
		kind = t.typeQueryVar("post")
	}
	add := kind != "post"
	if tax := TaxonomyOf(taxonomy); add && tax != nil && len(tax.ObjectTypes) > 0 && kind == tax.ObjectTypes[0] {
		add = false
	}
	var tax any
	if taxonomy != "" {
		tax = taxonomy
	}
	if Truthy(t.site.Filter("bcn_add_post_type_arg", add, kind, tax)) {
		return AddQueryArg("post_type", kind, url)
	}
	return url
}

// typeArchive is type_archive() for a term: its post type. The post type
// archive it may add belongs to a post type a plugin registers, which the
// host does not list.
func (t *Trail) typeArchive(term *Term) string {
	kind := ""
	// A post format's archive has its post types as an array in the
	// `post_type` query var (_post_format_request()), which no type follows.
	if term == nil {
		kind = t.typeQueryVar("post")
	} else if tax := TaxonomyOf(term.Taxonomy); tax != nil && len(tax.ObjectTypes) > 0 && term.Taxonomy != "post_format" &&
		Truthy(t.site.Filter("bcn_show_type_term_archive", true, term.Taxonomy)) {
		kind = Str(t.site.Filter("bcn_type_archive_post_type", t.typeQueryVar(tax.ObjectTypes[0])))
	}
	return kind
}

func (t *Trail) doRoot(kind string, root any, paged, current bool) {
	if kind == "page" {
		return
	}
	id := Int(root)
	front := t.frontPage()
	if id <= 0 || id == front {
		return
	}
	post := t.site.Post(id)
	if post == nil {
		return
	}
	b := t.add(t.newBreadcrumb(post.Title, t.opt("Hpost_"+kind+"_template_no_anchor"),
		[]string{kind + "-root", "post", "post-" + kind}, t.site.Permalink(id), id, false))
	if current {
		b.addType("current-item")
	}
	if !current || t.on("bcurrent_item_linked") || (paged && t.on("bpaged_display")) {
		t.setTemplate(b, t.opt("Hpost_"+kind+"_template"))
		t.setLinked(b, true)
	}
	if post.Parent > 0 && post.ID != post.Parent && front != post.Parent {
		t.postParents(post.Parent, front)
	}
}

func (t *Trail) rootOpt(kind string) (any, bool) {
	v, ok := t.Opt.Get("apost_" + kind + "_root")
	return v, ok && v != nil
}

// Fill is bcn_breadcrumb_trail::fill(): the trail for the page served,
// or for the post in the loop with useLoopPost.
func (t *Trail) Fill(useLoopPost bool) {
	if len(t.Breadcrumbs) > 0 {
		return
	}
	s := t.site
	if t.on("bblog_display") {
		t.Opt.Set("apost_post_root", s.Option("page_for_posts"))
	} else {
		t.Opt.Set("apost_post_root", false)
	}
	queried := s.Queried()
	paged := s.Is("is_paged")
	inLoop := useLoopPost && s.Is("in_the_loop")
	if t.on("bpaged_display") && (paged || s.Is("is_singular") && Int(s.QueryVar("page")) > 1) {
		n := Int(s.QueryVar("paged"))
		if n <= 0 {
			n = Int(s.QueryVar("page"))
		}
		t.Breadcrumbs = append(t.Breadcrumbs, t.newBreadcrumb(strconv.FormatInt(absint(n), 10), t.opt("Hpaged_template"), []string{"paged"}, "", nil, false))
	}
	front := s.Is("is_front_page")
	switch {
	case front && !inLoop:
		if t.on("bhome_display") {
			t.doHome(false, paged, true)
		}
	case s.Is("is_singular") || inLoop:
		post := s.CurrentPost()
		t.doPost(post, false, Int(s.QueryVar("page")) > 1, true)
		// get_post() of no parent is the global post, the attachment.
		if s.Is("is_attachment") && post != nil && post.Parent > 0 {
			post = s.Post(post.Parent)
		}
		if post != nil {
			root, _ := t.Opt.Get("apost_" + post.Type + "_root")
			t.doRoot(post.Type, root, paged, false)
		}
	case s.Is("is_search"):
		t.doSearch(EscAttr(s.QueryVar("s")), paged)
	case s.Is("is_author") && queried.Kind == "user":
		t.doAuthor(queried.ID, paged)
		root, _ := t.Opt.Get("aauthor_root")
		t.doRoot("post", root, paged, false)
	case s.Is("is_archive"):
		kind := s.QueryVar("post_type")
		if s.Is("is_date") {
			kind = t.typeQueryVar("post")
			if d, ok := t.archiveDate(); ok {
				if s.Is("is_day") {
					t.doDate(d, d, kind, paged, true, 3)
				}
				if s.Is("is_month") || s.Is("is_day") {
					t.doDate(d, d, kind, paged, s.Is("is_month"), 2)
				}
				t.doDate(d, d, kind, paged, s.Is("is_year"), 1)
			}
		} else if (s.Is("is_category") || s.Is("is_tag") || s.Is("is_tax")) && queried.Kind == "term" {
			term := s.Term(queried.ID, queried.Type)
			t.doArchiveByTerm(term, paged)
			kind = t.typeArchive(term)
		} else {
			t.typeArchive(nil)
		}
		if root, ok := t.rootOpt(kind); ok {
			t.doRoot(kind, root, paged, s.Is("is_home"))
		}
	case s.Is("is_404"):
		t.Breadcrumbs = append(t.Breadcrumbs, t.newBreadcrumb(t.opt("S404_title"), t.opt("H404_template"), []string{"404", "current-item"}, "", nil, false))
	default:
		kind := ""
		if queried.Kind == "term" {
			term := s.Term(queried.ID, queried.Type)
			t.doArchiveByTerm(term, paged)
			kind = t.typeArchive(term)
		} else if t.on("bblog_display") || s.Is("is_home") {
			kind = "post"
		}
		if root, ok := t.rootOpt(kind); ok && kind != "" {
			t.doRoot(kind, root, paged, s.Is("is_home"))
		}
	}
	if !front || inLoop {
		t.doHome(true, false, false)
	}
}

// archiveDate is the date of a date archive: its first post's, as PHP
// reads it, else the query's.
func (t *Trail) archiveDate() (Date, bool) {
	if post := t.site.CurrentPost(); post != nil {
		if d, ok := ParseDate(post.Date); ok {
			return d, true
		}
	}
	s := t.site
	d := Date{Month: 1, Day: 1}
	if m := s.QueryVar("m"); len(m) >= 4 {
		d.Year = int(Int(m[:4]))
		if len(m) >= 6 {
			d.Month = int(Int(m[4:6]))
		}
		if len(m) >= 8 {
			d.Day = int(Int(m[6:8]))
		}
	} else {
		d.Year = int(Int(s.QueryVar("year")))
		if n := Int(s.QueryVar("monthnum")); n > 0 {
			d.Month = int(n)
		}
		if n := Int(s.QueryVar("day")); n > 0 {
			d.Day = int(n)
		}
	}
	return d, d.Year > 0 && d.Month >= 1 && d.Month <= 12
}

// FillPost is fill_REST() for a post.
func (t *Trail) FillPost(post *Post) {
	if post == nil {
		return
	}
	t.doPost(post, false, false, true)
	root, _ := t.Opt.Get("apost_" + post.Type + "_root")
	t.doRoot(post.Type, root, false, false)
	t.doHome(true, false, false)
}

// FillTerm is fill_REST() for a term.
func (t *Trail) FillTerm(term *Term) {
	if term == nil {
		return
	}
	t.doArchiveByTerm(term, false)
	kind := t.typeArchive(term)
	root, _ := t.Opt.Get("apost_" + kind + "_root")
	t.doRoot(kind, root, t.site.Is("is_paged"), t.site.Is("is_home"))
	t.doHome(true, false, false)
}

// FillAuthor is fill_REST() for a user.
func (t *Trail) FillAuthor(user int64) {
	t.doAuthor(user, false)
	root, _ := t.Opt.Get("aauthor_root")
	t.doRoot("post", root, false, false)
	t.doHome(true, false, false)
}

// The templates display() is given.
const (
	TemplatePlain = "%1$s%2$s"
	TemplateList  = "<li%3$s>%1$s</li>\n"
)

// Display is bcn_breadcrumb_trail::display() of a one dimensional trail.
func (t *Trail) Display(linked, reverse bool, template string) string {
	order := t.ordered(reverse)
	last := len(order)
	position := 1
	if reverse {
		position = last
	}
	separator := t.opt("hseparator")
	var out strings.Builder
	for _, item := range order {
		b := item.crumb
		if (!reverse && position >= last) || (reverse && position == 1) {
			separator = ""
		}
		assembled := t.assemble(b, linked, position, item.key == 0)
		if assembled == "" {
			continue
		}
		var attribs strings.Builder
		attribArray := []Pair{{"class", strings.Join(b.types, " ")}}
		if v, ok := t.site.Filter("bcn_display_attribute_array", attribArray, b.types, b.id).([]Pair); ok {
			attribArray = v
		}
		for _, a := range attribArray {
			attribs.WriteString(" " + EscAttr(a.Key) + `="` + EscAttr(a.Value) + `"`)
		}
		attribsText := Str(t.site.Filter("bcn_display_attributes", attribs.String(), b.types, b.id))
		separator = Str(t.site.Filter("bcn_display_separator", separator, position, last, 1))
		out.WriteString(strings.NewReplacer("%1$s", assembled, "%2$s", t.kses(separator), "%3$s", attribsText).Replace(template))
		if reverse {
			position--
		} else {
			position++
		}
	}
	return out.String()
}

type keyed struct {
	key   int
	crumb *Breadcrumb
}

// ordered is the trail as krsort() (or ksort() when reversed) leaves it.
func (t *Trail) ordered(reverse bool) []keyed {
	n := len(t.Breadcrumbs)
	out := make([]keyed, n)
	for i, b := range t.Breadcrumbs {
		if reverse {
			out[i] = keyed{i, b}
		} else {
			out[n-1-i] = keyed{i, b}
		}
	}
	return out
}

// DisplayJSONLD is display_json_ld() encoded as wp_json_encode() with
// JSON_UNESCAPED_SLASHES and JSON_UNESCAPED_UNICODE writes it.
func (t *Trail) DisplayJSONLD(reverse bool) string {
	order := t.ordered(reverse)
	position := 1
	if reverse {
		position = len(order)
	}
	var out strings.Builder
	out.WriteString(`{"@context":"http://schema.org","@type":"BreadcrumbList","itemListElement":[`)
	for i, item := range order {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(t.assembleJSONLD(item.crumb, position))
		if reverse {
			position--
		} else {
			position++
		}
	}
	out.WriteString("]}")
	return out.String()
}
