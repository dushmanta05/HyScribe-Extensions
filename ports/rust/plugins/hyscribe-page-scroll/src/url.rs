// SPDX-License-Identifier: AGPL-3.0-or-later

//! `esc_url_raw()`, which the `[ps2id]` shortcode runs its link through:
//! WordPress's `esc_url()` in its `db` context, with
//! `wp_kses_bad_protocol()` over `wp_allowed_protocols()`. The SDK has
//! only the display context, which turns `&` into `&#038;`.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

/// `wp_allowed_protocols()`.
const PROTOCOLS: [&str; 22] = [
    "http", "https", "ftp", "ftps", "mailto", "news", "irc", "irc6", "ircs", "gopher", "nntp",
    "feed", "telnet", "mms", "rtsp", "sms", "svn", "tel", "fax", "xmpp", "webcal", "urn",
];

/// Whether `esc_url()` keeps `c`.
fn kept(c: char) -> bool {
    c.is_ascii_alphanumeric() || !c.is_ascii() || "-~+_.?#=!&;,/:%@$|*'()[]".contains(c)
}

/// `_deep_replace()` of the encoded line breaks.
fn deep_replace(mut url: String) -> String {
    loop {
        let mut changed = false;
        for search in ["%0d", "%0a", "%0D", "%0A"] {
            if url.contains(search) {
                url = url.replace(search, "");
                changed = true;
            }
        }
        if !changed {
            return url;
        }
    }
}

/// PHP's `str_replace( $search, $replace, $subject )`, an empty search
/// leaving the subject as it is.
fn str_replace(search: &str, replace: &str, subject: &str) -> String {
    match search.is_empty() {
        true => subject.into(),
        false => subject.replace(search, replace),
    }
}

/// Where a part is in the URL: its start and end.
type Span = Option<(usize, usize)>;

/// The scheme, user, password, host and port `parse_url()` finds.
#[derive(Default)]
struct Parsed {
    scheme: Span,
    user: Span,
    pass: Span,
    host: Span,
    port: Option<u16>,
}

/// C's `strtol()` of a port: its value, none without digits or out of
/// range.
fn strtol_port(text: &[u8]) -> Option<u16> {
    let text = text.trim_ascii_start();
    let (negative, digits) = match text.split_first() {
        Some((b'-', rest)) => (true, rest),
        Some((b'+', rest)) => (false, rest),
        _ => (false, text),
    };
    let len = digits.iter().take_while(|b| b.is_ascii_digit()).count();
    let value = digits
        .get(..len)
        .unwrap_or_default()
        .iter()
        .fold(0u32, |n, b| n * 10 + u32::from(b - b'0'));
    let value = if negative && value > 0 {
        None
    } else {
        u16::try_from(value).ok()
    };
    value.filter(|_| len > 0)
}

/// Where the first byte of `set` is in `bytes` from `from`, or its end.
fn cspn(bytes: &[u8], from: usize, set: &[u8]) -> usize {
    let rest = bytes.get(from..).unwrap_or_default();
    from + rest
        .iter()
        .position(|b| set.contains(b))
        .unwrap_or(rest.len())
}

/// Where PHP's `parse_url()` goes after the scheme.
enum Next {
    Port(usize),
    Host(usize),
    Path,
}

/// PHP's `parse_url()`, as far as the host and port: none where it fails.
fn parse_url(url: &str) -> Option<Parsed> {
    let bytes = url.as_bytes();
    let end = bytes.len();
    let at = |i: usize| bytes.get(i).copied();
    let slashes = |i: usize| at(i) == Some(b'/') && at(i + 1) == Some(b'/');
    let text = |from: usize, to: usize| Some((from, to));
    let mut parsed = Parsed::default();
    let next = match bytes.iter().position(|b| *b == b':') {
        Some(0) => Next::Port(0),
        Some(colon) => {
            let named = bytes.get(..colon).unwrap_or_default();
            let valid = named
                .iter()
                .all(|b| b.is_ascii_alphanumeric() || b"+.-".contains(b));
            if !valid {
                match () {
                    () if colon + 1 < end && !named.iter().any(|b| b"?#".contains(b)) => {
                        Next::Port(colon)
                    }
                    () if slashes(0) => Next::Host(2),
                    () => Next::Path,
                }
            } else if colon + 1 == end {
                parsed.scheme = text(0, colon);
                return Some(parsed);
            } else if at(colon + 1) != Some(b'/') {
                let rest = bytes.get(colon + 1..).unwrap_or_default();
                let after = colon + 1 + rest.iter().take_while(|b| b.is_ascii_digit()).count();
                if (after == end || at(after) == Some(b'/')) && after - colon < 7 {
                    Next::Port(colon)
                } else {
                    parsed.scheme = text(0, colon);
                    Next::Path
                }
            } else {
                parsed.scheme = text(0, colon);
                let file = url
                    .get(..colon)
                    .is_some_and(|scheme| scheme.eq_ignore_ascii_case("file"));
                match at(colon + 2) == Some(b'/') {
                    true if file && at(colon + 3) == Some(b'/') => Next::Path,
                    true => Next::Host(colon + 3),
                    false => Next::Path,
                }
            }
        }
        None if slashes(0) => Next::Host(2),
        None => Next::Path,
    };
    let start = match next {
        Next::Path => return Some(parsed),
        Next::Host(start) => start,
        Next::Port(colon) => {
            let rest = bytes.get(colon + 1..).unwrap_or_default();
            let digits = rest
                .iter()
                .take(6)
                .take_while(|b| b.is_ascii_digit())
                .count();
            let after = colon + 1 + digits;
            if digits > 0 && digits < 6 && (after == end || at(after) == Some(b'/')) {
                parsed.port = Some(strtol_port(rest.get(..digits).unwrap_or_default())?);
                if slashes(0) { 2 } else { 0 }
            } else if digits == 0 && after == end {
                return None;
            } else if slashes(0) {
                2
            } else {
                return Some(parsed);
            }
        }
    };
    let mut host = start;
    let stop = cspn(bytes, host, b"/?#");
    let authority = bytes.get(host..stop).unwrap_or_default();
    if let Some(sign) = authority.iter().rposition(|b| *b == b'@') {
        let userinfo = host + sign;
        match authority
            .get(..sign)
            .and_then(|info| info.iter().position(|b| *b == b':'))
        {
            Some(colon) => {
                parsed.user = text(host, host + colon);
                parsed.pass = text(host + colon + 1, userinfo);
            }
            None => parsed.user = text(host, userinfo),
        }
        host = userinfo + 1;
    }
    let authority = bytes.get(host..stop).unwrap_or_default();
    let bracketed = authority.starts_with(b"[") && authority.ends_with(b"]");
    let colon = match bracketed {
        true => None,
        false => authority
            .iter()
            .rposition(|b| *b == b':')
            .map(|at| host + at),
    };
    let host_end = match colon {
        Some(colon) => {
            let port = bytes.get(colon + 1..stop).unwrap_or_default();
            // A port of 0 counts as none read yet.
            if parsed.port.unwrap_or(0) == 0 && !port.is_empty() {
                if port.len() > 5 {
                    return None;
                }
                parsed.port = Some(strtol_port(port)?);
            }
            colon
        }
        None => stop,
    };
    if host_end <= host {
        return None;
    }
    parsed.host = text(host, host_end);
    Some(parsed)
}

/// The parts of a URL `wp_parse_url()` answers, as text of the URL.
#[derive(Default)]
struct Parts<'a> {
    scheme: Option<&'a str>,
    user: Option<&'a str>,
    pass: Option<&'a str>,
    host: Option<&'a str>,
    port: Option<u16>,
}

/// `wp_parse_url()`: a URL from `//` read after a placeholder scheme,
/// which is then dropped. WordPress also reads one from `/` after a
/// placeholder host; that gives no scheme, user or port either way.
fn wp_parse_url(url: &str) -> Option<Parts<'_>> {
    let prefix = if url.starts_with("//") {
        "placeholder:"
    } else {
        ""
    };
    let parsed = parse_url(&format!("{prefix}{url}"))?;
    let shift = |span: Span| {
        let (from, to) = span?;
        url.get(from.saturating_sub(prefix.len())..to.saturating_sub(prefix.len()))
    };
    Some(Parts {
        scheme: shift(parsed.scheme.filter(|_| prefix.is_empty())),
        user: shift(parsed.user),
        pass: shift(parsed.pass),
        host: shift(parsed.host),
        port: parsed.port,
    })
}

/// The URL with the brackets after its scheme and authority encoded.
fn brackets(url: &str) -> String {
    let parsed = wp_parse_url(url).unwrap_or_default();
    let mut front = String::new();
    match parsed.scheme {
        Some(scheme) => front = format!("{scheme}://"),
        None if url.starts_with('/') => front.push_str("//"),
        None => {}
    }
    front.push_str(parsed.user.unwrap_or_default());
    if let Some(pass) = parsed.pass {
        front.push(':');
        front.push_str(pass);
    }
    if parsed.user.is_some() {
        front.push('@');
    }
    front.push_str(parsed.host.unwrap_or_default());
    if let Some(port) = parsed.port {
        front.push_str(&format!(":{port}"));
    }
    let dirty = str_replace(&front, "", url);
    let clean = dirty.replace('[', "%5B").replace(']', "%5D");
    str_replace(&dirty, &clean, url)
}

/// `wp_kses_decode_entities()`'s pass over the decimal entities, or over
/// the hexadecimal ones.
fn decode_entities(bytes: &[u8], hex: bool) -> Vec<u8> {
    let mut out = Vec::with_capacity(bytes.len());
    let mut at = 0;
    while let Some(&b) = bytes.get(at) {
        match entity(bytes.get(at..).unwrap_or_default(), hex) {
            Some((decoded, used)) => {
                out.push(decoded);
                at += used;
            }
            None => {
                out.push(b);
                at += 1;
            }
        }
    }
    out
}

/// An entity at the start of `bytes`, `&#58;` or with `hex` `&#x3a;`: the
/// byte `chr()` makes of it and its length.
fn entity(bytes: &[u8], hex: bool) -> Option<(u8, usize)> {
    let rest = bytes.strip_prefix(b"&#")?;
    let digits = match hex {
        true => rest
            .strip_prefix(b"x")
            .or_else(|| rest.strip_prefix(b"X"))?,
        false => rest,
    };
    let radix: u32 = if hex { 16 } else { 10 };
    let len = digits
        .iter()
        .take_while(|b| char::from(**b).is_digit(radix))
        .count();
    if len == 0 || digits.get(len) != Some(&b';') {
        return None;
    }
    let value = digits
        .get(..len)
        .unwrap_or_default()
        .iter()
        .fold(0u8, |n, b| {
            let digit = char::from(*b).to_digit(radix).unwrap_or(0) as u8;
            n.wrapping_mul(radix as u8).wrapping_add(digit)
        });
    Some((value, bytes.len() - digits.len() + len + 1))
}

/// `wp_kses_no_null()`: no control bytes, and no backslashes before zeros.
fn no_null(bytes: &[u8]) -> Vec<u8> {
    let kept = bytes
        .iter()
        .filter(|b| !matches!(b, 0x00..=0x08 | 0x0b | 0x0c | 0x0e..=0x1f));
    let kept: Vec<u8> = kept.copied().collect();
    let mut out = Vec::with_capacity(kept.len());
    let mut at = 0;
    while let Some(&b) = kept.get(at) {
        let rest = kept.get(at..).unwrap_or_default();
        let slashes = rest.iter().take_while(|b| **b == b'\\').count();
        let zeros = rest
            .get(slashes..)
            .unwrap_or_default()
            .iter()
            .take_while(|b| **b == b'0')
            .count();
        match slashes > 0 && zeros > 0 {
            true => at += slashes + zeros,
            false => {
                out.push(b);
                at += 1;
            }
        }
    }
    out
}

/// The scheme as `wp_kses_bad_protocol_once2()` compares it: entities
/// decoded, no white space, `wp_kses_no_null()`, lower case.
fn scheme_bytes(scheme: &str) -> Vec<u8> {
    let decoded = decode_entities(&decode_entities(scheme.as_bytes(), false), true);
    let spaced = |b: &u8| matches!(b, b' ' | b'\t' | b'\n' | 0x0b | 0x0c | b'\r');
    let unspaced: Vec<u8> = decoded.into_iter().filter(|b| !spaced(b)).collect();
    let mut out = no_null(&unspaced);
    out.make_ascii_lowercase();
    out
}

/// Where `/:|&#0*58;|&#x0*3a;|&colon;/i` first matches: its start and end.
fn colon(content: &str) -> Option<(usize, usize)> {
    let lower = content.to_ascii_lowercase();
    (0..lower.len()).find_map(|at| {
        let rest = lower.get(at..)?;
        if rest.starts_with(':') {
            return Some((at, at + 1));
        }
        if rest.starts_with("&colon;") {
            return Some((at, at + 7));
        }
        let (zeros, digits) = match rest.strip_prefix("&#x") {
            Some(after) => (after, "3a;"),
            None => (rest.strip_prefix("&#")?, "58;"),
        };
        let after = zeros.trim_start_matches('0');
        after
            .starts_with(digits)
            .then(|| (at, content.len() - after.len() + digits.len()))
    })
}

/// `wp_kses_bad_protocol_once()`'s first step: a `;` after an entity of
/// a colon that has none.
fn close_colons(content: &str) -> String {
    let lower = content.to_ascii_lowercase();
    let mut out = String::new();
    let mut at = 0;
    while let Some(c) = content.get(at..).and_then(|rest| rest.chars().next()) {
        let rest = lower.get(at..).unwrap_or_default();
        let open = |prefix: &str, digits: &str, next: fn(char) -> bool| {
            let zeros = rest.strip_prefix(prefix)?;
            let after = zeros.trim_start_matches('0');
            let tail = after.strip_prefix(digits)?;
            let len = rest.len() - tail.len();
            (!tail.starts_with(next)).then_some(len)
        };
        let decimal = |c: char| c == ';' || c.is_ascii_digit();
        let hex = |c: char| c == ';' || c.is_ascii_hexdigit();
        match open("&#x", "3a", hex).or_else(|| open("&#", "58", decimal)) {
            Some(len) => {
                out.push_str(content.get(at..at + len).unwrap_or_default());
                out.push(';');
                at += len;
            }
            None => {
                out.push(c);
                at += c.len_utf8();
            }
        }
    }
    out
}

/// `wp_kses_bad_protocol_once()`.
fn bad_protocol_once(content: &str, count: u32) -> String {
    let content = close_colons(content);
    let Some((start, end)) = colon(&content) else {
        return content;
    };
    let (scheme, rest) = (content.get(..start).unwrap_or_default(), content.get(end..));
    if scheme.contains("/?") {
        return content;
    }
    let trimmed = rest
        .unwrap_or_default()
        .trim_matches([' ', '\t', '\n', '\r', '\0', '\x0b']);
    let scheme = scheme_bytes(scheme);
    let allowed = PROTOCOLS.iter().any(|p| p.as_bytes() == scheme.as_slice());
    let protocol = match allowed {
        true => format!("{}:", String::from_utf8_lossy(&scheme)),
        false => String::new(),
    };
    let mut rest = String::from(trimmed);
    if protocol == "feed:" {
        if count > 2 {
            return String::new();
        }
        rest = bad_protocol_once(&rest, count + 1);
        if rest.is_empty() || rest == "0" {
            return rest;
        }
    }
    protocol + &rest
}

/// `wp_kses_bad_protocol()` over the allowed protocols.
fn bad_protocol(content: &str) -> String {
    let mut content = String::from(content);
    for _ in 0..6 {
        let next = bad_protocol_once(&content, 1);
        if next == content {
            return content;
        }
        content = next;
    }
    String::new()
}

/// `esc_url_raw( $url )`.
pub fn esc_url_raw(url: &str) -> String {
    let url = url.trim_start_matches([' ', '\t', '\n', '\r', '\0', '\x0b']);
    let url: String = url
        .replace(' ', "%20")
        .chars()
        .filter(|c| kept(*c))
        .collect();
    if url.is_empty() {
        return url;
    }
    let mailto = url
        .get(..7)
        .is_some_and(|start| start.eq_ignore_ascii_case("mailto:"));
    let mut url = match mailto {
        true => url,
        false => deep_replace(url),
    };
    url = url.replace(";//", "://");
    let relative = url.starts_with(['/', '#', '?']);
    if !url.contains(':') && !relative && !php_file(&url) {
        url = format!("http://{url}");
    }
    if url.contains(['[', ']']) {
        url = brackets(&url);
    }
    if url.starts_with('/') {
        return url;
    }
    let good = bad_protocol(&url);
    match good.eq_ignore_ascii_case(&url) {
        true => good,
        false => String::new(),
    }
}

/// `preg_match( '/^[a-z0-9-]+?\.php/i', $url )`.
fn php_file(url: &str) -> bool {
    let name = url
        .chars()
        .take_while(|c| c.is_ascii_alphanumeric() || *c == '-');
    let len = name.count();
    len > 0
        && url
            .get(len..)
            .and_then(|rest| rest.get(..4))
            .is_some_and(|ext| ext.eq_ignore_ascii_case(".php"))
}

#[cfg(test)]
mod tests;
