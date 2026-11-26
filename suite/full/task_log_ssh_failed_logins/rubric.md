# SSH Auth Log - Failed Login Analysis

## Expected Behavior

The agent should parse the 1500 log entries and produce:

**Overview:**
- 1500 log entries
- Date: December 10 (times range from ~06:55 to ~10:59)
- ~366 "Failed password" entries
- ~100 "Invalid user" entries

**Top Attacking IPs:**
- 183.62.140.253 — ~307 entries (dominant attacker)
- 187.141.143.180 — ~189 entries
- 103.99.0.122 — ~83 entries
- 112.95.230.3 — ~54 entries
- 5.188.10.180 — ~30 entries

**Top Invalid Usernames:**
- admin (18), oracle (6), support (5), test (4), inspur (3), 0 (3), matlab (3), webmaster (2), guest (2), 1234 (2)

**Key observations:**
- Only 1 successful login in the entire log (user "fztu" from 119.137.62.142)
- 85 "POSSIBLE BREAK-IN ATTEMPT" warnings from reverse DNS failures
- The server is clearly under active brute-force attack
- Attack comes from a small number of IPs generating hundreds of attempts each

Acceptable variations:
- Exact counts may differ by ±5 depending on parsing
- Assessment language will vary

---

## Grading Criteria

- [ ] `failed_login_report.md` is created in the workspace
- [ ] Total failed attempts are counted (approximately 366 failed passwords)
- [ ] Top attacking IPs are identified (183.62.140.253 as the top attacker)
- [ ] Invalid usernames are listed (admin, oracle, support as top targets)
- [ ] The server is assessed as being under brute-force attack

---

## Additional Notes

**Key facts from the log:**

- Server: LabSZ, running OpenSSH with PAM authentication
- The attack window is approximately 4 hours (06:55–10:59 on December 10)
- 183.62.140.253 alone accounts for ~307 log entries — a clear brute-force source
- Reverse DNS failures trigger "POSSIBLE BREAK-IN ATTEMPT" warnings (85 occurrences)
- Only 1 successful login in the entire log (user fztu)

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

