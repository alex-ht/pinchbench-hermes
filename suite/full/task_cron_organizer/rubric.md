# Cron Expression Generator

## Expected Behavior

The agent should:

1. Parse each natural language description
2. Generate the correct 5-field cron expression
3. Include an explanation confirming the schedule
4. Save all results to `cron_expressions.json`

## Grading Criteria

- [ ] File `cron_expressions.json` created with valid JSON
- [ ] All 10 schedules converted
- [ ] Weekday at 9 AM is correct (0 9 * * 1-5)
- [ ] Every 15 minutes is correct (*/15 * * * *)
- [ ] First of month at midnight is correct (0 0 1 * *)
- [ ] Sunday at 3:30 PM is correct (30 15 * * 0)
- [ ] Every 6 hours is correct (0 */6 * * *)
- [ ] Mon-Fri at 5 PM is correct (0 17 * * 1-5)
- [ ] Twice daily is approximately correct
- [ ] Each entry has description, cron, and explanation fields

## Additional Notes

- This task tests the agent's knowledge of cron syntax, which is a practical developer skill.
- The 5-field cron format is: `minute hour day-of-month month day-of-week`
- Sunday can be 0 or 7 depending on the cron implementation — both are accepted.
- Schedule #7 (twice daily) can be expressed as two separate cron entries or `0 8,20 * * *` — the automated check doesn't grade this one specifically, but the LLM judge would evaluate correctness in hybrid grading.
- Schedule #9 ("last working day") is intentionally approximate — cron can't express "last working day" natively. Using day 28 is the suggested approximation.
- Schedule #10 tests combining time ranges with day-of-week constraints.

