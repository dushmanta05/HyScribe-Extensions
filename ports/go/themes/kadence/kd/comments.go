// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

// The comments component, without its AMP live list.

func init() {
	action("wp_enqueue_scripts", 10, 1, func([]V) {
		if is("is_singular") && is("comments_open") && Truthy(getOption("thread_comments")) {
			failed("enqueue", site.h.Enqueue(true, "comment-reply"))
		}
	})
	filter("comment_form_default_fields", 10, 1, func(args []V) V { return commentFields(args[0]) })
	filter("comment_form_defaults", 10, 1, func(args []V) V {
		a := args[0].Copy()
		a.Set("comment_field", S(`<p class="comment-form-comment comment-form-float-label"><textarea id="comment" name="comment" placeholder="`+
			EscHTML(__("Leave a comment..."))+`" cols="45" rows="8" maxlength="65525" aria-required="true" required="required"></textarea><label class="float-label" for="comment">`+
			EscHTML(__("Comment"))+` <span class="required">*</span></label></p>`))
		return applyFilters("kadence_comment_args", a)
	})
}

// TheComments is kadence()->the_comments().
func TheComments() {
	args := Map("style", "ol", "short_ping", true, "avatar_size", 60)
	w("\t\t<ol class=\"comment-list\">\n\t\t\t", tag("wp_list_comments", args), "\t\t</ol><!-- .comment-list -->\n\t\t", tag("the_comments_navigation"))
}

func commentFields(fields V) V {
	commenter := get("wp_get_current_commenter")
	ariaReq, labelReq := "", ""
	if Truthy(getOption("require_name_email")) {
		ariaReq, labelReq = " aria-required='true' required='required'", ` <span class="required">*</span>`
	}
	noWeb := On("comment_form_remove_web")
	wrap := "has-url-field"
	if noWeb {
		wrap = "no-url-field"
	}
	fields = fields.Copy()
	fields.Set("author", S(`<div class="comment-input-wrap `+wrap+`"><p class="comment-form-author"><input aria-label="`+EscHTML(__("Name"))+
		`" id="author" name="author" type="text" placeholder="`+EscHTML(__("John Doe"))+`" value="`+EscHTML(commenter.Get("comment_author").String())+
		`" size="30" maxlength="245"`+ariaReq+` /><label class="float-label" for="author">`+EscHTML(__("Name"))+labelReq+`</label></p>`))
	fields.Set("email", S(`<p class="comment-form-email"><input aria-label="`+EscHTML(__("Email"))+`" id="email" name="email" type="email" placeholder="`+
		EscHTML(__("john@example.com"))+`" value="`+EscHTML(commenter.Get("comment_author_email").String())+
		`" size="30" maxlength="100" aria-describedby="email-notes"`+ariaReq+` /><label class="float-label" for="email">`+EscHTML(__("Email"))+labelReq+`</label></p>`))
	if noWeb {
		fields.Set("url", S(`</div>`))
	} else {
		fields.Set("url", S(`<p class="comment-form-url"><input aria-label="`+EscHTML(__("Website"))+`" id="url" name="url" type="url" placeholder="`+
			EscHTML(__("https://www.example.com"))+`" value="`+EscHTML(commenter.Get("comment_author_url").String())+
			`" size="30" maxlength="200" /><label class="float-label" for="url">`+EscHTML(__("Website"))+`</label></p></div>`))
	}
	return applyFilters("kadence_comment_fields", fields)
}
