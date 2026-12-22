//! Decode before interpreting the operation. A duplicate anywhere in the
//! request is a decoding failure, even in a field the operation won't use.
use serde::de::{self, DeserializeSeed, MapAccess, SeqAccess, Visitor};
use serde_json::{Map, Value};
use std::fmt;

pub fn decode(raw: &[u8]) -> Result<Value, String> {
    let mut decoder = serde_json::Deserializer::from_slice(raw);
    let mut duplicate = None;
    let value = Strict(&mut duplicate)
        .deserialize(&mut decoder)
        .and_then(|v| decoder.end().map(|()| v))
        .map_err(|err| match duplicate {
            Some(key) => format!("duplicate key {}", Value::String(key)),
            None => format!("not valid JSON: {err}"),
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
