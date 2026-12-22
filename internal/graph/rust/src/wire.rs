//! Decode before interpreting the operation. A duplicate anywhere in the
//! request is a decoding failure, even in a field the operation won't use.
use serde::de::{self, DeserializeSeed, MapAccess, SeqAccess, Visitor};
use serde_json::{Map, Value};
use std::fmt;

pub fn decode(raw: &[u8], operation: &mut Option<String>) -> Result<Value, String> {
    if let Err(err) = std::str::from_utf8(raw) {
        let pos = err.valid_up_to();
        let byte = raw[pos];
        let why = match err.error_len() {
            None => "unexpected end of data",
            Some(_) if (0xc2..=0xf4).contains(&byte) => "invalid continuation byte",
            Some(_) => "invalid start byte",
        };
        let len = err.error_len().unwrap_or(raw.len() - pos);
        let what = if len == 1 {
            format!("byte 0x{byte:02x} in position {pos}")
        } else {
            format!("bytes in position {pos}-{}", pos + len - 1)
        };
        return Err(format!(
            "not valid UTF-8: 'utf-8' codec can't decode {what}: {why}"
        ));
    }
    let mut decoder = serde_json::Deserializer::from_slice(raw);
    let mut duplicate = None;
    let value = Strict(&mut duplicate)
        .deserialize(&mut decoder)
        .and_then(|v| decoder.end().map(|()| v))
        .map_err(|err| match duplicate {
            Some(key) => format!("duplicate key {}", Value::String(key)),
            None => diagnostic(raw, &err, operation),
        })?;
    if !value.is_object() {
        return Err("the request must be a JSON object".into());
    }
    Ok(value)
}

// Deserializing straight into Value would silently keep the last duplicate.
struct Strict<'a>(&'a mut Option<String>);

impl<'de> DeserializeSeed<'de> for Strict<'_> {
    type Value = Value;

    fn deserialize<D: de::Deserializer<'de>>(self, d: D) -> Result<Value, D::Error> {
        d.deserialize_any(self)
    }
}

impl<'de> Visitor<'de> for Strict<'_> {
    type Value = Value;

    fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("a JSON value")
    }

    fn visit_map<M: MapAccess<'de>>(self, mut map: M) -> Result<Value, M::Error> {
        let mut obj = Map::new();
        while let Some(key) = map.next_key::<String>()? {
            if obj.contains_key(&key) {
                *self.0 = Some(key);
                return Err(de::Error::custom("duplicate key"));
            }
            obj.insert(key, map.next_value_seed(Strict(self.0))?);
        }
        Ok(Value::Object(obj))
    }

    fn visit_seq<S: SeqAccess<'de>>(self, mut seq: S) -> Result<Value, S::Error> {
        let mut items = Vec::new();
        while let Some(item) = seq.next_element_seed(Strict(self.0))? {
            items.push(item);
        }
        Ok(Value::Array(items))
    }

    fn visit_unit<E>(self) -> Result<Value, E> {
        Ok(Value::Null)
    }
    fn visit_bool<E>(self, value: bool) -> Result<Value, E> {
        Ok(value.into())
    }
    fn visit_str<E>(self, value: &str) -> Result<Value, E> {
        Ok(value.into())
    }
    fn visit_i64<E>(self, value: i64) -> Result<Value, E> {
        Ok(value.into())
    }
    fn visit_u64<E>(self, value: u64) -> Result<Value, E> {
        Ok(value.into())
    }
    fn visit_f64<E>(self, value: f64) -> Result<Value, E> {
        Ok(value.into())
    }
}

// Serde rejects lone UTF-16 surrogates at decode time. Protocol 1 instead
// reports the field during validation. Only use the repaired object to
// recover the location and operation, never to compute a result.
fn surrogate_error(raw: &[u8], operation: &mut Option<String>) -> Option<String> {
    fn unit(b: &[u8]) -> Option<u16> {
        let hex = b.strip_prefix(br"\u")?.get(..4)?;
        u16::from_str_radix(std::str::from_utf8(hex).ok()?, 16).ok()
    }
    let mut repaired = raw.to_vec();
    let mut i = 0;
    let mut first = None;
    while i < raw.len() {
        if raw[i] != b'\\' {
            i += 1;
            continue;
        }
        let Some(c) = unit(&raw[i..]) else {
            i += 2;
            continue;
        };
        if (0xd800..=0xdbff).contains(&c) && matches!(unit(&raw[i + 6..]), Some(0xdc00..=0xdfff)) {
            i += 12;
            continue;
        }
        if (0xd800..=0xdfff).contains(&c) {
            first.get_or_insert(i);
            repaired[i + 2..i + 6].copy_from_slice(b"fffd");
        }
        i += 6;
    }
    let first = first?;
    let a: Value = serde_json::from_slice(&repaired).ok()?;
    repaired[first + 2..first + 6].copy_from_slice(b"fffc");
    let b: Value = serde_json::from_slice(&repaired).ok()?;
    let mut path = String::new();
    let (mut x, mut y) = (&a, &b);
    loop {
        match x {
            Value::Object(map) => {
                let (key, v) = map
                    .iter()
                    .find(|(key, v)| y.get(key.as_str()) != Some(*v))?;
                if !path.is_empty() {
                    path.push('.');
                }
                path.push_str(key);
                (x, y) = (v, y.get(key)?);
            }
            Value::Array(list) => {
                let j = list.iter().zip(y.as_array()?).position(|(l, r)| l != r)?;
                path.push_str(&format!("[{j}]"));
                (x, y) = (&list[j], &y[j]);
            }
            Value::String(_) => break,
            _ => return None,
        }
    }
    if path == "operation" {
        return None;
    }
    *operation = a["operation"].as_str().map(str::to_owned);
    Some(format!("{path}: not valid Unicode"))
}

fn diagnostic(raw: &[u8], err: &serde_json::Error, operation: &mut Option<String>) -> String {
    if let Some(message) = surrogate_error(raw, operation) {
        return message;
    }
    let line = raw
        .split(|&b| b == b'\n')
        .nth(err.line().saturating_sub(1))
        .unwrap_or_default();
    let tail = line
        .get(err.column().saturating_sub(1)..)
        .unwrap_or_default();
    for name in ["NaN", "-Infinity", "Infinity"] {
        if tail.starts_with(name.as_bytes())
            || (name == "-Infinity"
                && tail.starts_with(b"Infinity")
                && err.column() > 1
                && line.get(err.column() - 2) == Some(&b'-'))
        {
            return format!("not valid JSON: {name}");
        }
    }
    let text = std::str::from_utf8(raw).unwrap();
    if err.is_eof() && text.trim_end().ends_with('{') {
        let line = text.bytes().filter(|b| *b == b'\n').count() + 1;
        let column = text.rsplit('\n').next().unwrap().chars().count() + 1;
        return format!(
            "not valid JSON: Expecting property name enclosed in double quotes: line {line} column {column} (char {})",
            text.chars().count()
        );
    }
    format!("not valid JSON: {err}")
}
