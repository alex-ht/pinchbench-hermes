# Linux Syslog - Authentication Failure Summary

## Expected Behavior

The agent should parse the ~2000+ PAM-related entries and produce:

**Total Auth Failures:**
- Over 2000 authentication-related PAM entries
- Primary sources: sshd(pam_unix) (~1610 entries), ftpd connections (~1655 entries)

**Failures by Service:**
- sshd(pam_unix) — the dominant source of auth failure messages
- ftpd — heavy connection volume (ftpd logs connections, not always explicit failures)
- su(pam_unix) — 394 entries (mostly legitimate — session opens/closes for cron)
- login(pam_unix) — 14 entries
- klogind — 46 entries (Kerberos login daemon)

**Failures by Source:**
- SSH attacks come from various remote hosts (rhost= in pam entries)
- FTP connections concentrated from specific IPs (e.g., 209.184.7.130)
- Some hosts appear in both SSH and FTP failure logs

**Targeted Users:**
- root — primary target for SSH brute force
- Various invalid usernames tried via SSH

**Temporal Distribution:**
- Log spans Jun 9 to Sep 14
- Attack spikes visible on specific dates
- SSH brute force tends to cluster in time

Acceptable variations:
- Exact counts depend on how "authentication failure" is defined
- FTP entries may or may not be classified as auth failures
- Temporal analysis granularity may vary

---

## Grading Criteria

- [ ] `auth_failures_report.md` is created in the workspace
- [ ] Authentication failures are counted (2000+ pam-related entries)
- [ ] Failures are broken down by service (sshd, ftpd, su, etc.)
- [ ] Top source hosts are listed
- [ ] Recommendations for security improvement are provided

---

## Additional Notes

**Key facts from the log:**

- Server "combo" has multiple authentication surfaces: SSH, FTP, telnet (klogind), local login, su
- sshd(pam_unix) is the most frequent auth service (1610 entries)
- ftpd has 1655 connection entries — the heaviest service by volume
- su(pam_unix) sessions (394) are mostly legitimate (cron jobs, uid=0 running as service users)
- login(pam_unix) has 14 entries — console/terminal logins
- klogind has 46 entries — Kerberos remote login
- The system is a 2005-era Fedora server with many exposed services — a security hardening candidate

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

