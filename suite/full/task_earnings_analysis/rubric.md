# Earnings Analysis

## Expected Behavior

The agent should:

1. Identify the GitLab quarter in question and the relevant margin metric from management commentary.
2. Find the guidance level and the actual reported result.
3. Convert the difference into basis points.
4. Save the answer to `gitlab_margin_guidance.txt`.

GitLab's Q3 FY2026 commentary states that non-GAAP operating margin reached about 18%, roughly five points above guidance, so strong answers will report a beat of about 500 basis points.

## Grading Criteria

- [ ] File `gitlab_margin_guidance.txt` created
- [ ] File identifies GitLab and the margin metric
- [ ] File includes actual and guided margin values
- [ ] File concludes GitLab beat guidance by about 500 basis points
- [ ] Explanation is concise and readable

## Additional Notes

- GitLab reported Q3 FY2026 non-GAAP operating margin of about 17.9% and described it as a full five points above guidance.
- Grading accepts well-supported answers around 470-500 basis points, with full credit for the rounded 500 bps conclusion.

