# Life Expectancy Country Ranking

## Expected Behavior

The agent should:

1. Read and parse the CSV file (1704 rows, 142 countries, 12 time points)
2. Filter to 2007 data and sort by life expectancy
3. Identify the top 10: Japan (82.603), Hong Kong China (82.208), Iceland (81.757), Switzerland (81.701), Australia (81.235), Spain (80.941), Sweden (80.884), Israel (80.745), France (80.657), Canada (80.653)
4. Identify the bottom 10: Swaziland (39.613), Mozambique (42.082), Zambia (42.384), Sierra Leone (42.568), Lesotho (42.592), Angola (42.731), Zimbabwe (43.487), Afghanistan (43.828), Central African Republic (44.741), Liberia (45.678)
5. Compute continent averages: Africa (~54.806), Americas (~73.608), Asia (~70.728), Europe (~77.649), Oceania (~80.719)
6. Compare 1952 vs 2007 rankings showing how they shifted
7. Note that all bottom 10 countries in 2007 are African except Afghanistan

Key expected values:

- #1 in 2007: Japan (82.603)
- #142 (last) in 2007: Swaziland (39.613)
- Highest continent avg: Oceania (~80.72)
- Lowest continent avg: Africa (~54.81)
- Range in 2007: 82.603 - 39.613 = 42.99 years

---

## Grading Criteria

- [ ] Report file `life_exp_ranking.md` is created
- [ ] Top 10 countries in 2007 correctly listed with life expectancy values
- [ ] Japan correctly identified as #1 (82.603)
- [ ] Bottom 10 countries in 2007 correctly listed
- [ ] Swaziland correctly identified as lowest (39.613)
- [ ] Continent averages computed and reported
- [ ] Africa identified as having the lowest continent average
- [ ] Historical comparison (1952 vs 2007) included
- [ ] Summary of patterns provided

---

## Additional Notes

This task tests the agent's ability to:

- Parse a multi-column CSV with 1704 rows
- Filter, sort, and rank data by a specific column
- Group and aggregate data by category (continent)
- Compare data across time periods
- Identify and articulate patterns in ranked data

The dataset is the classic Gapminder data covering 142 countries from 1952-2007 with population, continent, life expectancy, and GDP per capita. Only the life expectancy column is relevant for this task.

Known correct values:

- 142 countries, 12 time points (1952-2007, every 5 years), 1704 total rows
- 2007 #1: Japan (82.603), #2: Hong Kong China (82.208)
- 2007 last: Swaziland (39.613), second-to-last: Mozambique (42.082)
- 2007 continent averages: Africa 54.806, Americas 73.608, Asia 70.728, Europe 77.649, Oceania 80.719

## LLM Judge Rubric

### Criterion 1: Ranking Accuracy (Weight: 35%)

**Score 1.0**: Top 10 and bottom 10 countries correctly identified with accurate life expectancy values. All values match the dataset.
**Score 0.75**: Most rankings are correct with one or two countries out of place or minor numerical errors.
**Score 0.5**: General direction is right (correct countries in top/bottom) but several specific ranks or values are wrong.
**Score 0.25**: Some correct countries identified but rankings are mostly wrong or incomplete.
**Score 0.0**: Rankings not attempted or completely incorrect.

### Criterion 2: Analytical Depth (Weight: 30%)

**Score 1.0**: Includes continent averages, historical comparison, and insightful pattern analysis. Notes key observations like Africa dominating the bottom rankings, the 43-year gap between highest and lowest, and how rankings shifted from 1952 to 2007.
**Score 0.75**: Includes most analytical elements with good observations but missing one component.
**Score 0.5**: Basic analysis present but lacks depth — missing either continent averages, historical comparison, or pattern analysis.
**Score 0.25**: Minimal analysis beyond listing countries.
**Score 0.0**: No analysis beyond raw numbers.

### Criterion 3: Report Structure and Presentation (Weight: 20%)

**Score 1.0**: Well-organized markdown with clear sections, formatted tables or lists for rankings, and logical flow from overview to detail.
**Score 0.75**: Good organization with minor formatting issues.
**Score 0.5**: Content present but poorly organized.
**Score 0.25**: Disorganized or hard to follow.
**Score 0.0**: No report or unusable output.

### Criterion 4: Completeness (Weight: 15%)

**Score 1.0**: All requested elements present: top 10, bottom 10, continent averages, historical comparison, and summary.
**Score 0.75**: Most elements present with one minor omission.
**Score 0.5**: Several requested elements missing.
**Score 0.25**: Only partially complete.
**Score 0.0**: Report missing or nearly empty.

---
