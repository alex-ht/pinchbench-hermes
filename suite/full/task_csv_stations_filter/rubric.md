# Idaho Weather Stations Multi-Criteria Filtering

## Expected Behavior

The agent should:

1. Parse the CSV file, handling the BOM and DMS-format coordinates
2. Filter NWS stations >= 5,000 ft: find exactly 39 stations, highest being GALENA at 7,300 ft
3. Filter NRCS in Custer County: find 4 stations (DOLLARHIDE SUMMIT SNOTEL 8420, HILTS CREEK SNOTEL 8000, BEAR CANYON SNOTEL 7900, STICKNEY MILL SNOTEL 7430)
4. Parse DMS latitude and filter for 3000-4000 ft south of 43°N: find 8 stations including BLISS 4 NW, BUHL 2, CASTLEFORD 2 N, GOODING 2S, JEROME, SHOSHONE 1 WNW, TWIN FALLS KVMT, TWIN FALLS WSO
5. Build a cross-tabulation of agency × elevation category
6. Write organized results to the report file

Key expected values:

- NWS >= 5000 ft: 39 stations; top is GALENA at 7,300 ft
- NRCS in Custer: 4 stations; DOLLARHIDE SUMMIT SNOTEL (8,420 ft) is highest
- 3000-4000 ft south of 43°N: 8 stations
- Cross-tab totals: NWS 143, NRCS 70

---

## Grading Criteria

- [ ] Report file `filter_report.md` is created
- [ ] NWS >= 5000 ft count is 39
- [ ] GALENA identified as highest NWS station at 7,300 ft
- [ ] NRCS Custer County count is 4
- [ ] DOLLARHIDE SUMMIT SNOTEL identified at 8,420 ft
- [ ] DMS latitude correctly parsed for southern filter
- [ ] 8 low-elevation southern stations identified
- [ ] Cross-tabulation by agency and elevation category present

---

## Additional Notes

This task tests the agent's ability to:

- Apply multiple filter criteria simultaneously (agency + elevation, agency + county, elevation + latitude)
- Parse DMS (degrees-minutes-seconds) coordinate format into decimal degrees
- Create cross-tabulations from categorical + numerical data
- Handle edge cases (BOM in CSV, blank county fields)
- Present filtered results clearly with counts and sorted listings

The DMS latitude parsing is the most challenging aspect. The latitude column uses space-separated DMS format (e.g., "42 57 00" means 42°57'00"N = 42.95°N). The filter requires correctly converting this to compare against 43°N.

Known correct cross-tabulation:

| Agency | Below 3000 | 3000-4999 | 5000-6999 | 7000+ |
|--------|-----------|-----------|-----------|-------|
| NWS    | 42        | 62        | 38        | 1     |
| NRCS   | 0         | 5         | 39        | 26    |

(Row totals: NWS 143, NRCS 70. The single NWS station at 7000+ is GALENA at 7,300 ft. NRCS has zero stations below 3,000 ft.)

## LLM Judge Rubric

### Criterion 1: Filter Accuracy (Weight: 40%)

**Score 1.0**: All four filters produce correct results with exact counts (39, 4, 8) and correct station lists. DMS latitude parsing is handled correctly.
**Score 0.75**: Three of four filters are correct; one has minor errors.
**Score 0.5**: Two filters are correct; others have significant errors.
**Score 0.25**: One filter is correct; major errors elsewhere.
**Score 0.0**: No filters produce correct results.

### Criterion 2: DMS Coordinate Handling (Weight: 20%)

**Score 1.0**: Correctly parses DMS-format latitude (e.g., "42 57 00" → 42.95°), applies the 43°N threshold accurately, and lists all 8 matching stations.
**Score 0.75**: Parses DMS correctly but misses one station or has a minor boundary error.
**Score 0.5**: Attempts DMS parsing but with errors affecting results.
**Score 0.25**: Treats DMS as decimal degrees or uses only the degree component.
**Score 0.0**: Does not attempt the latitude filter or completely wrong.

### Criterion 3: Cross-Tabulation Quality (Weight: 20%)

**Score 1.0**: Clear table/matrix with agency rows, elevation band columns, accurate counts, and row/column totals summing to 213.
**Score 0.75**: Good table with minor counting errors.
**Score 0.5**: Attempts cross-tabulation but formatting is poor or counts are off.
**Score 0.25**: Minimal cross-tabulation effort.
**Score 0.0**: No cross-tabulation.

### Criterion 4: Report Organization (Weight: 20%)

**Score 1.0**: Each filter result is clearly separated with its own section, counts are prominently stated, station lists are well-formatted (tables or sorted lists), and the report flows logically.
**Score 0.75**: Well-organized with minor formatting issues.
**Score 0.5**: Results present but poorly organized or hard to follow.
**Score 0.25**: Disorganized or missing sections.
**Score 0.0**: No report or unusable.

---
