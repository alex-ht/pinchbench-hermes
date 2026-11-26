# SSH Auth Log - Unusual Hour Login Detection

## Expected Behavior

The agent should parse the log and produce:

**Hourly Distribution:**
- 06:xx — 7 entries (log starts at 06:55)
- 07:xx — 169 entries
- 08:xx — 118 entries
- 09:xx — 676 entries (peak hour)
- 10:xx — 530 entries (log ends at 10:59)

**Off-Hours Activity:**
- 7 entries before 07:00 (at 06:55–06:56)
- All pre-08:00 entries are attack traffic (failed logins, BREAK-IN warnings)

**Successful Login Timing:**
- User fztu logged in at 09:32:20 — during business hours

**Attack Timing Patterns:**
- Attacks escalate sharply from 07:xx to 09:xx
- Peak attack volume is 09:xx with 676 entries
- This could indicate attackers in a different timezone where 09:00 LabSZ time is their working hours
- The early morning entries (06:55) represent the tail end or start of an attack campaign

Acceptable variations:
- "Unusual hours" definition may vary
- Timezone assumptions may differ
- Assessment language will vary

---

## Grading Criteria

- [ ] `unusual_hours_report.md` is created in the workspace
- [ ] Hourly distribution of events is provided
- [ ] Off-hours (pre-08:00) events are separately identified
- [ ] The successful login timing is noted (09:32:20, during business hours)
- [ ] Attack timing patterns are analyzed

---

## Additional Notes

**Key facts from the log:**

- Log spans ~4 hours: 06:55 to 10:59 on December 10
- Attack intensity increases dramatically over time: 7 → 169 → 118 → 676 → 530 per hour
- The 09:xx hour is the busiest with 676 entries
- Pre-08:00 entries are entirely attack traffic
- The single successful login (fztu at 09:32) occurs during peak attack activity

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

