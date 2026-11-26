# Global Temperature Trend Analysis

## Expected Behavior

The agent should:

1. Read and parse the CSV, filtering for GISTEMP
2. Compute annual averages from monthly data (using only years with all 12 months)
3. Fit linear regressions to determine warming rates
4. Compare pre-1950 and post-1950 trends to show acceleration
5. Find coldest and warmest 10-year stretches
6. Identify milestone years
7. Write a structured report

Key expected values:

- Full-period linear trend: ~0.08°C/decade (slope ~0.008°C/year)
- Pre-1950 trend: ~0.04°C/decade
- Post-1950 trend: ~0.15°C/decade (roughly 4× faster than pre-1950)
- Warmest decade: 2010s (~0.80°C average) or partial 2020s
- Coldest decade: 1900s (~-0.32°C) or 1910s (~-0.33°C)
- First year exceeding +0.5°C annual average: 1998 (~0.61°C)
- First year exceeding +1.0°C annual average: 2016 (~1.01°C)
- Recent decade (2014–2023) vs earliest decade (1880–1889): difference of ~1.0°C

---

## Grading Criteria

- [ ] Report file `trend_report.md` is created
- [ ] Overall warming rate approximately 0.07–0.09°C per decade reported
- [ ] Pre-1950 warming rate computed (~0.03–0.05°C/decade)
- [ ] Post-1950 warming rate computed (~0.14–0.17°C/decade)
- [ ] Acceleration noted (post-1950 rate significantly faster than pre-1950)
- [ ] First year exceeding +0.5°C identified (1998 or close)
- [ ] First year exceeding +1.0°C identified (2015 or 2016)
- [ ] Decade comparison between recent and earliest decades included
- [ ] Summary or conclusion provided

---

## Additional Notes

This task tests the agent's ability to:

- Compute linear regression on time-series data
- Split data into periods and compare trends
- Identify threshold crossings in sequential data
- Compare aggregated statistics across time periods
- Synthesize quantitative findings into a coherent narrative

The warming rate computation requires fitting a line to annual average anomalies. The agent must handle the YYYY-MM date format, aggregate to annual means, and correctly compute slopes.

Known correct values (GISTEMP):

- Full-period slope: ~0.008°C/year (~0.08°C/decade), R² ~0.77
- Pre-1950 slope: ~0.004°C/year (~0.04°C/decade)
- Post-1950 slope: ~0.015°C/year (~0.15°C/decade)
- Coldest decade by average: 1910s (~-0.33°C)
- Warmest full decade: 2010s (~0.80°C)
- First year > +0.5°C: 1998 (~0.61°C)
- First year > +1.0°C: 2016 (~1.01°C)
- 2014–2023 average: ~0.96°C; 1880–1889 average: ~-0.21°C; difference: ~1.17°C

## LLM Judge Rubric

### Criterion 1: Quantitative Accuracy (Weight: 35%)

**Score 1.0**: Linear regression slopes, decade rates, and milestone years are all numerically correct and clearly stated with units.
**Score 0.75**: Most values correct with one or two minor errors in less critical figures.
**Score 0.5**: Some values correct but key figures (overall rate, milestone years) are wrong.
**Score 0.25**: Few values correct; fundamental calculation errors.
**Score 0.0**: No correct calculations.

### Criterion 2: Trend Analysis Depth (Weight: 30%)

**Score 1.0**: Clearly demonstrates warming acceleration with quantitative comparison of pre- and post-1950 rates. Identifies milestone crossings with correct years. Provides meaningful decade comparisons showing the magnitude of recent warming.
**Score 0.75**: Good acceleration analysis with most components present and accurate.
**Score 0.5**: Mentions acceleration but lacks quantitative backing or misses key components.
**Score 0.25**: Superficial trend description without quantitative analysis.
**Score 0.0**: No trend analysis.

### Criterion 3: Report Quality (Weight: 20%)

**Score 1.0**: Well-structured markdown with clear sections, appropriate use of tables or formatted numbers, and a coherent narrative connecting the different analyses.
**Score 0.75**: Good structure with minor formatting or organizational issues.
**Score 0.5**: Contains the analysis but hard to follow or poorly formatted.
**Score 0.25**: Disorganized or missing major sections.
**Score 0.0**: No report or empty.

### Criterion 4: Completeness (Weight: 15%)

**Score 1.0**: All requested elements present: overall trend, split-period analysis, coldest/warmest stretches, milestone crossings, decade comparison, and summary.
**Score 0.75**: Most elements present with one minor omission.
**Score 0.5**: Several elements missing.
**Score 0.25**: Only a few elements present.
**Score 0.0**: Report missing or nearly empty.

---
