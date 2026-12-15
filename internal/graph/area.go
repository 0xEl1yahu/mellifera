package graph

// InArea reports whether the repo-relative path is one of the area's paths or
// under one of them. Whole folder names count, so internal/api doesn't match
// internal/apix. Blank entries never match, and an empty area matches nothing.
func InArea(path string, area []string) bool {
	for _, a := range area {
		if !blank(a) && inside(path, a) {
			return true
		}
	}
	return false
}
