# Apache Error Log - Generate Error Summary Report

## Expected Behavior

The agent should parse the entire log and produce a report covering:

**Overview:**
- ~1000 total log lines
- Date range: Thu Jun 9 to Thu Jun 16, 2005
- ~753 error entries, ~247 notice entries

**Server Configuration Issues:**
- JK connector (mod_jk/jk2) initialization failures — children not found in scoreboard
- env.createBean2() factory errors for channel.jni, vm, worker.jni (repeated on each startup)
- These occur during 3 server startups (Jun 9, Jun 10, Jun 12) and a graceful restart (Jun 12)

**Client Error Summary:**
- ~159 unique client IPs
- ~630 client-associated error entries
- Major categories: Directory index forbidden (~224), File does not exist (~200+), script not found (~66+), Invalid method (~17)

**Security Assessment:**
- IIS worm probes (Nimda/Code Red) via Invalid method requests targeting cmd.exe, root.exe
- Directory traversal attempts using encoded paths (%5c, %c0%af, %c1%9c, %e0%80%af, %252e)
- Awstats vulnerability scanning from 202.133.98.6 (~184 errors)
- FrontPage extensions probing (_vti_bin) from multiple IPs
- OpenWebMail scanning from 212.238.198.203

**Recommendations should address:**
- Adding a DirectoryIndex or default page to eliminate "Directory index forbidden" noise
- Blocking known scanner IPs or implementing rate limiting
- Fixing JK connector configuration to eliminate startup errors

Acceptable variations:
- Exact counts may differ by ±10%
- Recommendations may differ as long as they are actionable and relevant
- Security assessment may use different terminology for the same attacks

---

## Grading Criteria

- [ ] `error_summary.md` is created in the workspace
- [ ] Report includes date range and log level breakdown (error vs notice counts)
- [ ] Server-side configuration issues (mod_jk, createBean) are identified separately from client errors
- [ ] Security threats are identified with specific evidence (IIS worms, directory traversal, scanner IPs)
- [ ] At least 2 actionable recommendations are provided

---

## Additional Notes

**Key facts from the log:**

- The server was restarted/started 3 times: Jun 9 06:07, Jun 10 11:32, Jun 12 04:04 (graceful restart)
- The JK connector errors are consistent across all startups — indicating a persistent misconfiguration
- 202.133.98.6 generated a massive burst on Jun 11 03:03 (~184 entries in ~5 minutes), causing scoreboard slot exhaustion and mod_jk2 shutdowns
- The "Invalid method" attacks target IIS-specific paths on a Linux/Apache server — they will never succeed but indicate the server is being targeted by automated worms

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

