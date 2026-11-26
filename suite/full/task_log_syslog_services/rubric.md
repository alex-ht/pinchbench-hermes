# Linux Syslog - Service Start/Stop Summary

## Expected Behavior

The agent should identify:

**System Boots (3 detected):**
1. Jun 9 ~06:06 — Full boot (syslogd, klogd, kernel, irqbalance, portmap, etc.)
2. Jun 10 ~11:32 — Full boot (same service sequence)
3. Jul 27 ~14:42 — Another boot event

**Service Inventory (20+ services with startup events):**
- Core: syslogd, klogd, irqbalance, portmap
- Network: rpc.statd, rpc.idmapd, sendmail, sm-client, named
- Security: spamd, privoxy
- Hardware: bluetooth (hcid, sdpd), smartd, apmd, gpm
- Printing: cupsd (17 startups!)
- Scheduling: crond, anacron, xinetd
- Web: htt

**CUPS Pattern:**
- cupsd has 17 startup events and 15 shutdown events
- Regular weekly pattern: shutdown early morning (04:0x) followed by startup
- This matches logrotate triggering CUPS restart

**Service Dependencies (boot order):**
1. syslogd, klogd (logging first)
2. kernel messages
3. irqbalance, portmap (system services)
4. Network services (rpc, named)
5. Application services (cups, cron, sendmail)

Acceptable variations:
- Boot detection approaches may differ
- Service categorization is subjective
- Uptime calculations are approximate

---

## Grading Criteria

- [ ] `service_status_report.md` is created in the workspace
- [ ] System boot events are identified (at least 2 boots found)
- [ ] Services are listed with their start/stop events
- [ ] CUPS frequent restarts are noted (17 startups)
- [ ] Service startup ordering is analyzed

---

## Additional Notes

**Key facts from the log:**

- Server: "combo", Fedora/Red Hat, Linux 2.6.5-1.358
- 3 full system boots detected in the log
- CUPS restarts weekly — likely triggered by logrotate
- 20+ unique services with startup events
- The boot sequence is consistent across all 3 boots
- Boot sequence shows clear ordering: logging → system → network → application services

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

