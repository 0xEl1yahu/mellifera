package work

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// The ways running the graph worker can fail. Each comes wrapped in an
// *EngineError; match them with errors.Is.
var (
	ErrEngineMissing  = errors.New("no Python interpreter for the graph worker")
	ErrEngineVersion  = errors.New("the graph worker needs Python 3.13 or later")
	ErrEngineFailed   = errors.New("the graph worker failed")
	ErrEngineProtocol = errors.New("the graph worker broke its protocol")
)

// EngineError is one failure to get an answer from the graph worker.
type EngineError struct {
	Kind   error  // one of the ErrEngine values
	Detail string // what happened, for people
	Stderr string // what the interpreter wrote to stderr, if anything
}

func (e *EngineError) Error() string {
	s := e.Kind.Error() + ": " + e.Detail
	if e.Stderr != "" {
		s += "\n" + strings.TrimRight(e.Stderr, "\n")
	}
	return s
}

func (e *EngineError) Unwrap() error { return e.Kind }

func engineErr(kind error, stderr, format string, a ...any) error {
	return &EngineError{Kind: kind, Detail: fmt.Sprintf(format, a...), Stderr: stderr}
}

// EnginePythonEnv names the interpreter to run the worker with. Unset, it's
// python3 on PATH.
const EnginePythonEnv = "MELLIFERA_GRAPH_PYTHON"

// python finds the interpreter. Its version is the worker's to check: one
// process per call, not two (the worker answers "python-version" when the
// interpreter is too old).
func python() (string, error) {
	name := os.Getenv(EnginePythonEnv)
	if name == "" {
		name = "python3"
	}
	py, err := exec.LookPath(name)
	if err != nil {
		return "", engineErr(ErrEngineMissing, "", "%s: %v", name, err)
	}
	return py, nil
}

// The protocol, as docs/SPEC.md and the worker's docstring give it.
const protocol = 1

type workerTask struct {
	ID        string   `json:"id"`
	DependsOn []string `json:"depends_on"`
	Milestone string   `json:"milestone"`
	Effort    string   `json:"effort"`
	Area      []string `json:"area"`
}

type workerRequest struct {
	Protocol   int                `json:"protocol"`
	Operation  string             `json:"operation"`
	Milestones []string           `json:"milestones"`
	Tasks      []workerTask       `json:"tasks"`
	Statuses   *map[string]string `json:"statuses,omitempty"` // evaluate only
}

type workerResponse struct {
	Protocol  int             `json:"protocol"`
	Operation *string         `json:"operation"`
	Result    json.RawMessage `json:"result"`
	Error     *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type analyzeResult struct {
	Order []string `json:"order"`
	Tasks []struct {
		ID             string   `json:"id"`
		Blocks         []string `json:"blocks"`
		LeadsTo        []string `json:"leads_to"`
		Priority       int      `json:"priority"`
		Wave           int      `json:"wave"`
		OnCriticalPath bool     `json:"on_critical_path"`
	} `json:"tasks"`
	Waves        [][]string `json:"waves"`
	CriticalPath []string   `json:"critical_path"`
	Warnings     []struct {
		Task    string `json:"task"`
		Field   string `json:"field"`
		Problem string `json:"problem"`
	} `json:"warnings"`
}

type evaluateResult struct {
	analyzeResult
	Run         []string          `json:"run"`
	Skip        []string          `json:"skip"`
	Done        bool              `json:"done"`
	FailedAbove map[string]string `json:"failed_above"`
}

var (
	analyzeKeys  = []string{"order", "tasks", "waves", "critical_path", "warnings"}
	evaluateKeys = append(slices.Clone(analyzeKeys), "run", "skip", "done", "failed_above")
	taskKeys     = []string{"id", "blocks", "leads_to", "priority", "wave", "on_critical_path"}
	warningKeys  = []string{"task", "field", "problem"}
)

// Analyze computes g's plan with the graph worker: graph.Identify's identity
// plus every derived field (order, blocks, leads_to, priority, waves, the
// critical path and warnings).
func Analyze(g *graph.Graph) (*graph.Plan, error) {
	p, err := graph.Identify(g)
	if err != nil {
		return nil, err
	}
	var res analyzeResult
	if err := call(request(g, "analyze", nil), &res, analyzeKeys); err != nil {
		return nil, err
	}
	if err := res.check(g); err != nil {
		return nil, err
	}
	res.fill(p)
	return p, nil
}

// fill puts a checked result's derived fields into p, which graph.Identify
// made for the same graph.
func (res *analyzeResult) fill(p *graph.Plan) {
	byID := make(map[string]graph.Planned, len(p.Tasks))
	for _, t := range p.Tasks {
		byID[t.ID] = t
	}
	for i, wt := range res.Tasks {
		t := byID[wt.ID]
		t.Blocks = orEmpty(wt.Blocks)
		t.LeadsTo = orNil(wt.LeadsTo)
		t.Priority, t.Wave, t.OnCriticalPath = wt.Priority, wt.Wave, wt.OnCriticalPath
		p.Tasks[i] = t
	}
	p.Waves = res.Waves
	for i := range p.Waves {
		p.Waves[i] = orEmpty(p.Waves[i])
	}
	p.CriticalPath = orNil(res.CriticalPath)
	for _, w := range res.Warnings {
		p.Warnings = append(p.Warnings, graph.Warning{Task: w.Task, Field: w.Field, Text: w.Problem})
	}
}

// Evaluate works out, with the graph worker, where a run of p stands: the
// tasks to start, the ones to skip, whether it's done, and for each skipped
// task the failed one above it. Statuses of IDs not in p are ignored.
func Evaluate(p *graph.Plan, st map[string]graph.TaskStatus) (run, skip []string, done bool, failedAbove map[string]string, err error) {
	res, err := evaluate(p.Graph, st)
	if err != nil {
		return nil, nil, false, nil, err
	}
	return orNil(res.Run), orNil(res.Skip), res.Done, res.FailedAbove, nil
}

// AnalyzeEvaluate is Analyze and Evaluate in one worker call: g's plan, and
// where a run of it stands. The evaluate answer carries every analyze field,
// so a command that needs both starts one interpreter.
func AnalyzeEvaluate(g *graph.Graph, st map[string]graph.TaskStatus) (p *graph.Plan, run, skip []string, done bool, failedAbove map[string]string, err error) {
	if p, err = graph.Identify(g); err != nil {
		return nil, nil, nil, false, nil, err
	}
	res, err := evaluate(g, st)
	if err != nil {
		return nil, nil, nil, false, nil, err
	}
	res.analyzeResult.fill(p)
	return p, orNil(res.Run), orNil(res.Skip), res.Done, res.FailedAbove, nil
}

// evaluate asks the worker where a run of g stands and holds the answer to
// g, as check does for analyze.
func evaluate(g *graph.Graph, st map[string]graph.TaskStatus) (*evaluateResult, error) {
	statuses := map[string]string{}
	for _, t := range g.Tasks {
		switch st[t.ID] {
		case graph.StatusPending:
		case graph.StatusRunning:
			statuses[t.ID] = "running"
		case graph.StatusPassed:
			statuses[t.ID] = "passed"
		case graph.StatusFailed:
			statuses[t.ID] = "failed"
		default:
			return nil, fmt.Errorf("task %s: unknown status %d", t.ID, st[t.ID])
		}
	}
	var res evaluateResult
	if err := call(request(g, "evaluate", statuses), &res, evaluateKeys); err != nil {
		return nil, err
	}
	if err := res.check(g); err != nil {
		return nil, err
	}
	known := ids(g)
	if err := members("run", res.Run, known); err != nil {
		return nil, err
	}
	if err := members("skip", res.Skip, known); err != nil {
		return nil, err
	}
	for _, id := range res.Run {
		if slices.Contains(res.Skip, id) {
			return nil, engineErr(ErrEngineProtocol, "", "%s is in both run and skip", id)
		}
	}
	for id, f := range res.FailedAbove {
		if !slices.Contains(res.Skip, id) || !known[f] {
			return nil, engineErr(ErrEngineProtocol, "", "failed_above: %s: %s", id, f)
		}
	}
	return &res, nil
}

func request(g *graph.Graph, operation string, statuses map[string]string) workerRequest {
	req := workerRequest{Protocol: protocol, Operation: operation, Milestones: []string{}, Tasks: []workerTask{}}
	if operation == "evaluate" {
		req.Statuses = &statuses
	}
	for _, m := range g.Milestones {
		req.Milestones = append(req.Milestones, m.ID)
	}
	for _, t := range g.Tasks {
		req.Tasks = append(req.Tasks, workerTask{ID: t.ID, DependsOn: orEmpty(t.DependsOn),
			Milestone: t.Milestone, Effort: t.Effort, Area: orEmpty(t.Area)})
	}
	return req
}

// call runs the worker on one request and decodes its result into res,
// whose JSON object must have exactly keys.
func call(req workerRequest, res any, keys []string) error {
	py, err := python()
	if err != nil {
		return err
	}
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	var stdout, stderr bytes.Buffer
	// -S: the worker is standard library only, so site's start-up work is
	// time spent for nothing.
	cmd := exec.Command(py, "-I", "-B", "-S", "-c", graph.WorkerSource)
	cmd.Stdin = bytes.NewReader(body)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return engineErr(ErrEngineFailed, stderr.String(), "%s: %v", py, err)
	}
	var resp workerResponse
	if err := strict(stdout.Bytes(), &resp, nil); err != nil {
		return engineErr(ErrEngineFailed, stderr.String(), "bad response: %v", err)
	}
	switch {
	case resp.Protocol != protocol:
		return engineErr(ErrEngineProtocol, stderr.String(), "protocol %d, want %d", resp.Protocol, protocol)
	case resp.Error != nil && resp.Error.Code == "python-version": // before it read the request
		return engineErr(ErrEngineVersion, stderr.String(), "%s: %s", py, resp.Error.Message)
	case resp.Operation == nil || *resp.Operation != req.Operation:
		return engineErr(ErrEngineProtocol, stderr.String(), "operation not echoed")
	case resp.Error != nil && resp.Result != nil:
		return engineErr(ErrEngineProtocol, stderr.String(), "both a result and an error")
	case resp.Error != nil: // Identify already refused a graph with no order
		return engineErr(ErrEngineFailed, stderr.String(), "%s: %s", resp.Error.Code, resp.Error.Message)
	case resp.Result == nil:
		return engineErr(ErrEngineProtocol, stderr.String(), "no result")
	}
	if err := strict(resp.Result, res, keys); err != nil {
		return engineErr(ErrEngineProtocol, stderr.String(), "bad result: %v", err)
	}
	return nil
}

// strict decodes exactly one JSON object from raw into v, refusing unknown
// fields. If keys is given, raw is a result: it must have every one of them,
// and each of its tasks and warnings every one of theirs.
func strict(raw []byte, v any, keys []string) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("more than one JSON value")
	}
	if keys == nil {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	if err := hasKeys("result", fields, keys); err != nil {
		return err
	}
	var lists struct{ Tasks, Warnings []map[string]json.RawMessage }
	if err := json.Unmarshal(raw, &lists); err != nil {
		return err
	}
	for i, t := range lists.Tasks {
		if err := hasKeys(fmt.Sprintf("tasks[%d]", i), t, taskKeys); err != nil {
			return err
		}
	}
	for i, w := range lists.Warnings {
		if err := hasKeys(fmt.Sprintf("warnings[%d]", i), w, warningKeys); err != nil {
			return err
		}
	}
	return nil
}

func hasKeys(where string, fields map[string]json.RawMessage, keys []string) error {
	for _, k := range keys {
		if _, ok := fields[k]; !ok {
			return fmt.Errorf("%s: missing field %s", where, k)
		}
	}
	return nil
}

// check holds an analyze result to the graph it's for: every task covered
// exactly once, by order, tasks and waves, and every ID named known.
func (r *analyzeResult) check(g *graph.Graph) error {
	known := ids(g)
	if err := covers("order", r.Order, known); err != nil {
		return err
	}
	if len(r.Tasks) != len(r.Order) {
		return engineErr(ErrEngineProtocol, "", "tasks: %d, want %d", len(r.Tasks), len(r.Order))
	}
	priorities := make([]bool, len(r.Tasks)+1)
	for i, t := range r.Tasks {
		if t.ID != r.Order[i] {
			return engineErr(ErrEngineProtocol, "", "tasks[%d] is %s, want %s", i, t.ID, r.Order[i])
		}
		if err := members(t.ID+".blocks", t.Blocks, known); err != nil {
			return err
		}
		if err := members(t.ID+".leads_to", t.LeadsTo, known); err != nil {
			return err
		}
		if t.Priority < 1 || t.Priority > len(r.Tasks) || priorities[t.Priority] {
			return engineErr(ErrEngineProtocol, "", "%s: bad priority %d", t.ID, t.Priority)
		}
		priorities[t.Priority] = true
		if t.Wave < 1 || t.Wave > len(r.Waves) || !slices.Contains(r.Waves[t.Wave-1], t.ID) {
			return engineErr(ErrEngineProtocol, "", "%s: bad wave %d", t.ID, t.Wave)
		}
	}
	if err := covers("waves", slices.Concat(r.Waves...), known); err != nil {
		return err
	}
	if err := members("critical_path", r.CriticalPath, known); err != nil {
		return err
	}
	for _, w := range r.Warnings {
		if !known[w.Task] {
			return engineErr(ErrEngineProtocol, "", "warnings: unknown task %q", w.Task)
		}
	}
	return nil
}

// covers checks that list holds every known ID exactly once.
func covers(name string, list []string, known map[string]bool) error {
	if err := members(name, list, known); err != nil {
		return err
	}
	if len(list) != len(known) {
		return engineErr(ErrEngineProtocol, "", "%s: %d tasks, want %d", name, len(list), len(known))
	}
	return nil
}

// members checks that every ID in list is known and named once.
func members(name string, list []string, known map[string]bool) error {
	seen := make(map[string]bool, len(list))
	for _, id := range list {
		if !known[id] {
			return engineErr(ErrEngineProtocol, "", "%s: unknown task %q", name, id)
		}
		if seen[id] {
			return engineErr(ErrEngineProtocol, "", "%s: %s named twice", name, id)
		}
		seen[id] = true
	}
	return nil
}

func ids(g *graph.Graph) map[string]bool {
	out := make(map[string]bool, len(g.Tasks))
	for _, t := range g.Tasks {
		out[t.ID] = true
	}
	return out
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func orNil(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return s
}
