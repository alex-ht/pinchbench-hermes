# US Cities Multi-Criteria Filtering

## Expected Behavior

The agent should:

1. Read and parse the CSV file
2. Apply each filter correctly using column values
3. Perform aggregations on filtered subsets
4. Present results clearly for each section

Key expected values:

- California cities ≥ 200k: 21 cities (Los Angeles at top with 3,884,307; Moreno Valley at bottom with 201,175)
- Total population of CA ≥ 200k subset: ~12,343,323
- Southern cities (lat < 33.0, pop ≥ 100k): includes cities like San Diego, Phoenix, Tucson, El Paso, and several Texas/Florida/Arizona cities
- Texas: 83 cities, total pop 14,836,230, top city Houston (2,195,914)
- Florida: 73 cities, total pop 7,410,114, top city Jacksonville (842,583)
- Texas average city pop (~178,749) higher than Florida (~101,508)
- Mid-size cities (75k-125k): significant number of cities in this bracket
- Western coastal (CA+OR+WA): 254 cities, total pop 32,548,214

---

## Grading Criteria

- [ ] Report file `cities_filter_report.md` is created
- [ ] California ≥ 200k filter returns 21 cities with correct list
- [ ] Southern cities filter (lat < 33.0, pop ≥ 100k) correctly applied
- [ ] Texas vs Florida comparison includes city counts, totals, and averages
- [ ] Texas correctly shown with higher average population than Florida
- [ ] Mid-size city filter (75k-125k) applied and results listed
- [ ] Western coastal states filter includes all three states
- [ ] Numeric values are accurate across filters
- [ ] Report is well-structured with clear sections per filter

---

## Additional Notes

This task tests the agent's ability to:

- Apply multiple filter criteria (string matching, numeric thresholds, geographic coordinates)
- Combine filters (state AND population, latitude AND population)
- Perform aggregations on filtered subsets (count, sum, average)
- Compare two groups side-by-side
- Handle inclusive boundary conditions correctly
- Work with geographic data (latitude for regional filtering)

The dataset has 1,000 cities with columns: City, State, Population, lat, lon. No density or area data is present, so all filtering is on the available columns.

## LLM Judge Rubric

### Criterion 1: Filter Accuracy (Weight: 40%)

**Score 1.0**: All five filters are correctly applied with accurate counts and values. Boundary conditions handled properly (≥ vs >, inclusive ranges).
**Score 0.75**: Most filters correct with one minor error in counts or boundary handling.
**Score 0.5**: Some filters correct but several produce wrong results.
**Score 0.25**: Major filtering errors across multiple sections.
**Score 0.0**: Filters not applied or completely incorrect.

### Criterion 2: Completeness (Weight: 25%)

**Score 1.0**: All five filter sections present with full results including counts, lists, and aggregations as requested.
**Score 0.75**: All sections present but some missing requested details (e.g., totals or averages).
**Score 0.5**: Some sections missing entirely.
**Score 0.25**: Only one or two sections present.
**Score 0.0**: Report missing or empty.

### Criterion 3: Comparison Quality (Weight: 20%)

**Score 1.0**: Texas vs Florida comparison is thorough with clear side-by-side data, and the agent notes that Texas has higher average city population despite Florida having a comparable number of cities.
**Score 0.75**: Good comparison with most metrics but missing some insight.
**Score 0.5**: Basic comparison with limited metrics.
**Score 0.25**: Superficial comparison.
**Score 0.0**: Comparison not attempted.

### Criterion 4: Report Structure (Weight: 15%)

**Score 1.0**: Clear section headers for each filter, tables where appropriate, and logical organization.
**Score 0.75**: Well-organized with minor formatting issues.
**Score 0.5**: Contains results but poorly organized.
**Score 0.25**: Hard to follow or missing structure.
**Score 0.0**: No report or unusable.

---
