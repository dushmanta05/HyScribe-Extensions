// SPDX-License-Identifier: AGPL-3.0-or-later

//! The shortcodes `[ps2id]` and `[ps2id_wrap]`, and the `do_shortcode()`
//! they run over their content. The SDK has no `do_shortcode()`, so this
//! one is WordPress's over the plugin's own two tags: a shortcode of
//! another plugin or of core inside them stays as written, and one inside
//! an HTML tag's attribute is not run.

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::format::esc_attr;

use crate::url::esc_url_raw;
use crate::val::Val;

/// The tags, in the order the plugin adds them.
pub const TAGS: [&str; 2] = ["ps2id", "ps2id_wrap"];

/// The answer of `tag` for its attributes and content.
pub fn shortcode(tag: &str, atts: &Val, content: &str) -> String {
    let att = |name: &str| atts.get(name).map(Val::text);
    let markup = |name: &str, attribute: &str| match att(name) {
        Some(value) if Val::Str(value.clone()).truthy() => {
            alloc::format!(" {attribute}=\"{}\"", esc_attr(&value))
        }
        _ => String::new(),
    };
    let id = att("id").unwrap_or_default();
    let target = markup("target", "data-ps2id-target");
    let aria = markup("aria_label", "aria-label");
    if tag == "ps2id_wrap" {
        return match id.is_empty() {
            true => String::new(),
            false => {
                let inner = do_shortcode(content);
                alloc::format!("<div id=\"{}\"{target}{aria}>{inner}</div>", esc_attr(&id))
            }
        };
    }
    if !id.is_empty() {
        let id = esc_attr(&id);
        return match Val::str(content).truthy() {
            true => {
                let inner = do_shortcode(content);
                alloc::format!("<div id=\"{id}\"{target}{aria}>{inner}</div>")
            }
            false => alloc::format!("<a id=\"{id}\"{target}{aria}></a>"),
        };
    }
    let class = att("class").unwrap_or_default();
    let own = att("shortcode_class").unwrap_or_else(|| "_ps2id".into());
    let classes = match class.is_empty() {
        true => own,
        false => alloc::format!("{own} {class}"),
    };
    let offset = markup("offset", "data-ps2id-offset");
    let href = esc_url_raw(&att("url").unwrap_or_default());
    let inner = do_shortcode(content);
    alloc::format!(
        "<a href=\"{href}\" class=\"{}\"{offset}{aria}>{inner}</a>",
        esc_attr(&classes)
    )
}

/// `do_shortcode( $content )` with the plugin's tags alone.
pub fn do_shortcode(content: &str) -> String {
    if !content.contains('[') {
        return content.into();
    }
    let tags = tags_in(content);
    if tags.is_empty() {
        return content.into();
    }
    let escaped = in_html_tags(content, &tags);
    let done = replace_tags(&escaped, &tags);
    done.replace("&#91;", "[").replace("&#93;", "]")
}

/// Whether `b` is a byte of a name the tag scan reads.
fn name_byte(b: u8) -> bool {
    b > 0x20 && !b"<>&/[]=".contains(&b)
}

/// The plugin's tags `@\[([^<>&/\[\]\x00-\x20=]++)@` finds in `content`.
fn tags_in(content: &str) -> Vec<&'static str> {
    let bytes = content.as_bytes();
    let mut found = Vec::new();
    let mut at = 0;
    while let Some(open) = bytes
        .get(at..)
        .and_then(|rest| rest.iter().position(|b| *b == b'['))
    {
        let start = at + open + 1;
        let len = bytes
            .get(start..)
            .unwrap_or_default()
            .iter()
            .take_while(|b| name_byte(**b));
        let end = start + len.count();
        found.push(bytes.get(start..end).unwrap_or_default());
        at = end.max(start);
    }
    TAGS.into_iter()
        .filter(|tag| found.contains(&tag.as_bytes()))
        .collect()
}

/// `wp_html_split()`: the text and the elements of `content`, in order.
fn html_split(content: &str) -> Vec<&str> {
    let mut pieces = Vec::new();
    let mut copied = 0;
    while let Some(open) = content.get(copied..).and_then(|rest| rest.find('<')) {
        let start = copied + open;
        let rest = content.get(start..).unwrap_or_default();
        let len = match () {
            () if rest.starts_with("<!--") => ending(rest, 2, "-->"),
            () if rest.starts_with("<![CDATA[") => ending(rest, 9, "]]>"),
            () => rest.find('>').map_or(rest.len(), |at| at + 1),
        };
        pieces.push(content.get(copied..start).unwrap_or_default());
        pieces.push(rest.get(..len).unwrap_or_default());
        copied = start + len;
    }
    pieces.push(content.get(copied..).unwrap_or_default());
    pieces
}

/// The length of an escaped element of `rest`: up to `end` searched from
/// `from`, or all of it.
fn ending(rest: &str, from: usize, end: &str) -> usize {
    let found = rest.get(from..).and_then(|after| after.find(end));
    found.map_or(rest.len(), |at| from + at + end.len())
}

/// `[` and `]` as entities.
fn encode(element: &str) -> String {
    element.replace('[', "&#91;").replace(']', "&#93;")
}

/// `do_shortcodes_in_html_tags()`, a shortcode in an attribute left as
/// written (its brackets encoded). A tag with one kind of bracket only is
/// encoded too, as `bracket_tag()` needs both.
fn in_html_tags(content: &str, tags: &[&str]) -> String {
    let content = content
        .replace("&#91;", "&#091;")
        .replace("&#93;", "&#093;");
    let mut out = String::with_capacity(content.len());
    for element in html_split(&content) {
        let open = element.contains('[');
        let close = element.contains(']');
        let done = match () {
            () if !element.starts_with('<') || !open && !close => element.to_string(),
            () if bracket_tag(element) => encode(&replace_tags(element, tags)),
            () => encode(element),
        };
        out.push_str(&done);
    }
    out
}

/// `preg_match( '%^<\s*\[\[?[^\[\]]+\]%', $element )`.
fn bracket_tag(element: &str) -> bool {
    let rest = element.strip_prefix('<').unwrap_or_default();
    let rest = rest.trim_start_matches(php_space);
    let Some(rest) = rest.strip_prefix('[') else {
        return false;
    };
    let rest = rest.strip_prefix('[').unwrap_or(rest);
    let name = rest.find(['[', ']']);
    name.is_some_and(|at| at > 0 && rest.get(at..).is_some_and(|after| after.starts_with(']')))
}

/// PCRE's `\s`.
fn php_space(c: char) -> bool {
    matches!(c, ' ' | '\t' | '\n' | '\x0b' | '\x0c' | '\r')
}

/// One shortcode get_shortcode_regex() matches.
struct Matched<'a> {
    /// The whole match.
    whole: &'a str,
    /// `[[`: an extra opening bracket.
    open: bool,
    tag: &'a str,
    atts: &'a str,
    content: &'a str,
    /// `]]`: an extra closing bracket.
    close: bool,
}

/// A shortcode of `tags` starting at `at` of `content`, the `[` there.
fn matched<'a>(content: &'a str, at: usize, tags: &[&'a str]) -> Option<Matched<'a>> {
    let bytes = content.as_bytes();
    let open = bytes.get(at + 1) == Some(&b'[');
    let name_at = at + 1 + usize::from(open);
    let rest = content.get(name_at..).unwrap_or_default();
    let word = |b: Option<&u8>| b.is_some_and(|b| b.is_ascii_alphanumeric() || b"_-".contains(b));
    let tag = tags
        .iter()
        .copied()
        .find(|tag| rest.starts_with(tag) && !word(rest.as_bytes().get(tag.len())))?;
    let name_end = name_at + tag.len();
    let bracket = name_end + content.get(name_end..).unwrap_or_default().find(']')?;
    let selfclosing = bytes.get(bracket - 1) == Some(&b'/');
    let atts = content
        .get(name_end..bracket - usize::from(selfclosing))
        .unwrap_or_default();
    let mut end = bracket + 1;
    let mut inner = "";
    if !selfclosing {
        let closing = alloc::format!("[/{tag}]");
        if let Some(found) = content.get(end..).and_then(|after| after.find(&closing)) {
            inner = content.get(end..end + found).unwrap_or_default();
            end += found + closing.len();
        }
    }
    let close = bytes.get(end) == Some(&b']');
    end += usize::from(close);
    let whole = content.get(at..end).unwrap_or_default();
    Some(Matched {
        whole,
        open,
        tag,
        atts,
        content: inner,
        close,
    })
}

/// `preg_replace_callback( "/$pattern/", 'do_shortcode_tag', $content )`.
fn replace_tags(content: &str, tags: &[&str]) -> String {
    let mut out = String::with_capacity(content.len());
    let mut copied = 0;
    let mut at = 0;
    while let Some(found) = content.get(at..).and_then(|rest| rest.find('[')) {
        let start = at + found;
        let Some(m) = matched(content, start, tags) else {
            at = start + 1;
            continue;
        };
        out.push_str(content.get(copied..start).unwrap_or_default());
        let answer = match m.open && m.close {
            true => m
                .whole
                .get(1..m.whole.len() - 1)
                .unwrap_or_default()
                .to_string(),
            false => {
                let answer = shortcode(m.tag, &parse_atts(m.atts), m.content);
                let open = if m.open { "[" } else { "" };
                let close = if m.close { "]" } else { "" };
                alloc::format!("{open}{answer}{close}")
            }
        };
        out.push_str(&answer);
        at = start + m.whole.len();
        copied = at;
    }
    out.push_str(content.get(copied..).unwrap_or_default());
    out
}

/// What one try of `get_shortcode_atts_regex()` found.
enum Att<'a> {
    Named(&'a str, &'a str),
    Positional(&'a str),
    /// A match that adds nothing.
    Nothing,
}

/// `at` when `(?:\s|$)` matches there, none when it does not. A space it
/// would take starts no match, so the next one is looked for from `at`.
fn boundary(text: &[u8], at: usize) -> Option<usize> {
    let ends = text.get(at).is_none_or(|b| php_space(char::from(*b)));
    ends.then_some(at)
}

/// The attribute `get_shortcode_atts_regex()` matches at `at`, and where
/// its match ends.
fn att_at(text: &str, at: usize) -> Option<(Att<'_>, usize)> {
    let bytes = text.as_bytes();
    let slice = |from: usize, to: usize| text.get(from..to).unwrap_or_default();
    let skip_space = |from: usize| {
        let run = bytes.get(from..).unwrap_or_default();
        from + run
            .iter()
            .take_while(|b| php_space(char::from(**b)))
            .count()
    };
    // The closing quote of the one at `from`, and where what follows starts.
    let quoted = |from: usize, quote: u8| -> Option<(usize, usize)> {
        let after = bytes.get(from + 1..).unwrap_or_default();
        let close = from + 1 + after.iter().position(|b| *b == quote)?;
        Some((close, boundary(bytes, close + 1)?))
    };
    let name_run = bytes.get(at..).unwrap_or_default();
    let name_end = at
        + name_run
            .iter()
            .take_while(|b| b.is_ascii_alphanumeric() || b"_-".contains(b))
            .count();
    let equals = skip_space(name_end);
    if name_end > at && bytes.get(equals) == Some(&b'=') {
        let value = skip_space(equals + 1);
        let name = slice(at, name_end);
        // `! empty( $m[1] )` passes over a name `0`.
        let found = |from: usize, to: usize| match name {
            "0" => Att::Nothing,
            name => Att::Named(name, slice(from, to)),
        };
        match bytes.get(value) {
            Some(&quote @ (b'"' | b'\'')) => {
                if let Some((close, end)) = quoted(value, quote) {
                    return Some((found(value + 1, close), end));
                }
            }
            _ => {
                let run = bytes.get(value..).unwrap_or_default();
                let len = run
                    .iter()
                    .take_while(|b| !php_space(char::from(**b)) && !b"'\"".contains(b))
                    .count();
                if let (true, Some(end)) = (len > 0, boundary(bytes, value + len)) {
                    return Some((found(value, value + len), end));
                }
            }
        }
    }
    if let Some(&quote @ (b'"' | b'\'')) = bytes.get(at)
        && let Some((close, end)) = quoted(at, quote)
    {
        let value = slice(at + 1, close);
        let att = if value.is_empty() {
            Att::Nothing
        } else {
            Att::Positional(value)
        };
        return Some((att, end));
    }
    let run = bytes.get(at..).unwrap_or_default();
    let len = run
        .iter()
        .take_while(|b| !php_space(char::from(**b)))
        .count();
    let end = boundary(bytes, at + len).filter(|_| len > 0)?;
    Some((Att::Positional(slice(at, at + len)), end))
}

/// `shortcode_parse_atts( $text )`.
pub fn parse_atts(text: &str) -> Val {
    let mut spaced = String::with_capacity(text.len());
    let mut in_run = false;
    for c in text.chars() {
        let space = matches!(c, '\u{a0}' | '\u{200b}');
        match (space, in_run) {
            (true, true) => {}
            (true, false) => spaced.push(' '),
            (false, _) => spaced.push(c),
        }
        in_run = space;
    }
    let mut atts = Val::Arr(Vec::new());
    let mut at = 0;
    while spaced.as_bytes().get(at).is_some() {
        let Some((att, end)) = att_at(&spaced, at) else {
            at += 1;
            continue;
        };
        match att {
            Att::Named(name, value) => {
                atts.set(&name.to_ascii_lowercase(), Val::Str(decode(value)))
            }
            Att::Positional(value) => atts.push(Val::Str(decode(value))),
            Att::Nothing => {}
        }
        at = end;
    }
    let closed = atts
        .entries()
        .iter()
        .map(|(key, value)| match closed_html(&value.text()) {
            true => (key.clone(), value.clone()),
            false => (key.clone(), Val::str("")),
        });
    Val::Arr(closed.collect())
}

/// `preg_match( '/^[^<]*+(?:<[^>]*+>[^<]*+)*+$/', $value )`.
fn closed_html(value: &str) -> bool {
    let mut rest = value;
    while let Some((_, tag)) = rest.split_once('<') {
        let Some((_, after)) = tag.split_once('>') else {
            return false;
        };
        rest = after;
    }
    true
}

/// `stripcslashes()` of one escape, `\` and what follows: the byte it
/// stands for.
fn unescape(c: u8) -> u8 {
    match c {
        b'n' => b'\n',
        b't' => b'\t',
        b'r' => b'\r',
        b'a' => 0x07,
        b'v' => 0x0b,
        b'b' => 0x08,
        b'f' => 0x0c,
        c => c,
    }
}

/// `shortcode_parse_atts()`'s `$decode`: escapes as `stripcslashes()`
/// reads them, a longer one that makes `<`, `>`, `"` or `'` an entity.
/// A value that decodes to invalid UTF-8 is empty, as `esc_attr()` would
/// print it.
fn decode(value: &str) -> String {
    if !value.contains('\\') {
        return value.into();
    }
    let bytes = value.as_bytes();
    let mut out = Vec::with_capacity(bytes.len());
    let mut at = 0;
    while let Some(&b) = bytes.get(at) {
        let Some(&next) = bytes.get(at + 1).filter(|_| b == b'\\') else {
            out.push(b);
            at += 1;
            continue;
        };
        let digits = |from: usize, most: usize, radix: u32| {
            let run = bytes.get(from..).unwrap_or_default().iter().take(most);
            run.take_while(|b| char::from(**b).is_digit(radix)).count()
        };
        let number = |from: usize, len: usize, radix: u32| {
            let run = bytes.get(from..from + len).unwrap_or_default();
            run.iter().fold(0u8, |n, b| {
                let digit = char::from(*b).to_digit(radix).unwrap_or(0) as u8;
                n.wrapping_mul(radix as u8).wrapping_add(digit)
            })
        };
        let hex = digits(at + 2, 2, 16);
        let octal = digits(at + 1, 3, 8);
        let (decoded, len) = match () {
            () if next == b'x' && hex > 0 => (number(at + 2, hex, 16), 2 + hex),
            () if octal > 0 => (number(at + 1, octal, 8), 1 + octal),
            () => (unescape(next), 2),
        };
        let entity = match (len, decoded) {
            (2, _) => None,
            (_, b'<') => Some("&lt;"),
            (_, b'>') => Some("&gt;"),
            (_, b'"') => Some("&quot;"),
            (_, b'\'') => Some("&#039;"),
            _ => None,
        };
        match entity {
            Some(entity) => out.extend_from_slice(entity.as_bytes()),
            None => out.push(decoded),
        }
        at += len;
    }
    String::from_utf8(out).unwrap_or_default()
}

#[cfg(test)]
mod tests;
