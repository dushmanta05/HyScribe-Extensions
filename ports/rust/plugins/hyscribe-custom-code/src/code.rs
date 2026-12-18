// SPDX-License-Identifier: GPL-3.0-only

//! What the save writes into `uploads/custom-css-js/<id>.<language>`, and its
//! PCRE patterns matched by hand (ASCII case folding for the `i` flag).

use alloc::string::String;

/// The line written before an internal snippet.
pub const START: &str = "<!-- start Simple Custom CSS and JS -->\n";
/// The line written after it.
pub const END: &str = "<!-- end Simple Custom CSS and JS -->\n";

const DEFAULT_COMMENT: &[u8] = b"/* add your javascript code here";
const DEFAULT_COMMENT_END: &[u8] = b"end of comment */";

/// Where `needle` (lower case) first starts in `haystack` at or after
/// `from`, its letters matched in either case.
fn find(haystack: &[u8], needle: &[u8], from: usize, fold: bool) -> Option<usize> {
    let rest = haystack.get(from..).unwrap_or_default();
    rest.windows(needle.len())
        .position(|window| match fold {
            true => window.eq_ignore_ascii_case(needle),
            false => window == needle,
        })
        .map(|at| at + from)
}

/// `preg_replace( $pattern, $by, $text )` for a pattern that is a start,
/// the fewest bytes, then an end.
fn replace_spans(text: &str, start: &[u8], end: &[u8], fold: bool, by: &str) -> String {
    let bytes = text.as_bytes();
    let mut out = String::with_capacity(text.len());
    let mut kept = 0;
    let mut from = 0;
    while let Some(at) = find(bytes, start, from, fold) {
        let Some(close) = find(bytes, end, at + start.len(), fold) else {
            break;
        };
        out.push_str(text.get(kept..at).unwrap_or_default());
        out.push_str(by);
        kept = close + end.len();
        from = kept;
    }
    out.push_str(text.get(kept..).unwrap_or_default());
    out
}

/// The save's and the tree's replacement of the editor's default comment:
/// `@/\* Add your JavaScript code here[\s\S]*?End of comment \*/@im`.
pub fn replace_default_comment(code: &str) -> String {
    replace_spans(
        code,
        DEFAULT_COMMENT,
        DEFAULT_COMMENT_END,
        true,
        "/* Default comment here */",
    )
}

/// `preg_replace( '@/\*[\s\S]*?\*/@', '', $code )`: every block comment out.
pub fn strip_comments(code: &str) -> String {
    replace_spans(code, b"/*", b"*/", false, "")
}

/// `preg_match( '/<script\b[^>]*>([\s\S]*?)<\/script>/im', $code )`.
pub fn has_script_tag(code: &str) -> bool {
    let bytes = code.as_bytes();
    let mut from = 0;
    while let Some(at) = find(bytes, b"<script", from, true) {
        from = at + 1;
        let after = at + b"<script".len();
        let bounded = !bytes
            .get(after)
            .is_some_and(|b| b.is_ascii_alphanumeric() || *b == b'_');
        let opened = find(bytes, b">", after, false);
        if let (true, Some(opened)) = (bounded, opened) {
            return find(bytes, b"</script>", opened, true).is_some();
        }
    }
    false
}

/// `preg_match( '/jquery\s*(\(|\.)/i', $code )`.
pub fn mentions_jquery(code: &str) -> bool {
    let bytes = code.as_bytes();
    let mut from = 0;
    while let Some(at) = find(bytes, b"jquery", from, true) {
        from = at + 1;
        let next = bytes
            .iter()
            .skip(at + b"jquery".len())
            .find(|b| !matches!(b, b' ' | b'\t' | b'\n' | 0x0b | 0x0c | b'\r'));
        if matches!(next, Some(b'(' | b'.')) {
            return true;
        }
    }
    false
}

/// The file the save writes for an internal `css` or `js` snippet; see the
/// README for the comment and tag rules.
pub fn saved_file(language: &str, code: &str, locale: &str) -> String {
    let mut code = String::from(code);
    let (mut before, mut after) = (String::from(START), String::from(END));
    if language == "css" {
        before.push_str("<style type=\"text/css\">\n");
        after.insert_str(0, "</style>\n");
    } else {
        code = replace_default_comment(&code);
        if !locale.starts_with("en_") {
            code = strip_comments(&code);
        }
        if has_script_tag(&code) {
            code = strip_comments(&code);
        } else {
            before.push_str("<script type=\"text/javascript\">\n");
            after.insert_str(0, "</script>\n");
        }
    }
    before + &code + &after
}

/// `preg_replace( '@\.css\?v=.*$@', '', $file )`: a linked stylesheet's
/// file name without its version, for its `id`.
pub fn short_name(file: &str) -> String {
    let bytes = file.as_bytes();
    let mut from = 0;
    while let Some(at) = find(bytes, b".css?v=", from, false) {
        from = at + 1;
        let tail = bytes.get(at..).unwrap_or_default();
        let line = tail.iter().position(|b| *b == b'\n');
        // `.` stops at a line feed, and `$` matches before a final one.
        if line.is_none_or(|line| line + 1 == tail.len()) {
            let mut out = String::from(file.get(..at).unwrap_or_default());
            if line.is_some() {
                out.push('\n');
            }
            return out;
        }
    }
    file.into()
}

/// `intval( $file )`: the leading number PHP's `is_numeric_string()`
/// reads, truncated, capped at the integer limits, 0 for none.
pub fn intval(text: &str) -> i64 {
    let trimmed = text.trim_start_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let bytes = trimmed.as_bytes();
    let digits = |from: usize| {
        bytes
            .iter()
            .skip(from)
            .take_while(|b| b.is_ascii_digit())
            .count()
    };
    let mut end = usize::from(matches!(bytes.first(), Some(b'+' | b'-')));
    let whole = digits(end);
    end += whole;
    let dot = bytes.get(end) == Some(&b'.');
    let fraction = if dot { digits(end + 1) } else { 0 };
    if whole + fraction == 0 {
        return 0;
    }
    end += usize::from(dot) + fraction;
    let mut float = dot;
    if matches!(bytes.get(end), Some(b'e' | b'E')) {
        let sign = usize::from(matches!(bytes.get(end + 1), Some(b'+' | b'-')));
        let exponent = digits(end + 1 + sign);
        if exponent > 0 {
            end += 1 + sign + exponent;
            float = true;
        }
    }
    let number = trimmed.get(..end).unwrap_or_default();
    let negative = number.starts_with('-');
    match (float, number.parse::<i64>(), number.parse::<f64>()) {
        (false, Ok(value), _) => value,
        (false, Err(_), _) if negative => i64::MIN,
        (false, Err(_), _) => i64::MAX,
        // Rust's cast saturates as `zend_dval_to_lval_cap()` caps.
        (true, _, Ok(value)) if value.is_finite() => value as i64,
        _ => 0,
    }
}

#[cfg(test)]
mod tests;
