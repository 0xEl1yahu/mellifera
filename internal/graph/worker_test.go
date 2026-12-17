package graph

import (
	"os"
	"testing"
)

func TestWorkerSourceIsTheFile(t *testing.T) {
	want, err := os.ReadFile("py/mellifera_graph.py")
	if err != nil {
		t.Fatal(err)
	}
	if WorkerSource == "" || WorkerSource != string(want) {
		t.Errorf("WorkerSource is %d bytes, the file %d", len(WorkerSource), len(want))
	}
}
