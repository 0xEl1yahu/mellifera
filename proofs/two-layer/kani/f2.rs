
#[cfg(kani)]
mod pilot {
    use super::*;
    fn check(n: usize) {
        let ids = ["A", "B", "C"];
        let mut link = [[false; 3]; 3];
        let mut ts = Vec::new();
        for i in 0..n {
            let mut d = Vec::new();
            for j in 0..n { link[i][j] = kani::any(); if link[i][j] { d.push(ids[j].to_string()); } }
            ts.push(Task { id: ids[i].into(), depends_on: d, milestone: String::new(), effort: String::new(), area: Vec::new() });
        }
        // Reachability: a loop exists exactly if some task reaches itself.
        let mut r = link;
        for k in 0..n { for i in 0..n { for j in 0..n { r[i][j] |= r[i][k] && r[k][j]; } } }
        let looped = (0..n).any(|i| r[i][i]);
        kani::cover!(looped); kani::cover!(!looped);
        match Graph::new(&ts) {
            Err(e) => { assert!(looped); std::mem::forget(e); }
            Ok(g) => {
                assert!(!looped); assert!(g.order.len() == n);
                let mut seen = [false; 3];
                for &t in &g.order { assert!(!seen[t]); for d in 0..n { assert!(!link[t][d] || seen[d]); } seen[t] = true; }
            }
        }
    }
    #[kani::proof] #[kani::unwind(6)] fn bound_1() { check(1) }
    #[kani::proof] #[kani::unwind(8)] fn bound_2() { check(2) }
    #[kani::proof] #[kani::unwind(12)] fn bound_3() { check(3) }
}
