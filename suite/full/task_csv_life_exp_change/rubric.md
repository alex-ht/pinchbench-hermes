# Life Expectancy Change Over Time

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Compute global averages per year: 1952 (49.058), 1957 (51.507), 1962 (53.609), 1967 (55.678), 1972 (57.647), 1977 (59.570), 1982 (61.533), 1987 (63.213), 1992 (64.160), 1997 (65.015), 2002 (65.695), 2007 (67.007)
3. Compute continent averages showing Europe/Oceania at top, Africa at bottom, with Asia making the biggest gains
4. Identify top 10 improvers: Oman (+38.062), Vietnam (+33.837), Indonesia (+33.182), Saudi Arabia (+32.902), Libya (+31.229), Korea Rep. (+31.170), Nicaragua (+30.585), West Bank and Gaza (+30.262), Yemen Rep. (+30.150), Gambia (+29.448)
5. Identify bottom 10: Norway (+7.526), Congo Dem. Rep. (+7.319), Liberia (+7.198), Rwanda (+6.242), South Africa (+4.330), Botswana (+3.106), Lesotho (+0.454), Zambia (+0.346), Swaziland (-1.794), Zimbabwe (-4.964)
6. Analyze convergence/divergence: note that the gap between highest (Oceania/Europe) and lowest (Africa) continent averages persisted and may have widened slightly in the 1990s-2000s due to HIV/AIDS

Key expected values:

- Global average 1952: ~49.06, 2007: ~67.01
- Overall global gain: ~17.95 years
- Biggest improver: Oman (+38.062, from 37.578 to 75.640)
- Biggest decliner: Zimbabwe (-4.964, from 48.451 to 43.487)
- Only 2 countries had net negative change 1952-2007: Swaziland (-1.794), Zimbabwe (-4.964)

---

## Grading Criteria

- [ ] Report file `life_exp_change.md` is created
- [ ] Global average life expectancy computed for each year (or most years)
- [ ] Global upward trend correctly described (~49 to ~67 over 55 years)
- [ ] Continent-level trends computed and compared
- [ ] Top improvers identified with Oman as #1 (+38 years)
- [ ] Slowest improvers / decliners identified
- [ ] Zimbabwe and Swaziland identified as only countries with net decline
- [ ] Convergence/divergence analysis included
- [ ] Summary with key takeaways provided

---

## Additional Notes

This task tests the agent's ability to:

- Compute aggregated statistics across multiple grouping dimensions (year, continent)
- Identify extremes in change over time rather than absolute values
- Analyze convergence/divergence patterns in multi-group time series
- Distinguish between countries that improved, stagnated, and declined
- Synthesize findings across multiple levels of analysis into a coherent narrative

The Gapminder dataset is particularly well-suited for this analysis because it captures both the global health revolution (average life expectancy rose ~18 years) and its failures (HIV/AIDS devastating southern Africa, wars causing dramatic drops).

Known correct values:

- Global average: 49.058 (1952) → 67.007 (2007), gain of ~17.95 years
- Biggest gain: Oman +38.062 (37.578 → 75.640)
- Only net decliners: Zimbabwe -4.964 (48.451 → 43.487), Swaziland -1.794 (41.407 → 39.613)
- Africa continent average: 39.136 (1952) → 54.806 (2007), gain of ~15.67
- Europe continent average: 64.409 (1952) → 77.649 (2007), gain of ~13.24
- Asia continent average: 46.314 (1952) → 70.728 (2007), gain of ~24.41 (largest continent gain)

## LLM Judge Rubric

### Criterion 1: Data Analysis Accuracy (Weight: 35%)

**Score 1.0**: All computed values are correct — global averages match the data, top/bottom improvers correctly identified with accurate magnitudes, continent trends accurate.
**Score 0.75**: Most values correct with one or two minor numerical errors.
**Score 0.5**: General trends correct but several specific values are wrong or missing.
**Score 0.25**: Major calculation errors or most values incorrect.
**Score 0.0**: No correct calculations.

### Criterion 2: Trend Analysis Depth (Weight: 30%)

**Score 1.0**: Comprehensive analysis at global, continent, and country level. Notes the slowdown in global gains post-1990, Africa's stalled progress due to HIV/AIDS, Asia's dramatic catch-up, and the few countries that went backward. Discusses convergence/divergence between continents.
**Score 0.75**: Good multi-level analysis but missing one dimension or lacking detail on causes.
**Score 0.5**: Basic trend description at one or two levels without much depth.
**Score 0.25**: Superficial analysis with little insight.
**Score 0.0**: No trend analysis.

### Criterion 3: Comparative Insight (Weight: 20%)

**Score 1.0**: Effectively contrasts top improvers vs decliners, explains why Middle Eastern/Asian countries improved most (starting from low base, rapid development) while southern African countries declined (HIV/AIDS). Notes that Norway's small gain (+7.5) is because it already started high (72.7 in 1952).
**Score 0.75**: Good comparisons but missing some nuance.
**Score 0.5**: Some comparison attempted but lacks depth.
**Score 0.25**: Minimal comparative analysis.
**Score 0.0**: No comparison between groups.

### Criterion 4: Completeness and Presentation (Weight: 15%)

**Score 1.0**: All requested elements present (global trend, continent trends, top improvers, decliners, convergence analysis, summary), well-organized with tables or formatted data.
**Score 0.75**: Most elements present with good organization.
**Score 0.5**: Several elements missing or poorly organized.
**Score 0.25**: Incomplete or disorganized.
**Score 0.0**: Report missing or unusable.

---
