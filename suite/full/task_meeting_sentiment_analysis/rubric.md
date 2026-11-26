# Meeting Sentiment Analysis

## Expected Behavior

The agent should:

1. Read the meeting transcript
2. Identify overall positive/collaborative sentiment — the team is generally aligned and productive
3. Analyze sentiment per topic:
   - Corporate events: neutral/slightly uncertain (waiting on feedback from GTM teams)
   - Product announcements: positive/enthusiastic (team excited about aggregating wins)
   - Competitive infographic: positive with mild debate (color choices, descriptiveness of stage names)
   - Messaging framework: highly engaged, playful (Talladega Nights references, lively debate on taglines)
4. Note specific dynamics:
   - Enthusiasm about "more speed, less risk" tagline
   - Playful banter (Ricky Bobby/NASCAR references, school assemblies)
   - William's candid "I love it or I hate it" style
   - Mild frustration about company not celebrating wins enough
   - Samia's constructive pushback on competitor spreadsheet methodology
5. Pull relevant quotes showing tone
6. Assess high engagement level overall

---

## Grading Criteria

- [ ] File `sentiment_analysis.md` is created
- [ ] Overall sentiment correctly identified as positive/collaborative
- [ ] At least 3 topics analyzed with individual sentiment ratings
- [ ] Team dynamics or interpersonal observations included
- [ ] At least 2 direct quotes from the transcript included
- [ ] Engagement level assessed
- [ ] At least one concern or area of uncertainty identified
- [ ] Analysis distinguishes between different emotional tones across topics

---

## Additional Notes

This task tests the agent's ability to:

- Perform nuanced sentiment analysis on informal conversational text
- Distinguish between different emotional tones within a single document
- Identify interpersonal dynamics from dialogue patterns
- Extract meaningful quotes as evidence
- Provide actionable emotional intelligence insights

The transcript features natural conversation with humor, tangents, and informal language, making it more challenging than formal meeting notes. The agent must interpret tone from text without audio cues.

## LLM Judge Rubric

### Criterion 1: Analytical Depth (Weight: 35%)

**Score 1.0**: Analysis goes beyond surface-level sentiment labels. Identifies nuanced emotional shifts throughout the meeting, explains why certain topics generated more energy, and captures the informal-yet-productive dynamic. Notes specific moments like the Talladega Nights tangent as evidence of team rapport.
**Score 0.75**: Good analysis with clear topic-by-topic breakdown and some nuance.
**Score 0.5**: Basic sentiment labels assigned but limited explanation or insight.
**Score 0.25**: Shallow analysis that mostly restates obvious observations.
**Score 0.0**: No meaningful analysis attempted.

### Criterion 2: Evidence-Based Observations (Weight: 30%)

**Score 1.0**: Claims are backed by specific quotes or moments from the transcript. Attributes emotions to specific people where appropriate (e.g., William's strong opinions on taglines, Samia's methodical questions about competitors). Quotes are well-chosen and illustrative.
**Score 0.75**: Most claims supported with evidence, good quote selection.
**Score 0.5**: Some evidence provided but many claims are unsupported assertions.
**Score 0.25**: Few or no quotes, mostly speculation.
**Score 0.0**: No evidence from the transcript used.

### Criterion 3: Practical Value (Weight: 35%)

**Score 1.0**: Analysis provides actionable insights a team lead could use — identifies potential friction points, areas where the team is aligned, who might need more support, and what topics energize the group. The "concerns" section flags real issues worth addressing.
**Score 0.75**: Mostly actionable with good identification of dynamics and concerns.
**Score 0.5**: Some useful observations but mostly descriptive rather than actionable.
**Score 0.25**: Limited practical value; reads more like a book report than a useful analysis.
**Score 0.0**: No actionable insights.

---
