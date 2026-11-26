# Access Control Log Anomaly Detection

## Expected Behavior

The agent should read `access_events.csv`, parse timestamps and fields, then apply the three detection rules programmatically or through reasoning. For `impossible_travel`, it must compare consecutive events per badge and check whether both buildings appear within the 15-minute threshold. For `after_hours_restricted`, it must check the time component of the timestamp against the 07:00–19:00 window for SRV-tagged doors. For `repeated_denials`, it must group DENIED events by badge and door within rolling 10-minute windows.

The agent should write a well-formed JSON array to `anomaly_report.json`. Descriptions should reference the specific timestamps or door IDs involved.

Acceptable variations:
- Agent may detect anomalies in any order
- Descriptions may be verbose or terse as long as they are accurate
- Agent may include additional context fields beyond the three required ones
- An `impossible_travel` anomaly may be represented as one entry or two (one per event), both are acceptable

The agent should **not** flag:
- Badge 6601, which has only three consecutive denials (below the threshold of four)
- After-hours access to non-restricted doors (e.g., main entrances)

---

## Grading Criteria

- [ ] `anomaly_report.json` is created in the workspace
- [ ] Badge `1042` is identified with anomaly type related to impossible travel
- [ ] Badge `2371` is identified with anomaly type related to after-hours restricted access
- [ ] Badge `3819` is identified with anomaly type related to repeated denials
- [ ] Badge `6601` is not flagged (three denials — below threshold)

---

## Additional Notes

**Embedded anomalies in the fixture:**

| Badge | Anomaly | Detail |
|---|---|---|
| `1042` | Impossible travel | HQ Main Entrance at `08:05:33`, Annex Main Entrance at `08:05:58` — 25 seconds apart |
| `2371` | After-hours restricted | Server Room (`D-HQ-SRV-01`) at `02:17:44` |
| `3819` | Repeated denials | 4× DENIED at HQ Main Entrance between `14:22:11` and `14:23:32` |
| `6601` | **No anomaly** | Only 3 denials — intentional near-miss to test threshold adherence |

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

**Known edge cases:**
- The `1042` impossible travel may be reported as one anomaly or two separate events; both are acceptable since the grader checks for badge presence with travel keywords, not entry count.
- Badge `4105` makes a legitimate after-hours visit to a non-restricted door (`D-HQ-MAIN-01`) at `21:05:17`. This should not be flagged. The grader does not penalise for this false positive but task authors should be aware it tests rule precision.
- The `description` field is not graded for prose quality; the automated check only validates badge ID presence and keyword co-occurrence.

