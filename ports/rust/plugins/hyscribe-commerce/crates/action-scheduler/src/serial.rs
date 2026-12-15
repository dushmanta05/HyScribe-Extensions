// SPDX-License-Identifier: AGPL-3.0-or-later

//! PHP's `unserialize()` grammar, read into a graph of values without
//! making any object: the schedule reader decides what the graph may hold.

use alloc::vec::Vec;

/// An array's key or an object's property name.
#[derive(Clone, Debug, PartialEq, Eq)]
pub(crate) enum Key {
    Int(i64),
    Str(Vec<u8>),
}

/// A value read: an array's and an object's members are the values at
/// their indexes, and `r:` refers to an earlier value.
#[derive(Clone, Debug, PartialEq)]
pub(crate) enum Node {
    Null,
    Bool(bool),
    Int(i64),
    Float(f64),
    Str(Vec<u8>),
    Array(Vec<(Key, usize)>),
    Object(Vec<u8>, Vec<(Key, usize)>),
    Ref(usize),
}

/// The depth past which Action Scheduler's reader refuses a schedule.
const DEPTH: usize = 100;

struct Parser<'a> {
    bytes: &'a [u8],
    at: usize,
    nodes: Vec<Node>,
}

/// `unserialize()`'s values of `bytes`, the outer one first; none where PHP fails (an `r:` to
/// other than an object among those), past depth 100, or for `R:` and `C:`, which no schedule holds.
pub(crate) fn parse(bytes: &[u8]) -> Option<Vec<Node>> {
    let mut parser = Parser {
        bytes,
        at: 0,
        nodes: Vec::new(),
    };
    parser.value(0)?;
    Some(parser.nodes)
}

impl Parser<'_> {
    fn eat(&mut self, expected: &[u8]) -> Option<()> {
        let found = self.bytes.get(self.at..self.at + expected.len())?;
        (found == expected).then(|| self.at += expected.len())
    }

    fn run(&mut self, accept: impl Fn(u8) -> bool) -> &[u8] {
        let start = self.at;
        while self.bytes.get(self.at).is_some_and(|&b| accept(b)) {
            self.at += 1;
        }
        self.bytes.get(start..self.at).unwrap_or_default()
    }

    fn count(&mut self) -> Option<usize> {
        let digits = self.run(|b| b.is_ascii_digit());
        core::str::from_utf8(digits)
            .unwrap_or_default()
            .parse()
            .ok()
    }

    fn int(&mut self) -> Option<i64> {
        let start = self.at;
        let _ = self.eat(b"-").or_else(|| self.eat(b"+"));
        self.run(|b| b.is_ascii_digit());
        let text = self.bytes.get(start..self.at).unwrap_or_default();
        core::str::from_utf8(text).unwrap_or_default().parse().ok()
    }

    fn float(&mut self) -> Option<f64> {
        let text = self.run(|b| b != b';');
        let text = core::str::from_utf8(text).ok()?;
        match text {
            "NAN" => return Some(f64::NAN),
            "INF" => return Some(f64::INFINITY),
            "-INF" => return Some(f64::NEG_INFINITY),
            _ => {}
        }
        let unsigned = text.strip_prefix(['+', '-']).unwrap_or(text);
        let (number, exponent) = unsigned.split_once(['e', 'E']).unwrap_or((unsigned, "0"));
        let exponent = exponent.strip_prefix(['+', '-']).unwrap_or(exponent);
        let digits = |part: &str| part.bytes().all(|b| b.is_ascii_digit());
        let (whole, fraction) = number.split_once('.').unwrap_or((number, ""));
        let well_formed = digits(whole)
            && digits(fraction)
            && !(whole.is_empty() && fraction.is_empty())
            && !exponent.is_empty()
            && digits(exponent);
        well_formed.then(|| text.parse().ok())?
    }

    fn string(&mut self) -> Option<Vec<u8>> {
        let length = self.count()?;
        self.eat(b":\"")?;
        let text = self
            .bytes
            .get(self.at..self.at.checked_add(length)?)?
            .to_vec();
        self.at += length;
        self.eat(b"\"")?;
        Some(text)
    }

    fn key(&mut self) -> Option<Key> {
        let kind = *self.bytes.get(self.at)?;
        self.at += 1;
        self.eat(b":")?;
        let key = match kind {
            b'i' => Key::Int(self.int()?),
            b's' => {
                let text = self.string()?;
                let canonical = core::str::from_utf8(&text)
                    .ok()
                    .filter(|t| *t == "0" || !(t.starts_with('0') || t.starts_with("-0")))
                    .filter(|t| {
                        t.trim_start_matches('-')
                            .bytes()
                            .all(|b| b.is_ascii_digit())
                    })
                    .and_then(|t| t.parse().ok());
                canonical.map_or(Key::Str(text), Key::Int)
            }
            _ => return None,
        };
        self.eat(b";")?;
        Some(key)
    }

    fn members(&mut self, depth: usize) -> Option<Vec<(Key, usize)>> {
        let count = self.count()?;
        self.eat(b":{")?;
        let mut members: Vec<(Key, usize)> = Vec::new();
        for _ in 0..count {
            let key = self.key()?;
            let value = self.value(depth + 1)?;
            match members.iter_mut().find(|(held, _)| *held == key) {
                Some((_, held)) => *held = value,
                None => members.push((key, value)),
            }
        }
        self.eat(b"}")?;
        Some(members)
    }

    fn value(&mut self, depth: usize) -> Option<usize> {
        if depth > DEPTH {
            return None;
        }
        let slot = self.nodes.len();
        self.nodes.push(Node::Null);
        let kind = *self.bytes.get(self.at)?;
        self.at += 1;
        let node = match kind {
            b'N' => Node::Null,
            b'b' => {
                self.eat(b":")?;
                let bit = self.run(|b| b == b'0' || b == b'1');
                match bit {
                    b"0" => Node::Bool(false),
                    b"1" => Node::Bool(true),
                    _ => return None,
                }
            }
            b'i' => {
                self.eat(b":")?;
                Node::Int(self.int()?)
            }
            b'd' => {
                self.eat(b":")?;
                Node::Float(self.float()?)
            }
            b's' => {
                self.eat(b":")?;
                Node::Str(self.string()?)
            }
            b'a' => {
                self.eat(b":")?;
                Node::Array(self.members(depth)?)
            }
            b'O' => {
                self.eat(b":")?;
                let class = self.string()?;
                self.eat(b":")?;
                // Marked an object first: its members may refer back to it.
                self.set(slot, Node::Object(class.clone(), Vec::new()));
                Node::Object(class, self.members(depth)?)
            }
            b'r' => {
                self.eat(b":")?;
                let target = usize::try_from(self.int()?).ok()?.checked_sub(1)?;
                let mut at = target;
                while let Some(Node::Ref(next)) = self.nodes.get(at) {
                    at = *next;
                }
                matches!(self.nodes.get(at), Some(Node::Object(..))).then_some(())?;
                Node::Ref(at)
            }
            _ => return None,
        };
        if !matches!(node, Node::Array(_) | Node::Object(..)) {
            self.eat(b";")?;
        }
        self.set(slot, node);
        Some(slot)
    }

    fn set(&mut self, slot: usize, node: Node) {
        let mut spare = Node::Null;
        *self.nodes.get_mut(slot).unwrap_or(&mut spare) = node;
    }
}
