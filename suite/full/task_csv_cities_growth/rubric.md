# US Cities Geographic Distribution Analysis

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Compute weighted and unweighted geographic centroids
3. Find extreme locations using lat/lon columns
4. Bin cities by latitude and compute per-band statistics
5. Split by longitude and compare halves
6. Calculate per-state geographic extent

Key expected values:

- Population-weighted centroid: approximately (36.99°N, 96.51°W)
- Unweighted centroid: approximately (37.34°N, 96.48°W)
- Northernmost: Anchorage, Alaska (61.22°N)
- Southernmost: Honolulu, Hawaii (21.31°N)
- Easternmost: Portland, Maine (70.26°W)
- Westernmost: Honolulu, Hawaii (157.86°W)
- Most cities in a latitude band: 40-45°N (316 cities)
- Most total population in a band: 30-35°N (38,580,127)
- East of 95°W: 546 cities, pop ~67,016,952
- West of 95°W: 454 cities, pop ~64,115,491

---

## Grading Criteria

- [ ] Report file `cities_geographic_report.md` is created
- [ ] Population-weighted centroid calculated (approximately 37°N, 96-97°W)
- [ ] Unweighted centroid calculated and compared to weighted
- [ ] All four geographic extremes correctly identified
- [ ] Latitude band analysis with city counts and populations
- [ ] East-West split comparison included
- [ ] State geographic spread calculated for qualifying states
- [ ] Key insights drawn from the geographic patterns
- [ ] Report is well-structured with clear sections

---

## Additional Notes

This task tests the agent's ability to:

- Work with geographic coordinates (latitude/longitude)
- Calculate weighted and unweighted averages
- Bin continuous data into discrete ranges
- Split data along a dividing line and compare halves
- Calculate per-group spread/range metrics
- Interpret geographic patterns from numeric analysis

The dataset contains lat/lon coordinates for all 1,000 cities. Hawaii (Honolulu) is an outlier as both the southernmost and westernmost city. Alaska (Anchorage) is the northernmost. The contiguous US cities span roughly 25°N to 48°N latitude and 70°W to 122°W longitude.

Known correct values:

- Population-weighted centroid: ~(36.99°N, 96.51°W)
- Unweighted centroid: ~(37.34°N, 96.48°W)
- Extremes: Anchorage (N), Honolulu (S+W), Portland ME (E)
- 40-45°N band: 316 cities (most); 30-35°N band: 38,580,127 pop (most)
- East of 95°W: 546 cities / 67.0M pop; West: 454 cities / 64.1M pop

## LLM Judge Rubric

### Criterion 1: Analytical Accuracy (Weight: 35%)

**Score 1.0**: Centroid calculations are correct, extremes correctly identified (including Honolulu as both southernmost and westernmost), latitude bands match expected counts, and east-west split is accurate.
**Score 0.75**: Most calculations correct with one or two minor errors.
**Score 0.5**: Some correct but several key calculations wrong.
**Score 0.25**: Major errors in geographic calculations.
**Score 0.0**: No correct analysis.

### Criterion 2: Insight Quality (Weight: 30%)

**Score 1.0**: Draws meaningful conclusions from the data — e.g., population is concentrated in the 30-45°N corridor, the slight southward shift of the population-weighted centroid compared to unweighted, the rough east-west population balance, and how Hawaii/Alaska skew the geographic extremes.
**Score 0.75**: Good insights on most sections.
**Score 0.5**: Some observations but misses major patterns.
**Score 0.25**: Mostly raw numbers.
**Score 0.0**: No interpretation.

### Criterion 3: Completeness (Weight: 20%)

**Score 1.0**: All five requested analyses present with thorough treatment.
**Score 0.75**: All sections present with minor gaps.
**Score 0.5**: Some sections missing.
**Score 0.25**: Most sections missing.
**Score 0.0**: Report missing or empty.

### Criterion 4: Report Structure (Weight: 15%)

**Score 1.0**: Well-organized with clear sections, tables for band data, and logical flow.
**Score 0.75**: Good organization with minor issues.
**Score 0.5**: Contains analysis but poorly organized.
**Score 0.25**: Hard to follow.
**Score 0.0**: No report or unusable.

---
