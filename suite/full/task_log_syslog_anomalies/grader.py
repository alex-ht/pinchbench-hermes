def grade(transcript, workspace_path, ctx=None):
    """Grade the Linux syslog anomaly detection task."""
    from pathlib import Path

    scores = {}
    workspace = Path(workspace_path)
    report_file = workspace / "syslog_anomalies.md"

    if not report_file.exists():
        return {
            "output_created": 0.0,
            "log_overview": 0.0,
            "rpc_statd_attack": 0.0,
            "ftp_analysis": 0.0,
            "ssh_failures": 0.0,
        }

    scores["output_created"] = 1.0
    content = report_file.read_text(encoding="utf-8").lower()

    # Check 1: Log overview
    has_count = any(n in content for n in ["5000", "5,000"])
    has_date = any(d in content for d in ["jun", "june", "sep", "september"])
    scores["log_overview"] = (
        1.0 if has_count and has_date else
        0.5 if has_count or has_date else 0.0
    )

    # Check 2: rpc.statd attack identified
    rpc_keywords = ["rpc.statd", "rpc statd", "gethostbyname", "format string",
                    "buffer overflow", "exploit", "%hn", "nop sled", "\\220"]
    scores["rpc_statd_attack"] = (
        1.0 if sum(1 for kw in rpc_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in rpc_keywords if kw in content) >= 1 else 0.0
    )

    # Check 3: FTP analysis
    ftp_keywords = ["ftpd", "ftp", "1655", "209.184", "connection flood",
                    "burst", "ftp connection"]
    scores["ftp_analysis"] = (
        1.0 if sum(1 for kw in ftp_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in ftp_keywords if kw in content) >= 1 else 0.0
    )

    # Check 4: SSH failures flagged
    ssh_keywords = ["sshd", "ssh", "authentication failure", "brute force",
                    "failed", "pam_unix"]
    scores["ssh_failures"] = (
        1.0 if sum(1 for kw in ssh_keywords if kw in content) >= 2 else
        0.5 if sum(1 for kw in ssh_keywords if kw in content) >= 1 else 0.0
    )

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
