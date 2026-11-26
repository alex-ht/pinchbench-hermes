# US Pension Fund State Ranking

## Expected Behavior

The agent should:

1. Read and parse the CSV file, handling the dollar-formatted amounts (stripping `$` and commas)
2. Filter for state-level "Total" rows and extract amounts, payee counts, and deferred counts
3. Sort states by total payee amount to produce the top 10 ranking
4. Identify the bottom 5 states/territories with non-zero amounts
5. Sort by payee count for the payee ranking
6. Extract the grand total row
7. Write a structured markdown report with analysis

Key expected values:

- Grand Total: ~$5,711,533,247 across 877,305 payees with 483,720 deferred
- Top 3 by amount: Ohio (~$536.2M), Pennsylvania (~$456.4M), Florida (~$429.0M)
- #4-5 by amount: Michigan (~$389.7M), California (~$357.7M)
- Top 3 by payee count: Pennsylvania (78,119), Ohio (77,679), Florida (59,857)
- Bottom states include: Northern Mariana Islands (~$5,894), American Samoa (~$39,962), Armed Forces Pacific (~$103,423)

---

## Grading Criteria

- [ ] Report file `pension_ranking_report.md` is created
- [ ] Top 10 states by total payee amount listed correctly
- [ ] Ohio identified as #1 by amount (~$536M)
- [ ] Pennsylvania identified as #2 by amount (~$456M)
- [ ] Florida identified as #3 by amount (~$429M)
- [ ] Bottom 5 states/territories identified
- [ ] Grand total figures reported (~$5.7B, ~877K payees, ~484K deferred)
- [ ] Top states by payee count included
- [ ] Geographic pattern analysis provided

---

## Additional Notes

This task tests the agent's ability to:

- Parse a CSV with formatted currency values (dollar signs, commas, quoted fields)
- Filter and aggregate rows based on naming patterns ("Total" suffix)
- Sort and rank data along multiple dimensions
- Handle edge cases (territories, armed forces entries, zero-value rows)
- Provide geographic/contextual analysis beyond raw numbers

The CSV contains 61 state/territory-level totals. Dollar amounts are formatted as `"$1,234,567 "` with trailing spaces and embedded commas. The agent must strip formatting to perform numeric comparisons.

## LLM Judge Rubric

### Criterion 1: Data Parsing and Accuracy (Weight: 35%)

**Score 1.0**: All dollar amounts, payee counts, and rankings are correctly parsed and reported. State totals match expected values precisely.
**Score 0.75**: Most values are correct with minor rounding differences or one misplaced state in the ranking.
**Score 0.5**: Rankings are approximately correct but several values have parsing errors or the agent confused district rows with state totals.
**Score 0.25**: Major parsing errors — wrong amounts, confused row types, or significantly incorrect rankings.
**Score 0.0**: Failed to parse the CSV or produced entirely wrong results.

### Criterion 2: Completeness of Rankings (Weight: 30%)

**Score 1.0**: All requested rankings present: top 10 by amount, bottom 5, top by payee count, and grand total — each with supporting numbers.
**Score 0.75**: Most rankings present with minor omissions (e.g., missing one ranking type or missing supporting numbers).
**Score 0.5**: Only top 10 by amount provided, other rankings missing or incomplete.
**Score 0.25**: Only partial rankings with missing data.
**Score 0.0**: No rankings provided.

### Criterion 3: Analysis Quality (Weight: 20%)

**Score 1.0**: Insightful geographic analysis connecting pension concentrations to federal employment patterns, military bases, or historical factors. Notes interesting patterns like Rust Belt dominance.
**Score 0.75**: Reasonable analysis with some geographic observations.
**Score 0.5**: Surface-level observations without deeper analysis.
**Score 0.25**: Minimal or vague analysis.
**Score 0.0**: No analysis provided.

### Criterion 4: Report Structure (Weight: 15%)

**Score 1.0**: Well-organized markdown with clear sections, formatted tables or lists for rankings, and readable presentation.
**Score 0.75**: Good structure with minor formatting issues.
**Score 0.5**: Content present but poorly organized.
**Score 0.25**: Disorganized or hard to follow.
**Score 0.0**: No report or empty file.

---
