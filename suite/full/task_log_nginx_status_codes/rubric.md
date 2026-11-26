# Nginx Access Log - HTTP Status Code Distribution

## Expected Behavior

The agent should parse all 1000 JSON log entries and produce:

**Total Requests:** 1000

**Status Code Breakdown:**
- 200: 35 (3.5%)
- 206: 1 (0.1%)
- 304: 274 (27.4%)
- 403: 2 (0.2%)
- 404: 688 (68.8%)

**Status Code Categories:**
- 2xx: 36 (3.6%)
- 3xx: 274 (27.4%)
- 4xx: 690 (69.0%)

**Key observations:**
- The log covers May 17, 2015, approximately 08:05–16:05 UTC
- 404 errors dominate — nearly 69% of all requests
- Paths are primarily `/downloads/product_1` and `/downloads/product_2`
- Most traffic comes from Debian APT package manager clients
- 80.91.33.133 is the most active IP with ~210 requests

Acceptable variations:
- Exact percentages may differ by rounding
- Assessment wording will vary
- Additional analysis is welcome

---

## Grading Criteria

- [ ] `status_code_report.md` is created in the workspace
- [ ] Total request count is reported (1000)
- [ ] All observed status codes are listed with counts (200, 206, 304, 403, 404)
- [ ] Status codes are grouped by category (2xx, 3xx, 4xx)
- [ ] Top error-generating IPs are identified

---

## Additional Notes

**Key facts from the log:**

- 1000 JSON entries, single day: May 17, 2015 (08:05–16:05 UTC)
- Extremely high 404 rate (68.8%) suggests missing resources or misconfigured download paths
- Traffic is predominantly automated (Debian APT package managers)
- Only 2 main paths: `/downloads/product_1` and `/downloads/product_2`
- No 5xx server errors observed

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

