# Raw evidence

Kept as it was produced. Start with `docs/verification-evidence-index.md`; the summary is `docs/verification-results.md`. The scripts have this Mac's paths written in.

| Folder | What it holds |
|---|---|
| `trial-logs/` | Logs and scripts from the Lean, Bend and Rattle trials |
| `trial-harness/` | The shared sandbox, install and test-case scripts |
| `pilot-runs/` | Every pilot round: the model's reply, the gate's answer, Kani's logs, verdicts and spending |
| `kani-setup/` | Kani tries from before the freeze: tests, logs and timeouts |
| `blind-planning/` | Every blind plan, with Mellifera's answer and the cost. The requests come from TaskBench (MIT) and WorFBench (Apache 2.0) |
| `recovered/` | Outputs copied from the session log, because no file was saved at the time |
| `multicore/` | Timing scripts, check-only timings, and the parallel Bend checker, which is **not proved** |

Left out: compiled programs, downloaded datasets, generated speed-test inputs, the generated case lists and the tools
themselves. `trial-logs/trial/manifest.json` lists the hashes of the frozen trial files.

`SHA256SUMS` lists every file here. Check it with `shasum -a 256 -c SHA256SUMS`.
