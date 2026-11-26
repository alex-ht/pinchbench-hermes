# Meeting Messaging Framework Extraction

## Expected Behavior

The agent should:

1. Parse the transcript to find the messaging framework discussion
2. Identify the three messaging pillars and all candidate phrases

Key messaging content:

**Pillar 1 — Transparency/Single Platform:**
- "From roadmap to company vision, we are transparent" (original)
- "A single source of truth, countless possibilities" (proposed, well-liked)
- "All-in-one for everyone" (proposed, William liked it but acknowledged not everyone's cup of tea)

**Pillar 2 — End-to-end control:**
- "Automate nearly anything, collaborate on everything" (original)
- "End to end control over your software factory" (proposed, described as less catchy but descriptive)

**Pillar 3 — Speed/Security:**
- "Scale up, speed up, test up" (original — William hated it, especially "test up")
- "Move fast with confidence" (proposed — liked the sentiment but poor parity with other noun phrases)
- "More speed less risk" (proposed — team consensus favorite)
- "Increase speed and stay on track" (proposed — not liked)
- "Velocity with confidence" (mentioned as a concept)
- "No trade-offs" (briefly entertained, rejected because engineer mindset says there's always trade-offs)
- "More speed less risk with confidence" (suggested combination)

**Evaluation criteria discussed:**
- Parity of tone (noun phrases should match noun phrases)
- Catchiness/pithiness
- Technical accuracy (no absolute claims like "no trade-offs" or "100% secure")
- Ability to use in parallel construction ("With GitLab you get X")

**Final selections:**
- "A single source of truth, countless possibilities"
- "End to end control over your software factory"
- "More speed less risk"

**Security sub-tagline:**
- "Secure the factory and its deliverables" (credited to Cindy's blog post)

---

## Grading Criteria

- [ ] File `messaging_framework.md` is created
- [ ] All three messaging pillars identified
- [ ] Multiple candidate phrases listed per pillar
- [ ] "More speed less risk" identified as the chosen tagline for speed/security
- [ ] "A single source of truth, countless possibilities" identified as chosen for transparency pillar
- [ ] Rejected alternatives listed with reasons (e.g., "test up" rejected, "no trade-offs" rejected)
- [ ] Evaluation criteria captured (parity/tone, catchiness, accuracy)
- [ ] "Secure the factory and its deliverables" captured as security sub-tagline
- [ ] Final selections clearly distinguished from alternatives

---

## LLM Judge Rubric

### Criterion 1: Completeness of Options Captured (Weight: 30%)

**Score 1.0**: Lists all proposed taglines/phrases across all three pillars, including originals and alternatives. At least 8-10 distinct phrases captured with correct pillar grouping.
**Score 0.75**: Most phrases captured with correct grouping, missing one or two.
**Score 0.5**: Several phrases captured but missing entire alternatives or a pillar.
**Score 0.25**: Only captures the final selections without alternatives.
**Score 0.0**: No meaningful options captured.

### Criterion 2: Evaluation Criteria and Reasoning (Weight: 25%)

**Score 1.0**: Accurately captures the evaluation framework: parity of tone, catchiness, technical accuracy, parallel construction ability. Includes specific reasoning for rejections (e.g., "test up" sounds goofy, "no trade-offs" contradicts engineering mindset, "move fast with confidence" lacks noun-phrase parity).
**Score 0.75**: Most evaluation criteria captured with good reasoning.
**Score 0.5**: Some criteria mentioned but reasoning is incomplete.
**Score 0.25**: Minimal reasoning provided.
**Score 0.0**: No evaluation criteria or reasoning.

### Criterion 3: Final vs. Rejected Distinction (Weight: 25%)

**Score 1.0**: Clearly separates final selections from rejected alternatives. Easy to identify what was chosen and what was discarded.
**Score 0.75**: Good distinction with minor ambiguity.
**Score 0.5**: Some distinction but reader has to infer which are final.
**Score 0.25**: All options mixed together without clear resolution.
**Score 0.0**: No distinction made.

### Criterion 4: Nuance and Attribution (Weight: 20%)

**Score 1.0**: Captures who proposed what, includes the Cindy blog post credit for "secure the factory and its deliverables," notes the Ash Withers inspiration, and reflects the collaborative dynamic of the exercise.
**Score 0.75**: Good attribution with minor gaps.
**Score 0.5**: Some attribution but misses key contributions.
**Score 0.25**: No attribution of ideas to individuals.
**Score 0.0**: No nuance or attribution.
