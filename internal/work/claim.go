package work

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// State is where a claim stands after an event.
type State string

const (
	StateClaimed  State = "claimed"
	StateLanded   State = "landed"
	StateFailed   State = "failed"
	StateReleased State = "released"
)

var (
	// ErrClaimed means the task is already claimed. The error is a
	// *ClaimedError naming the holder.
	ErrClaimed = errors.New("task is already claimed")
	// ErrNotHolder means the caller doesn't hold the claim.
	ErrNotHolder = errors.New("agent does not hold the claim")
	// ErrNotClaimed means the task has no claim yet.
	ErrNotClaimed = errors.New("task is not claimed")
	// ErrBadEvent means the event is missing something it needs.
	ErrBadEvent = errors.New("bad claim event")
	// ErrClaimMoved means the claim kept changing under us.
	ErrClaimMoved = errors.New("claim changed while recording")
	// ErrAlreadyHeld means the agent already holds the claim: this call
	// created nothing, so it must not undo anything either.
	ErrAlreadyHeld = errors.New("agent already holds the claim")
	// ErrBadRun means the run's name can't be one part of a git ref name.
	ErrBadRun = errors.New("bad run name")
)

// Event is one record in a claim's history (docs/SPEC.md, Claims). It is
// stored as the JSON message of a commit.
type Event struct {
	Task        string `json:"task"`
	Fingerprint string `json:"fingerprint"`
	Agent       string `json:"agent"` // the session ID, the claim's holder
	Harness     string `json:"harness"`
	Worker      string `json:"worker"`
	Provider    string `json:"provider"`
	Model       string `json:"model"`
	Worktree    string `json:"worktree"`
	Branch      string `json:"branch"`
	Attempt     int    `json:"attempt"`
	State       State  `json:"state"`
	Reason      string `json:"reason"`
	Error       string `json:"error"`
}

// ClaimedError says who holds a task's claim, and in what state.
type ClaimedError struct {
	Task  string
	Agent string
	State State
}

func (e *ClaimedError) Error() string {
	return fmt.Sprintf("task %q is already claimed by %s (%s)", e.Task, e.Agent, e.State)
}

func (e *ClaimedError) Is(target error) bool { return target == ErrClaimed }

// identity lets commit-tree work in repos with no git config.
var identity = []string{
	"GIT_AUTHOR_NAME=mellifera", "GIT_AUTHOR_EMAIL=mellifera@localhost",
	"GIT_COMMITTER_NAME=mellifera", "GIT_COMMITTER_EMAIL=mellifera@localhost",
}

// checkRun checks that run can be one part of a git ref name: letters,
// digits, '.', '_' and '-', not starting with '.' or '-', with no "..", and
// not ending in ".lock".
func checkRun(run string) error {
	if !refSafe(run) {
		return fmt.Errorf("%w: %q (use letters, digits, '.', '_' and '-')", ErrBadRun, run)
	}
	return nil
}

// refSafe reports whether name can be one part of a git ref name (see
// checkRun for the rules).
func refSafe(run string) bool {
	bad := run == "" || run[0] == '.' || run[0] == '-' ||
		strings.Contains(run, "..") || strings.HasSuffix(run, ".lock")
	for _, c := range run {
		ok := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '.' || c == '_' || c == '-'
		bad = bad || !ok
	}
	return !bad
}

// claimRef is the task's claim reference in the run. The ID is hex-encoded,
// since task IDs may hold characters git refuses in a ref name.
func claimRef(run, task string) string {
	return "refs/mellifera/" + run + "/" + hex.EncodeToString([]byte(task))
}

// Claim creates the task's claim in the run with e as its first event. Git creates the
// ref only if it doesn't exist, so of many agents claiming at once exactly
// one wins; the rest get a *ClaimedError. The holder claiming again while
// still in state claimed gets ErrAlreadyHeld, and records nothing.
func Claim(repo, run string, e Event) error {
	if err := checkRun(run); err != nil {
		return err
	}
	if e.Task == "" || e.Agent == "" || e.State != StateClaimed {
		return fmt.Errorf("%w: claim needs a task, an agent and state %q", ErrBadEvent, StateClaimed)
	}
	ref := claimRef(run, e.Task)
	commit, err := writeEvent(repo, e, "")
	if err != nil {
		return err
	}
	// A failed create is either a held claim, or a lock race with the agent
	// about to win: re-read, and try again only if there's still no claim.
	for try := 0; ; try++ {
		_, err := Git(repo, "update-ref", ref, commit, "")
		if err == nil {
			return nil
		}
		_, last, rerr := tip(repo, ref)
		if rerr != nil {
			return rerr
		}
		if last != nil {
			if last.Agent == e.Agent && last.State == StateClaimed {
				return fmt.Errorf("%w: %q by %s", ErrAlreadyHeld, e.Task, e.Agent)
			}
			return &ClaimedError{Task: e.Task, Agent: last.Agent, State: last.State}
		}
		if try == 4 {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Record appends e to the task's claim, as agent. Only the agent holding
// the claim may record. The ref moves only if nobody else moved it since it
// was read; if somebody did, Record tries once more, then gives up.
func Record(repo, run, agent string, e Event) error {
	if err := checkRun(run); err != nil {
		return err
	}
	if e.Task == "" || agent == "" || e.State == "" {
		return fmt.Errorf("%w: an event needs a task, an agent and a state", ErrBadEvent)
	}
	e.Agent = agent
	ref := claimRef(run, e.Task)
	for try := 0; try < 2; try++ {
		old, last, err := tip(repo, ref)
		if err != nil {
			return err
		}
		if last == nil {
			return fmt.Errorf("%w: %q", ErrNotClaimed, e.Task)
		}
		if last.Agent != agent {
			return fmt.Errorf("%w: %q is held by %s, not %s", ErrNotHolder, e.Task, last.Agent, agent)
		}
		commit, err := writeEvent(repo, e, old)
		if err != nil {
			return err
		}
		if _, err := Git(repo, "update-ref", ref, commit, old); err == nil {
			return nil
		}
	}
	return fmt.Errorf("%w: %q", ErrClaimMoved, e.Task)
}

// History returns the task's events, oldest first. A task with no claim has
// no history.
func History(repo, run, task string) ([]Event, error) {
	if err := checkRun(run); err != nil {
		return nil, err
	}
	head, _, err := tip(repo, claimRef(run, task))
	if err != nil || head == "" {
		return nil, err
	}
	out, err := Git(repo, "log", "-z", "--reverse", "--format=%B", head)
	if err != nil {
		return nil, err
	}
	var events []Event
	for _, msg := range strings.Split(out, "\x00") {
		if msg = strings.TrimSpace(msg); msg == "" {
			continue
		}
		var e Event
		if err := json.Unmarshal([]byte(msg), &e); err != nil {
			return nil, fmt.Errorf("claim %q: bad event %q: %w", task, msg, err)
		}
		events = append(events, e)
	}
	return events, nil
}

// tip returns the commit the ref points to and its event, or "" and nil when
// the ref doesn't exist.
func tip(repo, ref string) (string, *Event, error) {
	out, err := Git(repo, "for-each-ref", "--format=%(objectname)", ref)
	if err != nil {
		return "", nil, err
	}
	commit, _, _ := strings.Cut(out, "\n")
	if commit == "" {
		return "", nil, nil
	}
	msg, err := Git(repo, "log", "-1", "--format=%B", commit)
	if err != nil {
		return "", nil, err
	}
	var e Event
	if err := json.Unmarshal([]byte(strings.TrimSpace(msg)), &e); err != nil {
		return "", nil, fmt.Errorf("%s: bad event %q: %w", ref, msg, err)
	}
	return commit, &e, nil
}

// writeEvent stores e as a commit on the empty tree, with parent as its
// parent if given, and returns the commit.
func writeEvent(repo string, e Event, parent string) (string, error) {
	msg, err := json.Marshal(e)
	if err != nil {
		return "", err
	}
	tree, err := Git(repo, "mktree")
	if err != nil {
		return "", err
	}
	args := []string{"commit-tree", tree}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	return GitWith(repo, identity, string(msg)+"\n", args...)
}
