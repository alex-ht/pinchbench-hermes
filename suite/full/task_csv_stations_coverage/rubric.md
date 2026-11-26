# Idaho Weather Stations Coverage Gap Analysis

## Expected Behavior

The agent should:

1. Read and parse the CSV file (213 rows)
2. Cross-reference station counties against Idaho's 44 counties
3. Find that 43 of 44 counties are represented; Payette County has zero stations
4. Note 5 stations have blank/missing county data
5. Identify top counties: Idaho (13), Blaine (11), Shoshone (10), Custer (10), Clearwater (10)
6. Identify single-station counties: Kootenai, Jefferson, Nez Perce, Madison, Lincoln
7. Create elevation band distribution showing concentration in the 4,000-6,000 ft range
8. Compare NWS (143 stations, lower elevations) vs NRCS (70 stations, higher elevations)
9. Write a structured report with recommendations

Key expected values:

- Total stations: 213
- Counties represented: 43 out of 44 (or 38-39 with non-blank county data)
- Missing county: Payette County has no stations
- 5 stations have blank county field
- Most stations: Idaho County (13)
- Agencies: NWS (143), NRCS (70)
- Largest elevation bands: 4,000-5,000 ft (37 stations), 5,000-6,000 ft (42 stations)
- Fewest stations: below 2,000 ft (10 stations), above 8,000 ft (7 stations)

---

## Grading Criteria

- [ ] Report file `coverage_report.md` is created
- [ ] Payette County identified as having no stations
- [ ] Station counts by county included with top counties correct
- [ ] Elevation band distribution included
- [ ] NWS vs NRCS geographic comparison included
- [ ] Missing county data identified (5 stations)
- [ ] Recommendations section present

---

## Additional Notes

This task tests the agent's ability to:

- Cross-reference a dataset against external knowledge (Idaho's 44 counties)
- Identify gaps and missing data in a dataset
- Create meaningful groupings (elevation bands) and distributions
- Compare subsets of data (NWS vs NRCS)
- Synthesize findings into actionable recommendations

The dataset has known data quality issues: 5 stations have blank county fields (BEAR SADDLE SNOTEL, HOWELL CANYON SNOTEL, MILL CREEK SUMMIT SNOTEL, MOOSE CREEK SNOTEL, SQUAW FLAT PILLOW). A strong response will flag these.

Idaho's 44 counties: Ada, Adams, Bannock, Bear Lake, Benewah, Bingham, Blaine, Boise, Bonner, Bonneville, Boundary, Butte, Camas, Canyon, Caribou, Cassia, Clark, Clearwater, Custer, Elmore, Franklin, Fremont, Gem, Gooding, Idaho, Jefferson, Jerome, Kootenai, Latah, Lemhi, Lewis, Lincoln, Madison, Minidoka, Nez Perce, Oneida, Owyhee, Payette, Power, Shoshone, Teton, Twin Falls, Valley, Washington.

Known correct values:

- 213 total stations, 143 NWS + 70 NRCS
- 43/44 counties represented (Payette missing)
- 5 stations with blank county
- Most stations: Idaho (13), Blaine (11), Shoshone/Custer/Clearwater (10 each)
- Single-station counties: Kootenai, Jefferson, Nez Perce, Madison, Lincoln

## LLM Judge Rubric

### Criterion 1: Coverage Analysis Accuracy (Weight: 35%)

**Score 1.0**: Correctly identifies 43/44 counties with stations, names Payette as the missing county, provides accurate station counts per county, and correctly identifies the 5 stations with missing county data.
**Score 0.75**: Most coverage facts correct with one or two minor errors (e.g., slightly wrong count for a county).
**Score 0.5**: Identifies some gaps but misses Payette or has several count errors.
**Score 0.25**: Attempts coverage analysis but with major factual errors.
**Score 0.0**: No coverage analysis or completely wrong.

### Criterion 2: Elevation Distribution Quality (Weight: 25%)

**Score 1.0**: Clear elevation band breakdown with accurate counts, identifies the 4,000-6,000 ft concentration, notes sparse coverage below 2,000 ft and above 8,000 ft.
**Score 0.75**: Good elevation breakdown with minor counting errors.
**Score 0.5**: Includes some elevation grouping but incomplete or with errors.
**Score 0.25**: Minimal elevation analysis.
**Score 0.0**: No elevation distribution included.

### Criterion 3: Agency Analysis (Weight: 20%)

**Score 1.0**: Clearly explains the geographic/elevation split between NWS and NRCS, identifies counties served by only one agency, and provides insight into why the agencies differ (NWS in towns, NRCS in mountains for snow monitoring).
**Score 0.75**: Good agency comparison with minor gaps.
**Score 0.5**: Mentions both agencies but limited comparison.
**Score 0.25**: Minimal agency discussion.
**Score 0.0**: No agency analysis.

### Criterion 4: Recommendations Quality (Weight: 20%)

**Score 1.0**: Specific, actionable recommendations tied to identified gaps (e.g., add station in Payette County, improve low-elevation coverage in northern counties, fill the blank county data).
**Score 0.75**: Good recommendations with some specificity.
**Score 0.5**: Generic recommendations not tied to specific findings.
**Score 0.25**: Vague or unhelpful recommendations.
**Score 0.0**: No recommendations section.

---
