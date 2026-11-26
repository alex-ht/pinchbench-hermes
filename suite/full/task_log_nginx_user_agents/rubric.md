# Nginx Access Log - User Agent Analysis

## Expected Behavior

The agent should parse all 1000 JSON log entries and produce:

**Unique User Agents:** 14 distinct agent strings (including "-" for empty)

**Top User Agents:**
- `Debian APT-HTTP/1.3 (0.9.7.9)` — 370 requests (37.0%)
- `Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.16)` — 177 (17.7%)
- `Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.22)` — 118 (11.8%)
- `Debian APT-HTTP/1.3 (1.0.1ubuntu2)` — 116 (11.6%)
- `Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)` — 64 (6.4%)
- Additional APT variants and a few others (Go 1.1 package http, urlgrabber, etc.)

**Classification:**
- Package managers (Debian APT): vast majority (~95%+)
- Other automated tools: Go HTTP client, urlgrabber
- Empty/missing agent ("-"): small number

**Conclusions:**
- This is clearly a Debian/Ubuntu package repository or software download mirror
- Multiple APT versions indicate clients running different Ubuntu/Debian releases
- Very little if any human browser traffic

Acceptable variations:
- Exact counts are deterministic from the log
- Classification categories may use different names
- Assessment language will vary

---

## Grading Criteria

- [ ] `user_agent_report.md` is created in the workspace
- [ ] All user agents are listed with counts
- [ ] Agents are classified by type (package manager, bot, etc.)
- [ ] The dominant agent (Debian APT) is identified as the primary client
- [ ] Server purpose is correctly inferred (package repository/download mirror)

---

## Additional Notes

**Key facts from the log:**

- 14 unique user agent strings
- Over 95% of traffic is from Debian APT package managers
- Multiple APT versions correspond to different Ubuntu/Debian releases
- The presence of `Go 1.1 package http` and `urlgrabber` agents indicates some non-APT automated traffic
- Some entries have agent "-" (empty/missing user agent)

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

