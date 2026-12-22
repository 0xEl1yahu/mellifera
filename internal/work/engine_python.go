//go:build !rustgraph

package work

import (
	"os"
	"os/exec"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

const EngineWorkerEnv = EnginePythonEnv
const missingEngine = "no Python interpreter for the graph worker"

// EngineExecutable resolves the interpreter for the embedded worker.
func EngineExecutable() (string, error) {
	name := os.Getenv(EngineWorkerEnv)
	if name == "" {
		name = "python3"
	}
	py, err := exec.LookPath(name)
	if err != nil {
		return "", engineErr(ErrEngineMissing, "", "%s: %v", name, err)
	}
	return py, nil
}

func workerArgs() []string {
	// -S skips site startup on every call. The worker uses only the standard library.
	return []string{"-I", "-B", "-S", "-c", graph.WorkerSource}
}
