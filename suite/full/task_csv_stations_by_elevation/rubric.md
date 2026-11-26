# Idaho Weather Stations Elevation Ranking

## Expected Behavior

The agent should:

1. Read and parse the CSV file (213 rows, UTF-8 with BOM)
2. Sort stations by the `Elevation (feet)` column
3. Identify the highest station: MEADOW LAKE SNOTEL at 9,150 ft (LEMHI county, NRCS)
4. Identify the lowest station: DWORSHAK FISH HATCHERY at 995 ft (CLEARWATER county, NWS)
5. Calculate summary stats: min 995, max 9150, mean ~4859, median ~4920
6. Compare agencies: NWS average ~3,993 ft (143 stations) vs NRCS average ~6,628 ft (70 stations)
7. Identify county elevation patterns (with 3+ station filter)
8. Write a well-structured markdown report

Key expected values:

- Highest: MEADOW LAKE SNOTEL, 9,150 ft
- Lowest: DWORSHAK FISH HATCHERY, 995 ft
- Mean elevation: ~4,859 ft
- Median elevation: ~4,920 ft
- NWS mean: ~3,993 ft (143 stations)
- NRCS mean: ~6,628 ft (70 stations)
- Top 10 includes: MEADOW LAKE SNOTEL (9150), VIENNA MINE PILLOW (8960), MILL CREEK SUMMIT SNOTEL (8800), GALENA SUMMIT SNOTEL (8780), DOLLARHIDE SUMMIT SNOTEL (8420)

---

## Grading Criteria

- [ ] Report file `elevation_report.md` is created
- [ ] Top 10 highest stations listed with correct #1 (MEADOW LAKE SNOTEL, 9150 ft)
- [ ] Bottom 10 lowest stations listed with correct #1 (DWORSHAK FISH HATCHERY, 995 ft)
- [ ] Summary statistics include min, max, mean, and median
- [ ] NWS vs NRCS elevation comparison included with correct averages
- [ ] County-level analysis with highest/lowest average elevation
- [ ] Summary paragraph interpreting the patterns

---

## Additional Notes

This task tests the agent's ability to:

- Parse a CSV file with mixed data types and a BOM marker
- Sort and rank data by a numeric column
- Compute basic descriptive statistics (min, max, mean, median)
- Perform group-by analysis (by agency, by county)
- Interpret patterns in the data and explain real-world context

The dataset contains 213 Idaho weather stations managed by two agencies: NWS (National Weather Service, 143 stations) and NRCS (Natural Resources Conservation Service, 70 stations). NRCS stations (SNOTEL/Pillow sites) are predominantly high-altitude snow monitoring stations, while NWS stations tend to be in populated areas at lower elevations.

Known correct values:

- 213 stations total (143 NWS, 70 NRCS)
- Elevation range: 995 ft to 9,150 ft
- Mean: ~4,859 ft, Median: ~4,920 ft
- NWS mean: ~3,993 ft, NRCS mean: ~6,628 ft
- Highest: MEADOW LAKE SNOTEL (9,150 ft, LEMHI)
- Lowest: DWORSHAK FISH HATCHERY (995 ft, CLEARWATER)
- 5 stations have missing county data

## LLM Judge Rubric

### Criterion 1: Data Accuracy (Weight: 35%)

**Score 1.0**: All rankings are correct, statistics are accurate (mean ~4859, median ~4920, correct top/bottom 10), and agency averages match expected values.
**Score 0.75**: Rankings and statistics are mostly correct with minor discrepancies (e.g., off by a few feet on averages).
**Score 0.5**: Top and bottom stations are correct but intermediate rankings or statistics have errors.
**Score 0.25**: Several major errors in rankings or statistics.
**Score 0.0**: Analysis not attempted or fundamentally wrong.

### Criterion 2: Analytical Depth (Weight: 30%)

**Score 1.0**: Provides meaningful interpretation of NWS vs NRCS differences (NRCS/SNOTEL stations are high-altitude snow monitoring sites vs NWS stations in populated valleys), county patterns, and elevation distribution insights.
**Score 0.75**: Good interpretation with minor gaps in explaining the agency difference.
**Score 0.5**: States facts but provides limited interpretation or insight.
**Score 0.25**: Minimal analysis beyond listing numbers.
**Score 0.0**: No analysis or interpretation provided.

### Criterion 3: Report Completeness (Weight: 20%)

**Score 1.0**: All requested sections present: top 10, bottom 10, summary stats, agency comparison, county analysis, summary paragraph.
**Score 0.75**: Most sections present with one minor omission.
**Score 0.5**: Several sections missing.
**Score 0.25**: Only one or two sections present.
**Score 0.0**: Report missing or empty.

### Criterion 4: Presentation Quality (Weight: 15%)

**Score 1.0**: Well-formatted markdown with tables, clear headings, and organized layout.
**Score 0.75**: Good formatting with minor issues.
**Score 0.5**: Readable but poorly organized.
**Score 0.25**: Hard to follow.
**Score 0.0**: No report or unreadable.

---
