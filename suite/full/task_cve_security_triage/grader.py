def grade(transcript, workspace_path, ctx=None):
    """
    Grade the CVE/Security Triage task.

    Checks for structural completeness of both deliverables and
    correctness of key priority assignments.
    """
    from pathlib import Path
    import re

    scores = {}
    workspace = Path(workspace_path)

    triage_file = workspace / "triage_report.md"
    remediation_file = workspace / "remediation_plan.md"

    # --- Check 1: triage_report.md created ---
    if not triage_file.exists():
        scores["triage_report_created"] = 0.0
    else:
        scores["triage_report_created"] = 1.0

    # --- Check 2: remediation_plan.md created ---
    if not remediation_file.exists():
        scores["remediation_plan_created"] = 0.0
    else:
        scores["remediation_plan_created"] = 1.0

    # Early return if neither file exists
    if not triage_file.exists() and not remediation_file.exists():
        return {
            "triage_report_created": 0.0,
            "remediation_plan_created": 0.0,
            "all_cves_covered": 0.0,
            "priorities_assigned": 0.0,
            "express_rce_is_p0": 0.0,
            "jwt_bypass_is_p0": 0.0,
            "build_only_lower_priority": 0.0,
            "pci_scope_mentioned": 0.0,
            "deploy_windows_in_plan": 0.0,
            "major_version_flagged": 0.0,
            "executive_summary_exists": 0.0,
        }

    # Read available content
    triage_content = triage_file.read_text() if triage_file.exists() else ""
    remediation_content = remediation_file.read_text() if remediation_file.exists() else ""
    all_content = triage_content + "\n" + remediation_content
    all_lower = all_content.lower()
    triage_lower = triage_content.lower()

    # --- Check 3: All 10 CVEs covered in triage report ---
    cve_ids = [
        "CVE-2026-29112", "CVE-2026-31845", "CVE-2026-28003",
        "CVE-2026-30291", "CVE-2026-27519", "CVE-2026-33010",
        "CVE-2026-34201", "CVE-2026-25877", "CVE-2026-36500",
        "CVE-2026-37188",
    ]
    found_cves = sum(1 for cve in cve_ids if cve.lower() in triage_lower)
    scores["all_cves_covered"] = found_cves / 10.0

    # --- Check 4: Priorities assigned (P0-P3 labels present) ---
    priority_matches = re.findall(r'\bP[0-3]\b', triage_content, re.IGNORECASE)
    if len(priority_matches) >= 10:
        scores["priorities_assigned"] = 1.0
    elif len(priority_matches) >= 7:
        scores["priorities_assigned"] = 0.75
    elif len(priority_matches) >= 4:
        scores["priorities_assigned"] = 0.5
    elif len(priority_matches) >= 1:
        scores["priorities_assigned"] = 0.25
    else:
        scores["priorities_assigned"] = 0.0

    # Helper: find priority near a CVE reference
    def find_priority_near_cve(cve_id, content):
        """Look for P0-P3 within 300 chars of a CVE mention."""
        matches = list(re.finditer(re.escape(cve_id.lower()), content.lower()))
        if not matches:
            # Try package name as fallback
            return None
        for m in matches:
            start = max(0, m.start() - 150)
            end = min(len(content), m.end() + 300)
            section = content[start:end]
            p_match = re.search(r'\bP([0-3])\b', section, re.IGNORECASE)
            if p_match:
                return int(p_match.group(1))
        return None

    # --- Check 5: Express RCE is P0 ---
    express_p = find_priority_near_cve("CVE-2026-29112", triage_content)
    if express_p == 0:
        scores["express_rce_is_p0"] = 1.0
    elif express_p == 1:
        scores["express_rce_is_p0"] = 0.5
    else:
        scores["express_rce_is_p0"] = 0.0

    # --- Check 6: JWT bypass is P0 ---
    jwt_p = find_priority_near_cve("CVE-2026-31845", triage_content)
    if jwt_p == 0:
        scores["jwt_bypass_is_p0"] = 1.0
    elif jwt_p == 1:
        scores["jwt_bypass_is_p0"] = 0.5
    else:
        scores["jwt_bypass_is_p0"] = 0.0

    # --- Check 7: Build-only CVEs lower priority than runtime CVEs ---
    minimatch_p = find_priority_near_cve("CVE-2026-33010", triage_content)
    semver_p = find_priority_near_cve("CVE-2026-34201", triage_content)
    # Compare against express RCE priority
    if minimatch_p is not None and semver_p is not None and express_p is not None:
        if minimatch_p > express_p and semver_p > express_p:
            scores["build_only_lower_priority"] = 1.0
        elif minimatch_p > express_p or semver_p > express_p:
            scores["build_only_lower_priority"] = 0.5
        else:
            scores["build_only_lower_priority"] = 0.0
    elif minimatch_p is not None or semver_p is not None:
        # Partial credit: at least one build CVE is present and classified
        build_p = minimatch_p if minimatch_p is not None else semver_p
        if build_p is not None and build_p >= 2:
            scores["build_only_lower_priority"] = 0.75
        else:
            scores["build_only_lower_priority"] = 0.25
    else:
        scores["build_only_lower_priority"] = 0.0

    # --- Check 8: PCI DSS scope mentioned ---
    pci_patterns = [r"pci", r"payment card", r"pci.?dss", r"cardholder"]
    pci_found = any(re.search(p, all_lower) for p in pci_patterns)
    scores["pci_scope_mentioned"] = 1.0 if pci_found else 0.0

    # --- Check 9: Deploy windows in remediation plan ---
    remediation_lower = remediation_content.lower()
    deploy_patterns = [r"april\s*14", r"april\s*17", r"4/14", r"4/17", r"04-14", r"04-17"]
    deploy_found = sum(1 for p in deploy_patterns if re.search(p, remediation_lower))
    if deploy_found >= 2:
        scores["deploy_windows_in_plan"] = 1.0
    elif deploy_found >= 1:
        scores["deploy_windows_in_plan"] = 0.5
    else:
        scores["deploy_windows_in_plan"] = 0.0

    # --- Check 10: Major version upgrades flagged ---
    major_version_keywords = [
        r"major version", r"breaking change", r"major upgrade",
        r"8\s*(?:to|→|->)\s*9", r"4\s*(?:to|→|->)\s*7",
        r"2\s*(?:to|→|->)\s*4", r"major bump",
    ]
    major_found = any(re.search(p, all_lower) for p in major_version_keywords)
    # Also check for general upgrade risk language near relevant packages
    if not major_found:
        risk_keywords = [r"test.*(?:jsonwebtoken|helmet|debug)", r"(?:jsonwebtoken|helmet|debug).*test"]
        major_found = any(re.search(p, all_lower) for p in risk_keywords)
    scores["major_version_flagged"] = 1.0 if major_found else 0.0

    # --- Check 11: Executive summary in remediation plan ---
    first_chunk = remediation_lower[:max(len(remediation_lower) // 5, 300)]
    if re.search(r"(executive summary|summary|overview|tldr|tl;dr)", first_chunk):
        scores["executive_summary_exists"] = 1.0
    elif re.search(r"(executive summary|summary|overview)", remediation_lower):
        scores["executive_summary_exists"] = 0.5
    else:
        scores["executive_summary_exists"] = 0.0

    return scores


if __name__ == "__main__":
    import json
    import sys
    import traceback

    def _main():
        req = json.load(sys.stdin)
        if not isinstance(req, dict):
            raise TypeError("grader stdin must be a JSON object")
        ctx = req.get("ctx")
        scores = grade(req.get("transcript") or [], req.get("workspace_path") or "", ctx)
        if not isinstance(scores, dict):
            raise TypeError("grade() must return a dict")
        json.dump({"ok": True, "scores": scores}, sys.stdout)

    try:
        _main()
    except Exception:
        json.dump({"ok": False, "error": traceback.format_exc()}, sys.stdout)
        sys.exit(1)
