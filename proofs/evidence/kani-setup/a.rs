
#[cfg(kani)]
mod smoke {
    use super::*;
    fn body() {
        let c: [u8; 3] = kani::any();
        for b in c { kani::assume(matches!(b, b'a' | b'A' | b'/' | b'.')); }
        let s = std::str::from_utf8(&c).unwrap();
        let n = normalize(s);
        assert!(!n.is_empty());
    }
    #[kani::proof] #[kani::unwind(8)] fn normalize_three() { body() }
    #[kani::proof] #[kani::unwind(2)] fn normalize_short_unwind() { body() }
}
