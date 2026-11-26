# World GDP Regional Analysis

## Expected Behavior

The agent should:

1. Read and parse the CSV file (222 entries)
2. Categorize each country into a region using geographic knowledge
3. Aggregate GDP by region
4. Compute percentage shares and averages
5. Identify top economies per region
6. Analyze internal regional disparity
7. Write a well-structured markdown report

Key expected values (approximate, depending on regional assignments):

- East Asia & Pacific: ~$21,000–27,000B (largest region, driven by China and Japan)
- North America: ~$20,500B (3 countries: US, Canada, Mexico)
- Europe: ~$18,000–22,000B (depends on Russia/Turkey assignment, 30–40 countries)
- South Asia: ~$2,500B (7 countries, dominated by India)
- Latin America & Caribbean: ~$4,500B (20+ countries, led by Brazil)
- Middle East & North Africa: ~$3,000–4,000B (led by Saudi Arabia)
- Sub-Saharan Africa: ~$1,700B (40+ countries, led by Nigeria)
- Central Asia & Caucasus: ~$400–500B (8 countries, led by Kazakhstan)

Top 3 regions should combine for ~75-80% of world GDP.
North America has the highest average GDP per country (~$6,800B/country with only 3 countries).
Sub-Saharan Africa has the lowest average (~$35B/country despite having the most entries).

---

## Grading Criteria

- [ ] Report file `gdp_regions_report.md` is created
- [ ] Regional GDP totals computed with percentage shares
- [ ] Top 3 economies per region listed
- [ ] Three dominant regions identified with combined share
- [ ] Average GDP per country by region analyzed
- [ ] Internal disparity ratio computed for regions
- [ ] Borderline cases noted (Russia, Turkey, etc.)
- [ ] Summary paragraph on geographic distribution

---

## Additional Notes

This task tests the agent's ability to:

- Parse a CSV file without explicit categorical labels
- Apply external geographic knowledge to categorize data
- Handle ambiguous classifications (e.g., Russia spans Europe and Asia, Turkey is transcontinental)
- Perform group-by aggregation across a self-defined categorical variable
- Compute and interpret multiple derived metrics per group
- Present complex multi-group analysis in a clear format

The dataset contains 222 entries including sovereign nations, territories, and dependencies. Some entries (e.g., Puerto Rico, Hong Kong, Macau) may be classified under their sovereign nation's region or separately. Sint Maarten's GDP of $304.1B appears anomalous.

The agent should recognize that North America has the highest average GDP per country (driven by having only 3 large economies), while Sub-Saharan Africa has the most entries but the lowest combined and average GDP. East Asia & Pacific typically emerges as the largest region by total GDP due to China and Japan.

## LLM Judge Rubric

### Criterion 1: Regional Classification Accuracy (Weight: 25%)

**Score 1.0**: Countries are assigned to sensible regions. The 8 regions cover all or nearly all 222 entries. Borderline cases (Russia, Turkey, Cyprus) are acknowledged and justified. Small territories are handled reasonably.
**Score 0.75**: Most assignments are correct, with a few misplacements and some acknowledgment of borderline cases.
**Score 0.5**: Generally correct but missing significant countries or placing several in wrong regions.
**Score 0.25**: Many misassignments or large gaps in coverage.
**Score 0.0**: Classification not attempted or fundamentally wrong.

### Criterion 2: Quantitative Analysis (Weight: 30%)

**Score 1.0**: Regional totals, percentages, averages, and disparity ratios are all computed correctly. Numbers are internally consistent (percentages sum to ~100%, totals match world GDP).
**Score 0.75**: Most calculations correct with minor discrepancies.
**Score 0.5**: Some calculations correct but noticeable errors or missing metrics.
**Score 0.25**: Major calculation errors.
**Score 0.0**: No calculations attempted.

### Criterion 3: Analytical Depth (Weight: 25%)

**Score 1.0**: Provides meaningful insights about global GDP distribution — why North America leads in average (only 3 large economies), why Sub-Saharan Africa has low averages (many small economies), how East Asia's total is driven by China/Japan, and what disparity ratios reveal about regional economic structure.
**Score 0.75**: Good insights with minor gaps.
**Score 0.5**: Basic observations without deeper interpretation.
**Score 0.25**: Superficial analysis.
**Score 0.0**: No analysis provided.

### Criterion 4: Completeness and Presentation (Weight: 20%)

**Score 1.0**: All requested sections present, well-formatted tables or lists, clear headings, and logical flow. Top 3 per region, averages, disparity, dominant regions, and summary all included.
**Score 0.75**: Most sections present with good formatting.
**Score 0.5**: Several sections missing or poorly formatted.
**Score 0.25**: Minimal content.
**Score 0.0**: Report missing or empty.

---
