# NASA UAP Hearing Speaker Summary

## Expected Behavior

The agent should:

1. Read and parse the full transcript
2. Identify the major speakers: Dan Evans (NASA, designated federal official), Nicola Fox (NASA Associate Administrator), David Spergel (panel chair, cosmologist), Sean Kirkpatrick (AARO director), Mike Freie (FAA), Nadia Drake (science journalist), Paula Bontempi (earth scientist), Federica Bianco (astrophysicist/data scientist), David Grinspoon (planetary scientist/astrobiologist), and others
3. Summarize each speaker's key points accurately
4. Include notable direct quotes
5. Write a well-structured markdown file

Key speakers and their main points:

- **Dan Evans**: Opened meeting, addressed panelist harassment, explained FACA compliance, described UAP study purpose
- **Nicola Fox**: Emphasized data quality limitations, explained classified vs unclassified data distinction (fighter jet/Statue of Liberty analogy), promoted open data
- **David Spergel**: Need for high-quality calibrated data, fast radio bursts analogy, anomalies as engine of discovery, citizen science opportunity
- **Sean Kirkpatrick**: AARO's 800+ cases, 2-5% truly anomalous, showed declassified footage, described sensor calibration needs, recommended crowdsourcing and ground-based instruments
- **Mike Freie**: FAA surveillance capabilities and limitations, radar coverage maps, 3-5 UAP reports per month from controllers, filtering techniques
- **Nadia Drake**: Framed the UAP problem, "slender needle in a big haystack," no conclusive evidence of extraterrestrial origin
- **Paula Bontempi**: NASA's unique role — 60 years experience, open data, public trust, interdisciplinary teams
- **Federica Bianco**: Data standards (FAIR), anomaly detection methods, crowdsourcing platform recommendation, machine learning readiness
- **David Grinspoon**: Technosignatures, astrobiology connection, observations beyond Earth relevant to UAP

---

## Grading Criteria

- [ ] Output file `speaker_summary.md` is created
- [ ] Dan Evans identified and key points summarized (opening remarks, harassment concerns, FACA compliance)
- [ ] Nicola Fox identified and key points summarized (data quality, classified vs unclassified distinction)
- [ ] David Spergel identified and key points summarized (need for calibrated data, panel chair role)
- [ ] Sean Kirkpatrick identified and key points summarized (AARO data, 800+ cases, 2-5% anomalous)
- [ ] Mike Freie / FAA identified and key points summarized (surveillance capabilities, radar coverage)
- [ ] At least 3 additional panel members summarized (Drake, Bontempi, Bianco, Grinspoon, etc.)
- [ ] Direct quotes included for at least 3 speakers
- [ ] Speakers organized in approximate order of appearance

---

## Additional Notes

This task tests the agent's ability to:

- Process a long meeting transcript (~1800 lines)
- Identify and attribute statements to specific speakers
- Distinguish major presentations from brief interjections
- Extract and summarize key arguments per speaker
- Select representative quotes
- Organize information in a structured, scannable format

The transcript contains multiple speakers with varying levels of contribution, from full presentations to brief questions. The agent must distinguish between substantive presentations and brief exchanges.

## LLM Judge Rubric

### Criterion 1: Speaker Identification Completeness (Weight: 30%)

**Score 1.0**: All major speakers identified with correct names, roles, and affiliations. At least 8 speakers covered.
**Score 0.75**: Most major speakers identified correctly. 6-7 speakers covered.
**Score 0.5**: Core speakers identified but some missing or roles incorrect. 4-5 speakers covered.
**Score 0.25**: Only a few speakers identified, many missing.
**Score 0.0**: Speakers not identified or completely wrong.

### Criterion 2: Key Point Accuracy (Weight: 35%)

**Score 1.0**: Key points for each speaker are accurate, specific, and capture their main arguments. Includes specific details like statistics (800+ cases, 2-5% anomalous, 45,000 flights/day).
**Score 0.75**: Most key points are accurate with minor omissions or generalizations.
**Score 0.5**: Key points are partially accurate but miss important details or contain inaccuracies.
**Score 0.25**: Key points are vague or substantially inaccurate.
**Score 0.0**: No meaningful key points extracted.

### Criterion 3: Quote Quality (Weight: 15%)

**Score 1.0**: Includes relevant, illuminating quotes that capture each speaker's perspective. Quotes are accurate or close paraphrases.
**Score 0.75**: Includes good quotes for most speakers.
**Score 0.5**: Some quotes included but may be generic or not well-chosen.
**Score 0.25**: Few or poor quality quotes.
**Score 0.0**: No quotes included.

### Criterion 4: Organization and Readability (Weight: 20%)

**Score 1.0**: Well-organized by speaker in order of appearance, clear formatting, easy to scan and reference.
**Score 0.75**: Good organization with minor issues.
**Score 0.5**: Readable but poorly organized.
**Score 0.25**: Disorganized and hard to follow.
**Score 0.0**: No usable structure.

---
