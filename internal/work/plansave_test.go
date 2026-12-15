package work

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// planJSON is a valid plan with the given tasks' titles as their IDs.
func planJSON(name string, ids ...string) string {
	tasks := ""
	for i, id := range ids {
		if i > 0 {
			tasks += ","
		}
		tasks += fmt.Sprintf(`{"id":%q,"title":%q,"instructions":"Do it","depends_on":[],
"milestone":"M1","effort":"S","intelligence":"low","creates":[],"area":["%s.go"],"done_when":["true"]}`, id, id, id)
	}
	return fmt.Sprintf(`{"version":1,"plan":%q,"milestones":[{"id":"M1","name":"One"}],"tasks":[%s]}`, name, tasks) + "\n"
}

func TestSavePlanDraft(t *testing.T) {
	needGit(t)
	repo := newRepo(t)
	if _, err := ReadDraft(repo, "r1"); !errors.Is(err, ErrNoDraft) {
		t.Fatalf("read before write: %v, want ErrNoDraft", err)
	}
	for _, raw := range []string{planJSON("A", "a"), planJSON("B", "b")} {
		if err := WriteDraft(repo, "r1", []byte(raw)); err != nil {
			t.Fatal(err)
		}
		got, err := ReadDraft(repo, "r1")
		if err != nil || string(got) != raw {
			t.Fatalf("ReadDraft = %q, %v; want %q", got, err, raw)
		}
	}
	// The folder ignores itself, so the repo stays clean.
	if _, err := os.Stat(filepath.Join(repo, ".mellifera", "r1", "plan.json")); err != nil {
		t.Fatal(err)
	}
	if out, _ := Git(repo, "status", "--porcelain"); out != "" {
		t.Fatalf("repo not clean: %q", out)
	}
	if err := WriteDraft(repo, "../x", []byte("{}")); !errors.Is(err, ErrBadRun) {
		t.Fatalf("bad run: %v, want ErrBadRun", err)
	}
}

func TestSavePlanApprove(t *testing.T) {
	needGit(t)
	repo := newRepo(t)
	versions := func() []PlanVersion {
		t.Helper()
		vs, err := PlanVersions(repo, "r1")
		if err != nil {
			t.Fatal(err)
		}
		return vs
	}
	write := func(raw string) {
		t.Helper()
		if err := WriteDraft(repo, "r1", []byte(raw)); err != nil {
			t.Fatal(err)
		}
	}

	write(planJSON("One", "a"))
	v1, added, err := Approve(repo, "r1", "Eli")
	if err != nil || !added || v1.Version != 1 || v1.ApprovedBy != "Eli" {
		t.Fatalf("first approve = %+v, %v, %v", v1, added, err)
	}
	if got := versions(); len(got) != 1 || got[0] != v1 {
		t.Fatalf("versions = %+v, want [%+v]", got, v1)
	}

	// Unchanged: nothing added, even by someone else.
	again, added, err := Approve(repo, "r1", "Other")
	if err != nil || added || again != v1 {
		t.Fatalf("approve again = %+v, %v, %v; want %+v, false", again, added, err, v1)
	}
	if got := versions(); len(got) != 1 {
		t.Fatalf("versions after unchanged approve = %+v", got)
	}

	// Edits after approval change nothing until approved.
	write(planJSON("Two", "a", "b"))
	p, err := Frozen(repo, "r1")
	if err != nil || p.Graph.Plan != "One" {
		t.Fatalf("frozen after edit = %v, %v; want the first version", p, err)
	}
	v2, added, err := Approve(repo, "r1", "Eli")
	if err != nil || !added || v2.Version != 2 || v2.PlanID == v1.PlanID {
		t.Fatalf("second approve = %+v, %v, %v", v2, added, err)
	}
	if got := versions(); len(got) != 2 || got[0] != v1 || got[1] != v2 {
		t.Fatalf("versions = %+v", got)
	}
	p, err = Frozen(repo, "r1")
	if err != nil || p.Graph.Plan != "Two" || p.ID != v2.PlanID {
		t.Fatalf("frozen = %+v, %v; want the edit", p, err)
	}
}

func TestSavePlanApproveRefused(t *testing.T) {
	needGit(t)
	tests := []struct {
		name     string
		draft    *string
		approver string
		want     error
	}{
		{"no draft", nil, "Eli", ErrNoDraft},
		{"not json", ptr("nope"), "Eli", graph.ErrBadJSON},
		{"invalid plan", ptr(`{"version":1,"plan":"","milestones":[],"tasks":[]}`), "Eli", nil},
		{"no approver", ptr(planJSON("A", "a")), "", ErrNoApprover},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newRepo(t)
			if tt.draft != nil {
				if err := WriteDraft(repo, "r1", []byte(*tt.draft)); err != nil {
					t.Fatal(err)
				}
			}
			_, added, err := Approve(repo, "r1", tt.approver)
			if err == nil || added {
				t.Fatalf("Approve = %v, %v; want a refusal", added, err)
			}
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if vs, _ := PlanVersions(repo, "r1"); len(vs) != 0 {
				t.Fatalf("something was frozen: %+v", vs)
			}
			if _, err := Frozen(repo, "r1"); !errors.Is(err, ErrNotApproved) {
				t.Fatalf("Frozen = %v, want ErrNotApproved", err)
			}
		})
	}
}

func ptr(s string) *string { return &s }

func TestSavePlanRace(t *testing.T) {
	needGit(t)
	repo := newRepo(t)
	const n = 8
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			raw := planJSON(fmt.Sprintf("Plan %d", i), "a")
			_, _, errs[i] = approveRaw(repo, "r1", []byte(raw), fmt.Sprintf("p%d", i))
		}()
	}
	close(start)
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	vs, err := PlanVersions(repo, "r1")
	if err != nil || len(vs) != n {
		t.Fatalf("versions = %+v, %v; want %d, none lost", vs, err, n)
	}
	for i, v := range vs {
		if v.Version != i+1 {
			t.Fatalf("version %d is numbered %d", i+1, v.Version)
		}
	}
}

func TestLatestPlanNotApproved(t *testing.T) {
	needGit(t)
	repo := newRepo(t)
	if err := WriteDraft(repo, "r1", []byte(planJSON("A", "a"))); err != nil {
		t.Fatal(err)
	}
	if _, err := Frozen(repo, "r1"); !errors.Is(err, ErrNotApproved) {
		t.Fatalf("Frozen = %v, want ErrNotApproved", err)
	}
}

func TestPlanVersionsEmpty(t *testing.T) {
	needGit(t)
	repo := newRepo(t)
	vs, err := PlanVersions(repo, "r1")
	if err != nil || len(vs) != 0 {
		t.Fatalf("PlanVersions = %+v, %v; want none", vs, err)
	}
	if _, err := PlanVersions(repo, "bad/run"); !errors.Is(err, ErrBadRun) {
		t.Fatalf("bad run: %v", err)
	}
}
