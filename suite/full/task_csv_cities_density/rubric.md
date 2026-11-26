# US Cities Population Concentration by State

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Group data by state and compute per-state metrics
3. Calculate concentration ratios and dominance percentages
4. Identify patterns in how population is distributed across cities within states
5. Create regional groupings and comparisons

Key expected values:

- Distinct states/territories: 48 (47 states + DC)
- Highest avg pop per city: DC (646,449 — only 1 city), then New York (584,314 with 17 cities)
- Lowest avg pop per city: Vermont (42,284 — 1 city), West Virginia (~50,000 with 2 cities)
- Most cities: California (212), Texas (83), Florida (73)
- States with only 1 city: DC, Hawaii, Alaska, Vermont, Maine (depending on exact count)
- California's largest city (LA at 3,884,307) is ~13.9% of CA's total dataset population (27,910,620)
- New York state: NYC (8,405,837) is ~84.6% of state's dataset total (9,933,332) — extreme dominance

---

## Grading Criteria

- [ ] Report file `cities_density_report.md` is created
- [ ] Average population per city calculated and ranked by state
- [ ] New York state identified as having high concentration (NYC dominance)
- [ ] Single-city dominance percentages calculated for qualifying states
- [ ] Number of distinct states/territories correctly reported (~48)
- [ ] States with fewest cities identified
- [ ] Population inequality ratios calculated for qualifying states
- [ ] Regional groupings created and compared
- [ ] Report is well-structured with clear sections

---

## Additional Notes

This task tests the agent's ability to:

- Group-by operations on categorical data (state)
- Calculate derived metrics (averages, percentages, ratios)
- Identify outliers and patterns within grouped data
- Create meaningful regional groupings from state-level data
- Analyze inequality/distribution within subgroups
- Synthesize multiple metrics into coherent insights

The dataset has no area or density columns — the "density" concept here is about population concentration patterns, not geographic density per square mile. The agent should work with what's available (population counts and city counts per state).

Known correct values:

- 48 distinct state/territory entries (47 states + DC)
- California: 212 cities, most in dataset
- NYC represents ~84.6% of New York state's dataset population
- DC, Hawaii, Alaska, Vermont, Maine each have only 1 city
- Average city population ranges from ~42,284 (Vermont) to ~646,449 (DC)

## LLM Judge Rubric

### Criterion 1: Analytical Accuracy (Weight: 35%)

**Score 1.0**: All concentration metrics, dominance percentages, and ratios are correctly calculated. State groupings and counts are accurate.
**Score 0.75**: Most metrics correct with one or two minor errors.
**Score 0.5**: Some metrics correct but several key calculations wrong.
**Score 0.25**: Major errors in most calculations.
**Score 0.0**: No correct analysis.

### Criterion 2: Insight Quality (Weight: 30%)

**Score 1.0**: Identifies key patterns like NYC's extreme dominance in New York state, California's distributed population, single-city states at the margins, and meaningful regional differences. Draws conclusions about what the patterns mean.
**Score 0.75**: Good pattern identification with most key insights.
**Score 0.5**: Some observations but misses major patterns.
**Score 0.25**: Mostly raw numbers with little interpretation.
**Score 0.0**: No insights or patterns identified.

### Criterion 3: Completeness (Weight: 20%)

**Score 1.0**: All five requested sections present with thorough analysis in each.
**Score 0.75**: All sections present with minor gaps.
**Score 0.5**: Some sections missing.
**Score 0.25**: Most sections missing.
**Score 0.0**: Report missing or empty.

### Criterion 4: Report Structure (Weight: 15%)

**Score 1.0**: Well-organized with clear sections, appropriate tables, and logical flow from concentration metrics to insights.
**Score 0.75**: Good organization with minor formatting issues.
**Score 0.5**: Contains analysis but poorly structured.
**Score 0.25**: Hard to follow.
**Score 0.0**: No report or unusable.

---
