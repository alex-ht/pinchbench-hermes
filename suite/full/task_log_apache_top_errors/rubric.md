# Apache Error Log - Rank Top Error Types

## Expected Behavior

The agent should parse all `[error]`-level lines and group them by error message pattern. The expected top error categories are:

| Rank | Error Type | Count |
|---|---|---|
| 1 | Directory index forbidden by rule | ~224 |
| 2 | File does not exist (various paths) | ~200+ |
| 3 | script not found or unable to stat | ~66+ |
| 4 | mod_jk child init failures | ~48 |
| 5 | jk2_init() Can't find child in scoreboard | ~30+ |
| 6 | env.createBean2() Factory errors | ~12 |
| 7 | config.update() errors | ~12 |
| 8 | Invalid method in request | ~17 |
| 9 | request failed: URI too long | ~3 |

The total number of `[error]` lines is 753. The agent may group subcategories differently (e.g., combining all "File does not exist" variants, or separating them by path). Both approaches are acceptable.

Acceptable variations:
- Counts may differ by ±10 depending on grouping strategy
- Categories may be named differently
- Sub-grouping of "File does not exist" entries is acceptable

---

## Grading Criteria

- [ ] `error_types_report.json` is created in the workspace
- [ ] "Directory index forbidden" is identified as the most frequent client error (~224)
- [ ] "File does not exist" errors are identified and counted
- [ ] "Invalid method in request" is identified as a distinct error type
- [ ] Server-internal errors (mod_jk, env.createBean2) are included in the analysis

---

## Additional Notes

**Key facts from the log:**

- 1000 total lines: 753 `[error]`, 247 `[notice]`
- The most common error is "Directory index forbidden by rule" (no index.html in /var/www/html/)
- "File does not exist" covers many sub-paths: sumthin, cgi, _vti_bin, awstats.pl, scripts/root.exe, MSADC, etc.
- "Invalid method" entries are IIS worm probes — the HTTP method itself is malformed ("get" lowercase with traversal paths)
- Server-internal errors (mod_jk, env.createBean2) are from JK connector misconfiguration

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

