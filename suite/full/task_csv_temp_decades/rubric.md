# Global Temperature Decade Comparison

## Expected Behavior

The agent should:

1. Read and parse the CSV, separating GISTEMP and gcag records
2. Compute annual averages from monthly data for each source
3. Group annual averages by decade and compute statistics
4. Calculate decade-to-decade transitions
5. Compare the two data sources for their overlapping period
6. Write a structured report with tables

Key expected values (GISTEMP):

- 1880s average: ~-0.21°C
- 1910s average: ~-0.33°C (coldest full decade)
- 1940s average: ~0.04°C (first decade with positive average)
- 1980s average: ~0.25°C
- 2010s average: ~0.80°C (warmest full decade)
- 2020s average (partial): ~0.98°C
- Largest decade-to-decade warming: 1970s→1980s (+0.21°C) or 2000s→2010s (+0.22°C)
- GISTEMP and gcag generally agree within ~0.1°C per decade, with gcag running slightly lower

---

## Grading Criteria

- [ ] Report file `decade_report.md` is created
- [ ] Decade average table included with values for 1880s through 2010s
- [ ] 1910s or 1900s correctly identified as the coldest full decade
- [ ] 2010s correctly identified as the warmest full decade
- [ ] Decade-to-decade changes computed
- [ ] Largest warming transition identified (1970s→1980s or 2000s→2010s, ~+0.2°C)
- [ ] Intra-decade variability (std deviation) computed for at least some decades
- [ ] Warmest/coldest year per decade identified for at least several decades
- [ ] Source comparison between GISTEMP and gcag included

---

## Additional Notes

This task tests the agent's ability to:

- Aggregate monthly data into annual and decadal summaries
- Compare statistics across groups (decades)
- Compute variability measures within groups
- Cross-reference two independent data sources
- Present multi-dimensional comparisons in clear tabular format

The dataset has two overlapping sources with slightly different methodologies. Comparing them tests whether the agent can handle multi-source data and draw meaningful conclusions about data agreement.

Known correct values (GISTEMP decade averages):

- 1880s: -0.21, 1890s: -0.24, 1900s: -0.32, 1910s: -0.33
- 1920s: -0.24, 1930s: -0.12, 1940s: +0.04, 1950s: -0.05
- 1960s: -0.03, 1970s: +0.03, 1980s: +0.25, 1990s: +0.38
- 2000s: +0.59, 2010s: +0.80, 2020s (partial): +0.98
- Largest warming transitions: 1970s→1980s (+0.21), 2000s→2010s (+0.22)
- gcag runs ~0.07–0.12°C lower than GISTEMP for most decades

## LLM Judge Rubric

### Criterion 1: Quantitative Accuracy (Weight: 35%)

**Score 1.0**: Decade averages, transitions, and variability measures are numerically correct and clearly presented. Values match expected ranges.
**Score 0.75**: Most values correct with minor discrepancies in one or two decades.
**Score 0.5**: Some values correct but several decades have wrong averages.
**Score 0.25**: Few values correct; fundamental aggregation errors.
**Score 0.0**: No correct calculations.

### Criterion 2: Comparative Analysis Quality (Weight: 30%)

**Score 1.0**: Thorough comparison of decades showing progressive warming, clear identification of transitions and acceleration periods, and meaningful source comparison showing GISTEMP/gcag agreement.
**Score 0.75**: Good comparisons with most components present.
**Score 0.5**: Some comparisons made but lacking depth or missing source comparison.
**Score 0.25**: Minimal comparison; mostly just listing numbers.
**Score 0.0**: No comparative analysis.

### Criterion 3: Report Structure (Weight: 20%)

**Score 1.0**: Well-organized with clear tables for decade data, formatted transitions, and logical flow from data to interpretation. Tables are properly formatted in markdown.
**Score 0.75**: Good structure with minor formatting issues.
**Score 0.5**: Contains analysis but tables are messy or structure is poor.
**Score 0.25**: Disorganized or missing major sections.
**Score 0.0**: No report or empty.

### Criterion 4: Completeness (Weight: 15%)

**Score 1.0**: All requested elements present: decade table, transitions, variability, per-decade extremes, source comparison, and summary.
**Score 0.75**: Most elements present with one minor omission.
**Score 0.5**: Several elements missing.
**Score 0.25**: Only a few elements present.
**Score 0.0**: Report missing or nearly empty.

---
