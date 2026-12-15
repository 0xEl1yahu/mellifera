package work

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Raw records are what Mellifera itself never writes: they go straight into
// a run's references, so the log's reader can be tested on them. The tests
// that use them are in package work_test (logread_test.go), since they also
// render; what they need from this package is exported here.

// RawCommit is one record as written: its commit message, byte for byte,
// and its committer date.
type RawCommit struct {
	Msg  string
	Time time.Time
}

// WriteRaw appends recs to ref, oldest first, creating ref if needed. It
// uses git fast-import rather than commit-tree: commit-tree refuses a
// message with a NUL byte, and a commit-tree per record is too slow for
// thousands of them.
func WriteRaw(t *testing.T, repo, ref string, recs ...RawCommit) {
	t.Helper()
	parent, err := refTip(repo, ref)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for i, r := range recs {
		if r.Time.IsZero() {
			t.Fatalf("record %d has no time", i)
		}
		fmt.Fprintf(&b, "commit %s\ncommitter T <t@example.com> %d +0000\ndata %d\n%s\n",
			ref, r.Time.Unix(), len(r.Msg), r.Msg)
		if i == 0 && parent != "" {
			fmt.Fprintf(&b, "from %s\n", parent)
		}
	}
	if _, err := GitWith(repo, nil, b.String(), "fast-import", "--quiet"); err != nil {
		t.Fatal(err)
	}
}

// PointRef points ref at a blob holding content: a reference that isn't a
// record.
func PointRef(t *testing.T, repo, ref, content string) {
	t.Helper()
	blob, err := GitWith(repo, nil, content, "hash-object", "-w", "--stdin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Git(repo, "update-ref", ref, blob); err != nil {
		t.Fatal(err)
	}
}

// TestRun and the helpers below are the package's own, for work_test.
const TestRun = testRun

var (
	NeedGit  = needGit
	NewRepo  = newRepo
	LandPlan = landPlan
)

// TaskRef is the task's chain in the run.
func TaskRef(run, task string) string { return claimRef(run, task) }

// LogRef is the run's log chain.
func LogRef(run string) string { return logRef(run) }

// ReadMessage reads msg, as git would hand it over in one commit, both as a
// record in run's log and as an event in task "a"'s chain, without git.
func ReadMessage(run string, msg []byte) *Log {
	obj := "tree 4b825dc642cb6eb9a060e54bf8d69288fbee4904\n" +
		"committer T <t@example.com> 1797325200 +0000\n\n" + string(msg) + "\n"
	batch := fmt.Sprintf("%040d commit %d\n%s", 0, len(obj), obj)
	raws := parseBatch(batch)
	l := &Log{Run: run, Totals: Totals{Refusals: map[ErrorType]int{}}}
	var an []Anomaly
	l.Records, an, l.Totals.Refusals = readRecords(run, logRef(run), raws)
	c := readEvents("a", claimRef(run, "a"), raws)
	l.Tasks = []TaskLog{{Task: "a", Attempts: attempts(c.shown)}}
	l.Anomalies = append(c.anomalies, an...)
	return l
}

// ParseBatch reads b as git cat-file --batch output.
func ParseBatch(b []byte) { parseBatch(string(b)) }
