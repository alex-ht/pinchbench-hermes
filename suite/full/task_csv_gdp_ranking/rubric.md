# World GDP Country Ranking

## Expected Behavior

The agent should:

1. Read and parse the CSV file (222 rows)
2. Sort countries by GDP descending
3. Identify the top economy: United States at $17,420.0B
4. Calculate total world GDP (~$78,285.45B)
5. Compute percentage shares for each country
6. Calculate concentration metrics (top 5, top 10, top 20 shares)
7. Identify the 15 countries with GDP above $1 trillion
8. Calculate summary statistics (mean ~$352.64B, median ~$21.52B)
9. Write a well-structured markdown report

Key expected values:

- Total world GDP: ~$78,285.45B
- #1: United States ($17,420.0B, ~22.3%)
- #2: China ($10,360.0B, ~13.2%)
- #3: Japan ($4,770.0B, ~6.1%)
- #4: Germany ($3,820.0B, ~4.9%)
- #5: France ($2,902.0B, ~3.7%)
- Top 5 share: ~50.2%
- Top 10 share: ~64.6%
- Top 20 share: ~79.2%
- Mean GDP: ~$352.64B
- Median GDP: ~$21.52B
- $1T+ club: 15 countries
- Smallest economy: Niue ($0.01B)

---

## Grading Criteria

- [ ] Report file `gdp_ranking_report.md` is created
- [ ] Top 20 economies correctly listed with #1 United States
- [ ] Bottom 10 economies correctly listed with Niue as smallest
- [ ] Summary statistics include total, mean, median, min, max
- [ ] Concentration analysis shows top 5, top 10, and top 20 shares
- [ ] $1 trillion club identified (15 countries)
- [ ] Percentage shares included for ranked countries
- [ ] Summary paragraph interpreting the distribution

---

## Additional Notes

This task tests the agent's ability to:

- Parse a simple three-column CSV file
- Sort and rank data by a numeric column
- Compute basic descriptive statistics (total, mean, median, min, max)
- Calculate derived metrics (percentage shares, concentration ratios)
- Identify threshold-based groups ($1T+ club)
- Interpret extreme distributional skew (mean >> median)

The dataset contains 222 countries and territories. Note that Sint Maarten shows a GDP of $304.1B which appears anomalous for a territory of ~40,000 people — this is a known data quirk. The data is from 2014.

Known correct values:

- 222 entries total
- Total world GDP: ~$78,285.45B
- Mean: ~$352.64B, Median: ~$21.52B
- Top 5 (US, China, Japan, Germany, France): ~50.2% of world GDP
- Top 10: ~64.6%, Top 20: ~79.2%
- 15 countries above $1 trillion
- Smallest: Niue ($0.01B), Largest: United States ($17,420.0B)

## LLM Judge Rubric

### Criterion 1: Data Accuracy (Weight: 35%)

**Score 1.0**: All rankings are correct, statistics match expected values (total ~$78,285B, mean ~$353B, median ~$21.5B), and percentage shares are accurately calculated.
**Score 0.75**: Rankings and statistics are mostly correct with minor rounding differences.
**Score 0.5**: Top economies are correct but statistics or lower rankings have errors.
**Score 0.25**: Several major errors in rankings or statistics.
**Score 0.0**: Analysis not attempted or fundamentally wrong.

### Criterion 2: Analytical Depth (Weight: 30%)

**Score 1.0**: Provides meaningful interpretation of GDP concentration (huge gap between mean and median indicating extreme skew), discusses US/China dominance, notes that most economies are small, and contextualizes the $1T club.
**Score 0.75**: Good interpretation with minor gaps.
**Score 0.5**: States facts but provides limited interpretation or insight.
**Score 0.25**: Minimal analysis beyond listing numbers.
**Score 0.0**: No analysis or interpretation provided.

### Criterion 3: Report Completeness (Weight: 20%)

**Score 1.0**: All requested sections present: top 20, bottom 10, summary stats, concentration analysis, $1T club, summary paragraph.
**Score 0.75**: Most sections present with one minor omission.
**Score 0.5**: Several sections missing.
**Score 0.25**: Only one or two sections present.
**Score 0.0**: Report missing or empty.

### Criterion 4: Presentation Quality (Weight: 15%)

**Score 1.0**: Well-formatted markdown with tables for rankings, clear headings, and organized layout. Percentage shares clearly displayed alongside GDP values.
**Score 0.75**: Good formatting with minor issues.
**Score 0.5**: Readable but poorly organized.
**Score 0.25**: Hard to follow.
**Score 0.0**: No report or unreadable.

---
