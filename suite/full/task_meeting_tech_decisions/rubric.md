# Meeting Decisions Extraction

## Expected Behavior

The agent should:

1. Read and parse the meeting transcript
2. Distinguish between decisions (conclusions reached) and open discussions
3. Capture the context behind each decision

Key decisions that should be identified:

1. **Event assignments**: Platform team → AWS re:Invent, CI/CD → Google Next, GitOps → KubeCon
2. **Product announcements approach**: Bundle small MVCs into larger themes (e.g., vulnerability management) rather than listing individual features; reuse GitLab 14.0 content plus new additions
3. **Top 5 feature selection**: Team to select top 5 overall features from all stages for the Commit keynote (rather than 3 per stage)
4. **Competitive sheet methodology**: Use only tier one competitors; only include competitors relevant to each specific stage (not all 5 for every stage); add a GitLab line item for comparison
5. **Infographic colors**: Keep the green-only color scheme (no red/yellow) to maintain a comparison tone rather than competitive attack
6. **Messaging tagline selection**: "More speed less risk" chosen as the final tagline (over alternatives like "move fast with confidence", "no trade-offs", etc.)
7. **Stage naming**: Acknowledged stages like "configure" and "monitor" are not descriptive enough but will keep them for now; the next iteration will add click-through detail pages

---

## Grading Criteria

- [ ] File `decisions.md` is created
- [ ] At least 5 distinct decisions identified
- [ ] Event assignment decisions captured (re:Invent, Google Next, KubeCon)
- [ ] Product announcement bundling approach captured
- [ ] Competitive methodology decisions captured (tier one only, relevant stages, GitLab row)
- [ ] Messaging tagline decision captured ("more speed less risk")
- [ ] Infographic color decision captured (green only, no red)
- [ ] Context provided for each decision
- [ ] Decision status indicated (final vs needs follow-up)

---

## LLM Judge Rubric

### Criterion 1: Decision Identification Accuracy (Weight: 35%)

**Score 1.0**: Identifies all major decisions including event assignments, announcement approach, competitive methodology, infographic colors, and messaging tagline. Correctly distinguishes decisions from ongoing discussions.
**Score 0.75**: Captures most decisions but misses one or includes an item that was discussed but not decided.
**Score 0.5**: Captures some decisions but misses several or conflates discussions with decisions.
**Score 0.25**: Only identifies one or two obvious decisions.
**Score 0.0**: No meaningful decisions identified.

### Criterion 2: Context Quality (Weight: 25%)

**Score 1.0**: Each decision includes accurate context explaining what prompted the discussion, what alternatives were considered, and why the chosen option was selected.
**Score 0.75**: Most decisions have good context with minor gaps.
**Score 0.5**: Some context provided but missing key reasoning or alternatives considered.
**Score 0.25**: Minimal context, decisions listed without explanation.
**Score 0.0**: No context provided.

### Criterion 3: Participant Attribution (Weight: 20%)

**Score 1.0**: Correctly identifies who advocated for each position and who was involved in reaching consensus. Names are accurately drawn from the transcript.
**Score 0.75**: Most participants correctly identified with minor errors.
**Score 0.5**: Some participants identified but several are missing or misattributed.
**Score 0.25**: Minimal participant identification.
**Score 0.0**: No participant attribution.

### Criterion 4: Structure and Usefulness (Weight: 20%)

**Score 1.0**: Decisions are clearly formatted with consistent structure, include a useful summary, and indicate which decisions are final vs. needing follow-up. Could be used directly as meeting minutes.
**Score 0.75**: Well-structured with minor formatting issues.
**Score 0.5**: Readable but inconsistently structured or missing summary.
**Score 0.25**: Poorly organized, hard to use as reference.
**Score 0.0**: No usable structure.
