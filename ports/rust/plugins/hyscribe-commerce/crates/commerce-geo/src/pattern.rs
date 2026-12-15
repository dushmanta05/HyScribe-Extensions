// SPDX-License-Identifier: AGPL-3.0-or-later

//! The slice of PCRE the postcode rules use, matched over bytes the way
//! `preg_match( '~\A(?:pattern)\z~' )` does without the `u` flag: literals,
//! classes, `\d`, groups, alternation, a negative lookahead and counted
//! repeats. Anything else is refused when the pattern is read.

#[derive(Debug, PartialEq, Eq)]
enum Node {
    Byte(u8),
    Class(Vec<(u8, u8)>),
    Group(Vec<Vec<Node>>),
    NotAhead(Vec<Vec<Node>>),
    Repeat(Box<Node>, u32, Option<u32>),
}

/// A parsed pattern.
#[derive(Debug, PartialEq, Eq)]
pub(crate) struct Pattern {
    alternatives: Vec<Vec<Node>>,
    caseless: bool,
}

struct Parser<'a> {
    src: &'a [u8],
    at: usize,
}

type Parsed<T> = Result<T, ()>;

impl Parser<'_> {
    fn peek(&self) -> Option<u8> {
        self.src.get(self.at).copied()
    }

    fn eat(&mut self, b: u8) -> bool {
        let found = self.peek() == Some(b);
        self.at += usize::from(found);
        found
    }

    fn alternatives(&mut self) -> Parsed<Vec<Vec<Node>>> {
        let mut all = vec![self.sequence()?];
        while self.eat(b'|') {
            all.push(self.sequence()?);
        }
        Ok(all)
    }

    fn sequence(&mut self) -> Parsed<Vec<Node>> {
        let mut nodes = Vec::new();
        while let Some(b) = self.peek().filter(|b| !matches!(b, b'|' | b')')) {
            self.at += 1;
            let atom = self.atom(b)?;
            nodes.push(self.quantified(atom)?);
        }
        Ok(nodes)
    }

    fn atom(&mut self, b: u8) -> Parsed<Node> {
        match b {
            b'(' => {
                let look = self.eat(b'?');
                let negative = look && self.eat(b'!');
                if look && !negative && !self.eat(b':') {
                    return Err(());
                }
                let alts = self.alternatives()?;
                if !self.eat(b')') {
                    return Err(());
                }
                Ok(if negative {
                    Node::NotAhead(alts)
                } else {
                    Node::Group(alts)
                })
            }
            b'[' => self.class(),
            b'\\' => match self.escape()? {
                Escaped::Byte(b) => Ok(Node::Byte(b)),
                Escaped::Digit => Ok(Node::Class(vec![(b'0', b'9')])),
            },
            b'*' | b'+' | b'?' | b'{' | b'}' | b'.' | b'^' | b'$' => Err(()),
            _ => Ok(Node::Byte(b)),
        }
    }

    fn escape(&mut self) -> Parsed<Escaped> {
        let b = self.peek().ok_or(())?;
        self.at += 1;
        match b {
            b'd' => Ok(Escaped::Digit),
            b if b.is_ascii_punctuation() => Ok(Escaped::Byte(b)),
            _ => Err(()),
        }
    }

    fn class(&mut self) -> Parsed<Node> {
        let mut ranges = Vec::new();
        while !self.eat(b']') {
            let first = match self.class_item()? {
                Escaped::Digit => {
                    ranges.push((b'0', b'9'));
                    continue;
                }
                Escaped::Byte(b) => b,
            };
            let range = self.peek() == Some(b'-') && self.src.get(self.at + 1) != Some(&b']');
            if range {
                self.at += 1;
                match self.class_item()? {
                    Escaped::Byte(last) if last >= first => ranges.push((first, last)),
                    _ => return Err(()),
                }
            } else {
                ranges.push((first, first));
            }
        }
        if ranges.is_empty() {
            return Err(());
        }
        Ok(Node::Class(ranges))
    }

    fn class_item(&mut self) -> Parsed<Escaped> {
        let b = self.peek().ok_or(())?;
        self.at += 1;
        match b {
            b'\\' => self.escape(),
            b'^' => Err(()),
            _ => Ok(Escaped::Byte(b)),
        }
    }

    fn quantified(&mut self, atom: Node) -> Parsed<Node> {
        let (min, max) = match self.peek() {
            Some(b'?') => (0, Some(1)),
            Some(b'*') => (0, None),
            Some(b'+') => (1, None),
            Some(b'{') => {
                self.at += 1;
                let min = self.number()?;
                let max = if self.eat(b',') { self.number()? } else { min };
                if max < min || self.peek() != Some(b'}') {
                    return Err(());
                }
                (min, Some(max))
            }
            _ => return Ok(atom),
        };
        self.at += 1;
        Ok(Node::Repeat(Box::new(atom), min, max))
    }

    fn number(&mut self) -> Parsed<u32> {
        let start = self.at;
        while self.peek().is_some_and(|b| b.is_ascii_digit()) {
            self.at += 1;
        }
        let digits = self.src.get(start..self.at).unwrap_or_default();
        std::str::from_utf8(digits)
            .ok()
            .and_then(|s| s.parse().ok())
            .ok_or(())
    }
}

enum Escaped {
    Byte(u8),
    Digit,
}

impl Pattern {
    /// Reads `pattern`; `Err` when it uses anything the engine does not do.
    pub(crate) fn new(pattern: &str, caseless: bool) -> Result<Pattern, ()> {
        let mut parser = Parser {
            src: pattern.as_bytes(),
            at: 0,
        };
        let alternatives = parser.alternatives()?;
        if parser.at != pattern.len() {
            return Err(());
        }
        Ok(Pattern {
            alternatives,
            caseless,
        })
    }

    /// Whether the pattern matches all of `input`.
    pub(crate) fn matches(&self, input: &[u8]) -> bool {
        let matcher = Matcher {
            input,
            caseless: self.caseless,
        };
        matcher.alternatives(&self.alternatives, 0, &mut |end| end == input.len())
    }
}

struct Matcher<'a> {
    input: &'a [u8],
    caseless: bool,
}

type Next<'k> = &'k mut dyn FnMut(usize) -> bool;

impl Matcher<'_> {
    fn alternatives(&self, alts: &[Vec<Node>], pos: usize, next: Next) -> bool {
        for alt in alts {
            if self.sequence(alt, pos, next) {
                return true;
            }
        }
        false
    }

    fn sequence(&self, nodes: &[Node], pos: usize, next: Next) -> bool {
        match nodes.split_first() {
            None => next(pos),
            Some((first, rest)) => self.node(first, pos, &mut |p| self.sequence(rest, p, next)),
        }
    }

    fn node(&self, node: &Node, pos: usize, next: Next) -> bool {
        match node {
            Node::Byte(b) => {
                self.input.get(pos).is_some_and(|&c| self.same(c, *b)) && next(pos + 1)
            }
            Node::Class(ranges) => {
                self.input
                    .get(pos)
                    .is_some_and(|&c| self.in_class(ranges, c))
                    && next(pos + 1)
            }
            Node::Group(alts) => self.alternatives(alts, pos, next),
            Node::NotAhead(alts) => !self.alternatives(alts, pos, &mut |_| true) && next(pos),
            Node::Repeat(inner, min, max) => self.repeat(inner, (*min, *max), pos, next),
        }
    }

    /// `min` more required repeats, then up to `max` optional ones (any number for `None`).
    fn repeat(&self, inner: &Node, bounds: (u32, Option<u32>), pos: usize, next: Next) -> bool {
        let (min, max) = bounds;
        let fewer = max.map(|m| m.saturating_sub(1));
        if min > 0 {
            return self.node(inner, pos, &mut |p| {
                self.repeat(inner, (min - 1, fewer), p, next)
            });
        }
        // An empty optional repeat would loop for ever.
        (max != Some(0)
            && self.node(inner, pos, &mut |p| {
                p != pos && self.repeat(inner, (0, fewer), p, next)
            }))
            || next(pos)
    }

    fn same(&self, a: u8, b: u8) -> bool {
        a == b || (self.caseless && a.eq_ignore_ascii_case(&b))
    }

    fn in_class(&self, ranges: &[(u8, u8)], c: u8) -> bool {
        let has = |c: u8| ranges.iter().any(|&(lo, hi)| (lo..=hi).contains(&c));
        has(c) || (self.caseless && (has(c.to_ascii_lowercase()) || has(c.to_ascii_uppercase())))
    }
}

#[cfg(test)]
mod tests {
    use super::Pattern;

    fn matches(pattern: &str, caseless: bool, input: &str) -> bool {
        Pattern::new(pattern, caseless)
            .expect("a supported pattern")
            .matches(input.as_bytes())
    }

    #[test]
    fn refuses_what_it_does_not_do() {
        for pattern in [
            "(", "(?=a)", "(?", "(?:a", "*", "+a", "a??", "a{", "a{2", "a{3,2}", "a{x}", "a{2,}",
            "[", "[]", "[^a]", "[z-a]", "[a-\\d]", "[a-", "[\\", "\\", "\\w", ")", "a)", ".", "^",
            "$", "}", "{", "a|(", "((", "(a|(", "(?:a|*)", "a(b*",
        ] {
            assert!(Pattern::new(pattern, false).is_err(), "{pattern}");
        }
    }

    #[test]
    fn matches_the_whole_input() {
        assert!(matches("", false, ""));
        assert!(!matches("", false, "a"));
        assert!(matches("a|b|", false, ""));
        assert!(
            matches("a{2,3}", false, "aaa")
                && !matches("a{2,3}", false, "aaaa")
                && !matches("a{2,3}", false, "a")
        );
        assert!(matches("a*b+c?", false, "bbb") && !matches("a*b+c?", false, "aac"));
        assert!(matches("(?:ab)*", false, "abab") && matches("(ab|a)(bc|c)", false, "abc"));
        assert!(
            matches("(?:a?){3}", false, "")
                && matches("(?:a?){2,3}x", false, "aax")
                && !matches("(?:a?){2,3}x", false, "aaaax")
        );
        assert!(matches("(?:a|)*b", false, "aab") && matches("(?:a?)*", false, "aa"));
        assert!(matches("[\\d]{2}[a-c\\-]-?[ ]\\/", false, "42- /") && !matches("\\d", false, "a"));
        assert!(matches("[-a]+", false, "a-a") && matches("[a-]", false, "-"));
        assert!(matches("a(?!b)[a-z]", false, "ac") && !matches("a(?!b)[a-z]", false, "ab"));
        assert!(matches("\\.\\(\\)", false, ".()"));
    }

    #[test]
    fn caseless_folds_ascii_only() {
        assert!(matches("ab[c-e]", true, "AbD") && !matches("ab[c-e]", false, "AbD"));
        assert!(matches("[A-C]+", true, "abcABC") && !matches("\\d", true, "\u{660}"));
        assert!(!matches("\u{e9}", true, "\u{c9}"));
    }
}
