package work

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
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
	// How the attempt ended, on a release: mellifera.task.run.result and
	// error.type (Reason holds the same error.type).
	Result    Result    `json:"result,omitempty"`
	ErrorType ErrorType `json:"error_type,omitempty"`
	// On a later attempt's claim: the branch the attempt before it worked
	// on, kept so its diff stays available.
	PreviousBranch string `json:"previous_branch,omitempty"`
	// The task's area paths joined with "\n", on every claimed event, so
	// another run's start can compare against it. Claims from before this
	// field have none.
	Area string `json:"area,omitempty"`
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

// startAdmissionRef is shared by all runs because their areas can overlap.
// Its blob names the previous admission's claim ref and has a unique nonce.
const startAdmissionRef = "refs/mellifera-admission"

var errAdmissionMoved = errors.New("start admission changed")

type startAdmission struct {
	revision string
	claim    string
	tip      string
}

func readStartAdmission(repo string) (startAdmission, error) {
	revision, err := refTip(repo, startAdmissionRef)
	if err != nil || revision == "" {
		return startAdmission{}, err
	}
	body, err := Git(repo, "cat-file", "blob", revision)
	if err != nil {
		return startAdmission{}, err
	}
	ref, _, ok := strings.Cut(body, "\n")
	path, hasPrefix := strings.CutPrefix(ref, "refs/mellifera/")
	run, task, hasTask := strings.Cut(path, "/")
	_, hexErr := hex.DecodeString(task)
	if !ok || !hasPrefix || !hasTask || !refSafe(run) || task == "" || hexErr != nil {
		return startAdmission{}, fmt.Errorf("%w: invalid start admission revision %s", ErrBadEvent, revision)
	}
	tip, err := refTip(repo, ref)
	return startAdmission{revision: revision, claim: ref, tip: tip}, err
}

func writeAdmissionRevision(repo, ref string) (string, error) {
	return GitWith(repo, nil, ref+"\n"+rand.Text(), "hash-object", "-w", "--stdin")
}

func (a startAdmission) publish(repo, revision, ref, commit, parent string) error {
	change := func(ref, next, prev string) string {
		if prev == "" {
			return "create " + ref + " " + next + "\n"
		}
		return "update " + ref + " " + next + " " + prev + "\n"
	}
	input := "start\n" + change(ref, commit, parent) + change(startAdmissionRef, revision, a.revision)
	if a.claim == ref {
		a.claim = "" // the update already checks this ref
	}
	if a.claim != "" {
		// Readers can see part of a Git ref transaction. Verify the claim
		// named by the last admission as well, in case we observed its
		// admission ref before its claim ref became visible.
		input += strings.TrimSpace("verify "+a.claim+" "+a.tip) + "\n"
	}
	input += "prepare\ncommit\n"
	for try := 0; ; try++ {
		_, err := GitWith(repo, nil, input, "update-ref", "--stdin")
		if err == nil {
			return nil
		}
		var gitErr *GitError
		if !errors.As(err, &gitErr) || errors.Is(err, ErrNotRepo) || errors.Is(err, ErrUnsafeRepo) {
			return err
		}
		// A changed ref requires rechecking areas. If all refs are still
		// where we read them, this may just be a lock another writer holds
		// before publishing. Retry the transaction briefly in that case.
		for _, check := range []struct{ ref, tip string }{
			{startAdmissionRef, a.revision}, {ref, parent}, {a.claim, a.tip},
		} {
			if check.ref == "" {
				continue
			}
			tip, readErr := refTip(repo, check.ref)
			if readErr != nil {
				return errors.Join(err, readErr)
			}
			if tip != check.tip {
				return errors.Join(errAdmissionMoved, err)
			}
		}
		if try == 4 {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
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

// Reclaim starts the task's next attempt: it appends e, a claimed event, to
// the claim's chain, only if the chain still ends with prev, an ended
// attempt (failed or released). Of many agents reclaiming at once exactly
// one wins; the rest get a *ClaimedError, or ErrAlreadyHeld if the winner
// was the same agent.
func Reclaim(repo, run string, prev, e Event) error {
	if err := checkRun(run); err != nil {
		return err
	}
	if e.Task == "" || e.Agent == "" || e.State != StateClaimed {
		return fmt.Errorf("%w: claim needs a task, an agent and state %q", ErrBadEvent, StateClaimed)
	}
	if prev.State != StateFailed && prev.State != StateReleased {
		return fmt.Errorf("%w: only an ended attempt can be claimed again, not %q", ErrBadEvent, prev.State)
	}
	err := appendAfter(repo, run, prev, e)
	var moved *movedError
	if !errors.As(err, &moved) {
		return err
	}
	if last := moved.last; last != nil && last.State == StateClaimed {
		if last.Agent == e.Agent {
			return fmt.Errorf("%w: %q by %s", ErrAlreadyHeld, e.Task, e.Agent)
		}
		return &ClaimedError{Task: e.Task, Agent: last.Agent, State: last.State}
	}
	return err
}

// movedError says the claim's chain no longer ends with the event the
// caller saw; last is the event it ends with now (nil if there's no claim).
type movedError struct {
	task string
	last *Event
}

func (e *movedError) Error() string { return fmt.Sprintf("%s: %q", ErrClaimMoved, e.task) }

func (e *movedError) Is(target error) bool { return target == ErrClaimMoved }

// appendAfter appends e to the task's chain only if the chain still ends
// with prev, moving the ref from the tip it read. A lost lock race is tried
// again; a chain that moved on gives a *movedError.
func appendAfter(repo, run string, prev, e Event) error {
	ref := claimRef(run, e.Task)
	for try := 0; ; try++ {
		old, last, err := tip(repo, ref)
		if err != nil {
			return err
		}
		if last == nil || *last != prev {
			return &movedError{task: e.Task, last: last}
		}
		commit, err := writeEvent(repo, e, old)
		if err != nil {
			return err
		}
		_, err = Git(repo, "update-ref", ref, commit, old)
		if err == nil {
			return nil
		}
		if try == 4 {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// History returns the task's events, oldest first. A task with no claim has
// no history.
func History(repo, run, task string) ([]Event, error) {
	events, _, err := claimHistory(repo, run, task)
	return events, err
}

// claimHistory also returns the exact tip the events were read from, so a
// writer can check that the history it used is still current.
func claimHistory(repo, run, task string) ([]Event, string, error) {
	if err := checkRun(run); err != nil {
		return nil, "", err
	}
	ref := claimRef(run, task)
	head, _, err := tip(repo, ref)
	if err != nil || head == "" {
		return nil, "", err
	}
	events, err := claimEventsAt(repo, ref, head)
	if err != nil {
		return nil, "", err
	}
	return events, head, nil
}

// claimEventsAt checks every event from a tip already read successfully.
func claimEventsAt(repo, ref, head string) ([]Event, error) {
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
			return nil, unreadableClaim(ref, len(events)+1, err)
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
	e, err := claimTipAt(repo, ref, commit)
	if err != nil {
		return "", nil, err
	}
	return commit, e, nil
}

func claimTipAt(repo, ref, oid string) (*Event, error) {
	msg, err := Git(repo, "log", "-1", "--format=%B", oid)
	if err != nil {
		return nil, err
	}
	var e Event
	if err := json.Unmarshal([]byte(strings.TrimSpace(msg)), &e); err != nil {
		n, cerr := Git(repo, "rev-list", "--count", oid)
		index, _ := strconv.Atoi(n)
		return nil, errors.Join(unreadableClaim(ref, index, err), cerr)
	}
	return &e, nil
}

type batchedClaimTip struct {
	event      Event
	hasParents bool
}

// batchClaimTips reads only the requested tips, even if the corresponding
// chains are long. An unreadable batch falls back to individual reads in
// admission order. Malformed claim messages do the same for their own tip
// so claimTipAt can report the right record number and ref.
func batchClaimTips(repo string, refs []gitRef) map[string]batchedClaimTip {
	if len(refs) == 0 {
		return nil
	}
	wanted := make(map[string]bool, len(refs))
	ids := make([]string, 0, len(refs))
	for _, ref := range refs {
		if !wanted[ref.oid] {
			wanted[ref.oid] = true
			ids = append(ids, ref.oid)
		}
	}
	out, err := GitWith(repo, nil, strings.Join(ids, "\n")+"\n", "log", "--no-walk=unsorted", "--stdin", "-z", "--format=%H%x00%P%x00%B")
	if err != nil {
		return nil
	}
	fields := strings.Split(out, "\x00")
	if len(fields) != 3*len(ids)+1 || fields[len(fields)-1] != "" {
		return nil
	}
	tips := make(map[string]batchedClaimTip, len(ids))
	for i := range ids {
		oid, parents, msg := fields[3*i], fields[3*i+1], fields[3*i+2]
		if !wanted[oid] {
			return nil
		}
		delete(wanted, oid)
		var e Event
		if json.Unmarshal([]byte(strings.TrimSpace(msg)), &e) == nil {
			tips[oid] = batchedClaimTip{event: e, hasParents: parents != ""}
		}
	}
	return tips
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

// ErrUnreadableClaim means a record in a task's claim can't be read. The
// claim can't be acted on safely, so start, land and release refuse it; the
// error is an *UnreadableClaimError.
var ErrUnreadableClaim = errors.New("claim has an unreadable record")

// UnreadableClaimError names the task, its claim and which record (counted
// from 1, oldest first) can't be read.
type UnreadableClaimError struct {
	Task, Ref string
	Index     int
	Detail    string
}

func (e *UnreadableClaimError) Error() string {
	return fmt.Sprintf("claim on %q has an unreadable record %d (%s); see mellifera log, then release or clean the run",
		e.Task, e.Index, e.Detail)
}

func (e *UnreadableClaimError) Is(target error) bool { return target == ErrUnreadableClaim }

// unreadableClaim is the error for record index (from 1) of the claim at ref.
func unreadableClaim(ref string, index int, cause error) error {
	task := ref[strings.LastIndex(ref, "/")+1:]
	if id, err := hex.DecodeString(task); err == nil {
		task = string(id)
	}
	return &UnreadableClaimError{Task: task, Ref: ref, Index: index, Detail: cause.Error()}
}

// CheckRun says whether run can name a run, before anything else is read:
// a bad name is ErrBadRun.
func CheckRun(run string) error { return checkRun(run) }
