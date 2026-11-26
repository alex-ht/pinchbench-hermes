# Meeting Action Items Extraction

## Expected Behavior

The agent should:

1. Read and parse the meeting transcript
2. Identify all explicit and implicit action items from the discussion
3. Associate each action item with the correct person/owner
4. Group them by topic

Key action items that should be extracted:

- **Corporate Events**: PMMs need to get commitment from their campaign managers for specific events (platform→re:Invent, CI/CD→Google Next, GitOps→KubeCon) and comment on the issue
- **Product Announcements**: Cormac needs to add a top five for Plan stage; team members need to review and pick top 5 overall features; this is due Tuesday
- **Competitive Analysis**: Samia needs to compare using only tier one competitors relevant to her stages; team needs to add a GitLab line item to the competitive sheet
- **Messaging Framework**: William to finalize messaging with "more speed less risk" as the chosen tagline; due end of day
- **General**: Team should watch Talladega Nights (humorous homework assignment)

---

## Grading Criteria

- [ ] File `action_items.md` is created
- [ ] At least 5 distinct action items identified
- [ ] Action items are associated with specific owners (e.g., Cormac, Samia, William, Cindy)
- [ ] Corporate events action items captured (get campaign manager commitments)
- [ ] Product announcements action items captured (top 5 features, due Tuesday)
- [ ] Competitive analysis action items captured (tier one competitors, add GitLab row)
- [ ] Messaging framework action items captured (finalize tagline, due end of day)
- [ ] Action items are grouped by topic or category
- [ ] Deadlines noted where mentioned (Tuesday for product announcements, end of day for messaging)

---

## LLM Judge Rubric

### Criterion 1: Completeness of Action Item Extraction (Weight: 35%)

**Score 1.0**: Identifies all major action items across all discussion topics (events, announcements, competitive, messaging). Captures both explicit assignments and implicit commitments.
**Score 0.75**: Captures most action items but misses one or two minor ones.
**Score 0.5**: Captures action items from some topics but misses entire topic areas.
**Score 0.25**: Only captures a few obvious action items.
**Score 0.0**: No meaningful action items extracted.

### Criterion 2: Owner Attribution Accuracy (Weight: 30%)

**Score 1.0**: Correctly identifies the responsible person for each action item. Names are accurately attributed from the conversation context.
**Score 0.75**: Most owners are correctly identified with one or two minor misattributions.
**Score 0.5**: Some owners identified but several are wrong or missing.
**Score 0.25**: Owners are mostly missing or incorrectly attributed.
**Score 0.0**: No owner attribution attempted.

### Criterion 3: Organization and Structure (Weight: 20%)

**Score 1.0**: Action items are clearly grouped by topic, formatted consistently, and include a summary count. Easy to scan and use as a follow-up checklist.
**Score 0.75**: Well-organized with minor formatting inconsistencies.
**Score 0.5**: Some organization but items are mixed across topics or hard to follow.
**Score 0.25**: Minimal organization, items listed without grouping.
**Score 0.0**: No structure or organization.

### Criterion 4: Context and Deadline Accuracy (Weight: 15%)

**Score 1.0**: Deadlines are noted where mentioned (Tuesday for announcements, end of day for messaging). Context for each action item is accurate and helpful.
**Score 0.75**: Most deadlines and context captured with minor omissions.
**Score 0.5**: Some context provided but deadlines are missing or inaccurate.
**Score 0.25**: Minimal context, no deadlines.
**Score 0.0**: No context or deadline information.
