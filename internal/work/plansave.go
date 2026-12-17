package work

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

var (
	// ErrNotApproved means the run has no approved plan yet.
	ErrNotApproved = errors.New("run has no approved plan")
	// ErrNoDraft means the run has no draft plan.
	ErrNoDraft = errors.New("run has no draft plan")
	// ErrNoApprover means nobody was named as the approver.
	ErrNoApprover = errors.New("approval needs the approver's name")
	// ErrPlanMoved means the plan's versions kept changing under us.
	ErrPlanMoved = errors.New("plan versions changed while approving")
)

// PlanVersion is one frozen version of a run's plan: the JSON message of
// its commit on refs/mellifera/<run>/_plan (docs/SPEC.md, "The plan's life").
type PlanVersion struct {
	PlanID     string `json:"plan_id"`
	Version    int    `json:"version"` // from 1
	ApprovedBy string `json:"approved_by"`
}

// planRef is the run's chain of frozen plans. Task refs are hex, which has
// no '_', so the two can't clash.
func planRef(run string) string { return "refs/mellifera/" + run + "/_plan" }

// draftPath is the run's draft: inside .mellifera, which git ignores.
func draftPath(repo, run string) string {
	return filepath.Join(repo, worktreeDir, run, "plan.json")
}

// WriteDraft saves raw as the run's draft, making its folder (which ignores
// itself) if needed. It is the one file Mellifera writes outside git
// references. raw isn't checked here: Approve does that.
func WriteDraft(repo, run string, raw []byte) error {
	if err := checkRun(run); err != nil {
		return err
	}
	repo, err := mainFolder(repo)
	if err != nil {
		return err
	}
	if err := ignoreWorktrees(repo); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(draftPath(repo, run)), 0o755); err != nil {
		return err
	}
	return os.WriteFile(draftPath(repo, run), raw, 0o644)
}

// ReadDraft returns the run's draft, or ErrNoDraft.
func ReadDraft(repo, run string) ([]byte, error) {
	if err := checkRun(run); err != nil {
		return nil, err
	}
	repo, err := mainFolder(repo)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(draftPath(repo, run))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %q", ErrNoDraft, run)
	}
	return raw, err
}

// Approve freezes the run's draft as a new version of its plan, approved by
// approver. The draft must pass graph.Load and Analyze, or nothing is
// frozen. A draft identical to the latest version adds nothing: added is
// false and v is that latest version.
func Approve(repo, run, approver string) (v PlanVersion, added bool, err error) {
	raw, err := ReadDraft(repo, run)
	if err != nil {
		return PlanVersion{}, false, err
	}
	return approveRaw(repo, run, raw, approver)
}

// approveRaw is Approve for a draft already read.
func approveRaw(repo, run string, raw []byte, approver string) (PlanVersion, bool, error) {
	if err := checkRun(run); err != nil {
		return PlanVersion{}, false, err
	}
	if strings.TrimSpace(approver) == "" {
		return PlanVersion{}, false, ErrNoApprover
	}
	g, err := graph.Load(bytes.NewReader(raw))
	if err != nil {
		return PlanVersion{}, false, err
	}
	plan, err := Analyze(g)
	if err != nil {
		return PlanVersion{}, false, err
	}
	blob, err := GitWith(repo, nil, string(raw), "hash-object", "-w", "--stdin")
	if err != nil {
		return PlanVersion{}, false, err
	}
	tree, err := GitWith(repo, nil, "100644 blob "+blob+"\tplan.json\n", "mktree")
	if err != nil {
		return PlanVersion{}, false, err
	}
	ref := planRef(run)
	// The ref moves only from the tip we read. If another approval got
	// there first, build again on the new tip, so each version lands once.
	for try := 0; try < 64; try++ {
		old, err := refTip(repo, ref)
		if err != nil {
			return PlanVersion{}, false, err
		}
		next := PlanVersion{PlanID: plan.ID, Version: 1, ApprovedBy: approver}
		if old != "" {
			latest, err := tipVersion(repo, ref, old)
			if err != nil {
				return PlanVersion{}, false, err
			}
			if same, err := Git(repo, "rev-parse", old+":plan.json"); err != nil {
				return PlanVersion{}, false, err
			} else if same == blob {
				return latest, false, nil
			}
			next.Version = latest.Version + 1
		}
		msg, err := json.Marshal(next)
		if err != nil {
			return PlanVersion{}, false, err
		}
		args := []string{"commit-tree", tree}
		if old != "" {
			args = append(args, "-p", old)
		}
		commit, err := GitWith(repo, identity, string(msg)+"\n", args...)
		if err != nil {
			return PlanVersion{}, false, err
		}
		if _, err := Git(repo, "update-ref", ref, commit, old); err == nil {
			return next, true, nil
		}
		time.Sleep(time.Millisecond)
	}
	return PlanVersion{}, false, fmt.Errorf("%w: run %q", ErrPlanMoved, run)
}

// tipVersion reads the version recorded in the message of commit.
func tipVersion(repo, ref, commit string) (PlanVersion, error) {
	msg, err := Git(repo, "log", "-1", "--format=%B", commit)
	if err != nil {
		return PlanVersion{}, err
	}
	var v PlanVersion
	if err := json.Unmarshal([]byte(strings.TrimSpace(msg)), &v); err != nil {
		return PlanVersion{}, fmt.Errorf("%s: bad version record %q: %w", ref, msg, err)
	}
	return v, nil
}

// PlanVersions lists the run's frozen plan versions, oldest first. A run
// with none returns an empty list.
func PlanVersions(repo, run string) ([]PlanVersion, error) {
	if err := checkRun(run); err != nil {
		return nil, err
	}
	head, err := refTip(repo, planRef(run))
	if err != nil || head == "" {
		return nil, err
	}
	out, err := Git(repo, "log", "-z", "--reverse", "--format=%B", head)
	if err != nil {
		return nil, err
	}
	var vs []PlanVersion
	for _, msg := range strings.Split(out, "\x00") {
		if msg = strings.TrimSpace(msg); msg == "" {
			continue
		}
		var v PlanVersion
		if err := json.Unmarshal([]byte(msg), &v); err != nil {
			return nil, fmt.Errorf("%s: bad version record %d %q: %w", planRef(run), len(vs)+1, msg, err)
		}
		vs = append(vs, v)
	}
	return vs, nil
}

// Frozen returns the run's latest frozen plan, computed from the stored
// file, or ErrNotApproved if the run has none.
func Frozen(repo, run string) (*graph.Plan, error) {
	g, err := frozenGraph(repo, run)
	if err != nil {
		return nil, err
	}
	return Analyze(g)
}

// FrozenIdentified is Frozen without the graph worker: the plan's ID, order
// and fingerprints, and nothing the worker derives. NextActions fills in the
// rest.
func FrozenIdentified(repo, run string) (*graph.Plan, error) {
	g, err := frozenGraph(repo, run)
	if err != nil {
		return nil, err
	}
	return graph.Identify(g)
}

func frozenGraph(repo, run string) (*graph.Graph, error) {
	if err := checkRun(run); err != nil {
		return nil, err
	}
	head, err := refTip(repo, planRef(run))
	if err != nil {
		return nil, err
	}
	if head == "" {
		return nil, fmt.Errorf("%w: %q", ErrNotApproved, run)
	}
	return frozenGraphAt(repo, head)
}

func frozenGraphAt(repo, head string) (*graph.Graph, error) {
	raw, err := Git(repo, "show", head+":plan.json")
	if err != nil {
		return nil, err
	}
	return graph.Load(strings.NewReader(raw))
}
