# Setup, measured 23 Dec 2026 (M5 Pro, 18 cores, 48 GB, macOS 26.6)
| | Lean 4.37.1 | Bend 2.0.41 | Rattle 3237c149 (Docker) |
|---|---|---|---|
| Download and install | 70 s | 2.4 s + 46 s for Lean 4.34.0 | 181 s |
| Disk | 3.3 GB | 62 MB + 2.7 GB for Lean | 12.1 GB image |
| Hello world, normal check + run | 1.2 s compile (cold) | 0.10 s | 0.8 s unproved |
| Strongest check, cold | same as normal | 22.3 s (builds kernel once) | 60-65 s |
| Strongest check, warm | | 0.10 s | 38.5 s |
