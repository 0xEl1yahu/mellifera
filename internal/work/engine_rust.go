//go:build rustgraph

package work

import (
	"os"
	"os/exec"
	"path/filepath"
)

// EngineWorkerEnv points test binaries in temporary directories at the staged Rust executable.
const EngineWorkerEnv = "MELLIFERA_GRAPH_RUST"
const missingEngine = "no Rust graph worker"

// EngineExecutable resolves the worker beside this CLI. Never search the
// working directory or PATH for a substitute and never fall back to Python.
func EngineExecutable() (string, error) {
	path := os.Getenv(EngineWorkerEnv)
	if path == "" {
		cli, err := os.Executable()
		if err != nil {
			return "", engineErr(ErrEngineMissing, "", "locating CLI: %v", err)
		}
		cli, err = filepath.EvalSymlinks(cli)
		if err != nil {
			return "", engineErr(ErrEngineMissing, "", "resolving CLI: %v", err)
		}
		path = filepath.Join(filepath.Dir(cli), "mellifera-graph")
	}
	if !filepath.IsAbs(path) {
		return "", engineErr(ErrEngineMissing, "", "%s must be an absolute path: %s", EngineWorkerEnv, path)
	}
	worker, err := exec.LookPath(path)
	if err != nil {
		return "", engineErr(ErrEngineMissing, "", "%s: %v", path, err)
	}
	return worker, nil
}

func workerArgs() []string { return nil }
