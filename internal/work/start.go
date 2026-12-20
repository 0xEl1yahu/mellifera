package work

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

var (
	// ErrUnknownTask means the plan has no task with that ID.
	ErrUnknownTask = errors.New("unknown task")
	// ErrNotReady means a task it depends on hasn't landed. The error is a
	// *NotReadyError naming the first one.
	ErrNotReady = errors.New("a task it depends on has not landed")
	// ErrDirtyArea means the main folder has uncommitted changes inside the
	// task's area. The error is a *DirtyAreaError listing the files.
	ErrDirtyArea = errors.New("uncommitted changes in the task's area")
	// ErrAreaInOtherRun means another run of the repo has a running task
	// whose area overlaps this task's. The error is an *AreaInOtherRunError.
	ErrAreaInOtherRun = errors.New("area is in use by another run")
	// ErrAreaInUse means a task already running in this run has an area that
	// overlaps this task's. The error is an *AreaInUseError.
	ErrAreaInUse = errors.New("area is in use by a running task in this run")
	// ErrNoCommits means the repo has no commit to branch from.
	ErrNoCommits = errors.New("repository has no commits")
)

// NotReadyError names the dependency that hasn't landed.
type NotReadyError struct {
	Task       string
	Dependency string
}

func (e *NotReadyError) Error() string {
	return fmt.Sprintf("task %q depends on %q, which has not landed", e.Task, e.Dependency)
}

func (e *NotReadyError) Is(target error) bool { return target == ErrNotReady }

// DirtyAreaError lists the changed files inside the task's area.
type DirtyAreaError struct {
	Task  string
	Files []string
}

func (e *DirtyAreaError) Error() string {
	return fmt.Sprintf("task %q: uncommitted changes in its area: %s", e.Task, strings.Join(e.Files, ", "))
}

func (e *DirtyAreaError) Is(target error) bool { return target == ErrDirtyArea }

// AreaInOtherRunError names the other run and its running task, and the
// area it recorded.
type AreaInOtherRunError struct {
	Task       string // the task being started
	Run        string
	Other      string // the other run's task
	Area       []string
	Unreadable bool // the other claim has a record that can't be read
}

func (e *AreaInOtherRunError) Error() string {
	if e.Unreadable {
		return fmt.Sprintf("task %q: %q in run %q has an unreadable claim, so it may overlap; "+
			"see mellifera log --run %s, then end it with mellifera release %s --run %s --force",
			e.Task, e.Other, e.Run, e.Run, e.Other, e.Run)
	}
	if len(e.Area) == 0 {
		return fmt.Sprintf("task %q: %q in run %q is still running and its area is not recorded, so it may overlap",
			e.Task, e.Other, e.Run)
	}
	return fmt.Sprintf("task %q: its area overlaps %q in run %q, which is still running (%s)",
		e.Task, e.Other, e.Run, strings.Join(e.Area, ", "))
}

func (e *AreaInOtherRunError) Is(target error) bool { return target == ErrAreaInOtherRun }

// AreaInUseError names the running task of this run and the area they share.
type AreaInUseError struct {
	Task   string // the task being started
	Other  string // the running task
	Shared string // a path of the task's area that overlaps the other's
}

func (e *AreaInUseError) Error() string {
	if e.Shared == "" {
		return fmt.Sprintf("task %q: %q is still running in this run and its area is not recorded, so it may overlap", e.Task, e.Other)
	}
	return fmt.Sprintf("task %q: its area overlaps %q, which is still running in this run (%s)", e.Task, e.Other, e.Shared)
}

func (e *AreaInUseError) Is(target error) bool { return target == ErrAreaInUse }

// hexID encodes a task ID for use in a ref, branch or folder name.
func hexID(id string) string { return hex.EncodeToString([]byte(id)) }

// Who names the agent starting a task, as OpenTelemetry does. Agent is the
// session ID (gen_ai.agent.id) and the claim's holder; Harness is
// gen_ai.agent.name. Worker, Provider and Model are optional.
type Who struct {
	Agent, Harness, Worker, Provider, Model string
}

// check says what Start needs of who: a session, a ref-safe harness, and
// the provider and model doing the work, so the record says who did it.
func (w Who) check() error {
	if w.Agent == "" || w.Harness == "" {
		return fmt.Errorf("%w: start needs an agent and a harness", ErrBadEvent)
	}
	if w.Provider == "" || w.Model == "" {
		return fmt.Errorf("%w: start needs the provider and model doing the work", ErrBadEvent)
	}
	if !refSafe(w.Harness) {
		return fmt.Errorf("%w: harness %q (use letters, digits, '.', '_' and '-')", ErrBadEvent, w.Harness)
	}
	return nil
}

// refusalTypes maps each refusal to the error.type its log record carries.
// The order matters only where an error could match two.
var refusalTypes = []struct {
	err error
	typ ErrorType
}{
	{ErrClaimed, ErrorTypeClaimed},
	{ErrNotHolder, ErrorTypeNotHolder},
	{ErrNotReady, ErrorTypeNotReady},
	{ErrDirtyArea, ErrorTypeDirtyArea},
	{ErrWrongBranch, ErrorTypeWrongBranch},
	{ErrNothingToLand, ErrorTypeNothingToLand},
	{ErrLandRunning, ErrorTypeLandRunning},
	{ErrAlreadyLanded, ErrorTypeAlreadyLanded},
	{ErrNoAttemptsLeft, ErrorTypeNoAttemptsLeft},
	{ErrPlanChanged, ErrorTypePlanChanged},
	{ErrAreaInOtherRun, ErrorTypeAreaInOtherRun},
	{ErrAreaInUse, ErrorTypeAreaInUse},
}

// logRefusal writes the WARN record for a refusal and returns the refusal.
// If the record can't be written, it returns both errors joined; the
// refusal still stands. An error that isn't a refusal is returned as it is.
func logRefusal(repo, run, task, agent, harness string, refusal error) error {
	var typ ErrorType
	for _, r := range refusalTypes {
		if errors.Is(refusal, r.err) {
			typ = r.typ
			break
		}
	}
	if typ == "" {
		return refusal
	}
	attrs := map[string]string{"error.type": string(typ), "gen_ai.agent.id": agent}
	if harness != "" {
		attrs["gen_ai.agent.name"] = harness
	}
	err := AppendLog(repo, run, LogRecord{
		SeverityNumber: SeverityWarn, SeverityText: "WARN",
		TraceID: TraceID(run), SpanID: TaskSpanID(task), Attributes: attrs,
		Body: refusal.Error(),
	})
	if err != nil {
		return errors.Join(refusal, fmt.Errorf("recording the refusal: %w", err))
	}
	return refusal
}

// Start claims the task for who.Agent in the named run and makes its worktree,
// returning the worktree's path (docs/SPEC.md, Commands: start). Claims,
// branches and worktrees are keyed by the run, not the plan, so editing the
// plan mid-run keeps them. repo is any folder inside
// the main working tree. Every refusal comes before anything is created, and
// a worktree that can't be made takes its claim with it. The same session
// (whatever its worker) starting the same task again gets the same worktree back.
func Start(repo, run string, p *graph.Plan, id string, who Who) (worktree string, err error) {
	if err := checkRun(run); err != nil {
		return "", err
	}
	if err := who.check(); err != nil {
		return "", err
	}
	if repo, err = mainFolder(repo); err != nil {
		return "", err
	}
	if err := noteBuild(repo, run, p.ID); err != nil {
		return "", err
	}
	var task *graph.Planned
	for i := range p.Tasks {
		if p.Tasks[i].ID == id {
			task = &p.Tasks[i]
		}
	}
	if task == nil {
		return "", fmt.Errorf("%w: %q", ErrUnknownTask, id)
	}
	head, err := Git(repo, "rev-parse", "--verify", "-q", "HEAD")
	if err != nil {
		var ge *GitError
		if errors.As(err, &ge) {
			return "", fmt.Errorf("%w: %w", ErrNoCommits, err)
		}
		return "", err
	}

	e, parent, commit, err := reserveStart(repo, run, p, task, who)
	if err != nil {
		return "", logRefusal(repo, run, id, who.Agent, who.Harness, err)
	}
	if commit == "" {
		return e.Worktree, nil
	}
	runRef := "refs/heads/mellifera-work/" + run + "/run"

	// Create the run branch from HEAD only if it's missing. If another start
	// made it first, update-ref fails and that branch is the one we use.
	if _, err := Git(repo, "update-ref", runRef, head, ""); err != nil {
		if _, verr := Git(repo, "rev-parse", "--verify", "-q", runRef); verr != nil {
			return "", dropClaim(repo, run, id, commit, parent, err)
		}
	}

	if err := ignoreWorktrees(repo); err != nil {
		return "", dropClaim(repo, run, id, commit, parent, err)
	}

	_, hadBranch := Git(repo, "rev-parse", "--verify", "-q", "refs/heads/"+e.Branch)
	if _, err := Git(repo, "worktree", "add", "-b", e.Branch, e.Worktree, runRef); err != nil {
		if hadBranch != nil {
			// Git may have made the branch before failing.
			_, _ = Git(repo, "branch", "-D", e.Branch)
		}
		return "", dropClaim(repo, run, id, commit, parent, err)
	}
	return e.Worktree, nil
}

// beforeStartClaim lets tests pause a start after it checks the claims and
// before it publishes its own.
var beforeStartClaim func(Event)

// reserveStart retries the checks if another start moved the admission ref or
// Git could not acquire the ref locks. A successful nonempty commit owns only
// its task's claim. Worktree setup happens after the transaction has ended.
func reserveStart(repo, run string, p *graph.Plan, task *graph.Planned, who Who) (Event, string, string, error) {
	ref := claimRef(run, task.ID)
	var revision string
	for try := 0; ; try++ {
		admission, err := readStartAdmission(repo)
		if err != nil {
			return Event{}, "", "", err
		}
		e, parent, err := nextStartEvent(repo, run, p, task, who)
		if errors.Is(err, ErrAlreadyHeld) {
			return e, "", "", nil
		}
		if err != nil {
			return Event{}, "", "", err
		}
		commit, err := writeEvent(repo, e, parent)
		if err != nil {
			return Event{}, "", "", err
		}
		if revision == "" {
			revision, err = writeAdmissionRevision(repo, ref)
			if err != nil {
				return Event{}, "", "", err
			}
		}
		if beforeStartClaim != nil {
			beforeStartClaim(e)
		}
		err = admission.publish(repo, revision, ref, commit, parent)
		if err == nil {
			return e, parent, commit, nil
		}
		// Bound retries under sustained contention so a caller can retry
		// the operation without waiting forever for a quiet snapshot.
		if !errors.Is(err, errAdmissionMoved) || try == 15 {
			return Event{}, "", "", err
		}
	}
}

func nextStartEvent(repo, run string, p *graph.Plan, task *graph.Planned, who Who) (Event, string, error) {
	h, parent, err := claimHistory(repo, run, task.ID)
	if err != nil {
		return Event{}, "", err
	}
	var last Event
	if len(h) != 0 {
		last = h[len(h)-1]
	}
	// A holder gets the same worktree before checking readiness or area again.
	if last.Agent == who.Agent && last.State == StateClaimed {
		return last, "", ErrAlreadyHeld
	}

	attempt := 1
	retrying := last.State == StateFailed || last.State == StateReleased
	if retrying {
		used := usedAttempts(h)
		if used >= maxAttempts {
			return Event{}, "", fmt.Errorf("%w: %q has used %d of %d", ErrNoAttemptsLeft, task.ID, used, maxAttempts)
		}
		attempt = used + 1
	}

	for _, dep := range task.DependsOn {
		h, err := History(repo, run, dep)
		if err != nil {
			return Event{}, "", err
		}
		if len(h) == 0 || h[len(h)-1].State != StateLanded {
			return Event{}, "", &NotReadyError{Task: task.ID, Dependency: dep}
		}
	}
	if err := overlapHolding(repo, run, p, task); err != nil {
		return Event{}, "", err
	}
	if files, err := dirtyInArea(repo, task.Area); err != nil {
		return Event{}, "", err
	} else if len(files) != 0 {
		return Event{}, "", &DirtyAreaError{Task: task.ID, Files: files}
	}
	if len(h) != 0 && !retrying {
		return Event{}, "", &ClaimedError{Task: task.ID, Agent: last.Agent, State: last.State}
	}

	// Each claim after the first gets a new worktree and branch, even when
	// the previous claim ended without using up the attempt.
	key := hexID(task.ID)
	if retrying {
		key = fmt.Sprintf("%s-%d", key, claims(h)+1)
	}
	return Event{
		Task: task.ID, Fingerprint: task.Fingerprint, Agent: who.Agent,
		Harness: who.Harness, Worker: who.Worker, Provider: who.Provider, Model: who.Model,
		Worktree: filepath.Join(repo, worktreeDir, run, key), Branch: "mellifera-work/" + run + "/" + key,
		Attempt: attempt, State: StateClaimed, PreviousBranch: last.Branch, Area: strings.Join(task.Area, "\n"),
	}, parent, nil
}

// sharedPath finds the first path of a or b that overlaps the other area.
func sharedPath(a, b []string) (string, bool) {
	for _, p := range a {
		if graph.InArea(p, b) {
			return p, true
		}
	}
	for _, p := range b {
		if graph.InArea(p, a) {
			return p, true
		}
	}
	return "", false
}

// overlapHolding checks this plan in task order, then the remaining claims
// in ref order. An approval can remove a task from the plan without ending
// its existing claim. The caller has already read the admission revision.
func overlapHolding(repo, run string, p *graph.Plan, task *graph.Planned) error {
	const prefix = "refs/mellifera/"
	refs, err := listGitRefs(repo, prefix)
	if err != nil {
		return err
	}
	oids := make(map[string]string, len(refs))
	for _, ref := range refs {
		oids[ref.name] = ref.oid
	}
	known := make(map[string]*graph.Planned, len(p.Tasks))
	var checks []gitRef
	for i := range p.Tasks {
		other := &p.Tasks[i]
		ref := claimRef(run, other.ID)
		known[ref] = other
		if oid := oids[ref]; oid != "" && other.ID != task.ID {
			checks = append(checks, gitRef{name: ref, oid: oid})
		}
	}
	for _, ref := range refs {
		_, name, ok := strings.Cut(strings.TrimPrefix(ref.name, prefix), "/")
		if !ok || strings.Contains(name, "/") || name == "_log" || name == "_plan" || known[ref.name] != nil {
			continue
		}
		checks = append(checks, ref)
	}
	tips := batchClaimTips(repo, checks)
	for _, ref := range checks {
		otherRun, _, _ := strings.Cut(strings.TrimPrefix(ref.name, prefix), "/")
		planned := known[ref.name]
		batched, ok := tips[ref.oid]
		var last *Event
		var err error
		if ok {
			last = &batched.event
		} else {
			last, err = claimTipAt(repo, ref.name, ref.oid)
		}
		var ue *UnreadableClaimError
		if errors.As(err, &ue) && otherRun != run {
			return &AreaInOtherRunError{Task: task.ID, Run: otherRun, Other: ue.Task, Unreadable: true}
		}
		if err != nil {
			return err
		}
		if planned != nil && (!ok || batched.hasParents) {
			// The same-plan path has always checked the whole chain.
			history, err := claimEventsAt(repo, ref.name, ref.oid)
			if err != nil {
				return err
			}
			if len(history) == 0 {
				continue
			}
			last = &history[len(history)-1]
		}
		if last == nil || last.State != StateClaimed {
			continue
		}
		area := splitArea(last.Area)
		if planned != nil {
			if len(area) == 0 {
				area = planned.Area
			}
			if shared, overlaps := sharedPath(task.Area, area); overlaps {
				return &AreaInUseError{Task: task.ID, Other: planned.ID, Shared: shared}
			}
			continue
		}
		shared, overlaps := sharedPath(task.Area, area)
		if len(area) != 0 && !overlaps {
			continue
		}
		if otherRun == run {
			return &AreaInUseError{Task: task.ID, Other: last.Task, Shared: shared}
		}
		return &AreaInOtherRunError{Task: task.ID, Run: otherRun, Other: last.Task, Area: area}
	}
	return nil
}

// splitArea turns an Event's Area back into paths.
func splitArea(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// claims counts the claimed events in a task's history.
func claims(h []Event) int {
	n := 0
	for _, e := range h {
		if e.State == StateClaimed {
			n++
		}
	}
	return n
}

// dropClaim undoes only the claim published by this start. If the task was
// released or reclaimed during worktree setup, Git leaves its newer ref alone.
func dropClaim(repo, run, task, commit, parent string, cause error) error {
	ref := claimRef(run, task)
	var err error
	if parent != "" {
		_, err = Git(repo, "update-ref", ref, parent, commit)
	} else {
		_, err = Git(repo, "update-ref", "-d", ref, commit)
	}
	if err != nil {
		return errors.Join(cause, fmt.Errorf("removing the claim: %w", err))
	}
	return cause
}

// dirtyInArea lists the files with uncommitted or untracked changes in the
// main working tree that are inside area.
func dirtyInArea(repo string, area []string) ([]string, error) {
	out, err := Git(repo, "status", "--porcelain", "-z", "-uall")
	if err != nil {
		return nil, err
	}
	var files []string
	fields := strings.Split(out, "\x00")
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if len(f) < 4 {
			continue
		}
		paths := []string{f[3:]}
		// A rename or copy is followed by the path it came from.
		if strings.ContainsAny(f[:2], "RC") && i+1 < len(fields) {
			i++
			paths = append(paths, fields[i])
		}
		for _, path := range paths {
			if graph.InArea(path, area) {
				files = append(files, path)
			}
		}
	}
	return files, nil
}

// mainFolder finds the repo's main working folder from dir, which may be
// anywhere inside it or inside one of its worktrees. Agents usually run from
// their own worktree, but the dirty-area check and HEAD must be the main
// folder's.
func mainFolder(dir string) (string, error) {
	gitDir, err := Git(dir, "rev-parse", "--path-format=absolute", "--git-dir")
	if err != nil {
		return "", err
	}
	common, err := Git(dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	if gitDir == common {
		// dir is in the main folder itself, wherever its git folder is.
		top, err := Git(dir, "rev-parse", "--show-toplevel")
		if err != nil {
			return "", fmt.Errorf("%w: %s has no main working folder (a bare repo?)", ErrNotRepo, dir)
		}
		return top, nil
	}
	// dir is in a linked worktree. Git lists the main one first, except that
	// with a separate git folder it lists the git folder there instead.
	out, err := Git(dir, "worktree", "list", "--porcelain")
	if err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(out, "\n\n")
	main, bare := "", false
	for _, line := range strings.Split(first, "\n") {
		if p, ok := strings.CutPrefix(line, "worktree "); ok {
			main = p
		}
		bare = bare || line == "bare"
	}
	if main != "" && !bare && main != common {
		return main, nil
	}
	// Mellifera's own worktrees live in <main folder>/.mellifera/.
	top, err := Git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	for d := top; d != filepath.Dir(d); d = filepath.Dir(d) {
		if filepath.Base(d) == worktreeDir {
			return filepath.Dir(d), nil
		}
	}
	return "", fmt.Errorf("%w: can't find the main working folder from %s", ErrNotRepo, dir)
}

// worktreeDir is the folder, at the repo's root, that holds the worktrees.
const worktreeDir = ".mellifera"

// ignoreWorktrees makes git ignore worktreeDir with a .gitignore inside it
// that ignores everything, itself included, so the main folder stays clean
// and nothing in the repo's own files changes.
func ignoreWorktrees(repo string) error {
	dir := filepath.Join(repo, worktreeDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	ignore := filepath.Join(dir, ".gitignore")
	if _, err := os.Stat(ignore); err == nil {
		return nil
	}
	return os.WriteFile(ignore, []byte("# Mellifera's worktrees: not part of the repo.\n*\n"), 0o644)
}

// CheckHarness says whether h can name a harness: one word of letters,
// digits, '.', '_' and '-'. A bad name is ErrBadEvent.
func CheckHarness(h string) error {
	if !refSafe(h) {
		return fmt.Errorf("%w: harness %q (use letters, digits, '.', '_' and '-')", ErrBadEvent, h)
	}
	return nil
}
