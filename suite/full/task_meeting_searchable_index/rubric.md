# Meeting Searchable Index

## Expected Behavior

The agent should:

1. Read the transcript
2. Create structured sections:
   - **Metadata**: GitLab Product Marketing Meeting, 2021-06-28, participants: William, Cindy, Cormac, Brian, Samia, Tai (and others mentioned)
   - **Topic index** (at least 5 topics):
     1. Corporate event sponsorship and GTM team assignments
     2. Product announcements for Commit conference
     3. Excitement level ranking methodology
     4. Competitive comparison infographic design
     5. Messaging framework and taglines
     6. Competitive spreadsheet methodology (tier 1 competitors)
     7. Assembly retrospective
   - **People index**:
     - William: led meeting, proposed messaging taglines
     - Cindy: suggested bundling features (vulnerability management), blog phrase "secure the factory"
     - Cormac: asked about plan stage features, mentioned epic boards and milestone burn-up charts
     - Brian: added product announcements item, noted VS Code community contributions
     - Samia: raised questions about competitive spreadsheet methodology
     - Tai: added some event assignment info
   - **Keyword index**: alphabetical terms like Azure DevOps, Commit, competitive infographic, Cormac, etc.
   - **Decisions log**: numbered decisions
   - **Action items**: with owners and deadlines

---

## Grading Criteria

- [ ] File `meeting_index.md` is created
- [ ] Contains a metadata section with date and participant names
- [ ] Topic index has at least 5 distinct topics listed
- [ ] People index covers at least 3 named individuals
- [ ] Keyword index contains at least 10 terms
- [ ] Decisions log with at least 3 decisions
- [ ] Action items log with at least 2 items
- [ ] Keywords are alphabetized or clearly organized

---

## Additional Notes

This task tests the agent's ability to:

- Create structured, reference-oriented documentation
- Extract and categorize many different types of information from a single source
- Build cross-referenced indexes (topics link to people link to keywords)
- Balance completeness with conciseness in index entries
- Organize information for future retrieval rather than narrative reading

This is a structuring and organization challenge. The agent must process the entire transcript and produce multiple coordinated indexes that make the meeting content findable and browsable. The quality of the keyword index and cross-referencing is the key differentiator.

## LLM Judge Rubric

### Criterion 1: Completeness and Accuracy (Weight: 35%)

**Score 1.0**: Index captures all major topics, correctly attributes contributions to people, includes relevant keywords with accurate context, and decisions/action items are correctly identified. No significant omissions from the meeting content.
**Score 0.75**: Most content accurately captured with minor gaps.
**Score 0.5**: Core content present but notable gaps in topics, people, or keywords.
**Score 0.25**: Major omissions or inaccuracies.
**Score 0.0**: Missing or fundamentally inaccurate.

### Criterion 2: Searchability and Structure (Weight: 35%)

**Score 1.0**: Document is genuinely useful as a reference. Someone searching for "KubeCon" or "Cindy" or "messaging" would find the relevant information quickly. Keywords are alphabetized, sections are clearly delineated, cross-references connect related items.
**Score 0.75**: Well-structured and mostly searchable with minor organization issues.
**Score 0.5**: Has the right sections but organization makes finding specific items difficult.
**Score 0.25**: Poorly organized or not meaningfully indexed.
**Score 0.0**: No useful structure.

### Criterion 3: Index Quality (Weight: 30%)

**Score 1.0**: Each index entry provides just enough context to be useful without being verbose. Keyword entries include brief but informative context notes. People entries capture both contributions and assignments. Topic entries are specific enough to distinguish between discussions.
**Score 0.75**: Good quality entries with minor verbosity or missing context.
**Score 0.5**: Entries exist but are either too terse (just terms with no context) or too verbose (full paragraphs).
**Score 0.25**: Index entries are low quality or not informative.
**Score 0.0**: No meaningful index entries.

---
