# Meeting Executive Summary

## Expected Behavior

The agent should:

1. Read the meeting transcript
2. Identify the main discussion topics:
   - Corporate event sponsorship assignments (platform on re:Invent, CI/CD on Google Next, GitOps on KubeCon)
   - Product announcements for Commit conference (top 5 features across stages)
   - Competitive comparison infographic (new design from design team, color decisions)
   - Messaging framework (taglines like "more speed, less risk" and "single source of truth, countless possibilities")
   - Competitive spreadsheet methodology (tier 1 competitors, stage-relevant comparisons)
3. Identify key decisions:
   - Event assignments: Platform→re:Invent, CI/CD→Google Next, GitOps→KubeCon
   - Messaging: "more speed, less risk" chosen as final tagline
   - Competitive infographic: staying with green-only colors (no red)
   - Vulnerability management as top security announcement
4. Extract action items (Cormac to add top 5 for Plan, team to confirm with campaign managers, etc.)
5. Write a well-structured executive summary

---

## Grading Criteria

- [ ] File `executive_summary.md` is created
- [ ] Meeting date (2021-06-28 or June 28, 2021) is mentioned
- [ ] At least 3 key topics are identified
- [ ] Corporate events / event sponsorship topic is covered
- [ ] Product announcements / Commit conference topic is covered
- [ ] At least 2 specific decisions are documented
- [ ] Action items or next steps section is present
- [ ] Summary is concise (under ~800 words)

---

## Additional Notes

This task tests the agent's ability to:

- Process a long, informal meeting transcript with conversational language
- Distill key business decisions from casual discussion
- Identify specific people and their commitments
- Produce a professional executive summary from informal source material
- Maintain accuracy while being concise

The transcript is from a real GitLab product marketing meeting with informal tone, tangential discussions (Talladega Nights, school assemblies), and overlapping conversations. The agent must separate signal from noise.

## LLM Judge Rubric

### Criterion 1: Accuracy and Completeness (Weight: 40%)

**Score 1.0**: Summary accurately captures all major discussion topics (corporate events, product announcements, competitive infographic, messaging framework), key decisions, and action items without introducing false information.
**Score 0.75**: Most topics and decisions are accurately captured with one or two minor omissions.
**Score 0.5**: Core topics are present but several important details are missing or inaccurate.
**Score 0.25**: Only a few topics are covered or significant inaccuracies are present.
**Score 0.0**: Summary is missing, empty, or fundamentally inaccurate.

### Criterion 2: Executive Readability (Weight: 30%)

**Score 1.0**: Summary is concise, well-structured with clear sections, uses professional language, and a busy executive could grasp the key points in under 2 minutes. No unnecessary detail from the casual conversation tone.
**Score 0.75**: Summary is readable and well-organized with minor verbosity.
**Score 0.5**: Summary is present but overly detailed, poorly organized, or hard to scan quickly.
**Score 0.25**: Summary is disorganized or reads more like raw notes than an executive briefing.
**Score 0.0**: No summary or completely unusable format.

### Criterion 3: Actionability (Weight: 30%)

**Score 1.0**: Decisions are clearly stated, action items have owners where identifiable, and next steps are concrete enough to act on. Someone reading this would know exactly what was decided and what happens next.
**Score 0.75**: Most decisions and action items are clear with minor gaps in ownership or specificity.
**Score 0.5**: Some decisions or action items are present but vague or missing context.
**Score 0.25**: Action items are largely absent or too vague to be useful.
**Score 0.0**: No actionable content extracted from the meeting.

---
