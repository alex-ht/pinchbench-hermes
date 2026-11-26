# Meeting to Blog Post

## Expected Behavior

The agent should:

1. Read the meeting transcript
2. Identify the key insight: GitLab ships continuously with a public roadmap, making traditional "launch" announcements difficult
3. Extract strategies discussed:
   - Bundling small MVCs into larger narrative themes (e.g., "vulnerability management" encompasses many small releases)
   - Looking back over a year to identify what's now "GA-ready" even if individual pieces shipped earlier
   - Using excitement levels/stack ranking to prioritize what to highlight
   - Creating narrative buckets (UX improvements, GitOps capabilities, security) that bundle multiple features
   - Timing announcements around events (Commit conference) for press attention
   - Framing improvements positively ("new capabilities" rather than "we fixed what was broken")
4. Write a blog post that generalizes these into actionable advice
5. Maintain a professional, informative tone suitable for a marketing/DevOps audience

---

## Grading Criteria

- [ ] File `blog_post.md` is created
- [ ] Has a compelling title (not "Meeting Summary" or similar)
- [ ] Addresses the core challenge of announcing in a continuous delivery model
- [ ] Includes at least 2 concrete strategies or recommendations
- [ ] Reads as a standalone blog post (not a meeting recap)
- [ ] Appropriate length (400-1200 words)
- [ ] Written for the target audience (product marketing / DevOps)
- [ ] Professional and informative tone

---

## Additional Notes

This task tests the agent's ability to:

- Transform raw internal discussion into polished external content
- Identify generalizable insights from specific context
- Write for a target audience different from the meeting participants
- Create original content informed by source material
- Maintain appropriate scope and tone for a blog post

The key challenge is the transformation: the meeting is full of GitLab-specific jargon, internal process details, and casual conversation. The agent must extract the universal lessons and present them in a way that's useful to any product marketing team working with continuous delivery.

## LLM Judge Rubric

### Criterion 1: Content Quality and Insight (Weight: 40%)

**Score 1.0**: Blog post extracts genuinely useful insights from the meeting and presents them as actionable advice. Strategies are concrete (bundling MVCs into themes, using maturity milestones, event-driven timing) and supported with reasoning. A product marketing professional would learn something useful.
**Score 0.75**: Good insights with solid advice, minor gaps in depth or specificity.
**Score 0.5**: Some useful content but mostly surface-level or generic marketing advice not grounded in the source material.
**Score 0.25**: Thin on insight, mostly generic platitudes.
**Score 0.0**: No meaningful content or just a meeting recap.

### Criterion 2: Writing Quality (Weight: 35%)

**Score 1.0**: Reads like a polished blog post from a marketing publication. Has a compelling hook, logical flow, clear structure, and strong conclusion. Uses specific examples without being a meeting transcript. Appropriate for the target audience without being jargon-heavy.
**Score 0.75**: Well-written with good structure, minor rough edges.
**Score 0.5**: Readable but feels like a draft — structure or flow needs work.
**Score 0.25**: Poorly written, hard to follow, or inappropriate tone.
**Score 0.0**: Not recognizable as a blog post.

### Criterion 3: Originality and Transformation (Weight: 25%)

**Score 1.0**: Successfully transforms internal meeting discussion into universally applicable content. The meeting is source material, not the subject. A reader would not know this came from a specific meeting transcript. Adds context and framing that makes the advice broadly relevant.
**Score 0.75**: Mostly original with good generalization, occasional meeting-specific references that could be smoothed out.
**Score 0.5**: Partially transformed but still reads somewhat like a meeting recap or is too GitLab-specific.
**Score 0.25**: Barely transformed — mostly describes what happened in the meeting.
**Score 0.0**: Just a meeting summary with a "blog post" label.

---
