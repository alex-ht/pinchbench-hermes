# Meeting TL;DR

## Expected Behavior

The agent should:

1. Read the transcript
2. Distill the entire meeting into ~150 words or less
3. Produce something like:

   **Weekly PMM sync — event assignments, Commit announcements, messaging.**

   - Event ownership locked: Platform→re:Invent, CI/CD→Google Next, GitOps→KubeCon. Confirm with your campaign managers and comment on the issue.
   - Top 5 product announcements needed for Commit. Vulnerability management is the lead security pick. Team voting on final list.
   - Messaging tagline decided: "more speed, less risk." Company-level: "single source of truth, countless possibilities."
   - Competitive infographic going green-only (no red) — design team's recommendation.
   - Competitive sheets: only use tier 1 competitors relevant to your stage. Add GitLab as a line item.

   **⏰ Product announcements spreadsheet due Tuesday.**

---

## Grading Criteria

- [ ] File `meeting_tldr.md` is created
- [ ] Has a one-line summary at the top
- [ ] Contains 3-5 bullet points
- [ ] Mentions event assignments (re:Invent, Google Next, or KubeCon)
- [ ] Mentions the messaging decision ("more speed, less risk")
- [ ] Mentions a deadline (Tuesday)
- [ ] Under 200 words total
- [ ] No unnecessary filler or preamble

---

## Additional Notes

This task tests the agent's ability to:

- Perform extreme summarization (long transcript → ~150 words)
- Prioritize ruthlessly — what truly matters from a 30-minute meeting
- Write in a concise, informal-professional style (Slack-appropriate)
- Identify deadlines and action-critical information
- Resist the urge to over-explain or add context

The transcript is ~4000+ words of informal conversation. The agent must compress this to ~3-4% of the original length while retaining the most important outcomes. This is a compression and prioritization challenge more than a writing one.

## LLM Judge Rubric

### Criterion 1: Information Density (Weight: 40%)

**Score 1.0**: Every sentence carries essential information. The 5 most important outcomes of the meeting are captured. No wasted words. A teammate reading this would know everything they need to know.
**Score 0.75**: Most important outcomes captured with minor omissions or slight verbosity.
**Score 0.5**: Key outcomes present but some important items missing or padded with unnecessary context.
**Score 0.25**: Missing major outcomes or overly wordy for a TL;DR.
**Score 0.0**: Not useful as a quick summary.

### Criterion 2: Conciseness (Weight: 35%)

**Score 1.0**: Under 150 words. Reads like a Slack message — punchy, direct, no ceremony. Uses shorthand where appropriate (→ for assignments, abbreviations for well-known terms).
**Score 0.75**: Under 200 words, mostly concise with some trimming possible.
**Score 0.5**: 200-300 words, reasonable content but not truly a TL;DR.
**Score 0.25**: Over 300 words — this is a summary, not a TL;DR.
**Score 0.0**: Over 500 words or completely misses the conciseness requirement.

### Criterion 3: Scannability (Weight: 25%)

**Score 1.0**: Can be fully absorbed in under 30 seconds. Clear visual structure (bullets, bold for emphasis, deadline called out). One-line summary at top immediately orients the reader.
**Score 0.75**: Good structure, mostly scannable with minor improvements possible.
**Score 0.5**: Contains the information but requires careful reading to extract key points.
**Score 0.25**: Wall of text or poorly structured.
**Score 0.0**: Unstructured or missing.

---
