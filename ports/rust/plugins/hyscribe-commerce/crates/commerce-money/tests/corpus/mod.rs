// SPDX-License-Identifier: AGPL-3.0-or-later

//! The seeded corpora of reference/corpus.php, case for case, and the
//! goldens recorded over them.

#![allow(
    clippy::unwrap_used,
    clippy::expect_used,
    clippy::panic,
    clippy::indexing_slicing,
    clippy::string_slice,
    dead_code
)]

use std::collections::HashMap;
use std::fmt::Write as _;

use commerce_money::{Num, Scalar, Tree};

pub const PIECES: &[&str] = &[
    "0", "1", "5", "9", "00", "12", ".", ",", "-", "+", "e", "E", " ", "\t", "\n", "\0", "\x0b",
    "\x0c", "%", "%2", "%20", "%41", "%2C", "a", "x", "é", "٫", "'", "\"", "&", "#", ";", "$", "€",
    "\\", "1,234.56", "0.0", "1e3", ".5", "5.", "--", "..", "1.005", "&#36;", "&nbsp;",
];
pub const TAGS: &[&str] = &[
    "<",
    ">",
    "<b>",
    "</b>",
    "<p title=\"9\">",
    "<script>7</script>",
    "<style>8",
    "</style>",
    "<!--3-->",
    "<?php 4 ?>",
    "<!doctype>",
    "< 2",
    "<<",
    "<5",
    "<?xml 6?>",
    "<\n",
    "<a href='1'>",
];
pub const NUMBERS: &[&str] = &[
    " ",
    "\t",
    "\n",
    "\x0b",
    "\x0c",
    "\r",
    "\0",
    "+",
    "-",
    "0",
    "00",
    "1",
    "9",
    "123",
    ".",
    "e",
    "E",
    "e-",
    "e+",
    "5",
    "0x1A",
    "inf",
    "nan",
    "abc",
    "99999999999999999999",
    "9223372036854775807",
    "9223372036854775808",
    "-9223372036854775808",
    "1e308",
    "1e309",
    "1e-400",
    "4.9e-324",
    ",",
    "٫",
    "0.1",
    "2.5",
    "1e400",
];
const PADS: &[&str] = &[
    "", "", "", " ", "\t", "\n", "\r", "\x0b", "\x0c", "\0", "  ",
];
pub const SEPARATORS: &[&str] = &[".", ",", "", " ", "&nbsp;", "'", "٫", "ab", "\\,", "0"];
pub const CODES: &[&str] = &[
    "USD", "EUR", "GBP", "JPY", "INR", "BHD", "LBP", "AED", "BTC", "CHF", "ZAR", "KWD", "VND",
    "XOF", "USDT", "usd", "XYZ", "", "0",
];
const SPECIALS: &[f64] = &[
    0.0,
    -0.0,
    f64::INFINITY,
    f64::NEG_INFINITY,
    f64::NAN,
    1.0,
    -1.0,
    0.5,
    -0.5,
    1.5,
    2.5,
    1.005,
    1.015,
    0.285,
    1.955,
    5.055,
    1e15,
    1e16,
    9999999999999998.0,
    4503599627370496.0,
    4503599627370497.0,
    9.223372036854776E18,
    -9.223372036854776E18,
    1.7976931348623157E308,
    4.9E-324,
    2.2250738585072014E-308,
    0.1,
    0.7,
    1e22,
    1e23,
    123456789.125,
];
const PLACES: &[i64] = &[
    i64::MAX,
    i64::MIN,
    2147483647,
    2147483648,
    -2147483648,
    -2147483647,
    -2147483649,
    22,
    23,
    -22,
    -23,
    308,
    309,
    325,
];

/// A PHP value of a case.
#[derive(Clone, Debug, PartialEq)]
pub enum V {
    Null,
    Bool(bool),
    Int(i64),
    Float(f64),
    Str(String),
    Arr(Vec<(V, V)>),
}

impl V {
    pub fn scalar(&self) -> Scalar<'_> {
        match self {
            V::Null => Scalar::Null,
            V::Bool(b) => Scalar::Bool(*b),
            V::Int(n) => Scalar::Int(*n),
            V::Float(f) => Scalar::Float(*f),
            V::Str(s) => Scalar::Str(s),
            V::Arr(_) => panic!("an array where a scalar was expected"),
        }
    }

    pub fn opt(&self) -> Option<&str> {
        match self {
            V::Null => None,
            V::Str(s) => Some(s),
            other => panic!("an option that is not a string: {other:?}"),
        }
    }

    pub fn tree(&self) -> Tree<V, Scalar<'_>> {
        match self {
            V::Arr(items) => {
                Tree::Array(items.iter().map(|(k, v)| (k.clone(), v.tree())).collect())
            }
            leaf => Tree::Leaf(leaf.scalar()),
        }
    }
}

impl From<Num> for V {
    fn from(n: Num) -> V {
        match n {
            Num::Int(n) => V::Int(n),
            Num::Float(f) => V::Float(f),
        }
    }
}

impl From<&str> for V {
    fn from(s: &str) -> V {
        V::Str(s.to_string())
    }
}

pub fn tree_value<T: Clone + Into<V>>(tree: &Tree<V, T>) -> V {
    match tree {
        Tree::Leaf(value) => value.clone().into(),
        Tree::Array(items) => V::Arr(
            items
                .iter()
                .map(|(k, v)| (k.clone(), tree_value(v)))
                .collect(),
        ),
    }
}

impl From<f64> for V {
    fn from(f: f64) -> V {
        V::Float(f)
    }
}

pub fn esc(text: &str) -> String {
    let mut out = String::new();
    for &b in text.as_bytes() {
        match b {
            b'\\' => out.push_str("\\\\"),
            b'\t' => out.push_str("\\t"),
            b'\n' => out.push_str("\\n"),
            b'\r' => out.push_str("\\r"),
            0..0x20 | 0x7f => write!(out, "\\x{b:02x}").unwrap(),
            _ => out.push(char::from(b)),
        }
    }
    // Bytes of 0x80 and up went through `char::from` one at a time: undo it.
    String::from_utf8(out.chars().map(|c| c as u32 as u8).collect()).unwrap()
}

pub fn unesc(text: &str) -> String {
    let bytes = text.as_bytes();
    let mut out = Vec::new();
    let mut i = 0;
    while i < bytes.len() {
        if bytes[i] == b'\\' {
            match bytes[i + 1] {
                b't' => out.push(b'\t'),
                b'n' => out.push(b'\n'),
                b'r' => out.push(b'\r'),
                b'x' => {
                    out.push(u8::from_str_radix(&text[i + 2..i + 4], 16).unwrap());
                    i += 2;
                }
                other => out.push(other),
            }
            i += 2;
        } else {
            out.push(bytes[i]);
            i += 1;
        }
    }
    String::from_utf8(out).unwrap()
}

pub fn enc(v: &V) -> String {
    match v {
        V::Null => "n".into(),
        V::Bool(b) => format!("b:{}", u8::from(*b)),
        V::Int(n) => format!("i:{n}"),
        V::Float(f) if f.is_nan() => "d:nan".into(),
        V::Float(f) => format!("d:{:016x}", f.to_bits()),
        V::Str(s) => format!("s:{}", esc(s)),
        V::Arr(items) => {
            let items: Vec<String> = items
                .iter()
                .map(|(k, v)| format!("{}>{}", enc(k), enc(v)))
                .collect();
            format!("a[{}]", items.join(","))
        }
    }
}

/// xorshift32, as corpus.php's `Corpus`.
pub struct Corpus(u32);

impl Corpus {
    pub fn new(seed: u32) -> Corpus {
        Corpus(seed)
    }

    pub fn next(&mut self) -> u32 {
        let mut x = self.0;
        x ^= x << 13;
        x ^= x >> 17;
        x ^= x << 5;
        self.0 = x;
        x
    }

    pub fn below(&mut self, n: usize) -> usize {
        self.next() as usize % n
    }

    pub fn pick<T: Clone>(&mut self, items: &[T]) -> T {
        items[self.below(items.len())].clone()
    }

    pub fn bits(&mut self) -> u64 {
        let high = u64::from(self.next());
        (high << 32) | u64::from(self.next())
    }

    pub fn int(&mut self) -> i64 {
        let bits = self.bits() as i64;
        bits >> self.below(64)
    }

    pub fn digits(&mut self, n: usize) -> String {
        (0..n)
            .map(|_| char::from(b'0' + self.below(10) as u8))
            .collect()
    }

    pub fn decimal(&mut self) -> String {
        let n = self.pick(&[0, 0, 1, 2, 3, 5, 8, 14]);
        let whole = self.digits(1 + n);
        let fraction = self.below(13);
        if fraction > 0 {
            format!("{whole}.{}", self.digits(fraction))
        } else {
            whole
        }
    }

    pub fn signed(&mut self, text: String) -> String {
        if self.below(4) == 0 {
            format!("-{text}")
        } else {
            text
        }
    }

    pub fn half(&mut self, places: usize) -> f64 {
        let n = self.below(16 - places);
        let whole = self.digits(1 + n);
        let text = format!("{whole}.{}5", self.digits(places));
        let bits = text.parse::<f64>().unwrap().to_bits() as i64 + self.below(3) as i64 - 1;
        let value = f64::from_bits(bits as u64);
        if self.below(4) == 0 { -value } else { value }
    }

    pub fn float(&mut self) -> f64 {
        let kind = self.below(10);
        if kind < 5 {
            let places = self.below(9);
            self.half(places)
        } else if kind < 7 {
            let text = self.decimal();
            self.signed(text).parse().unwrap()
        } else if kind == 7 {
            f64::from_bits(self.bits())
        } else if kind == 8 {
            self.pick(SPECIALS)
        } else {
            self.int() as f64
        }
    }

    pub fn junk(&mut self, pieces: &[&str]) -> String {
        let n = self.below(7);
        (0..n).map(|_| self.pick(pieces)).collect()
    }

    pub fn numeric_text(&mut self) -> String {
        let before = self.pick(PADS);
        let text = self.decimal();
        let text = self.signed(text);
        format!("{before}{text}{}", self.pick(PADS))
    }

    pub fn mixed(&mut self) -> V {
        let kind = self.below(20);
        match kind {
            0..9 => V::Float(self.float()),
            9..11 => V::Int(self.int()),
            11..14 => V::Str(self.numeric_text()),
            14..17 => V::Str(self.junk(PIECES)),
            17 => V::Null,
            18 => V::Bool(true),
            _ => V::Bool(false),
        }
    }

    pub fn places(&mut self) -> i64 {
        match self.below(10) {
            0..7 => self.below(9) as i64,
            7 => self.below(41) as i64 - 20,
            8 => self.below(801) as i64 - 400,
            _ => self.pick(PLACES),
        }
    }

    pub fn option(&mut self, values: &[&str]) -> V {
        if self.below(8) == 0 {
            V::Null
        } else {
            V::from(self.pick(values))
        }
    }

    pub fn decimals_option(&mut self, large: bool) -> V {
        let mut values = vec![
            "2", "0", "1", "3", "4", "8", " 3", "3 ", "3abc", "-4", "1e1", "2.9", "abc", "",
            "0x10", "+5", "1e400",
        ];
        if large {
            values.push("4294967295");
        }
        self.option(&values)
    }

    pub fn tree(&mut self, depth: u32) -> V {
        if depth == 0 || self.below(3) == 0 {
            return self.mixed();
        }
        let n = self.below(4);
        let mut items = Vec::new();
        for i in 0..n {
            let key = if self.below(2) != 0 {
                V::Int(i as i64)
            } else {
                V::Str(format!("k{i}"))
            };
            items.push((key, self.tree(depth - 1)));
        }
        V::Arr(items)
    }
}

fn fnv1a64(text: &str) -> String {
    let mut hash: u64 = 0xcbf29ce484222325;
    for b in text.bytes() {
        hash ^= u64::from(b);
        hash = hash.wrapping_mul(0x100000001b3);
    }
    format!("{hash:016x}")
}

const CHUNK: usize = 1000;

/// A golden of tests/golden/: its shown cases, its chunks' hashes and what
/// `wc_clean()` was given and gave in each case.
pub struct Golden {
    pub count: usize,
    pub seed: u32,
    shown: Vec<String>,
    chunks: Vec<String>,
    pub cleaned: HashMap<usize, (String, String)>,
}

impl Golden {
    pub fn load(name: &str) -> Golden {
        let path = format!("{}/tests/golden/{name}.tsv", env!("CARGO_MANIFEST_DIR"));
        let text = std::fs::read_to_string(&path).unwrap();
        let mut lines = text.lines();
        let head = lines.next().unwrap();
        let words: Vec<&str> = head.split(' ').collect();
        let mut golden = Golden {
            count: words[2].parse().unwrap(),
            seed: words[6].trim_end_matches(',').parse().unwrap(),
            shown: Vec::new(),
            chunks: Vec::new(),
            cleaned: HashMap::new(),
        };
        for line in lines {
            let fields: Vec<&str> = line.split('\t').collect();
            match fields[0] {
                "#chunk" => golden.chunks.push(fields[2].to_string()),
                "#clean" => {
                    let pair = (unesc(&fields[2][2..]), unesc(&fields[3][2..]));
                    golden.cleaned.insert(fields[1].parse().unwrap(), pair);
                }
                _ => golden.shown.push(format!("{line}\n")),
            }
        }
        golden
    }

    /// Makes every case with `case`, which gives its arguments and its
    /// encoded answer, and compares them with PHP's.
    pub fn check(name: &str, mut case: impl FnMut(&mut Corpus, usize) -> (Vec<V>, String)) {
        let golden = Golden::load(name);
        golden.check_with(name, |g, i| case(g, i));
    }

    pub fn check_with(
        &self,
        name: &str,
        mut case: impl FnMut(&mut Corpus, usize) -> (Vec<V>, String),
    ) {
        let mut g = Corpus::new(self.seed);
        let mut chunk = String::new();
        let mut chunks = 0;
        for i in 0..self.count {
            let (args, answer) = case(&mut g, i);
            let args: Vec<String> = args.iter().map(enc).collect();
            let line = format!("{}\t{answer}\n", args.join("\t"));
            if let Some(shown) = self.shown.get(i) {
                assert_eq!(&line, shown, "{name}: case {i}");
            }
            chunk.push_str(&line);
            if (i + 1) % CHUNK == 0 || i + 1 == self.count {
                let index = i / CHUNK;
                assert_eq!(
                    fnv1a64(&chunk),
                    self.chunks[index],
                    "{name}: chunk {index} differs; reference/golden.sh {name} {index} prints PHP's cases"
                );
                chunk.clear();
                chunks += 1;
            }
        }
        assert_eq!(chunks, self.chunks.len(), "{name}: chunk count");
    }
}

/// The encoded answer of one value.
pub fn answer(v: V) -> String {
    enc(&v)
}

/// The encoded answers of several values.
pub fn answers(values: &[V]) -> String {
    values.iter().map(enc).collect::<Vec<_>>().join("\t")
}
