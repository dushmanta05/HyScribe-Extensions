// SPDX-License-Identifier: AGPL-3.0-or-later

//! The bits of PHP's string handling the ports rely on.

/// The bytes `trim()` strips by default.
pub(crate) fn is_trim_byte(b: u8) -> bool {
    matches!(b, b' ' | b'\t' | b'\n' | b'\r' | 0 | 0x0B)
}

/// `\s` of PCRE without UTF mode.
pub(crate) fn is_space(b: u8) -> bool {
    matches!(b, b' ' | 9..=13)
}

/// `trim( $s )`.
pub(crate) fn trim(s: &str) -> &str {
    s.trim_matches(|c: char| u8::try_from(c).is_ok_and(is_trim_byte))
}

/// `trim( $b )` on bytes.
pub(crate) fn trim_bytes(b: &[u8]) -> &[u8] {
    let start = b.iter().position(|&c| !is_trim_byte(c)).unwrap_or(b.len());
    let end = b
        .iter()
        .rposition(|&c| !is_trim_byte(c))
        .map_or(start, |i| i + 1);
    b.get(start..end).unwrap_or_default()
}

/// `substr_replace( $s, $insert, $at, 0 )`: a negative `at` counts from the end,
/// and either side is clamped to the string.
pub(crate) fn insert_at(s: &[u8], insert: u8, at: isize) -> Vec<u8> {
    let len = s.len();
    let at = if at < 0 {
        len.saturating_sub(at.unsigned_abs())
    } else {
        at.unsigned_abs().min(len)
    };
    let (head, tail) = s.split_at(at);
    let mut out = head.to_vec();
    out.push(insert);
    out.extend_from_slice(tail);
    out
}

/// Letters this Rust gives an upper case that the Unicode version of PHP 8.4's
/// mbstring does not know yet.
const UNMAPPED: [(u32, u32); 4] = [
    (0xA7CF, 0xA7CF),
    (0xA7D3, 0xA7D3),
    (0xA7D5, 0xA7D5),
    (0x16EBB, 0x16ED3),
];

/// `wc_strtoupper()`: `mb_strtoupper()`'s full case mapping.
pub fn wc_strtoupper(s: &str) -> String {
    s.chars()
        .flat_map(|c| {
            let known = !UNMAPPED
                .iter()
                .any(|&(lo, hi)| (lo..=hi).contains(&u32::from(c)));
            let upper: Vec<char> = if known {
                c.to_uppercase().collect()
            } else {
                vec![c]
            };
            upper
        })
        .collect()
}

#[cfg(test)]
mod tests {
    use super::insert_at;

    #[test]
    fn inserts_where_substr_replace_does() {
        assert_eq!(insert_at(b"abcd", b'-', 0), b"-abcd");
        assert_eq!(insert_at(b"abcd", b'-', 2), b"ab-cd");
        assert_eq!(insert_at(b"abcd", b'-', 9), b"abcd-");
        assert_eq!(insert_at(b"abcd", b'-', -1), b"abc-d");
        assert_eq!(insert_at(b"abcd", b'-', -9), b"-abcd");
    }
}
