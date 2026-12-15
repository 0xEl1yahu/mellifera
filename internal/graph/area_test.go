package graph

import "testing"

func TestInArea(t *testing.T) {
	tests := []struct {
		name string
		path string
		area []string
		want bool
	}{
		{"equal path", "internal/api/handler.go", []string{"internal/api/handler.go"}, true},
		{"file under a folder", "internal/api/handler.go", []string{"internal/api/"}, true},
		{"file under a folder without slash", "internal/api/handler.go", []string{"internal/api"}, true},
		{"deeper file under a folder", "internal/api/v2/handler.go", []string{"internal/api"}, true},
		{"folder is not a file in it", "internal/api", []string{"internal/api/handler.go"}, false},
		{"sibling folder with shared prefix", "internal/apix/handler.go", []string{"internal/api"}, false},
		{"folder with shared prefix as area", "internal/api/handler.go", []string{"internal/apix"}, false},
		{"unrelated path", "cmd/mellifera/main.go", []string{"internal/api"}, false},
		{"dot matches everything", "internal/api/handler.go", []string{"."}, true},
		{"blank entry never matches", "internal/api/handler.go", []string{""}, false},
		{"blank spaces never match", "internal/api/handler.go", []string{"   "}, false},
		{"blank entry beside a match", "internal/api/handler.go", []string{"", "internal/api"}, true},
		{"empty area matches nothing", "internal/api/handler.go", nil, false},
		{"empty area slice matches nothing", "internal/api/handler.go", []string{}, false},
		{"a file in a folder written in another case", "Src/Main.go", []string{"src/"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := InArea(tt.path, tt.area); got != tt.want {
				t.Errorf("InArea(%q, %q) = %v, want %v", tt.path, tt.area, got, tt.want)
			}
		})
	}
}
