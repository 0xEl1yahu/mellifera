// Stands in for std's HashMap in Kani runs only: a plain list with the few methods the worker uses.
use std::{borrow::Borrow, ops::Index};
pub struct HashMap<K, V>(Vec<(K, V)>);
impl<K, V> Default for HashMap<K, V> { fn default() -> Self { Self(Vec::new()) } }
pub struct Entry<'a, K, V>(&'a mut Vec<(K, V)>, K);
impl<K: Eq, V> HashMap<K, V> {
    pub fn new() -> Self { Self(Vec::new()) }
    pub fn with_capacity(_: usize) -> Self { Self(Vec::new()) }
    pub fn insert(&mut self, k: K, v: V) -> Option<V> {
        for e in &mut self.0 { if e.0 == k { return Some(std::mem::replace(&mut e.1, v)); } }
        self.0.push((k, v)); None
    }
    pub fn get<Q: Eq + ?Sized>(&self, k: &Q) -> Option<&V> where K: Borrow<Q> {
        for e in &self.0 { if e.0.borrow() == k { return Some(&e.1); } }
        None
    }
    pub fn values(&self) -> impl Iterator<Item = &V> { self.0.iter().map(|e| &e.1) }
    pub fn entry(&mut self, k: K) -> Entry<'_, K, V> { Entry(&mut self.0, k) }
}
impl<'a, K: Eq, V> Entry<'a, K, V> {
    pub fn or_insert_with(self, f: impl FnOnce() -> V) -> &'a mut V {
        let at = match self.0.iter().position(|e| e.0 == self.1) { Some(i) => i, None => { self.0.push((self.1, f())); self.0.len() - 1 } };
        &mut self.0[at].1
    }
    pub fn or_insert(self, v: V) -> &'a mut V { self.or_insert_with(|| v) }
}
impl<K: Eq + Borrow<Q>, Q: Eq + ?Sized, V> Index<&Q> for HashMap<K, V> { type Output = V; fn index(&self, k: &Q) -> &V { self.get(k).unwrap() } }
