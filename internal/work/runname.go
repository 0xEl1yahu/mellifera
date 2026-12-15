package work

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0xEl1yahu/mellifera/internal/graph"
)

// maxSlug is the longest slug a run name is made from.
const maxSlug = 40

// NewRun names a run for plan p and the session of harness that drives it
// (docs/SPEC.md, run new). The run is the plan line's slug plus the lowest
// number from 1 not yet used by a run in the repo; the session is
// <harness>-<run>. It reads the repo and writes nothing, and uses no clock
// or randomness, so the same repo state gives the same names.
func NewRun(repo string, p *graph.Plan, harness string) (run, session string, err error) {
	if err := CheckHarness(harness); err != nil {
		return "", "", err
	}
	if repo, err = mainFolder(repo); err != nil {
		return "", "", err
	}
	used, err := usedRuns(repo)
	if err != nil {
		return "", "", err
	}
	slug := runSlug(p.Graph.Plan)
	n := 1
	for used[slug+"-"+strconv.Itoa(n)] {
		n++
	}
	run = slug + "-" + strconv.Itoa(n)
	if err := checkRun(run); err != nil {
		return "", "", err
	}
	return run, harness + "-" + run, nil
}

// runSlug turns a plan line into a ref-safe slug: lower case, every run of
// characters other than ASCII letters and digits one '-', none at either
// end, at most maxSlug characters. A line with nothing to keep gives "run".
func runSlug(line string) string {
	var b strings.Builder
	dash := false
	for _, c := range strings.ToLower(line) {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(c)
		} else {
			dash = true
		}
	}
	slug := b.String()
	if len(slug) > maxSlug {
		slug = strings.TrimRight(slug[:maxSlug], "-")
	}
	if slug == "" {
		return "run"
	}
	return slug
}

// usedRuns is the set of runs the repo already has: one is used once it has
// a folder in .mellifera (its draft or worktrees) or any reference under
// refs/mellifera.
func usedRuns(repo string) (map[string]bool, error) {
	used := map[string]bool{}
	out, err := Git(repo, "for-each-ref", "--format=%(refname)", "refs/mellifera/")
	if err != nil {
		return nil, err
	}
	for _, ref := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(ref, "refs/mellifera/"); ok {
			run, _, _ := strings.Cut(rest, "/")
			used[run] = true
		}
	}
	entries, err := os.ReadDir(filepath.Join(repo, worktreeDir))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("reading %s: %w", worktreeDir, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			used[e.Name()] = true
		}
	}
	return used, nil
}
