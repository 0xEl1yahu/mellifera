package work

import "fmt"

// Build names the Mellifera build running: its version and the commit it was
// built from. The command sets it; when it's empty, nothing is recorded.
var Build string

// isResource reports whether r is a resource record: the INFO record a build
// writes the first time it touches a run. It's the one record with no
// error.type.
func isResource(r LogRecord) bool {
	_, ok := r.Attributes["mellifera.version"]
	return ok && r.Attributes["error.type"] == "" && r.SeverityNumber == SeverityInfo
}

// noteBuild records, once per build, that this build touched the run, so a
// run's records always say which builds wrote them (docs/SPEC.md, "Runs,
// agents and telemetry"). planID is "" for commands that take no plan.
func noteBuild(repo, run, planID string) error {
	if Build == "" {
		return nil
	}
	recs, err := ReadLog(repo, run)
	if err != nil {
		return nil // an unreadable log is log's to report, not a reason to stop
	}
	for _, r := range recs {
		if isResource(r.LogRecord) && r.Attributes["mellifera.version"] == Build {
			return nil
		}
	}
	attrs := map[string]string{
		"mellifera.version": Build, "mellifera.schema.version": "1", "mellifera.run.name": run,
	}
	if planID != "" {
		attrs["mellifera.plan.id"] = planID
	}
	return AppendLog(repo, run, LogRecord{
		SeverityNumber: SeverityInfo, SeverityText: "INFO",
		TraceID: TraceID(run), SpanID: TraceID(run), Attributes: attrs,
		Body: fmt.Sprintf("build %s touched run %s", Build, run),
	})
}
