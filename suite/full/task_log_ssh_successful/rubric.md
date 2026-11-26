# SSH Auth Log - Successful Authentication Summary

## Expected Behavior

The agent should identify:

**Successful Logins:**
- Only 1 successful login in the entire log:
  - Time: Dec 10 09:32:20
  - User: fztu
  - Source: 119.137.62.142
  - Port: 49116
  - Method: password (ssh2)
  - Entry: "Accepted password for fztu from 119.137.62.142 port 49116 ssh2"

**Success vs Failure Ratio:**
- 1 success out of hundreds of attempts — extremely low success rate
- This reinforces that the log captures a server under brute-force attack

**Anomaly Check:**
- 119.137.62.142 (the successful login IP) should be checked against the failed attempt list
- If it appears only in the successful entry, it's likely a legitimate user
- If it also has failed attempts, it could be a compromised credential

**Session Activity:**
- Look for corresponding "session opened" / "session closed" events for user fztu

Acceptable variations:
- Analysis depth may vary
- Some agents may find additional session-related entries
- Anomaly assessment wording will vary

---

## Grading Criteria

- [ ] `successful_auth_report.md` is created in the workspace
- [ ] The single successful login is identified (user fztu, IP 119.137.62.142)
- [ ] Success/failure ratio is calculated (1 success vs hundreds of failures)
- [ ] The successful login IP is checked against failed attempt sources
- [ ] An assessment of whether the login appears legitimate is provided

---

## Additional Notes

**Key facts from the log:**

- Only 1 successful login among 1500 entries
- User "fztu" authenticated via password from 119.137.62.142:49116 at 09:32:20
- 119.137.62.142 does NOT appear as a source of any failed attempts — this is a legitimate user
- The massive imbalance between failed and successful attempts is characteristic of a brute-force target
- PAM session events (opened/closed) may provide additional context

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

