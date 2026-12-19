// SPDX-License-Identifier: AGPL-3.0-or-later

//! The REST feedback route (`includes/rest-api.php`) and `submit()`
//! (`includes/contact-form.php`). A submission the port cannot finish as
//! PHP would answers 501 before it sends anything.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::i18n::translate;
use hyscribe_sdk::mail::Message;
use hyscribe_sdk::{Value, auth, hooks, rest};

use crate::form::ContactForm;
use crate::json::Json;
use crate::mail::compose;
use crate::submission::{Submission, sanitize_unit_tag};
use crate::{Answer, ContactForm7, post_id, why};

/// The namespace.
pub(crate) const NAMESPACE: &str = "contact-form-7/v1";

/// `register_rest_route( 'contact-form-7/v1', '/contact-forms/(?P<id>\d+)/feedback' )`'s path.
pub(crate) const FEEDBACK: &str = "/contact-forms/(?P<id>\\d+)/feedback";

/// `__return_true`, the feedback route's permission callback.
pub(crate) fn anyone(_: Vec<Value>) -> Answer {
    Ok(Value::Bool(true))
}

/// A request parameter as a string, as PHP casts it.
fn param(request: &Json, name: &str) -> String {
    let value = request.get("params").and_then(|params| params.get(name));
    value.map(Json::string).unwrap_or_default()
}

/// `submit()`'s result, in its order.
fn submit(form: &ContactForm) -> Result<Vec<(String, Json)>, String> {
    let id = Json::Number(form.id.to_string());
    let can = auth::can(
        "wpcf7_submit",
        &[Value::Int(i64::try_from(form.id).unwrap_or(i64::MAX))],
    );
    if form.is_true("subscribers_only") && !can {
        let message = translate("This contact form is available only for logged in users.");
        return Ok(Vec::from([
            ("contact_form_id".into(), id),
            ("status".into(), Json::text("error")),
            ("message".into(), Json::Text(message)),
        ]));
    }
    let mut submission = Submission::new(form)?;
    let (status, message) = if !submission.validate()? {
        ("validation_failed", "validation_error")
    } else if !submission.accepted() {
        ("acceptance_missing", "accept_terms")
    } else if submission.spam()? {
        ("spam", "spam")
    } else {
        ("", "")
    };
    let mut result = Vec::from([("contact_form_id".into(), id)]);
    let (shown, message, hash) = match status {
        "" => {
            let mails = compose_all(form, &submission)?;
            before_send_mail(form, &submission);
            let (status, message) = mail_status(send(&mails)?);
            (status, message, submission.posted_data_hash.clone())
        }
        status => (status, message, String::new()),
    };
    result.push(("status".into(), Json::text(shown)));
    result.push(("message".into(), Json::Text(submission.message(message)?)));
    if status == "validation_failed" {
        result.push(("invalid_fields".into(), invalid_fields(&submission)));
    }
    result.push(("posted_data_hash".into(), Json::Text(hash)));
    if form.is_true("demo_mode") {
        result.push(("demo_mode".into(), Json::Bool(true)));
    }
    Ok(result)
}

/// The mails `mail()` sends: the mail, then `mail_2` when active, both
/// composed first; none in demo mode or with `skip_mail`.
fn compose_all(form: &ContactForm, submission: &Submission<'_>) -> Result<Vec<Message>, String> {
    if form.is_true("demo_mode") || form.is_true("skip_mail") {
        return Ok(Vec::new());
    }
    let mut mails = Vec::from([compose(submission, &form.mail)?]);
    if form.mail_2.get("active").is_some_and(Json::truthy) {
        mails.push(compose(submission, &form.mail_2)?);
    }
    Ok(mails)
}

/// `mail()`: whether the first mail went; PHP ignores whether `mail_2` did.
fn send(mails: &[Message]) -> Result<bool, String> {
    let Some((mail, rest)) = mails.split_first() else {
        return Ok(true);
    };
    let sent = hyscribe_sdk::mail::send(mail).map_err(why)?;
    for mail in rest.iter().filter(|_| sent) {
        let _ignored = hyscribe_sdk::mail::send(mail);
    }
    Ok(sent)
}

/// `before_send_mail()`: `wpcf7_before_send_mail` with the form, `$abort`
/// and the submission as JSON, as PHP's objects cannot cross. `$abort` is
/// passed as false and not read back.
fn before_send_mail(form: &ContactForm, submission: &Submission<'_>) {
    let tags = submission.tags().iter().map(|tag| {
        Json::map(Vec::from([
            ("type", Json::text(&tag.kind)),
            ("basetype", Json::text(&tag.basetype)),
            ("name", Json::text(&tag.name)),
        ]))
    });
    let contact_form = Json::map(Vec::from([
        ("id", Json::Number(form.id.to_string())),
        ("title", Json::text(&form.title)),
        ("locale", Json::text(&form.locale)),
        ("form_tags", Json::List(tags.collect())),
    ]));
    let posted = Json::Map(submission.posted.clone());
    let submission = Json::map(Vec::from([
        ("posted_data", posted),
        ("uploaded_files", Json::Map(Vec::new())),
        ("posted_data_hash", Json::text(&submission.posted_data_hash)),
    ]));
    let args = [
        Value::Json(contact_form.encode()),
        Value::Bool(false),
        Value::Json(submission.encode()),
    ];
    hooks::fire::<ContactForm7>("wpcf7_before_send_mail", &args);
}

/// The status and message of a submission whose mail was sent or not.
fn mail_status(sent: bool) -> (&'static str, &'static str) {
    match sent {
        true => ("mail_sent", "mail_sent_ok"),
        false => ("mail_failed", "mail_sent_ng"),
    }
}

/// The response's `invalid_fields`.
fn invalid_fields(submission: &Submission<'_>) -> Json {
    let unit_tag = &submission.meta.unit_tag;
    let fields = submission.invalid.iter().map(|(name, reason, idref)| {
        let idref = idref.as_deref().map_or(Json::Null, Json::text);
        Json::map(Vec::from([
            ("field", Json::text(name)),
            ("message", Json::text(reason)),
            ("idref", idref),
            ("error_id", Json::Text(format!("{unit_tag}-ve-{name}"))),
        ]))
    });
    Json::List(fields.collect())
}

/// `WPCF7_REST_Controller::create_feedback()`.
pub(crate) fn create_feedback(args: Vec<Value>) -> Answer {
    let request = match args.first() {
        Some(Value::Json(json)) => Json::parse(json).unwrap_or(Json::Null),
        _ => Json::Null,
    };
    let content_type = request
        .get("content_type")
        .map(Json::string)
        .unwrap_or_default();
    if !content_type.starts_with("multipart/form-data") {
        let message = translate("The request payload format is not supported.");
        return Ok(rest::error("wpcf7_unsupported_media_type", &message, 415));
    }
    let id = post_id(&param(&request, "id"));
    let found = if id == 0 {
        None
    } else {
        ContactForm::find(id)?
    };
    let Some(form) = found else {
        let message = translate("The requested contact form was not found.");
        return Ok(rest::error("wpcf7_not_found", &message, 404));
    };
    let unit_tag = sanitize_unit_tag(&param(&request, "_wpcf7_unit_tag"));
    if unit_tag.is_empty() {
        let message = translate("There is no valid unit tag.");
        return Ok(rest::error("wpcf7_unit_tag_not_found", &message, 400));
    }
    let Ok(mut response) = submit(&form) else {
        let message = "This Contact Form 7 submission is not ported yet.";
        return Ok(rest::error("wpcf7_not_ported", message, 501));
    };
    response.push(("into".into(), Json::Text(format!("#{unit_tag}"))));
    if !response.iter().any(|(key, _)| key == "invalid_fields") {
        response.push(("invalid_fields".into(), Json::List(Vec::new())));
    }
    Ok(Value::Json(Json::Map(response).encode()))
}

#[cfg(test)]
mod tests;
