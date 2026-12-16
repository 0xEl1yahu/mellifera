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
	refuse := func(err error) error { return logRefusal(repo, run, id, who.Agent, who.Harness, err) }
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

	// The holder starting again gets its worktree back, before any other
	// check: those were passed when it claimed.
	h, err := History(repo, run, id)
	if err != nil {
		return "", err
	}
	if n := len(h); n > 0 && h[n-1].Agent == who.Agent && h[n-1].State == StateClaimed {
		return h[n-1].Worktree, nil
	}

	// After an attempt ended (failed or released), any session may start
	// the next one, unless both are used up.
	var prev *Event
	attempt := 1
	if n := len(h); n > 0 && (h[n-1].State == StateFailed || h[n-1].State == StateReleased) {
		used := usedAttempts(h)
		if used >= maxAttempts {
			return "", refuse(fmt.Errorf("%w: %q has used %d of %d", ErrNoAttemptsLeft, id, used, maxAttempts))
		}
		prev, attempt = &h[n-1], used+1
	}

	for _, dep := range task.DependsOn {
		h, err := History(repo, run, dep)
		if err != nil {
			return "", err
		}
		if len(h) == 0 || h[len(h)-1].State != StateLanded {
			return "", refuse(&NotReadyError{Task: id, Dependency: dep})
		}
	}

	if err := sameRunHolding(repo, run, p, task); err != nil {
		var ue *AreaInUseError
		if errors.As(err, &ue) {
			return "", refuse(err)
		}
		return "", err
	}

	if err := otherRunHolding(repo, run, task); err != nil {
		var oe *AreaInOtherRunError
		if errors.As(err, &oe) {
			return "", refuse(err)
		}
		return "", err
	}

	if files, err := dirtyInArea(repo, task.Area); err != nil {
		return "", err
	} else if len(files) > 0 {
		return "", refuse(&DirtyAreaError{Task: id, Files: files})
	}

	// Worktrees live in .mellifera/ at the repo's root: inside .git, many
	// test tools skip them, so checks there would find nothing to run.
	// Each claim after the first gets a fresh worktree and branch, numbered
	// by claim, since an attempt that wasn't used up is claimed again under
	// the same number. The old branch keeps the earlier claim's work.
	key := hexID(id)
	if prev != nil {
		key = fmt.Sprintf("%s-%d", key, claims(h)+1)
	}
	worktree = filepath.Join(repo, worktreeDir, run, key)
	runRef := "refs/heads/mellifera-work/" + run + "/run"
	branch := "mellifera-work/" + run + "/" + key

	e := Event{
		Task: id, Fingerprint: task.Fingerprint, Agent: who.Agent,
		Harness: who.Harness, Worker: who.Worker, Provider: who.Provider, Model: who.Model,
		Worktree: worktree, Branch: branch, Attempt: attempt, State: StateClaimed,
		Area: strings.Join(task.Area, "\n"),
	}
	if prev == nil {
		err = Claim(repo, run, e)
	} else {
		e.PreviousBranch = prev.Branch
		err = Reclaim(repo, run, *prev, e)
	}
	if errors.Is(err, ErrAlreadyHeld) {
		// Another start by this agent got in first and is making the
		// worktree: its claim isn't ours to undo, and the path is the same.
		return worktree, nil
	}
	if err != nil {
		return "", refuse(err) // a *ClaimedError is a refusal; other errors pass through
	}

	// Create the run branch from HEAD only if it's missing. If another start
	// made it first, update-ref fails and that branch is the one we use.
	if _, err := Git(repo, "update-ref", runRef, head, ""); err != nil {
		if _, verr := Git(repo, "rev-parse", "--verify", "-q", runRef); verr != nil {
			return "", dropClaim(repo, run, id, err)
		}
	}

	if err := ignoreWorktrees(repo); err != nil {
		return "", dropClaim(repo, run, id, err)
	}

	_, hadBranch := Git(repo, "rev-parse", "--verify", "-q", "refs/heads/"+branch)
	if _, err := Git(repo, "worktree", "add", "-b", branch, worktree, runRef); err != nil {
		if hadBranch != nil {
			// Git may have made the branch before failing.
			_, _ = Git(repo, "branch", "-D", branch)
		}
		return "", dropClaim(repo, run, id, err)
	}
	return worktree, nil
}

// sameRunHolding returns an *AreaInUseError for the first other task of this
// run that is still running and whose area overlaps the task's. The area
// recorded on the claim is compared; a claim with none falls back to the
// plan's area for that task.
func sameRunHolding(repo, run string, p *graph.Plan, task *graph.Planned) error {
	for i := range p.Tasks {
		other := &p.Tasks[i]
		if other.ID == task.ID {
			continue
		}
		h, err := History(repo, run, other.ID)
		if err != nil {
			return err
		}
		if len(h) == 0 || h[len(h)-1].State != StateClaimed {
			continue
		}
		area := splitArea(h[len(h)-1].Area)
		if len(area) == 0 {
			area = other.Area
		}
		if shared, ok := sharedPath(task.Area, area); ok {
			return &AreaInUseError{Task: task.ID, Other: other.ID, Shared: shared}
		}
	}
	return nil
}

// sharedPath finds the first path of a that overlaps one of b, by the same
// rule as areasOverlap.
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

// otherRunHolding looks at the claims of the repo's other runs (never the
// run log) and returns an *AreaInOtherRunError for the first one that is
// still running and whose recorded area overlaps the task's. A claim with no
// area recorded can't be compared, so it is skipped.
func otherRunHolding(repo, run string, task *graph.Planned) error {
	out, err := Git(repo, "for-each-ref", "--format=%(refname)", "refs/mellifera/")
	if err != nil {
		return err
	}
	for _, ref := range strings.Split(out, "\n") {
		parts := strings.Split(strings.TrimPrefix(ref, "refs/mellifera/"), "/")
		if ref == "" || len(parts) != 2 || parts[0] == run || parts[1] == "_log" {
			continue
		}
		_, last, err := tip(repo, ref)
		var ue *UnreadableClaimError
		if errors.As(err, &ue) { // can't be compared, so it blocks, saying how to end it
			return &AreaInOtherRunError{Task: task.ID, Run: parts[0], Other: ue.Task, Unreadable: true}
		}
		if err != nil {
			return err
		}
		if last == nil || last.State != StateClaimed {
			continue
		}
		// A claim from before claims recorded their area can't be ruled
		// out, so it blocks too.
		if last.Area != "" && !areasOverlap(task.Area, splitArea(last.Area)) {
			continue
		}
		return &AreaInOtherRunError{Task: task.ID, Run: parts[0], Other: last.Task, Area: splitArea(last.Area)}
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

// areasOverlap reports whether a path of one area is inside a path of the
// other, either way round (graph's folder rule).
func areasOverlap(a, b []string) bool {
	for _, p := range a {
		if graph.InArea(p, b) {
			return true
		}
	}
	for _, p := range b {
		if graph.InArea(p, a) {
			return true
		}
	}
	return false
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

// dropClaim undoes the claimed event a failed start just added: it moves the
// claim back to the event before it, or deletes a claim that had none. It
// returns cause (joined with the cleanup's own error, if that failed too).
func dropClaim(repo, run, task string, cause error) error {
	ref := claimRef(run, task)
	commit, _, err := tip(repo, ref)
	if err == nil && commit != "" {
		var parent string
		if parent, err = Git(repo, "log", "-1", "--format=%P", commit); err == nil {
			if parent != "" {
				_, err = Git(repo, "update-ref", ref, parent, commit)
			} else {
				_, err = Git(repo, "update-ref", "-d", ref, commit)
			}
		}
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
