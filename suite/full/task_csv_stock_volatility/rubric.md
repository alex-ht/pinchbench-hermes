# Apple Stock 2014 Volatility Analysis

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Calculate daily percentage returns as `(price_today - price_yesterday) / price_yesterday * 100`
3. Compute the standard deviation of daily returns (~1.47%)
4. Annualize the volatility (~23.35%)
5. Identify the top 5 most volatile days by absolute daily percentage change
6. Compute quarterly standard deviations to compare volatility across the year
7. Write a well-structured markdown report

Key expected values:

- Daily return std dev: ~1.47%
- Annualized volatility: ~23.35%
- Top 5 most volatile days (by absolute % change):
  1. 2014-01-28: -7.51%
  2. 2014-04-24: +7.40%
  3. 2014-10-21: +4.78%
  4. 2014-12-02: -4.47%
  5. 2014-09-04: -4.13%
- Quarterly std dev: Q1 ~1.58%, Q2 ~1.39%, Q3 ~1.30%, Q4 ~1.64%

---

## Grading Criteria

- [ ] Report file `volatility_report.md` is created
- [ ] Daily return standard deviation correctly calculated (~1.47%)
- [ ] Annualized volatility correctly calculated (~23%)
- [ ] Top 5 most volatile days identified with correct dates
- [ ] Daily percentage changes shown for volatile days
- [ ] Quarterly volatility breakdown included
- [ ] Average daily return or average absolute change included
- [ ] Summary interpretation of volatility patterns provided

---

## Additional Notes

This task tests the agent's ability to:

- Parse a two-column CSV of time-series data
- Calculate financial volatility metrics (returns, standard deviation)
- Perform annualization of volatility
- Segment data by time period (quarters) for comparison
- Identify outlier days in a dataset
- Interpret statistical results in a financial context

The CSV contains only adjusted closing prices (no OHLCV data), so volatility is measured via close-to-close returns only. There are 240 trading days (239 daily returns) from 2014-01-02 to 2014-12-12.

Known correct values:

- 239 daily returns from 240 trading days
- Average daily return: ~0.158%
- Std dev of daily returns: ~1.47%
- Annualized volatility: ~23.35% (daily std * sqrt(252))
- Most volatile day: 2014-01-28 (-7.51%)
- Quarterly std devs: Q1 ~1.58%, Q2 ~1.39%, Q3 ~1.30%, Q4 ~1.64%

## LLM Judge Rubric

### Criterion 1: Analytical Accuracy (Weight: 35%)

**Score 1.0**: All volatility metrics are correctly computed: daily std dev (~1.47%), annualized volatility (~23%), top volatile days match expected values, and quarterly breakdowns are accurate.
**Score 0.75**: Most metrics are correct with one or two minor numerical discrepancies.
**Score 0.5**: Some metrics are correct but several key figures are wrong or the methodology is partially incorrect.
**Score 0.25**: Few metrics are correct; major calculation errors or wrong methodology present.
**Score 0.0**: No correct calculations or analysis not attempted.

### Criterion 2: Volatility Interpretation (Weight: 30%)

**Score 1.0**: Provides meaningful interpretation of volatility patterns, explains what quarterly differences might mean, connects high-volatility days to potential market events (earnings, product launches), and contextualizes the annualized volatility figure.
**Score 0.75**: Good interpretation with some meaningful context about patterns and possible causes.
**Score 0.5**: Basic interpretation that identifies patterns but offers limited insight into causes or implications.
**Score 0.25**: Minimal interpretation; mostly just presents numbers without context.
**Score 0.0**: No interpretation provided or completely incorrect analysis.

### Criterion 3: Report Structure and Presentation (Weight: 20%)

**Score 1.0**: Report is well-organized with clear sections, uses tables for volatile days and quarterly data, includes proper formatting, and flows logically.
**Score 0.75**: Report is organized and readable with minor formatting issues.
**Score 0.5**: Report contains the analysis but is poorly organized or hard to follow.
**Score 0.25**: Report is disorganized or missing major sections.
**Score 0.0**: No report created or report is empty/unusable.

### Criterion 4: Completeness (Weight: 15%)

**Score 1.0**: All requested elements are present: daily std dev, annualized volatility, top 5 volatile days, average metric, quarterly comparison, and summary.
**Score 0.75**: Most requested elements are present with one or two minor omissions.
**Score 0.5**: Several requested elements are missing.
**Score 0.25**: Only a few requested elements are present.
**Score 0.0**: Report is missing or nearly empty.

---
