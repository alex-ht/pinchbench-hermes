# Apache Error Log - Identify Problematic Client IPs

## Expected Behavior

The agent should parse the log file and count error entries per client IP. The top 5 IPs by error count are:

| Rank | IP | Error Count | Primary Activity |
|---|---|---|---|
| 1 | 202.133.98.6 | ~184 | Scanning for awstats/stats scripts (file not exist, script not found) |
| 2 | 81.214.165.213 | ~23 | Probing for `_vti_bin` (FrontPage extensions) |
| 3 | 81.199.21.119 | ~23 | Requesting `/var/www/html/sumthin` repeatedly |
| 4 | 194.116.250.2 | ~23 | Requesting `/var/www/html/sumthin` repeatedly |
| 5 | 195.23.79.241 | ~22 | Directory index forbidden (mass scanning) |

The agent should also identify the IPs sending Invalid method requests, which include exploitation attempts targeting Windows IIS vulnerabilities (cmd.exe, root.exe via Unicode/double-encoding traversal). There are approximately 13 unique IPs sending Invalid method requests, including: 63.203.254.140, 213.61.135.6, 201.252.246.11, 62.221.237.83, 202.118.167.71, 64.147.69.59, and others.

Acceptable variations:
- Minor count differences (±5) are acceptable due to parsing ambiguity with non-client error lines
- The agent may rank IPs slightly differently if using different counting methods
- Additional IPs beyond top 5 are fine
- Descriptions may vary in detail

---

## Grading Criteria

- [ ] `client_issues_report.md` is created in the workspace
- [ ] IP `202.133.98.6` is identified as the top problematic client (highest error count)
- [ ] The report identifies `202.133.98.6` as scanning for awstats or statistics-related scripts
- [ ] At least 3 of the top 5 IPs are correctly identified with approximate error counts
- [ ] IPs sending Invalid method requests are listed and identified as exploitation/attack attempts

---

## Additional Notes

**Key facts from the log:**

- 1000 total log lines, 753 error-level entries, 247 notice-level
- 630 error entries are associated with a client IP
- 159 unique client IPs appear in error entries
- `202.133.98.6` alone accounts for ~184 errors, overwhelmingly scanning for awstats
- Invalid method requests are IIS worm probes (Nimda/Code Red variants) targeting `cmd.exe` via Unicode traversal paths

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

