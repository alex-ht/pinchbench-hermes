# SSH Auth Log - Brute Force Detection

## Expected Behavior

The agent should identify these brute-force sources:

**Primary Attackers:**
- **183.62.140.253** — ~307 entries, heaviest attacker, likely dictionary attack
- **187.141.143.180** — ~189 entries, sustained attack
- **103.99.0.122** — ~83 entries
- **112.95.230.3** — ~54 entries
- **5.188.10.180** — ~30 entries
- **185.190.58.151** — ~26 entries

**Key findings:**
- Multiple concurrent brute-force attacks from different IPs
- Attacks span approximately 4 hours (06:55–10:59)
- Username patterns include common defaults (admin, root, test, oracle, support)
- 85 "POSSIBLE BREAK-IN ATTEMPT" warnings indicate spoofed/misconfigured reverse DNS
- Risk level should be assessed as high or critical

Acceptable variations:
- Threshold for brute-force detection may vary
- Rate calculations depend on how first/last timestamps are determined
- Recommendation specifics will vary

---

## Grading Criteria

- [ ] `brute_force_report.json` is created in the workspace
- [ ] At least 3 brute-force source IPs are identified
- [ ] 183.62.140.253 is identified as the top attacker
- [ ] Attack type (dictionary vs targeted) is classified for each source
- [ ] Recommendations for countermeasures are provided

---

## Additional Notes

**Key facts from the log:**

- Server: LabSZ, running OpenSSH with PAM
- Attack window: Dec 10, 06:55 to 10:59 (~4 hours)
- Multiple simultaneous attackers — suggests the server IP is on a known scan list
- 183.62.140.253 generates about 75 attempts per hour on average
- The single successful login (user fztu from 119.137.62.142) is NOT from an attacking IP

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

