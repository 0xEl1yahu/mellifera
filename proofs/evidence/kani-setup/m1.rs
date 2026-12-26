
#[cfg(kani)]
mod smoke { use super::*;
    #[kani::proof] #[kani::unwind(3)] fn empty_graph() { assert!(Graph::new(&[]).unwrap().order.is_empty()); } }
