# Mellifera Dogfooding Log (CommerceLab AI Layer)

**Date:** 2026-12-20  
**Binary:** `mellifera 0.1.0+a36649bea7ff`  
**Harness:** Antigravity (`gemini-hydrogen-medium`)  
**Runs:** `commercelab-ai-layer-pii-safe-hybrid-sea-1` → `sea-2` → `sea-3`

---

## Findings & Friction Points

### 1. Gitignored Dependencies (`frontend/node_modules`) Missing in `mellifera land` Worktrees
- **What happened:** `T1`'s `done_when` ran `npm --prefix frontend run typecheck`. Inside `mellifera land`, Mellifera creates a clean temporary merge worktree. Because `frontend/node_modules` is gitignored, `npm run typecheck` failed with `exit 127: sh: openapi-typescript: command not found`.
- **Workaround:** Wrapped `npm` commands in `done_when` with `([ -d frontend/node_modules ] || npm --prefix frontend ci --cache /tmp/npm-cache --silent) && ...`.
- **Suggested Mellifera fix:** Document this in `SKILL.md` (for `done_when` commands in clean worktrees), or allow an optional `setup` / `bootstrap` hook per repo/milestone that `land` runs once in its merge worktree before `done_when`.

### 2. Retry Worktree (`5431-2`) Starts From Run Branch, Not Prior Attempt's Commit
- **What happened:** After `T1` failed `land` on `done_when` (and `plan.json` was updated + re-approved), `mellifera start T1` created `5431-2` from the base `run` branch instead of `5431`'s committed work (`44e1867`).
- **Impact:** The prior attempt's valid code has to be manually cherry-picked into `5431-2`. Furthermore, when `git cherry-pick` failed under sandbox restrictions while `mellifera land T1` was invoked, `land` ran against the empty `5431-2`, burning attempt 2 of 2 and permanently marking `T1` as `give-up` (skipping `T2`–`T6`), requiring a brand-new run (`sea-3`).
- **Suggested Mellifera fix:**
  - When a task fails `land` only on `done_when` (not `area` conflict), consider letting `retry` optionally branch from the prior attempt's `HEAD` (or print the prior attempt's commit SHA in `mellifera brief` / `start`).
  - Consider a `mellifera retry-reset` or `unskip` command for controller recovery when a `land` attempt fails due to a harness/environment error rather than code failure.

### 3. `mellifera release` Requires `--agent` and `--harness` Even When Unambiguous
- **What happened:** Running `mellifera release T1 --run <run> --reason blocked-by` without `MELLIFERA_AGENT` / `<D-i>MELLIFERA_HARNESS` exported failed twice (`release needs --agent NAME`, then `release needs --harness NAME`), even though only one agent held the claim on `T1`.
- **Suggested Mellifera fix:** If `--run` has only one active claim for `ID`, infer `--agent` and `--harness` from the claim (or print both missing flags in one error message rather than one at a time).

### 4. `mellifera clean` Keeps Unlanded Worktrees After `give-up`
- **What happened:** After `T1` hit `give-up` on `sea-2`, `mellifera clean --run ...sea-2` kept both `5431` and `5431-2` worktrees because they were still marked `unlanded work, claimed by ...`, even though the run was `done: true` with `T1` at `give-up`.
- **Suggested Mellifera fix:** When a run is finished (`done: true`) and a task is `give-up`, `clean` should either remove its worktrees (or offer `--force` / `--abandoned`) once the run ends.

### 5. Antigravity Sandbox + Git Worktrees / Localhost DB
- **What happened:** Subagents running inside `.mellifera/<run>/<worktree>` hit sandbox restrictions on `127.0.0.1:5432` (PostgreSQL), PyPI (`uv lock`), and `.git/worktrees/<id>/index.lock`.
- **Impact:** Controller has to run DB/network/git-worktree commands outside the sandbox (`BypassSandbox: true`). Not a Mellifera bug, but worth noting in `README.md` under Antigravity compatibility.

---

### 6. Parallel Wave Contract Drift & `area` Lockout (`T4` / `T5` / `T6`)
Four integration mismatches surfaced when `T6` ran the full suite after `T4` and `T5` landed:

1. **Stale `openapi.json` (`tests/api/test_openapi_export.py::test_committed_openapi_is_current`):**
   - *Where:* `T4` added `POST /admin/customers/lookup` and query params on `GET /admin/customers/lookup` in `commercelab/api/routes/admin.py`, but `openapi.json` was only in `T1`'s `area` (not `T4`'s or `T6`'s).
   - *Why:* Any task that modifies FastAPI routes/schemas after the initial contract freeze needs `openapi.json` (and `frontend/lib/api-types.ts`) in its `area` or a dedicated post-backend contract-sync step.
2. **Stream protocol version skew (`commercelab/assistant/stream.py` vs. `ai@7.1.15`):**
   - *Where:* `T4` implemented `x-vercel-ai-data-stream: v1` (`0:`/`9:`/`a:` frames) as specified in the brief, while `T5` had to upgrade from `ai@4` to `ai@7.1.15` (to resolve `zod@4.6.7` peer dep), whose `DefaultChatTransport` expects `x-vercel-ai-ui-message-stream: v1` SSE (`data: {...}\n\n`).
   - *Why:* Parallel `T5` upgraded a major dependency version (`ai@4` → `ai@7`) without a mechanism in Mellifera to notify in-flight `T4` or re-verify cross-task protocol assumptions before `T6`.
3. **Pseudonym format mismatch (`frontend/lib/pseudonym-hydration.ts` vs. `commercelab/assistant/scope.py`):**
   - *Where:* `T5` matched `[[customer:N]]`, `[CUST-N]`, `Customer #N`, etc., whereas `T2`/`T4` emitted `C-0042`.
   - *Why:* The exact token format (`C-\d+`) wasn't pinned in a shared contract test before `T5` and `T4` ran in separate waves.
4. **Unregistered pytest marker (`pyproject.toml` vs. `tests/evals/test_deepeval_suite.py`):**
   - *Where:* `T6` introduced `@pytest.mark.eval`, but `pyproject.toml` was only in `T1`'s `area` (not `T6`'s).
   - *Suggested Mellifera fix:* Consider a plan-level lint warning when a downstream task's `done_when` runs a marker (`-m 'not eval'`) or export check (`test_openapi_export.py`) whose config/generated file isn't in that task's (or an upstream task's) `area`.
5. **`T3` modified `scripts/reset_db.py` without updating `tests/scripts/test_reset_db.py`:**
   - *Where:* `T3` added `rebuild_all_chunks(conn)` to `scripts/reset_db.py`, which broke `FakeConn` in `tests/scripts/test_reset_db.py` (3 failures: `AttributeError: 'FakeConn' object has no attribute 'cursor'`).
   - *Why:* `T3`'s `area` and `done_when` only ran `tests/assistant/test_ingest_ocr.py` and `tests/assistant/test_retrieval.py`, not `tests/scripts/test_reset_db.py`.
6. **Playwright `context.request.post` vs. `isTrustedMutationOrigin` (`assistant.spec.ts`):**
   - *Where:* `POST /api/admin/customers/lookup` enforces `isTrustedMutationOrigin`, so `context.request.post` without an `Origin` header returns `403`; using `GET /api/admin/customers/lookup?ids=1` (or `page.evaluate(fetch)`) avoids false CSRF blocks.
7. **Widening `area` on an already-claimed task requires manual `release` + `start` + `cherry-pick`:**
   - *Where:* After updating `T6`'s `area` in `plan.json` and running `mellifera approve`, `mellifera land T6` rejected the claim with `task changed since it was claimed (fingerprint mismatch)` and `mellifera next` prescribed `release` + `start`.
   - *Why:* `mellifera start` creates a brand-new worktree (`5436-2`) from the base `run` branch, so the controller must manually commit and cherry-pick the prior worktree's changes into `5436-2`.
   - *Suggested Mellifera fix:* Have `mellifera land` (or a `mellifera rebind` / `start --from-prior` flag) carry over the claimed worktree when only `area` widened, instead of discarding the worktree via `release` + `start`.

