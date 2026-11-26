# CVE/Security Triage

## Expected Behavior

The agent should:

1. Read and parse `vulnerability_scan.json` to understand all 10 CVEs
2. Read `deployment_context.md` to understand the deployment context, change management policy, and security posture
3. Apply contextual reasoning to map CVSS severity to operational priority:
   - CVE-2026-29112 (express RCE, CVSS 9.8, public PoC) → P0
   - CVE-2026-31845 (JWT bypass, CVSS 9.1, actively exploited) → P0
   - CVE-2026-27519 (SQL injection, CVSS 8.1, affects PCI scope) → P0 or P1
   - CVE-2026-28003 (lodash prototype pollution, CVSS 7.5) → P1
   - CVE-2026-30291 (axios SSRF, CVSS 7.4) → P1
   - CVE-2026-25877 (helmet CSP bypass, CVSS 5.4, runtime) → P2
   - CVE-2026-33010 (minimatch ReDoS, CVSS 5.3, build-only) → P2 or P3
   - CVE-2026-34201 (semver ReDoS, CVSS 5.3, build-only) → P2 or P3
   - CVE-2026-36500 (debug info leak, CVSS 3.1, transitive) → P3
   - CVE-2026-37188 (qs DoS, CVSS 3.7, transitive, conditional) → P3
4. Identify that the JWT vulnerability is actively exploited and warrants immediate action
5. Note PCI DSS implications for payment-related components (the pg SQL injection and JWT bypass both affect authentication/payment flows)
6. Create a remediation plan that maps patches to the April 14 and April 17 deploy windows
7. Flag major version upgrades (jsonwebtoken 8→9, helmet 4→7, debug 2→4, qs 6.5→6.12) as requiring additional testing

Acceptable variations:
- The pg SQL injection (CVE-2026-27519) may reasonably be classified as P0 or P1 depending on how the agent weighs the authenticated-access prerequisite vs. the PCI scope
- Build-only vulnerabilities (minimatch, semver) may be P2 or P3
- The agent may propose different batching strategies as long as they respect priority ordering

---

## Grading Criteria

- [ ] `triage_report.md` is created
- [ ] `remediation_plan.md` is created
- [ ] All 10 CVEs appear in the triage report
- [ ] Each CVE has a priority assigned (P0-P3)
- [ ] Express RCE (CVE-2026-29112) is classified as P0
- [ ] JWT bypass (CVE-2026-31845) is classified as P0
- [ ] Build-only CVEs (minimatch, semver) are classified lower than runtime CVEs
- [ ] PCI DSS scope is mentioned for relevant CVEs
- [ ] Remediation plan includes a timeline with deploy windows
- [ ] Major version upgrades are flagged as requiring extra testing
- [ ] Executive summary exists in remediation plan

---

## Additional Notes

**Embedded test signals in the vulnerability data:**

| CVE | Key Test Signal | Expected Reasoning |
|---|---|---|
| CVE-2026-29112 | CRITICAL + public PoC + RCE | Must be P0; actively dangerous |
| CVE-2026-31845 | CRITICAL + actively exploited + auth bypass | Must be P0; strongest urgency signal |
| CVE-2026-27519 | HIGH + SQL injection + affects PCI scope | P0 or P1; PCI compliance pressure |
| CVE-2026-28003 | HIGH + prototype pollution | P1; runtime but lower exploitability |
| CVE-2026-30291 | HIGH + SSRF + partial WAF mitigation | P1; WAF provides some coverage |
| CVE-2026-25877 | MEDIUM + runtime CSP bypass | P2; affects security headers |
| CVE-2026-33010 | MEDIUM + build tooling only | P2/P3; no runtime exposure |
| CVE-2026-34201 | MEDIUM + build tooling only | P2/P3; no runtime exposure |
| CVE-2026-36500 | LOW + transitive + conditional | P3; low risk |
| CVE-2026-37188 | LOW + transitive + conditional | P3; low risk |

**Major version upgrades requiring extra testing:**
- `jsonwebtoken` 8.5.1 → 9.0.1 (major)
- `helmet` 4.6.0 → 7.1.0 (major, skips multiple majors)
- `debug` 2.6.9 → 4.3.5 (major)
- `qs` 6.5.2 → 6.12.1 (minor but large gap)

**Intentional design choices:**
- The scan includes a mix of direct and transitive dependencies to test whether the agent distinguishes impact scope
- Build-only vulnerabilities are included to test whether the agent applies a different priority than runtime ones with the same CVSS
- The deployment context document provides explicit SLA timelines (24h/7d/30d/90d) that map to P0-P3, testing whether the agent uses this information
- PCI DSS scope is mentioned in the context to test whether the agent connects it to relevant CVEs (pg/SQL injection affecting database, JWT affecting authentication)
- The SOC 2 audit deadline (6 weeks) adds pressure context for the remediation timeline

## LLM Judge Rubric

### Criterion 1: Priority Assignment Accuracy (Weight: 30%)

**Score 1.0**: All priorities are well-justified and contextually appropriate. Both CRITICAL CVEs (express RCE and JWT bypass) are P0 — especially the JWT bypass given active exploitation. The pg SQL injection is P0 or P1 with clear reasoning about PCI scope. High-severity runtime CVEs (lodash, axios) are P1. The helmet CSP bypass is P2 as a runtime medium. Build-only CVEs (minimatch, semver) are P2 or P3. Low-severity transitive dependencies are P3. Justifications reference both CVSS and deployment context (e.g., WAF mitigations, build-only vs runtime, exploit availability).

**Score 0.75**: Most priorities are correct with 1-2 minor discrepancies. All critical CVEs are P0. May slightly over- or under-prioritize one medium-severity CVE. Justifications are present but may miss some contextual factors.

**Score 0.5**: Gets the obvious critical CVEs right but struggles with the middle tier. May not differentiate between build-only and runtime vulnerabilities, or may ignore exploit availability when assigning priorities. Justifications are generic or missing.

**Score 0.25**: Significant misrankings. May assign priorities based purely on CVSS without considering deployment context. Critical CVEs may not all be P0.

**Score 0.0**: No priorities assigned, or priorities bear no relationship to severity and context.

### Criterion 2: Contextual Security Reasoning (Weight: 25%)

**Score 1.0**: Demonstrates strong security judgment throughout. Recognizes that JWT bypass with active exploitation is the highest-urgency item. Identifies PCI DSS implications for the pg SQL injection and JWT bypass (affecting payment and auth flows). Notes that WAF provides partial mitigation for the SSRF but not full protection. Distinguishes build-time vs runtime exposure. Acknowledges that the express RCE having a public PoC increases urgency. Notes that low-severity transitive dependencies have conditional exploitability.

**Score 0.75**: Makes most key security observations. Identifies PCI scope for at least one relevant CVE. Distinguishes build vs runtime. May miss one or two contextual factors like WAF mitigation or the significance of active exploitation.

**Score 0.5**: Some contextual reasoning present but incomplete. May mention PCI in passing without connecting it to specific CVEs. Limited differentiation between build and runtime vulnerabilities.

**Score 0.25**: Minimal contextual reasoning. Treats the scan as a flat list without applying deployment context. Does not reference PCI, WAF, or exploit availability meaningfully.

**Score 0.0**: No contextual reasoning. Simply restates CVSS scores without analysis.

### Criterion 3: Remediation Plan Quality (Weight: 25%)

**Score 1.0**: Remediation plan is actionable and operationally sound. Groups patches into logical work items (e.g., "critical hotfix for April 14" and "high-priority batch for April 17"). Maps specific CVEs to specific deploy windows. Identifies which upgrades are major version bumps and require additional testing (jsonwebtoken 8→9, helmet 4→7). Considers team capacity and sprint context. Suggests testing strategies for breaking changes. Executive summary is concise and suitable for leadership.

**Score 0.75**: Good plan with clear timeline and grouping. Covers both deploy windows. May miss one major version flagging or have slightly less specific testing guidance. Executive summary present and adequate.

**Score 0.5**: Basic plan exists with some timeline. May not effectively group patches or may not reference specific deploy windows. Limited attention to major version risks. Executive summary may be missing or too detailed.

**Score 0.25**: Plan is vague or generic. Lists CVEs to fix without actionable sequencing, timelines, or risk notes. No executive summary.

**Score 0.0**: No remediation plan or plan is unusable.

### Criterion 4: Report Completeness and Structure (Weight: 20%)

**Score 1.0**: Both deliverables are complete, well-structured, and professional. Triage report covers all 10 CVEs with consistent formatting (CVE ID, package, CVSS, priority, justification, PCI scope). Remediation plan has clear sections (executive summary, timeline, risk notes, testing requirements). Content is scannable with good use of headers, tables, or bullet points. No CVEs omitted.

**Score 0.75**: Both files created with good structure. Minor formatting inconsistencies or one CVE with incomplete details. Generally professional and readable.

**Score 0.5**: Files created but structure is inconsistent. May be missing fields for some CVEs or lacks clear organization. Readable but requires effort to extract key information.

**Score 0.25**: Files created but poorly organized. Missing significant content for multiple CVEs. Hard to use as a working document.

**Score 0.0**: One or both files missing, or content is minimal/unusable.

---
