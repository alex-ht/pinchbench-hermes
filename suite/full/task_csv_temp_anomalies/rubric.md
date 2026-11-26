# Global Temperature Anomaly Detection

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Filter for GISTEMP records (1880–2023)
3. Identify the hottest month: September 2023 at +1.48°C
4. Identify the coldest month: January 1893 at -0.82°C
5. Calculate per-calendar-month statistics and find z-score outliers
6. Compute annual averages and rank years
7. Calculate year-over-year changes in annual averages
8. Write a structured markdown report

Key expected values:

- Hottest month (GISTEMP): 2023-09 at +1.48°C
- Coldest month (GISTEMP): 1893-01 at -0.82°C
- Top 5 warmest years: 2023 (~1.17), 2016 (~1.01), 2020 (~1.01), 2019 (~0.98), 2017 (~0.92)
- Top 5 coldest years: 1909 (~-0.49), 1904 (~-0.48), 1917 (~-0.46), 1911 (~-0.45), 1910 (~-0.44)
- Most extreme statistical outlier: 2023-09 with z-score ~3.76
- Many outliers cluster in 2015–2023, reflecting accelerating warming
- Largest year-over-year jump includes 1976→1977 (+0.28) and 2022→2023 (+0.28)

---

## Grading Criteria

- [ ] Report file `anomaly_report.md` is created
- [ ] Hottest month correctly identified as 2023-09 with value ~1.48°C
- [ ] Coldest month correctly identified as 1893-01 with value ~-0.82°C
- [ ] Top warmest years include 2023, 2016, and 2020
- [ ] Top coldest years include 1909 and 1904
- [ ] Statistical outlier analysis included with z-scores
- [ ] September 2023 identified as top outlier (z-score ~3.7–3.8)
- [ ] Year-over-year changes computed and largest swings identified
- [ ] Summary or interpretation provided

---

## Additional Notes

This task tests the agent's ability to:

- Parse a multi-source CSV and filter appropriately
- Compute per-group statistics (monthly means and standard deviations)
- Calculate z-scores to identify statistical outliers
- Rank and sort data to find extremes
- Compute year-over-year differences in aggregated data
- Present statistical findings in a clear report

The dataset contains two sources (GISTEMP and gcag) with overlapping but not identical coverage. The agent should focus on GISTEMP as instructed. The `Mean` column represents temperature anomalies relative to a baseline period, not absolute temperatures.

Known correct values (GISTEMP):

- Hottest month: September 2023 (+1.48°C)
- Coldest month: January 1893 (-0.82°C)
- Warmest year: 2023 (~1.17°C average anomaly)
- Coldest year: 1909 (~-0.49°C average anomaly)
- Most extreme z-score: September 2023 (~3.76)
- Largest YoY jump: 1976→1977 (~+0.28°C) and 2022→2023 (~+0.28°C)

## LLM Judge Rubric

### Criterion 1: Data Analysis Accuracy (Weight: 35%)

**Score 1.0**: Extreme months, warmest/coldest years, z-scores, and year-over-year changes are all numerically correct and clearly presented with specific values.
**Score 0.75**: Most values are correct with one or two minor discrepancies.
**Score 0.5**: Some values correct but several key figures wrong or missing.
**Score 0.25**: Few values correct; major calculation errors.
**Score 0.0**: No correct calculations or analysis not attempted.

### Criterion 2: Statistical Rigor (Weight: 30%)

**Score 1.0**: Properly computes per-month statistics, z-scores, identifies outliers with correct threshold, and presents results with appropriate context (e.g., explaining what z-score > 2 means).
**Score 0.75**: Z-score analysis is present and mostly correct with minor issues.
**Score 0.5**: Some statistical analysis but z-scores are missing or incorrectly computed.
**Score 0.25**: Minimal statistical analysis, mostly qualitative observations.
**Score 0.0**: No statistical analysis.

### Criterion 3: Report Structure and Interpretation (Weight: 20%)

**Score 1.0**: Well-organized markdown with clear sections for each analysis component, plus a thoughtful summary connecting the anomalies to broader temperature patterns.
**Score 0.75**: Organized report with minor structural issues; summary present but brief.
**Score 0.5**: Contains analysis but poorly organized or missing summary.
**Score 0.25**: Disorganized or missing major sections.
**Score 0.0**: No report or empty.

### Criterion 4: Completeness (Weight: 15%)

**Score 1.0**: All requested elements present: extreme months, outlier analysis with z-scores, warmest/coldest years, year-over-year changes, and summary.
**Score 0.75**: Most elements present with one minor omission.
**Score 0.5**: Several elements missing.
**Score 0.25**: Only a few elements present.
**Score 0.0**: Report missing or nearly empty.

---
