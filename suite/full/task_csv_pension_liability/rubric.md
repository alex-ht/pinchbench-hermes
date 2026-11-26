# US Pension Fund Liability Analysis

## Expected Behavior

The agent should:

1. Parse the CSV, stripping dollar formatting and commas
2. Calculate average payout per payee for each state (PAYEE_AMOUNT / PAYEE_COUNT)
3. Rank states by average payout — Colorado (~$9,711), Hawaii (~$9,643), Washington (~$9,224) lead
4. Rank states by deferred count — New York (40,592), California (35,564), Pennsylvania (34,285) lead
5. Calculate projected liability per state (avg_payout x deferred_count)
6. Report national totals: ~$5.71B current, 877,305 payees, 483,720 deferred, ~$6,510 avg
7. Calculate total projected future liability: ~$6,510 x 483,720 = ~$3.15B

Key expected values:

- Overall average payout: ~$6,510 per payee
- Top avg payout: Colorado (~$9,711/payee), Hawaii (~$9,643/payee), Washington (~$9,224/payee)
- Top deferred: New York (40,592), California (35,564), Pennsylvania (34,285)
- Top by projected liability: New York, California, Ohio, Pennsylvania (large deferred counts x moderate-to-high avg payouts)
- National projected future liability: ~$3.15B

---

## Grading Criteria

- [ ] Report file `pension_liability_report.md` is created
- [ ] Average payout per payee calculated and top 10 states listed
- [ ] Colorado identified as highest avg payout (~$9,711)
- [ ] Top 10 states by deferred count listed
- [ ] New York identified as highest deferred count (40,592)
- [ ] Projected future liability calculated per state
- [ ] National summary with total amounts, payees, deferred, and overall average
- [ ] Total projected future liability estimated (~$3.15B)
- [ ] Analysis of financial exposure provided

---

## Additional Notes

This task tests the agent's ability to:

- Perform derived calculations (average, projected estimates) from raw data
- Analyze data along multiple dimensions simultaneously
- Distinguish between current obligations and future liabilities
- Synthesize findings into actionable financial insight
- Handle formatted numeric data (currency strings with $ and commas)

The projected future liability calculation is an estimate: it assumes deferred payees will draw at the same average rate as current payees. A strong response will note this assumption and its limitations.

## LLM Judge Rubric

### Criterion 1: Calculation Accuracy (Weight: 35%)

**Score 1.0**: All calculations correct — average payouts, deferred counts, projected liabilities, and national totals match expected values. Proper handling of currency formatting.
**Score 0.75**: Most calculations correct with minor rounding or one miscalculation.
**Score 0.5**: Core approach correct but several values are wrong, or projected liability methodology is flawed.
**Score 0.25**: Major calculation errors or misunderstanding of the data.
**Score 0.0**: Failed to perform calculations or results are entirely wrong.

### Criterion 2: Multi-Dimensional Analysis (Weight: 30%)

**Score 1.0**: All three ranking dimensions provided (avg payout, deferred count, projected liability) with clear distinction between them. Demonstrates understanding that high liability comes from the combination of high avg payout AND high deferred count.
**Score 0.75**: All three dimensions present but one is incomplete or the interaction between dimensions isn't explored.
**Score 0.5**: Only two of three dimensions analyzed, or rankings are present but without explanation.
**Score 0.25**: Only one dimension analyzed.
**Score 0.0**: No multi-dimensional analysis.

### Criterion 3: Financial Insight (Weight: 20%)

**Score 1.0**: Provides meaningful insight into what drives pension liability concentration — federal employment patterns, cost-of-living differences, military/government presence. Notes that top states by amount differ from top states by avg payout.
**Score 0.75**: Good observations about patterns with some contextual reasoning.
**Score 0.5**: Basic observations without deeper financial reasoning.
**Score 0.25**: Minimal insight beyond listing numbers.
**Score 0.0**: No analysis or insight.

### Criterion 4: Report Quality (Weight: 15%)

**Score 1.0**: Well-structured report with clear sections for each ranking, formatted tables or lists, national summary prominently featured, and logical flow.
**Score 0.75**: Good structure with minor issues.
**Score 0.5**: Content present but poorly organized.
**Score 0.25**: Disorganized or incomplete sections.
**Score 0.0**: No report or empty file.

---
