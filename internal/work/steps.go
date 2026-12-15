package work

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Step is one thing a land did for an attempt: the merge, or one check.
// Every step is recorded, passing or not, so the records prove what ran.
type Step struct {
	Name     string        // "merge" or "check"
	Command  string        // the check's command; "" for the merge
	ExitCode int           // 0 when it passed
	Duration time.Duration // shown only; never used to decide anything
}

// isStep reports whether r records a step. Steps and resource records are
// the only records without an error.type.
func isStep(r LogRecord) bool {
	return r.Attributes["mellifera.step.name"] != "" && r.Attributes["error.type"] == ""
}

// recordSteps writes each step as an INFO record tied to the attempt's span.
func recordSteps(repo, run, id string, attempt int, agent string, steps []Step) error {
	for _, s := range steps {
		attrs := map[string]string{
			"mellifera.step.name":        s.Name,
			"mellifera.check.exit_code":  strconv.Itoa(s.ExitCode),
			"mellifera.step.duration_ms": strconv.FormatInt(s.Duration.Milliseconds(), 10),
			"gen_ai.agent.id":            agent,
		}
		body := s.Name
		if s.Command != "" {
			attrs["mellifera.check.command"] = s.Command
			body += " " + s.Command
		}
		if err := AppendLog(repo, run, LogRecord{
			SeverityNumber: SeverityInfo, SeverityText: "INFO", TraceID: TraceID(run),
			SpanID: SpanID(id, attempt), Attributes: attrs,
			Body: fmt.Sprintf("%s: exit %d", body, s.ExitCode),
		}); err != nil {
			return err
		}
	}
	return nil
}

// stepOf reads a step back from its record, and which attempt it belongs
// to. ok is false if the record isn't a readable step.
func stepOf(r LogRecord) (task string, attempt int, s Step, ok bool) {
	i := strings.LastIndex(r.SpanID, "#")
	if !isStep(r) || i < 0 {
		return "", 0, Step{}, false
	}
	n, err := strconv.Atoi(r.SpanID[i+1:])
	code, cerr := strconv.Atoi(r.Attributes["mellifera.check.exit_code"])
	ms, _ := strconv.ParseInt(r.Attributes["mellifera.step.duration_ms"], 10, 64)
	if err != nil || cerr != nil {
		return "", 0, Step{}, false
	}
	return r.SpanID[:i], n, Step{Name: r.Attributes["mellifera.step.name"], Command: r.Attributes["mellifera.check.command"],
		ExitCode: code, Duration: time.Duration(ms) * time.Millisecond}, true
}
