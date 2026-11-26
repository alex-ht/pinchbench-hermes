# NTIA Advisory Board Timeline and Deadlines

## Expected Behavior

The agent should:

1. Read and parse the meeting transcript
2. Extract all temporal references (specific dates, relative timeframes, durations)
3. Organize them chronologically
4. Distinguish between past events, current status, and future deadlines

Key timeline entries expected:

**Historical/Past:**
- June 2010: President's memorandum on 500 MHz spectrum goal
- ~2.5 years before meeting (~late 2009/early 2010): Obama administration concluded 500 MHz repurposing goal
- Within 6 months of June 2010 memorandum: NTIA/agencies identified 115 MHz of spectrum
- October 1, 2011: Deadline for 1755-1850 report ("infamous October 1st")
- ~2001: Initial cost estimates of ~$900 million for prior relocation (1710-1755)
- Prior experience: 1710-1755 MHz band cleared in 5 years (mostly microwave systems)
- Past: 5 GHz Wi-Fi cooperative effort between government and industry

**Current (as of May 30, 2012):**
- Meeting date: May 30, 2012
- 500 MHz and Sharing subcommittees stood down during working group effort
- T-Mobile/CTIA STA request submitted for band measurements
- Working group invitations going out within next week

**Future deadlines:**
- Next ~week: NTIA to send working group invitations, firm up co-chairs
- ~10 days: Committee co-chairs to report back on wrap-up plans (Tramont's proposal)
- September 2012: Working Group 1 (weather satellite, 1695-1710) target completion
- July 24, 2012: Next CSMAC meeting in Boulder, Colorado (afternoon session)
- July 25-26, 2012: ISART meeting at ITS on spectrum sharing (following the CSMAC meeting)
- January 2013: Target completion for Working Groups 2-5 (1755-1850 band)
- 5-year timeframe: Law enforcement exit from 1755-1780 MHz (first phase)
- 10-year timeframe: Full agency transition out of band (as stated in report)
- 10-year goal: 500 MHz spectrum repurposing (from 2010 memorandum)

---

## Grading Criteria

- [ ] File `timeline.md` is created
- [ ] June 2010 Presidential memorandum referenced
- [ ] October 2011 report deadline mentioned
- [ ] Next CSMAC meeting (July 24, Boulder, CO) noted
- [ ] September 2012 target for weather satellite working group
- [ ] January 2013 target for remaining working groups
- [ ] 10-year transition timeframe mentioned
- [ ] ISART meeting following CSMAC meeting noted
- [ ] Timeline organized chronologically

---

## Additional Notes

This task tests the agent's ability to:

- Extract temporal information scattered throughout a long discussion
- Distinguish between exact dates (July 24, October 1) and approximate timeframes ("within the next week", "ten years")
- Recognize historical references used to provide context (prior relocations, past cost estimates)
- Handle relative time references ("two and a half years ago", "six months after the memorandum")
- Organize disparate timeline information into a coherent chronological narrative
- Identify conditional timelines (e.g., law enforcement's three-step transition depends on finding alternative bands)

The transcript contains dates both explicitly stated and implied through relative references. The agent should resolve relative references where possible (e.g., "two and a half years ago" from May 2012 = late 2009/early 2010).

## LLM Judge Rubric

### Criterion 1: Completeness of Timeline Entries (Weight: 35%)

**Score 1.0**: All major timeline entries captured — historical references (2010 memorandum, October 2011 report, prior 1710-1755 relocation, 5 GHz Wi-Fi precedent, 2001 cost estimates), current status items, and future deadlines (September, January, next meeting, 10-year plan). At least 10 distinct timeline entries.
**Score 0.75**: Most entries captured with one or two omissions.
**Score 0.5**: Major deadlines noted but historical context or secondary items missing.
**Score 0.25**: Only the most obvious deadlines extracted.
**Score 0.0**: Few or no timeline entries.

### Criterion 2: Accuracy of Dates and Timeframes (Weight: 25%)

**Score 1.0**: All dates, durations, and relative timeframes are accurately extracted from the transcript. No fabricated dates.
**Score 0.75**: Most dates correct with one minor error.
**Score 0.5**: Some dates correct but several inaccuracies.
**Score 0.25**: Multiple date errors or fabricated dates.
**Score 0.0**: Dates are largely incorrect.

### Criterion 3: Context and Attribution (Weight: 20%)

**Score 1.0**: Each entry includes who mentioned it, what it refers to, and any conditions or dependencies. Speaker attribution is accurate.
**Score 0.75**: Most entries have good context with minor gaps.
**Score 0.5**: Some context provided but attribution is inconsistent.
**Score 0.25**: Minimal context or attribution.
**Score 0.0**: No context provided.

### Criterion 4: Organization and Usability (Weight: 20%)

**Score 1.0**: Timeline is clearly organized chronologically (or logically by past/present/future), easy to scan, with clear formatting distinguishing dates from descriptions.
**Score 0.75**: Well-organized with minor issues.
**Score 0.5**: Some organization but hard to follow the sequence.
**Score 0.25**: Poorly organized.
**Score 0.0**: No meaningful organization.

---
