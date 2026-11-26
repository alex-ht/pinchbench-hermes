# US Cities Population Ranking

## Expected Behavior

The agent should:

1. Read and parse the CSV file (1,000 data rows, 5 columns)
2. Sort cities by population to find rankings
3. Compute aggregate statistics
4. Group by state for state-level rankings
5. Create population distribution brackets
6. Write a well-structured markdown report

Key expected values:

- #1 city: New York, New York — 8,405,837
- #2: Los Angeles, California — 3,884,307
- #3: Chicago, Illinois — 2,718,782
- #4: Houston, Texas — 2,195,914
- #5: Philadelphia, Pennsylvania — 1,553,165
- Smallest city in dataset: Panama City, Florida — 36,877
- Total population: 131,132,443
- Mean population: ~131,132
- Median population: ~68,224
- Top state by total pop: California (212 cities, 27,910,620)
- Cities with population > 1M: 10
- Cities >= 500k: 34

---

## Grading Criteria

- [ ] Report file `cities_ranking_report.md` is created
- [ ] Top 10 cities correctly identified with New York as #1
- [ ] Bottom 10 cities listed with Panama City, FL as the smallest
- [ ] Total population correctly reported (~131,132,443)
- [ ] Mean population correctly calculated (~131,132)
- [ ] Median population correctly calculated (~68,224)
- [ ] Top states by total population listed with California as #1
- [ ] Population distribution brackets included
- [ ] Report is well-structured with clear sections

---

## Additional Notes

This task tests the agent's ability to:

- Parse a CSV file with 1,000 rows
- Sort and rank data by a numeric column
- Compute basic descriptive statistics (sum, mean, median)
- Group data by a categorical column (State) and aggregate
- Create meaningful population distribution brackets
- Present ranked data in a clear report format

The dataset contains the top 1,000 US cities by population. The smallest city (Panama City, FL at 36,877) still represents a significant population, so all bracket analysis should account for this floor.

Known correct values:

- 1,000 cities across 47 states + DC
- Top city: New York (8,405,837), 2nd: Los Angeles (3,884,307)
- Smallest: Panama City, FL (36,877)
- Total: 131,132,443 | Mean: ~131,132 | Median: ~68,224
- California leads with 212 cities and 27,910,620 total population
- Texas is 2nd with 83 cities and 14,836,230 total population

## LLM Judge Rubric

### Criterion 1: Data Accuracy (Weight: 35%)

**Score 1.0**: All rankings, totals, means, medians, and state aggregations are numerically correct.
**Score 0.75**: Most values correct with one or two minor numerical errors.
**Score 0.5**: Some values correct but several key figures are wrong.
**Score 0.25**: Major calculation errors across multiple metrics.
**Score 0.0**: No correct calculations or analysis not attempted.

### Criterion 2: Completeness (Weight: 30%)

**Score 1.0**: All requested elements present: top 10, bottom 10, total/mean/median, state rankings, and distribution brackets.
**Score 0.75**: Most elements present with one minor omission.
**Score 0.5**: Several requested elements missing.
**Score 0.25**: Only a few elements present.
**Score 0.0**: Report missing or nearly empty.

### Criterion 3: Report Quality (Weight: 20%)

**Score 1.0**: Well-organized markdown with clear sections, tables for rankings, and logical flow.
**Score 0.75**: Organized and readable with minor formatting issues.
**Score 0.5**: Contains analysis but poorly organized.
**Score 0.25**: Disorganized or hard to follow.
**Score 0.0**: No report or unusable.

### Criterion 4: Insight Quality (Weight: 15%)

**Score 1.0**: Goes beyond raw numbers to note patterns — e.g., California's dominance, the wide gap between #1 and #2, the long tail of smaller cities.
**Score 0.75**: Some observations about patterns in the data.
**Score 0.5**: Mostly raw numbers with minimal interpretation.
**Score 0.25**: Pure numbers with no commentary.
**Score 0.0**: No analysis attempted.

---
