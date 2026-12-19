// SPDX-License-Identifier: AGPL-3.0-or-later

//! `add_query_arg()` and `remove_query_arg()` over URLs whose arguments have no
//! brackets, read as `wp_parse_str()` reads them and written as WordPress
//! writes them, and `esc_url()` of what they write.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

/// PHP's `urldecode()`.
pub fn urldecode(text: &str) -> String {
    let bytes = text.as_bytes();
    let mut out = Vec::with_capacity(bytes.len());
    let mut at = 0;
    while let Some(&b) = bytes.get(at) {
        let hex = bytes
            .get(at + 1..at + 3)
            .and_then(|pair| core::str::from_utf8(pair).ok())
            .filter(|pair| pair.bytes().all(|b| b.is_ascii_hexdigit()))
            .and_then(|pair| u8::from_str_radix(pair, 16).ok());
        match (b, hex) {
            (b'+', _) => out.push(b' '),
            (b'%', Some(byte)) => {
                out.push(byte);
                at += 2;
            }
            (b, _) => out.push(b),
        }
        at += 1;
    }
    String::from_utf8_lossy(&out).into_owned()
}

/// PHP's `urlencode()`.
pub fn urlencode(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for b in text.bytes() {
        match b {
            b'a'..=b'z' | b'A'..=b'Z' | b'0'..=b'9' | b'-' | b'_' | b'.' => out.push(b as char),
            b' ' => out.push('+'),
            b => out.push_str(&format!("%{b:02X}")),
        }
    }
    out
}

/// A URL with its query read into arguments.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Url {
    base: String,
    args: Vec<(String, String)>,
    fragment: String,
}

impl Url {
    /// `$url` read as `add_query_arg()` reads it; a name with a bracket,
    /// which `wp_parse_str()` would nest, is left out.
    pub fn parse(url: &str) -> Url {
        let (url, fragment) = match url.split_once('#') {
            Some((url, fragment)) => (url, format!("#{fragment}")),
            None => (url, String::new()),
        };
        let (base, query) = url.split_once('?').unwrap_or((url, ""));
        let mut parsed = Url {
            base: base.into(),
            args: Vec::new(),
            fragment,
        };
        for pair in query.split('&').filter(|pair| !pair.is_empty()) {
            let (name, value) = pair.split_once('=').unwrap_or((pair, ""));
            let name = urldecode(name);
            if name.contains(['[', ']']) {
                continue;
            }
            parsed = parsed.with(&[(&name.replace([' ', '.'], "_"), &urldecode(value))]);
        }
        parsed
    }

    /// `add_query_arg( $args, $url )`: each added or replaced in place.
    pub fn with(&self, args: &[(&str, &str)]) -> Url {
        let mut url = self.clone();
        for (name, value) in args {
            match url.args.iter_mut().find(|(held, _)| held == name) {
                Some(held) => held.1 = String::from(*value),
                None => url.args.push((String::from(*name), String::from(*value))),
            }
        }
        url
    }

    /// `remove_query_arg( $keys, $url )`.
    pub fn without(&self, names: &[&str]) -> Url {
        let mut url = self.clone();
        url.args.retain(|(name, _)| !names.contains(&name.as_str()));
        url
    }

    /// The URL with `origin` before its path.
    pub fn at(&self, origin: &str) -> Url {
        let mut url = self.clone();
        url.base.insert_str(0, origin);
        url
    }

    /// The URL written back.
    pub fn text(&self) -> String {
        let query: Vec<String> = self
            .args
            .iter()
            .map(|(name, value)| match value.is_empty() {
                true => name.clone(),
                false => format!("{name}={}", urlencode(value)),
            })
            .collect();
        match query.is_empty() {
            true => format!("{}{}", self.base, self.fragment),
            false => format!("{}?{}{}", self.base, query.join("&"), self.fragment),
        }
    }
}

/// `esc_url()` of a URL [`Url::text`] wrote, whose other characters it keeps.
pub fn esc_url(url: &str) -> String {
    url.replace('&', "&#038;").replace('\'', "&#039;")
}

#[cfg(test)]
mod tests;
