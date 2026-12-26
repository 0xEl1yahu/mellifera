
#[cfg(kani)]
mod smoke { use super::*;
    #[kani::proof] #[kani::unwind(6)] fn index_dot() {
        let a = Area { paths: vec![("a", "a".to_string())] }; let b = Area { paths: vec![(".", ".".to_string())] };
        let mut i = AreaIndex::new(); i.add(0, &a); assert!(i.conflicts(&b)); } }
