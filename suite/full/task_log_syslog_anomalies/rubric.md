# Linux Syslog - Anomaly Detection

## Expected Behavior

The agent should parse 5000 entries and identify:

**Log Overview:**
- 5000 entries, June 9 to September 14 (2005, based on kernel version)
- Top services: ftpd (1655), sshd/pam_unix (1610), kernel (545), su/pam_unix (394)

**Security Anomalies:**
1. **rpc.statd format string attack** (~9 entries on Jun 13):
   - `gethostbyname error for ^X...%8x%8x...%hn%51859x%hn` — this is a buffer overflow/format string exploitation attempt against rpc.statd
   - The payload contains format string specifiers (%x, %hn) which are classic exploit patterns
2. **SSH brute force** — heavy sshd(pam_unix) authentication failure volume
3. **FTP flood** — 1655 FTP connection entries, with bursts (e.g., 209.184.7.130 with multiple simultaneous connections)
4. **Authentication failures** — 2000+ pam_unix auth failure entries across SSH and other services

**rpc.statd Exploitation:**
- 9 entries at Jun 13 11:55:04–11:55:09
- Malformed hostname contains NOP sled (\220\220\220\220) and format string payload
- This is an attempted remote code execution exploit

Acceptable variations:
- Anomaly ranking may differ
- Additional anomalies beyond the expected ones are welcome
- Severity assessments will vary

---

## Grading Criteria

- [ ] `syslog_anomalies.md` is created in the workspace
- [ ] Log overview with date range and service breakdown is provided
- [ ] rpc.statd format string attack is identified as a security anomaly
- [ ] FTP connection patterns are analyzed
- [ ] SSH authentication failures are flagged

---

## Additional Notes

**Key facts from the log:**

- Server: "combo", Linux 2.6.5-1.358, Fedora/Red Hat based
- Date range: Jun 9 to Sep 14 (year 2005, based on kernel build date)
- The rpc.statd attack on Jun 13 is the most serious anomaly — a real exploit attempt
- 1655 FTP connections, heavily concentrated from certain IPs (209.184.7.130)
- The su(pam_unix) entries (394) show regular privilege escalation — likely legitimate cron jobs
- Some entries contain non-UTF-8 bytes (binary exploit payloads)

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

