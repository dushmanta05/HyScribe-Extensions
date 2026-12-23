// SPDX-License-Identifier: AGPL-3.0-or-later

package hs

import (
	"strconv"
	"strings"

	"go.bytecodealliance.org/cm"
	"kadence/internal/hyscribe/sdk/attachments"
	"kadence/internal/hyscribe/sdk/dates"
	"kadence/internal/hyscribe/sdk/meta"
	"kadence/internal/hyscribe/sdk/options"
	"kadence/internal/hyscribe/sdk/query"
	"kadence/internal/hyscribe/sdk/template"
	"kadence/internal/hyscribe/sdk/types"
	"kadence/kd"
)

// unserved is whether a template tag failed as one the host does not serve.
func unserved(e types.SdkError) bool {
	s := e.Failed()
	return s != nil && *s == "not served by this host yet"
}

func arg(args []kd.V, i int) kd.V {
	if i < len(args) {
		return args[i]
	}
	return kd.V{}
}

// elsewhere answers a template tag a host does not serve through the SDK's
// other interfaces, as WordPress computes it; ok is false where none does.
func elsewhere(name string, args []kd.V) (v kd.V, ok bool, err error) {
	switch name {
	case "get_post_meta", "get_term_meta":
		kind := types.ObjectKindPost
		if name == "get_term_meta" {
			kind = types.ObjectKindTerm
		}
		r := meta.Get(kind, uint64(max(arg(args, 0).Int(), 0)), arg(args, 1).String())
		if e := r.Err(); e != nil {
			return kd.V{}, true, Why(*e)
		}
		values := r.OK().Slice()
		if kd.Truthy(arg(args, 2)) {
			if len(values) == 0 {
				return kd.S(""), true, nil
			}
			return from(values[0]), true, nil
		}
		out := kd.NewArray()
		for _, value := range values {
			out.Push(from(value))
		}
		return out, true, nil
	case "get_posts":
		q := arg(args, 0)
		if !q.Get("fields").Is("ids") {
			return kd.V{}, false, nil
		}
		// get_posts() is a WP_Query with these set; the IDs are read from its posts.
		q = q.Copy()
		q.Unset("fields")
		q.Set("ignore_sticky_posts", kd.B(true))
		q.Set("no_found_rows", kd.B(true))
		r := query.Posts(kd.EncodeJSON(q))
		if e := r.Err(); e != nil {
			return kd.V{}, true, Why(*e)
		}
		out := kd.NewArray()
		for _, p := range r.OK().Posts.Slice() {
			out.Push(kd.I(int64(p.ID)))
		}
		return out, true, nil
	case "get_post_thumbnail_id":
		r := attachments.ThumbnailID(postID(arg(args, 0)))
		if e := r.Err(); e != nil {
			return kd.V{}, true, Why(*e)
		}
		return kd.I(int64(*r.OK())), true, nil
	case "wp_get_attachment_image":
		attr := arg(args, 3)
		if !attr.IsArray() {
			attr = kd.NewArray()
		}
		r := attachments.Image(uint64(max(arg(args, 0).Int(), 0)), toWIT(orDefault(arg(args, 1), kd.S("thumbnail"))), kd.EncodeJSON(attr))
		if e := r.Err(); e != nil {
			return kd.V{}, true, Why(*e)
		}
		return kd.S(*r.OK()), true, nil
	case "date_i18n":
		ts := cm.None[int64]()
		if t := arg(args, 1); kd.Truthy(t) {
			ts = cm.Some(t.Int())
		}
		r := dates.DateI18n(arg(args, 0).String(), ts, kd.Truthy(arg(args, 2)))
		if e := r.Err(); e != nil {
			return kd.V{}, true, Why(*e)
		}
		return from(*r.OK()), true, nil
	case "get_the_time":
		format := arg(args, 0)
		if kd.Empty(format) {
			format = optionText("time_format")
		}
		r := template.Get("get_post_time", list([]kd.V{format}))
		if e := r.Err(); e != nil {
			return kd.V{}, true, Why(*e)
		}
		return from(*r.OK()), true, nil
	case "get_the_modified_time", "get_the_modified_date":
		r := query.GetPost(postID(kd.V{}))
		if e := r.Err(); e != nil {
			return kd.V{}, true, Why(*e)
		}
		p := r.OK().Some()
		if p == nil {
			return kd.B(false), true, nil
		}
		ts := unix(p.ModifiedGmt)
		format := arg(args, 0)
		if kd.Empty(format) {
			format = optionText(map[bool]string{true: "time_format", false: "date_format"}[name == "get_the_modified_time"])
		}
		if format.Is("U") {
			return kd.I(ts), true, nil
		}
		d := dates.WpDate(format.String(), cm.Some(ts))
		if e := d.Err(); e != nil {
			return kd.V{}, true, Why(*e)
		}
		return kd.S(*d.OK()), true, nil
	case "get_post_mime_type":
		r := template.Get("get_post_field", list([]kd.V{kd.S("post_mime_type"), arg(args, 0)}))
		if e := r.Err(); e != nil {
			return kd.V{}, true, Why(*e)
		}
		return from(*r.OK()), true, nil
	case "do_shortcode":
		// Text with no opening bracket holds no shortcode.
		if text := arg(args, 0).String(); !strings.Contains(text, "[") {
			return kd.S(text), true, nil
		}
	case "wpautop":
		if text, ok := oneParagraph(arg(args, 0).String()); ok {
			return kd.S(text), true, nil
		}
	}
	return kd.V{}, false, nil
}

// inline are the elements wpautop() leaves inside a paragraph untouched.
var inline = map[string]bool{"a": true, "span": true, "strong": true, "em": true, "b": true, "i": true, "code": true, "small": true, "abbr": true}

// oneParagraph is wpautop() of one line holding only inline elements, which
// it wraps in a paragraph; ok is false for any other text.
func oneParagraph(text string) (string, bool) {
	if strings.Trim(text, " \t\n\r\x00\x0b") == "" {
		return "", true
	}
	if strings.ContainsAny(text, "\n\r") {
		return "", false
	}
	for rest := text; ; {
		i := strings.IndexByte(rest, '<')
		if i < 0 {
			break
		}
		rest = strings.TrimPrefix(rest[i+1:], "/")
		end := strings.IndexAny(rest, " >/")
		if end <= 0 || !inline[strings.ToLower(rest[:end])] {
			return "", false
		}
	}
	return "<p>" + text + "</p>\n", true
}

func orDefault(v, def kd.V) kd.V {
	if v.IsNull() {
		return def
	}
	return v
}

// postID is a tag's post argument, the current post where none is given.
func postID(v kd.V) uint64 {
	if v.IsNull() {
		if r := template.Get("get_the_ID", list(nil)); r.OK() != nil {
			v = from(*r.OK())
		}
	}
	return uint64(max(v.Int(), 0))
}

func optionText(name string) kd.V {
	if r := options.Get(name); r.OK() != nil {
		if some := r.OK().Some(); some != nil {
			return from(*some)
		}
	}
	return kd.S("")
}

// unix is the timestamp of a GMT date as MySQL stores it, "Y-m-d H:i:s".
func unix(date string) int64 {
	n := func(from, to int) int64 {
		if to > len(date) {
			return 0
		}
		v, _ := strconv.ParseInt(date[from:to], 10, 64)
		return v
	}
	y, m, d := n(0, 4), n(5, 7), n(8, 10)
	if m <= 2 {
		y--
		m += 12
	}
	era := y / 400
	yoe := y - era*400
	doy := (153*(m-3)+2)/5 + d - 1
	days := era*146097 + yoe*365 + yoe/4 - yoe/100 + doy - 719468
	return days*86400 + n(11, 13)*3600 + n(14, 16)*60 + n(17, 19)
}
