
#[cfg(kani)]
mod pilot {
    use super::*;
    // Tidied paths of up to two one-letter folders, so tidying itself is out of these bounds.
    fn path(parts: &[u8]) -> String { if parts.is_empty() { ".".into() } else { let mut s = String::new(); for (i, &p) in parts.iter().enumerate() { if i > 0 { s.push('/'); } s.push(if p == 0 { 'a' } else { 'b' }); } s } }
    fn check(max: usize) {
        let (x, y): ([u8; 2], [u8; 2]) = (kani::any(), kani::any());
        let (m, n): (usize, usize) = (kani::any(), kani::any());
        kani::assume(m <= max && n <= max && x[0] < 2 && x[1] < 2 && y[0] < 2 && y[1] < 2);
        let k = m.min(n);
        let mut want = true;
        for i in 0..k { want &= x[i] == y[i]; }
        kani::cover!(want && m < n); kani::cover!(want && m > n); kani::cover!(!want);
        let a = Area { paths: vec![("", path(&x[..m]))] };
        let b = Area { paths: vec![("", path(&y[..n]))] };
        let mut index = AreaIndex::new();
        index.add(0, &a);
        assert!(index.conflicts(&b) == want);
    }
    #[kani::proof] #[kani::unwind(6)] fn bound_1() { check(1) }
    #[kani::proof] #[kani::unwind(8)] fn bound_2() { check(2) }
    // Tidying and case, one letter each: upper and lower case agree, in English and beyond.
    #[kani::proof] #[kani::unwind(6)] fn letters() {
        let c: char = kani::any();
        kani::assume(matches!(c, 'A'..='C' | 'É' | 'Я'));
        let low = match c { 'A' => 'a', 'B' => 'b', 'C' => 'c', 'É' => 'é', _ => 'я' };
        kani::cover!(c == 'É');
        let (mut s, mut t) = (String::new(), String::new()); s.push(c); t.push(low);
        assert!(normalize(&s) == normalize(&t));
    }
}
