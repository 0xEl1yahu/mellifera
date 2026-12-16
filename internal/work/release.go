package work

import (
	"errors"
	"fmt"
	"os"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// releaseResults gives each reason a release may have the result it ends
// the attempt with (docs/SPEC.md, How an attempt ends).
var releaseResults = map[ErrorType]Result{
	ErrorTypeAgentFailed:  ResultError, // uses up the attempt
	ErrorTypeOutOfCredits: ResultError,
	ErrorTypeBlockedBy:    ResultSkip,
	ErrorTypeReleased:     ResultCancellation, // released by hand
}

// Release gives up the task's claim in the named run, ending its attempt
// with reason (docs/SPEC.md, Commands: release). Only the holder may
// release, unless force; a claim forced away from another agent also writes
// an INFO forced log record naming both. The worktree is removed, but the
// task's branch stays, so the attempt's work can still be seen. start may
// then claim the task again: as the next attempt after agent-failed, as the
// same attempt after any other reason.
func Release(repo, run string, p *graph.Plan, id string, who Who, reason ErrorType, errText string, force bool) error {
	if err := checkRun(run); err != nil {
		return err
	}
	if who.Agent == "" {
		return fmt.Errorf("%w: release needs an agent", ErrBadEvent)
	}
	result, ok := releaseResults[reason]
	if !ok || !ValidResult(result, reason) {
		return fmt.Errorf("%w: a release's reason is %s, %s, %s or %s, not %q", ErrBadEvent,
			ErrorTypeAgentFailed, ErrorTypeOutOfCredits, ErrorTypeBlockedBy, ErrorTypeReleased, reason)
	}
	repo, err := mainFolder(repo)
	if err != nil {
		return err
	}
	if err := noteBuild(repo, run, p.ID); err != nil {
		return err
	}
	known := false
	for _, t := range p.Tasks {
		known = known || t.ID == id
	}
	if !known {
		return fmt.Errorf("%w: %q", ErrUnknownTask, id)
	}

	// Its refusals are WARN records, as start's and land's are.
	refuse := func(err error) error { return logRefusal(repo, run, id, who.Agent, who.Harness, err) }
	// A claim mustn't end under a land: hold the landing lock while releasing.
	unlock, err := takeLandingLock(repo, run, id)
	if err != nil {
		return refuse(err)
	}
	defer unlock()

	h, err := History(repo, run, id)
	if errors.Is(err, ErrUnreadableClaim) && force {
		return refuse(endUnreadable(repo, run, id, who, reason, result, errText))
	}
	if err != nil {
		return err
	}
	if n := len(h); n > 0 && h[n-1].State == StateLanded {
		return refuse(fmt.Errorf("%w: %q", ErrAlreadyLanded, id))
	}
	if len(h) == 0 || h[len(h)-1].State != StateClaimed {
		return fmt.Errorf("%w: %q", ErrNotClaimed, id)
	}
	claim := h[len(h)-1]
	if claim.Agent != who.Agent && !force {
		return refuse(fmt.Errorf("%w: %q is held by %s, not %s", ErrNotHolder, id, claim.Agent, who.Agent))
	}

	e := claim
	e.Agent, e.State = who.Agent, StateReleased
	// Who released, and with what: for out-of-credits, whose credits ran out.
	for _, f := range []struct {
		to   *string
		from string
	}{
		{&e.Worker, who.Worker}, {&e.Provider, who.Provider}, {&e.Model, who.Model},
	} {
		if f.from != "" {
			*f.to = f.from
		}
	}
	e.Reason, e.ErrorType, e.Result, e.Error = string(reason), reason, result, errText
	if err := appendAfter(repo, run, claim, e); err != nil {
		return err
	}

	var errs []error
	if claim.Agent != who.Agent {
		attrs := map[string]string{"error.type": string(ErrorTypeForced), "gen_ai.agent.id": who.Agent}
		if who.Harness != "" {
			attrs["gen_ai.agent.name"] = who.Harness
		}
		err := AppendLog(repo, run, LogRecord{
			SeverityNumber: SeverityInfo, SeverityText: "INFO",
			TraceID: TraceID(run), SpanID: SpanID(id, claim.Attempt), Attributes: attrs,
			Body: fmt.Sprintf("claim on %q taken from %s by %s", id, claim.Agent, who.Agent),
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("logging the forced release: %w", err))
		}
	}
	// Remove the worktree, if it's still there; the branch stays.
	if _, err := os.Stat(claim.Worktree); err == nil {
		if _, err := Git(repo, "worktree", "remove", "--force", claim.Worktree); err != nil {
			errs = append(errs, fmt.Errorf("removing the worktree: %w", err))
		}
	}
	return errors.Join(errs...)
}

// endUnreadable ends a claim that has a record that can't be read, which
// only release --force does: it can't tell who holds the claim. It appends
// the release after the chain's last record, so every record is kept, the
// unreadable one too, and writes the INFO forced record. The worktree stays
// for clean, which keeps an unreadable claim's work.
func endUnreadable(repo, run, id string, who Who, reason ErrorType, result Result, errText string) error {
	ref := claimRef(run, id)
	switch _, last, err := tip(repo, ref); {
	case errors.Is(err, ErrUnreadableClaim): // the claim's state can't be read: end it
	case err != nil:
		return err
	case last.State == StateLanded:
		return fmt.Errorf("%w: %q", ErrAlreadyLanded, id)
	case last.State != StateClaimed:
		return fmt.Errorf("%w: %q", ErrNotClaimed, id)
	}
	raws, bad, err := readRaw(repo, ref)
	if err != nil {
		return err
	}
	if bad != "" {
		return fmt.Errorf("%w: %s: %s", ErrUnreadableClaim, ref, bad) // not a chain to append to
	}
	// The release carries what the last readable event says about the
	// attempt: its number, worktree and branch.
	e := Event{Attempt: 1}
	if c := readEvents(id, ref, raws); len(c.shown) > 0 {
		e = c.shown[len(c.shown)-1].Event
	}
	e.Task, e.Agent, e.State = id, who.Agent, StateReleased
	for _, f := range []struct {
		to   *string
		from string
	}{
		{&e.Harness, who.Harness}, {&e.Worker, who.Worker}, {&e.Provider, who.Provider}, {&e.Model, who.Model},
	} {
		if f.from != "" {
			*f.to = f.from
		}
	}
	e.Reason, e.ErrorType, e.Result, e.Error = string(reason), reason, result, errText
	old, err := refTip(repo, ref)
	if err != nil {
		return err
	}
	commit, err := writeEvent(repo, e, old)
	if err != nil {
		return err
	}
	if _, err := Git(repo, "update-ref", ref, commit, old); err != nil {
		return &movedError{task: id}
	}
	attrs := map[string]string{"error.type": string(ErrorTypeForced), "gen_ai.agent.id": who.Agent}
	if who.Harness != "" {
		attrs["gen_ai.agent.name"] = who.Harness
	}
	return AppendLog(repo, run, LogRecord{
		SeverityNumber: SeverityInfo, SeverityText: "INFO",
		TraceID: TraceID(run), SpanID: SpanID(id, e.Attempt), Attributes: attrs,
		Body: fmt.Sprintf("unreadable claim on %q ended by %s; every record is kept", id, who.Agent),
	})
}

// Attempts: the first try and the one retry.

// ErrNoAttemptsLeft means the task has used both its attempts: the first
// try and the one retry.
var ErrNoAttemptsLeft = errors.New("task has no attempts left")

// maxAttempts is the first try and the spec's one retry.
const maxAttempts = 2

// usesAttempt reports whether e ends an attempt and uses it up: every land
// failure (state failed, whatever its reason), and a release because the
// agent failed or crashed. Out of credits, blocked by and released by hand
// don't.
func usesAttempt(e Event) bool {
	switch e.State {
	case StateFailed:
		return true
	case StateReleased:
		return e.ErrorType == ErrorTypeAgentFailed || e.ErrorType == ErrorTypeCrashed
	}
	return false
}

// usedAttempts counts the attempts the history has used up. It is the one
// count: start, next, log and report all come here. An event with a value
// the spec doesn't list counts as forStatus reads it, so a run can't retry
// forever.
func usedAttempts(h []Event) int {
	n := 0
	for _, e := range h {
		if usesAttempt(forStatus(e)) {
			n++
		}
	}
	return n
}
