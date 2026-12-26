
#[cfg(kani)]
mod smoke {
    use super::*;
    fn t(id: &str, d: Option<&str>) -> Task { Task { id: id.into(), depends_on: d.into_iter().map(String::from).collect(), milestone: "M".into(), effort: "S".into(), area: vec![] } }
    #[kani::proof]
    #[kani::unwind(8)]
    fn graph_two_tasks() {
        let (x, y): (bool, bool) = (kani::any(), kani::any());
        let ts = [t("A", x.then_some("B")), t("B", y.then_some("A"))];
        assert_eq!(Graph::new(&ts).is_err(), x && y);
    }
}
