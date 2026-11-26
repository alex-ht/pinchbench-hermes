# Apache Error Log - Identify Critical Security Issues

## Expected Behavior

The agent should identify at least these findings:

**Critical:**
- **IIS directory traversal / command execution attempts**: Multiple IPs sending "Invalid method" requests containing paths like `/scripts/..%c0%af../winnt/system32/cmd.exe?/c+dir`. These use Unicode encoding exploits (CVE-2000-0884, CVE-2001-0333) to attempt remote command execution. Source IPs include: 63.203.254.140, 213.61.135.6, 201.252.246.11, 62.221.237.83, 213.205.73.192, 64.147.69.59, 207.181.126.3, 12.216.230.125, 220.228.80.199, 64.60.251.53, 63.197.230.242, 61.72.66.8, 202.118.167.71.
- **IIS worm propagation probes**: IPs scanning for root.exe, MSADC, _vti_bin, _mem_bin, msadc, and traversal paths (`..%5c..`, `..\xc1\x1c..`, `..\xc0\xaf..`, `..\xc1\x9c..`, `..%2f..`). These match Nimda/Code Red worm behavior.

**High:**
- **Awstats vulnerability scanning**: 202.133.98.6 sent ~184 requests probing for awstats.pl in multiple paths (cgi-bin, /awstats/, /stats/, /cgi/). AWStats had known remote code execution vulnerabilities.
- **OpenWebMail scanning**: 212.238.198.203 probed /var/www/cgi-bin/openwebmail 20 times.
- **Buffer overflow attempts**: IPs 210.91.137.35, 211.211.14.224, and 150.161.187.25 sent requests that triggered "URI too long (longer than 8190)" errors, combined with _vti_bin probing.

**Medium:**
- **Mass directory probing**: Multiple IPs repeatedly requesting the directory index (195.23.79.241 with ~22 requests, 219.133.246.207 with ~15, 218.82.188.130 with ~13, etc.)

Acceptable variations:
- Severity classifications may differ slightly (e.g., awstats as "critical" vs "high")
- Additional findings beyond the expected ones are fine
- IP lists may be partial as long as key offenders are identified

---

## Grading Criteria

- [ ] `security_findings.json` is created in the workspace
- [ ] Command execution / directory traversal attempts identified as critical (cmd.exe, root.exe patterns)
- [ ] Awstats scanning identified (202.133.98.6 or awstats keyword)
- [ ] At least 3 distinct attack categories are identified
- [ ] Findings use a severity classification system

---

## Additional Notes

**Key attack patterns in the log:**

| Attack Pattern | Example Path | CVE / Worm |
|---|---|---|
| Unicode traversal | `/scripts/..%c0%af../winnt/system32/cmd.exe?/c+dir` | CVE-2000-0884 (Nimda) |
| Double-encode traversal | `/scripts/.%252e/.%252e/winnt/system32/cmd.exe?/c+dir` | CVE-2001-0333 |
| IIS root.exe | `/scripts/root.exe?/c+dir` | Nimda/Code Red |
| Superfluous decode | `/scripts/..%e0%80%af../winnt/system32/cmd.exe?/c+dir` | CVE-2001-0333 |
| Awstats scanning | `/cgi-bin/awstats.pl`, `/awstats/awstats.pl`, `/stats/awstats.pl` | CVE-2005-0116 |
| FrontPage probing | `/_vti_bin`, URI too long with _vti_bin | FrontPage RPC vulnerabilities |

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

