// SPDX-License-Identifier: AGPL-3.0-or-later

//! PHP 8.4's answers, as the oracle's `php` gave them.

use crate::php::{Number, Php, add, eq, float_int, gcvt, intval, le, lt, numeric, rem};

fn s(text: &str) -> Php {
    Php::Str(text.into())
}

#[test]
fn strings_cast_to_integers_as_in_php() {
    let cases = [
        ("12", 12),
        (" 12abc", 12),
        ("1e3", 1000),
        ("1.9", 1),
        ("-1.9", -1),
        ("1e30", i64::MAX),
        ("-1e30", i64::MIN),
        ("1e999", 0),
        ("abc", 0),
        ("", 0),
        (".5", 0),
        ("5.", 5),
        ("+7", 7),
        ("0x1A", 0),
        (" \t\n12 ", 12),
        ("1e", 1),
        ("1e+2", 100),
        ("9223372036854775808", i64::MAX),
        ("-.5e1x", -5),
    ];
    for (text, int) in cases {
        assert_eq!(intval(text), int, "{text:?}");
    }
}

#[test]
fn floats_cast_to_integers_as_in_php() {
    let cases = [
        (1e18, 1_000_000_000_000_000_000),
        (1e30, 5_076_964_154_930_102_272),
        (-1e30, -5_076_964_154_930_102_272),
        (-2.5, -2),
        (1e19, -8_446_744_073_709_551_616),
        (-1e19, 8_446_744_073_709_551_616),
        (9_223_372_036_854_775_808.0, i64::MIN),
        (-9_223_372_036_854_775_808.0, i64::MIN),
        (f64::NAN, 0),
        (f64::INFINITY, 0),
    ];
    for (float, int) in cases {
        assert_eq!(float_int(float), int, "{float}");
    }
}

#[test]
fn compares_loosely_as_in_php() {
    let cases = [
        (s("10"), s("9"), [false, false, false]),
        (s("abc"), s("abd"), [false, true, true]),
        (Php::Int(5), s("5.0"), [true, false, true]),
        (Php::Float(1.5), s("1.5"), [true, false, true]),
        (s("1e1"), Php::Int(10), [true, false, true]),
        (s("abc"), Php::Int(0), [false, false, false]),
        (Php::Float(1e20), s("x"), [false, true, true]),
        (Php::Int(3), Php::Float(3.0), [true, false, true]),
        (s(" 5"), s("5 "), [true, false, true]),
        (Php::Float(2.5), s("abc"), [false, true, true]),
        (s("07"), s("7"), [true, false, true]),
        (Php::Float(1e20), s("1.0E+20"), [true, false, true]),
        (
            Php::Int(9_007_199_254_740_992),
            Php::Int(9_007_199_254_740_993),
            [false, true, true],
        ),
        (Php::Float(1.5), Php::Float(2.5), [false, true, true]),
        (Php::Float(f64::NAN), Php::Float(1.0), [false, false, false]),
        (Php::Float(1.0), Php::Float(f64::NAN), [false, false, false]),
    ];
    for (a, b, [equal, less, at_most]) in cases {
        assert_eq!(
            [eq(&a, &b), lt(&a, &b), le(&a, &b)],
            [equal, less, at_most],
            "{a:?} {b:?}"
        );
    }
}

#[test]
fn adds_as_in_php() {
    let cases = [
        (s("5"), s("3"), Ok(Php::Int(8))),
        (s("1.5"), Php::Int(2), Ok(Php::Float(3.5))),
        (
            Php::Int(i64::MAX),
            Php::Int(1),
            Ok(Php::Float(9.223_372_036_854_776e18)),
        ),
        (
            s("abc"),
            Php::Int(1),
            Err("Unsupported operand types: string + int"),
        ),
        (
            Php::Int(1),
            s("x"),
            Err("Unsupported operand types: int + string"),
        ),
        (Php::Float(2.5), s("1"), Ok(Php::Float(3.5))),
        (
            Php::Int(i64::MAX),
            Php::Int(i64::MAX),
            Ok(Php::Float(1.844_674_407_370_955_2e19)),
        ),
        (s("5abc"), Php::Int(1), Ok(Php::Int(6))),
        (s(" 4"), Php::Float(1.5), Ok(Php::Float(5.5))),
        (
            s("x"),
            Php::Float(1.5),
            Err("Unsupported operand types: string + float"),
        ),
    ];
    for (a, b, sum) in cases {
        let made = add(&a, &b).map_err(|fault| fault.message);
        assert_eq!(made, sum.map_err(String::from), "{a:?} {b:?}");
    }
}

#[test]
fn takes_the_remainder_as_in_php() {
    let cases = [
        (10, "3", Ok(1)),
        (10, "0", Err("Modulo by zero")),
        (10, "-1", Ok(0)),
        (10, "2.5", Ok(0)),
        (10, "abc", Err("Unsupported operand types: int % string")),
        (-7, "3", Ok(-1)),
        (10, "1e30", Ok(10)),
        (10, "1e999", Err("Modulo by zero")),
        (i64::MIN, "-1", Ok(0)),
    ];
    for (a, b, remainder) in cases {
        let made = rem(a, b).map_err(|fault| fault.message);
        assert_eq!(made, remainder.map_err(String::from), "{a} % {b}");
    }
}

#[test]
fn prints_floats_as_in_php() {
    // A float, then json_encode(), serialize()'s and (string)'s digits.
    let cases = [
        (0.1, "0.1", "0.1", "0.1"),
        (1e25, "1.0e+25", "1.0E+25", "1.0E+25"),
        (1.5e-7, "1.5e-7", "1.5E-7", "1.5E-7"),
        (0.0001, "0.0001", "0.0001", "0.0001"),
        (-0.0, "-0", "-0", "-0"),
        (1e15, "1000000000000000", "1000000000000000", "1.0E+15"),
        (
            1.234_567_890_123_456_8e20,
            "1.2345678901234568e+20",
            "1.2345678901234568E+20",
            "1.2345678901235E+20",
        ),
        (
            1.0 / 3.0,
            "0.3333333333333333",
            "0.3333333333333333",
            "0.33333333333333",
        ),
        (100.0, "100", "100", "100"),
        (-2.5, "-2.5", "-2.5", "-2.5"),
        (1e17, "1.0e+17", "1.0E+17", "1.0E+17"),
        (123_456.789, "123456.789", "123456.789", "123456.789"),
        (0.00001, "1.0e-5", "1.0E-5", "1.0E-5"),
        (1e16, "10000000000000000", "10000000000000000", "1.0E+16"),
        (0.5, "0.5", "0.5", "0.5"),
    ];
    for (float, json, serialized, text) in cases {
        assert_eq!(gcvt(float, None, 'e'), json, "{float}");
        assert_eq!(gcvt(float, None, 'E'), serialized, "{float}");
        assert_eq!(gcvt(float, Some(14), 'E'), text, "{float}");
    }
    for (float, text) in [
        (f64::NAN, "NAN"),
        (f64::INFINITY, "INF"),
        (f64::NEG_INFINITY, "-INF"),
    ] {
        assert_eq!(gcvt(float, None, 'E'), text);
    }
}

#[test]
fn reads_numbers_as_php_s_numeric_strings() {
    let cases = [
        ("1.", Some((Number::Float(1.0), false))),
        (".5", Some((Number::Float(0.5), false))),
        (" -.5x", Some((Number::Float(-0.5), true))),
        ("12", Some((Number::Int(12), false))),
        (".", None),
        ("-.", None),
    ];
    for (text, number) in cases {
        assert_eq!(numeric(text), number, "{text:?}");
    }
}
