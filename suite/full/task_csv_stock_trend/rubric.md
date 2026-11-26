# Apple Stock 2014 Trend Analysis

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Compute the starting price ($77.45 on 2014-01-02) and ending price ($110.03 on 2014-12-12)
3. Calculate the overall percentage change (~42.07%)
4. Determine the overall trend is bullish (significant upward movement)
5. Compute monthly average prices showing the upward trajectory
6. Identify the longest consecutive up streak (9 days, 2014-08-11 to 2014-08-21)
7. Identify the longest consecutive down streak (5 days, 2014-01-27 to 2014-01-31)
8. Note key trend shifts (e.g., the January dip, the April breakout, the steady climb from May through year end)
9. Write a well-structured markdown report

Key expected values:

- Starting price: ~$77.45 (2014-01-02)
- Ending price: ~$110.03 (2014-12-12)
- Overall change: ~42.07%
- Trend: Bullish
- Longest up streak: 9 days (2014-08-11 to 2014-08-21)
- Longest down streak: 5 days (2014-01-27 to 2014-01-31)

---

## Grading Criteria

- [ ] Report file `stock_trend_report.md` is created
- [ ] Overall trend correctly identified as bullish/upward
- [ ] Starting price correctly reported (~$77.45)
- [ ] Ending price correctly reported (~$110.03)
- [ ] Percentage change correctly calculated (~42%)
- [ ] Monthly average prices or monthly breakdown included
- [ ] Longest up streak identified (approximately 9 consecutive days in August)
- [ ] Longest down streak identified (approximately 5 consecutive days in late January)
- [ ] Key trend periods or notable movements described

---

## Additional Notes

This task tests the agent's ability to:

- Parse a simple two-column CSV file
- Perform time-series analysis on stock price data
- Identify trends and patterns in sequential data
- Calculate streaks and sustained movements
- Present financial analysis in a clear, structured report

The CSV contains only adjusted closing prices (no OHLCV data), so analysis must be based on close-to-close price changes. There are 240 trading days from 2014-01-02 to 2014-12-12.

Known correct values:

- 240 trading days
- Start: $77.45 (2014-01-02), End: $110.03 (2014-12-12)
- Overall change: +42.07%
- Longest up streak: 9 days (2014-08-11 to 2014-08-21)
- Longest down streak: 5 days (2014-01-27 to 2014-01-31)
- Notable periods: January sell-off, April earnings breakout, steady summer climb, November/December highs

## LLM Judge Rubric

### Criterion 1: Data Analysis Accuracy (Weight: 35%)

**Score 1.0**: All computed values (starting/ending prices, percentage change, streaks) are numerically correct and clearly presented.
**Score 0.75**: Most values are correct with one or two minor numerical discrepancies.
**Score 0.5**: Some values are correct but several key figures are wrong or missing.
**Score 0.25**: Few values are correct; major calculation errors present.
**Score 0.0**: No correct calculations or analysis not attempted.

### Criterion 2: Trend Identification Quality (Weight: 30%)

**Score 1.0**: Correctly identifies the bullish trend, provides detailed description of trend periods (January dip, April breakout, summer rally, fall continuation), and notes key inflection points with specific dates.
**Score 0.75**: Correctly identifies the bullish trend and describes most major trend periods with reasonable detail.
**Score 0.5**: Identifies the overall direction but provides limited analysis of sub-periods or key shifts.
**Score 0.25**: Vague or partially incorrect trend identification with minimal supporting detail.
**Score 0.0**: Fails to identify the trend or provides completely incorrect analysis.

### Criterion 3: Report Structure and Presentation (Weight: 20%)

**Score 1.0**: Report is well-organized with clear markdown sections, includes tables or formatted data for monthly prices, and presents information in a logical flow from summary to detail.
**Score 0.75**: Report is organized and readable with minor formatting issues.
**Score 0.5**: Report contains the analysis but is poorly organized or hard to follow.
**Score 0.25**: Report is disorganized or missing major sections.
**Score 0.0**: No report created or report is empty/unusable.

### Criterion 4: Completeness (Weight: 15%)

**Score 1.0**: All requested elements are present: overall trend, start/end prices, percentage change, monthly breakdown, up/down streaks, sustained movements, and summary.
**Score 0.75**: Most requested elements are present with one or two minor omissions.
**Score 0.5**: Several requested elements are missing.
**Score 0.25**: Only a few requested elements are present.
**Score 0.0**: Report is missing or nearly empty.

---
