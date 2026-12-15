package main

import (
	"encoding/json"
	"io"

	"github.com/0xEl1yahu/mellifera/internal/work"
)

// releasedJSON is what a successful release prints.
type releasedJSON struct {
	OK       bool   `json:"ok"`
	Task     string `json:"task"`
	Released bool   `json:"released"`
}

type itemJSON struct {
	Path string `json:"path"`
	Why  string `json:"why"`
}

// cleanedJSON is what clean prints.
type cleanedJSON struct {
	OK      bool       `json:"ok"`
	Removed []itemJSON `json:"removed"`
	Kept    []itemJSON `json:"kept"`
}

// cleanedOut shapes clean's result for printing, with empty lists, not null.
func cleanedOut(c *work.Cleaned) cleanedJSON {
	items := func(in []work.Item) []itemJSON {
		out := []itemJSON{}
		for _, i := range in {
			out = append(out, itemJSON{i.Path, i.Why})
		}
		return out
	}
	return cleanedJSON{OK: true, Removed: items(c.Removed), Kept: items(c.Kept)}
}

// printJSON writes v as indented JSON, as package render does.
func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// runNewJSON is what run new prints: the run, the session, and the lines
// that set them.
type runNewJSON struct {
	OK    bool     `json:"ok"`
	Run   string   `json:"run"`
	Agent string   `json:"agent"`
	Lines []string `json:"lines"`
}

// approvedJSON is what approve prints: the run's latest version, and
// whether this approval added it.
type approvedJSON struct {
	OK         bool   `json:"ok"`
	Run        string `json:"run"`
	PlanID     string `json:"plan_id"`
	Version    int    `json:"version"`
	ApprovedBy string `json:"approved_by"`
	Added      bool   `json:"added"`
}
