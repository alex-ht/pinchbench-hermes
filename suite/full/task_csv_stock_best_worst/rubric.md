# Apple Stock 2014 Best and Worst Days

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Calculate daily close-to-close percentage changes for all 239 day pairs
3. Sort to find the best and worst days
4. Check for clustering patterns among extreme days
5. Calculate the positive/negative day split
6. Write a well-structured markdown report

Key expected values:

- Top 5 best days:
  1. 2014-04-24: +7.40% (+$5.49)
  2. 2014-10-21: +4.78% (+$4.66)
  3. 2014-12-10: +3.83% (+$4.20)
  4. 2014-04-29: +3.65% (+$2.93)
  5. 2014-01-15: +2.84% (+$2.13)
- Top 5 worst days:
  1. 2014-01-28: -7.51% (-$5.76)
  2. 2014-12-02: -4.47% (-$5.29)
  3. 2014-09-04: -4.13% (-$4.22)
  4. 2014-12-09: -3.43% (-$3.90)
  5. 2014-09-16: -2.92% (-$2.98)

---

## Grading Criteria

- [ ] Report file `best_worst_days_report.md` is created
- [ ] Top 5 best days correctly identified with dates
- [ ] Percentage changes for best days are accurate
- [ ] Top 5 worst days correctly identified with dates
- [ ] Percentage changes for worst days are accurate
- [ ] Dollar changes shown for extreme days
- [ ] Clustering patterns discussed
- [ ] Positive vs negative day distribution included
- [ ] Summary analysis provided

---

## Additional Notes

This task tests the agent's ability to:

- Parse a two-column CSV of time-series data
- Calculate day-over-day percentage and dollar changes
- Sort and rank data to find extremes
- Identify temporal patterns and clustering in data
- Present financial analysis with proper tabular formatting

The CSV contains only adjusted closing prices (no OHLCV data), so daily changes are close-to-close only. There is no volume data in this dataset, so volume analysis is not possible (the issue description mentions volume but the data doesn't include it).

Known correct values:

- 239 daily changes from 240 trading days
- Best day: 2014-04-24 (+7.40%, +$5.49) - likely Apple earnings reaction
- Worst day: 2014-01-28 (-7.51%, -$5.76) - likely January earnings miss
- Notable clustering: Two worst days in Dec (12/02 and 12/09), two best days in Apr (4/24 and 4/29), two worst days in Sep (9/04 and 9/16)

## LLM Judge Rubric

### Criterion 1: Analytical Accuracy (Weight: 35%)

**Score 1.0**: All top 5 best and worst days are correctly identified with accurate dates, dollar changes, and percentage changes matching expected values.
**Score 0.75**: Most days are correctly identified with one or two minor errors in values or ranking.
**Score 0.5**: Several correct days identified but with notable errors in values or missing entries.
**Score 0.25**: Few correct values; significant errors in identification or calculation.
**Score 0.0**: No correct calculations or analysis not attempted.

### Criterion 2: Pattern Analysis (Weight: 25%)

**Score 1.0**: Insightful clustering analysis noting that December has two worst days close together, April has two best days close together, and September has two worst days. Connects patterns to potential market events.
**Score 0.75**: Identifies most clustering patterns with some meaningful interpretation.
**Score 0.5**: Notes some proximity of extreme days but offers limited analysis.
**Score 0.25**: Minimal pattern analysis; mostly just lists days without examining relationships.
**Score 0.0**: No clustering or pattern analysis provided.

### Criterion 3: Report Structure and Presentation (Weight: 25%)

**Score 1.0**: Report is well-organized with clear tables for best/worst days, proper formatting showing all requested columns (date, prices, change, percentage), logical flow from data to analysis.
**Score 0.75**: Report is organized and readable with minor formatting issues.
**Score 0.5**: Report contains the analysis but is poorly organized or missing column details.
**Score 0.25**: Report is disorganized or missing major sections.
**Score 0.0**: No report created or report is empty/unusable.

### Criterion 4: Context and Distribution (Weight: 15%)

**Score 1.0**: Includes positive/negative day distribution, average daily return, and contextualizes extreme days relative to the overall distribution.
**Score 0.75**: Includes distribution metrics with minor omissions.
**Score 0.5**: Some context provided but incomplete distribution data.
**Score 0.25**: Very limited contextual information.
**Score 0.0**: No distributional context provided.

---
