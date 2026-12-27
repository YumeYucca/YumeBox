use serde_json::{Number, Value};

/// The sparse set of values that change representation in JavaScript's Number.
pub enum ExactNumbers {
    Number(Number),
    Array(Vec<(usize, Self)>),
    Object(Vec<(String, Self)>),
}

impl ExactNumbers {
    pub fn collect(value: &Value) -> Option<Self> {
        match value {
            Value::Number(number) => {
                if number.as_i64().is_some_and(|n| i32::try_from(n).is_ok()) {
                    return None;
                }
                let rounded = Number::from_f64(number.as_f64()?)?;
                (&rounded != number).then(|| Self::Number(number.clone()))
            }
            Value::Array(items) => {
                let numbers: Vec<_> = items
                    .iter()
                    .enumerate()
                    .filter_map(|(index, value)| Some((index, Self::collect(value)?)))
                    .collect();
                (!numbers.is_empty()).then_some(Self::Array(numbers))
            }
            Value::Object(fields) => {
                let numbers: Vec<_> = fields
                    .iter()
                    .filter_map(|(name, value)| {
                        let exact = Self::collect(value)?;
                        Some((name.clone(), exact))
                    })
                    .collect();
                (!numbers.is_empty()).then_some(Self::Object(numbers))
            }
            _ => None,
        }
    }

    pub fn restore(self, value: &mut Value) {
        match (self, value) {
            (Self::Number(original), Value::Number(current))
                if original.as_f64().map(f64::to_bits) == current.as_f64().map(f64::to_bits) =>
            {
                *current = original;
            }
            (Self::Array(numbers), Value::Array(items)) => {
                for (index, exact) in numbers {
                    if let Some(item) = items.get_mut(index) {
                        exact.restore(item);
                    }
                }
            }
            (Self::Object(numbers), Value::Object(fields)) => {
                for (name, exact) in numbers {
                    if let Some(field) = fields.get_mut(&name) {
                        exact.restore(field);
                    }
                }
            }
            _ => {}
        }
    }
}
