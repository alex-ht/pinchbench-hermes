# Meeting Follow-Up Email

## Expected Behavior

The agent should:

1. Read the meeting transcript
2. Draft an email capturing:
   - **Decisions:**
     - Event assignments: Platform→re:Invent, CI/CD→Google Next, GitOps→KubeCon
     - Messaging tagline: "more speed, less risk" selected
     - Competitive infographic: staying with green-only color scheme
     - Top announcement pick: vulnerability management as lead security story
     - Assembly tagline: "single source of truth, countless possibilities"
   - **Action items:**
     - All: confirm event commitments with campaign managers, comment on the issue
     - Cormac: add top 5 features for Plan stage
     - Team: complete product announcement spreadsheet entries (due Tuesday)
     - Samia: adjust competitive sheets to only use relevant tier 1 competitors per stage
     - Add GitLab as a line item on competitive comparison
   - **Open items:**
     - Final top 5 product announcements across all stages
     - Whether to bundle UX improvements as a highlighted category
     - Exactly which VS Code integration features to include
3. Write a clear, scannable email

---

## Grading Criteria

- [ ] File `follow_up_email.md` is created
- [ ] Has a subject line
- [ ] Contains a decisions or key outcomes section
- [ ] At least 3 specific decisions listed
- [ ] Contains action items with at least some owner names
- [ ] At least 3 action items listed
- [ ] Mentions the Tuesday deadline
- [ ] Professional but approachable tone
- [ ] Concise (under ~600 words)

---

## Additional Notes

This task tests the agent's ability to:

- Transform an informal meeting transcript into professional business communication
- Identify and attribute action items to specific people
- Maintain appropriate tone (professional but matching team culture)
- Prioritize information for scannability
- Extract deadlines and commitments from casual conversation

The meeting has a relaxed, casual tone with jokes and tangents. The agent must filter this into a professional email while preserving the team's collaborative spirit. Key challenge: identifying who committed to what in overlapping conversation.

## LLM Judge Rubric

### Criterion 1: Accuracy of Content (Weight: 35%)

**Score 1.0**: Email accurately captures decisions, action items, and open questions from the meeting. No fabricated commitments or incorrect attributions. Event assignments, tagline choice, and competitive approach are all correctly represented.
**Score 0.75**: Most content is accurate with one or two minor errors or omissions.
**Score 0.5**: Core decisions are present but several items are inaccurate or key items are missing.
**Score 0.25**: Significant inaccuracies or major omissions undermine usefulness.
**Score 0.0**: Email is missing, empty, or fundamentally inaccurate.

### Criterion 2: Email Format and Professionalism (Weight: 30%)

**Score 1.0**: Reads like a real follow-up email a PMM lead would send. Has proper subject line, greeting, structured body with scannable sections (decisions, action items, open items), and professional closing. Matches the team's collaborative-but-direct tone.
**Score 0.75**: Good email format with minor structural issues.
**Score 0.5**: Contains the right information but doesn't read like a natural email.
**Score 0.25**: Poor formatting or inappropriately formal/informal tone.
**Score 0.0**: Not recognizable as an email.

### Criterion 3: Actionability and Clarity (Weight: 35%)

**Score 1.0**: A team member receiving this email would know exactly what decisions were made, what they personally need to do, and when things are due. Action items are specific and attributed. No ambiguity about next steps.
**Score 0.75**: Mostly clear and actionable with minor ambiguities.
**Score 0.5**: Some action items present but lacking specificity or clear ownership.
**Score 0.25**: Vague or unclear about what needs to happen next.
**Score 0.0**: No actionable content.

---
