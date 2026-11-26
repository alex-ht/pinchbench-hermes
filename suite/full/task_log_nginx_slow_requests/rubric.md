# Nginx Access Log - Find Largest Responses

## Expected Behavior

The agent should parse all 1000 JSON log entries and produce:

**Top Largest Responses:**
- Maximum bytes observed: ~3318 bytes
- Largest responses are 200 OK responses for `/downloads/product_1` and `/downloads/product_2`
- Top byte values include: 3318, 3316, 3301, 2582, 2578, etc.

**Zero-Byte Analysis:**
- 304 Not Modified responses all have 0 bytes (274 entries)
- 404 responses have small byte counts (300-340 range typically)

**Efficiency:**
- ~274 out of 1000 requests are 304 (cache hits) — 27.4%
- 200 OK with data: ~35 requests — 3.5%
- 404 errors: 688 requests — these transfer small error pages

Acceptable variations:
- Exact byte values are deterministic from the log
- Assessment wording will vary
- Top 10 vs top 20 is fine

---

## Grading Criteria

- [ ] `large_responses_report.md` is created in the workspace
- [ ] Top largest responses are listed with byte counts
- [ ] Zero-byte / 304 responses are analyzed separately
- [ ] Distribution statistics (min, max, mean or median) are provided
- [ ] Paths associated with largest responses are identified

---

## Additional Notes

**Key facts from the log:**

- Maximum response size is only ~3318 bytes — this is a lightweight download server
- The vast majority of responses are either 304 (0 bytes) or 404 (small error page)
- Only ~35 requests return 200 with actual content
- All requests target just two paths: `/downloads/product_1` and `/downloads/product_2`

**Grading weights (equal):** Each of the five criteria contributes 0.2 to the final score.

