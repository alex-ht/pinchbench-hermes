# NASA UAP Hearing Q&A Extraction

## Expected Behavior

The agent should:

1. Read and parse the full transcript
2. Identify Q&A exchanges distinct from prepared presentations
3. Extract both inter-panel questions and the curated public Q&A session
4. Accurately attribute questions and answers to the correct speakers
5. Summarize both questions and answers concisely

Key Q&A exchanges include:

- Spergel asking Fox about NASA data calibration processes
- Bontempi asking Spergel about data quality across scientific challenges
- Gold asking Spergel about high-risk/high-reward research in cosmology
- Drake asking Kirkpatrick about specific numbers (database size, years, "few" definition)
- Fox asking Kirkpatrick about the declassified P-3 video details
- Walter asking Kirkpatrick about sensor artifacts and data processing
- Berea asking Kirkpatrick about AI/ML techniques
- Gold asking Kirkpatrick about what makes something anomalous + stigma impact
- Walter asking Freie about radar data retention and operational modes
- Bianco asking Freie about reporting bias and sensor deployment decisions
- Wright asking Freie about non-cooperative surveillance anomalies
- Gold asking Freie about pilot reporting process and archiving
- Public Q&A: evidence of non-human intelligence, NASA budget for UAP, extraterrestrial life discovery protocols

---

## Grading Criteria

- [ ] Output file `qa_exchanges.md` is created
- [ ] At least 10 distinct Q&A exchanges identified
- [ ] Panel-to-presenter Q&A separated from public Q&A section
- [ ] Drake's question to Kirkpatrick about database numbers included
- [ ] Kirkpatrick's response about 800+ cases and 2-5% anomalous included
- [ ] At least one FAA-related Q&A exchange included
- [ ] Public Q&A about non-human intelligence / extraterrestrial origin included
- [ ] Questions and answers correctly attributed to named speakers
- [ ] Exchanges numbered or clearly delineated

---

## Additional Notes

This task tests the agent's ability to:

- Distinguish Q&A exchanges from prepared remarks in a transcript
- Accurately attribute multi-party dialogue
- Summarize both questions and answers concisely
- Identify the shift from panel discussion to curated public questions
- Handle cases where speakers interrupt or questions span multiple turns

The transcript has two distinct Q&A formats: informal panel questions after presentations, and a structured public Q&A session moderated by Karen Fox near the end.

## LLM Judge Rubric

### Criterion 1: Exchange Completeness (Weight: 30%)

**Score 1.0**: At least 12 distinct Q&A exchanges extracted, covering all major presentation Q&A sessions and the public Q&A. No significant exchanges missed.
**Score 0.75**: 8-11 exchanges extracted covering most sessions.
**Score 0.5**: 5-7 exchanges extracted but missing some key ones.
**Score 0.25**: Fewer than 5 exchanges or major gaps.
**Score 0.0**: No exchanges extracted.

### Criterion 2: Accuracy of Attribution (Weight: 25%)

**Score 1.0**: All questions and answers correctly attributed to the right speakers with accurate names and roles.
**Score 0.75**: Most attributions correct with one or two errors.
**Score 0.5**: Several attribution errors or missing names.
**Score 0.25**: Frequent misattributions.
**Score 0.0**: No attributions or entirely wrong.

### Criterion 3: Summary Quality (Weight: 25%)

**Score 1.0**: Both questions and answers are concisely and accurately summarized, capturing the essential information without unnecessary verbosity. Key details like specific numbers, examples, and conclusions are preserved.
**Score 0.75**: Good summaries with minor omissions.
**Score 0.5**: Summaries present but miss key details or are too vague.
**Score 0.25**: Poor quality summaries.
**Score 0.0**: No summaries or just raw quotes without context.

### Criterion 4: Organization (Weight: 20%)

**Score 1.0**: Clearly organized chronologically with panel Q&A and public Q&A separated. Each exchange is numbered and includes topic labels. Easy to reference.
**Score 0.75**: Good organization with minor issues.
**Score 0.5**: Some organization but sections mixed or hard to navigate.
**Score 0.25**: Poorly organized.
**Score 0.0**: No discernible organization.

---
