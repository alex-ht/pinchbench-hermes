# Apache Error Log - Create Error Timeline

## Expected Behavior

The agent should parse timestamps and group entries by day. Expected daily breakdown (approximate):

| Date | Day | Error Count | Notable Events |
|---|---|---|---|
| Jun 9 | Thu | ~50 | Server startup, JK connector errors, directory scanning begins |
| Jun 10 | Fri | ~80 | Server restart at 11:32, IIS worm probes (Invalid method), 210.22.201.x subnet scan |
| Jun 11 | Sat | ~350+ | **Major burst** from 202.133.98.6 at 03:03 (awstats scanning causing scoreboard exhaustion and mod_jk2 shutdowns), IIS worm probes continue |
| Jun 12 | Sun | ~100 | Graceful restart at 04:04, 210.91.137.35 probing _vti_bin, URI too long attack |
| Jun 13 | Mon | ~90 | 195.23.79.241 mass scanning (~22 errors), 218.68.233.47 scanning, 218.82.188.130 scanning |
| Jun 14 | Tue | ~80 | 81.214.165.213 _vti_bin probing (23 requests), 60.191.134.226 mass scanning (19 requests) |
| Jun 15 | Wed | ~50 | 219.133.247.159 scanning (18 requests), URI too long attacks, general directory scanning |
| Jun 16 | Thu | ~3 | Only 2-3 entries (log likely truncated early in the day) |

The **peak burst** is the awstats scanning from 202.133.98.6 on Saturday June 11, starting around 03:03:03, generating approximately 150+ error entries in under 10 minutes. This burst was so intense it caused Apache to spawn many new child processes (visible from jk2_init scoreboard slot messages) and triggered a cascade of mod_jk2 shutdowns.

Acceptable variations:
- Daily counts may vary by ±15 depending on how boundaries are handled
- The peak burst identification is the key insight — timing and IP should match
- Day-of-week labels may be omitted

---

## Grading Criteria

- [ ] `error_timeline.json` is created in the workspace
- [ ] Daily breakdown covers at least 5 of the 8 days with error counts
- [ ] June 11 (Saturday) is identified as the day with the most errors
- [ ] The peak burst is attributed to 202.133.98.6 or awstats scanning around 03:03 on June 11
- [ ] Server restart events are noted (at least one of: Jun 9, Jun 10, Jun 12 startups)

---

## Additional Notes

**Server lifecycle events in the log:**

| Timestamp | Event |
|---|---|
| Thu Jun 9 06:07 | Initial server startup (Apache/2.0.49 configured) |
| Fri Jun 10 11:32 | Server restart (full startup sequence repeated) |
| Sun Jun 12 04:04 | Graceful restart requested |

**The 202.133.98.6 burst on Jun 11:**
- Starts at 03:03:03, ends around 03:04:02
- Generates ~150+ error entries in ~70 seconds
- Causes Apache to fork many new children (scoreboard slots 8→70)
- Triggers cascading mod_jk2 shutdown messages as old workers are replaced
- This single burst accounts for roughly half of all Jun 11 errors

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

