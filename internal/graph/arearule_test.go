package graph

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path"
	"strings"
	"testing"
	"unicode"
)

var updateAreaRule = flag.Bool("update-arearule", false, "rewrite testdata/arearule.json")

// areaRuleGolden builds the frozen description of the area rule: the lower-
// casing and whitespace tables of this Unicode version, and a table of
// path cases. One entry per line, so a diff names the entry that moved.
func areaRuleGolden(t *testing.T) []byte {
	t.Helper()
	enc := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("marshal %v: %v", v, err)
		}
		return string(b)
	}
	section := func(b *strings.Builder, name string, lines []string, last bool) {
		b.WriteString("  " + enc(name) + ": [\n")
		for i, l := range lines {
			b.WriteString("    " + l)
			if i < len(lines)-1 {
				b.WriteString(",")
			}
			b.WriteString("\n")
		}
		b.WriteString("  ]")
		if !last {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}

	var lower, space []string
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		if l := strings.ToLower(string(r)); l != string(r) {
			lower = append(lower, enc([]any{int(r), l}))
		}
		if unicode.IsSpace(r) {
			space = append(space, enc(int(r)))
		}
	}

	paths := []string{
		"//x", "x//y", "./x", "x/.", "x/../y", ".", "", "x/", "x//", "/", "../x",
		"pkg/api", "pkg/apix", "pkg/api/", "PKG/Api", "pkg/API/sub",
		"ΟΔΟΣ/", "οδοσ/", "οδος/", "İx", "ix", "i\u0307x", "Straße", "STRASSE", "strasse", "ß/x", "SS/x",
	}
	pairs := [][2]string{
		{"//x", "x"}, {"x//y", "x/y"}, {"./x", "x"}, {"x/.", "x"}, {"x/../y", "y"},
		{"x", "."}, {".", "x"}, {"x/y", "x/"}, {"x/y/", "x"}, {"x", "x/y"},
		{"PKG/api", "pkg/API"}, {"pkg/api/sub", "pkg/api"}, {"pkg/apix", "pkg/api"}, {"pkg/api", "pkg/apix"},
		{"ΟΔΟΣ/", "οδοσ/"}, {"οδοσ/", "ΟΔΟΣ/"}, {"ΟΔΟΣ/", "οδος/"}, {"ΟΔΟΣ/a", "οδοσ"},
		{"İx", "ix"}, {"ix", "İx"}, {"İx", "i\u0307x"},
		{"Straße", "STRASSE"}, {"Straße", "strasse"}, {"STRASSE", "straße"}, {"ß/x", "SS"},
		{"", "."}, {"/", "/"}, {"/x", "/"}, {"../x", ".."},
	}
	var clean, inside2 []string
	for _, p := range paths {
		clean = append(clean, enc([]any{p, path.Clean(p), strings.ToLower(path.Clean(p))}))
	}
	for _, p := range pairs {
		inside2 = append(inside2, enc([]any{p[0], p[1], inside(p[0], p[1])}))
	}
	var blanks []string
	for _, s := range []string{"", " ", "\t\n", " ", " ", "​", "\ufeff", "\u0085", "a", " a "} {
		blanks = append(blanks, enc([]any{s, blank(s)}))
	}

	var b strings.Builder
	b.WriteString("{\n")
	b.WriteString("  \"unicode_version\": " + enc(unicode.Version) + ",\n")
	section(&b, "lower", lower, false)
	section(&b, "space", space, false)
	section(&b, "clean", clean, false)
	section(&b, "inside", inside2, false)
	section(&b, "blank", blanks, true)
	b.WriteString("}\n")
	return []byte(b.String())
}

func TestAreaRuleGolden(t *testing.T) {
	const golden = "testdata/arearule.json"
	got := areaRuleGolden(t)
	if !json.Valid(got) {
		t.Fatal("generated golden is not valid JSON")
	}
	if *updateAreaRule {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden (run with -update-arearule to create it): %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("area rule drifted from %s (unicode %s); rerun with -update-arearule if intended", golden, unicode.Version)
	}
}
