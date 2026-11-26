# SSH Auth Log - User Login Activity Report

## Expected Behavior

The agent should identify:

**Invalid Users (top by frequency):**
- admin (18 attempts), oracle (6), support (5), test (4), inspur (3), 0 (3), matlab (3), webmaster (2), guest (2), 1234 (2), and others

**Valid Users:**
- fztu — the only user with a successful login
- root — likely a valid user that's targeted (check for "Failed password for root" vs "Failed password for invalid user root")

**Username Patterns:**
- Common service accounts: admin, oracle, support, webmaster
- Default credentials: test, guest, 1234, 0
- Application-specific: matlab, inspur
- This is clearly a dictionary attack using common username lists

**Risk Assessment:**
- "admin" and "root" are highest risk — if compromised, full system access
- "oracle" suggests attackers know this is likely a Linux server running databases
- Numeric usernames like "0" and "1234" indicate automated/scripted attacks

Acceptable variations:
- The distinction between valid and invalid users depends on parsing "invalid user" messages
- Some usernames may be ambiguous
- Risk assessment language will vary

---

## Grading Criteria

- [ ] `user_activity_report.md` is created in the workspace
- [ ] Both valid and invalid usernames are listed
- [ ] The most-targeted username (admin) is identified
- [ ] Username patterns are analyzed (dictionary attack, common defaults)
- [ ] A risk assessment is provided for the most dangerous usernames

---

## Additional Notes

**Key facts from the log:**

- ~100 "Invalid user" entries with various usernames
- "admin" is tried 18 times — the most popular target
- User "fztu" is the only confirmed valid user (successful login)
- "root" appears in failed password attempts but NOT as "invalid user" — suggesting root is a real account
- The username list reads like a standard SSH brute-force dictionary

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

