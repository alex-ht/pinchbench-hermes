# Meeting Competitor Analysis Extraction

## Expected Behavior

The agent should:

1. Read the meeting transcript carefully
2. Extract all competitor names and classify them

Key competitors and details:

- **Tier 1 competitors** (the focus of current analysis): Azure DevOps (ADO), Atlassian, GitHub, Jenkins, JFrog, CloudBees
- **Tier classification**: The team previously tiered competitors into tier 1, 2, and 3; currently focusing only on tier 1
- **Stage relevance**: Not all tier 1 competitors apply to all stages (e.g., CloudBees may not be relevant for Monitor; GitHub may not be relevant for Monitor)
- **Platform positioning**: Some competitors (Azure DevOps, GitHub, Atlassian, JFrog) position themselves as platforms; Jenkins/CloudBees do not
- **Methodology**: The competitive spreadsheet was copy-pasted with the same 6 competitors on every stage tab, which was identified as wrong — only relevant competitors should appear per stage
- **GitLab line item**: The team decided to add a GitLab row to the comparison so the sheet doesn't only show what GitLab is better at
- **Feature selection lens**: Features should be chosen from a market lens (what buyers shop for), not a GitLab-only lens; should include some competitor-only features for honesty
- **Infographic approach**: New design uses green-only colors (no red) to appear as a helpful industry comparison rather than a competitive attack piece

---

## Grading Criteria

- [ ] File `competitor_analysis.md` is created
- [ ] All tier 1 competitors listed (ADO/Azure DevOps, Atlassian, GitHub, Jenkins, JFrog, CloudBees)
- [ ] Tier classification system mentioned (tier 1, 2, 3)
- [ ] Stage-specific relevance discussed (not all competitors apply to all stages)
- [ ] Platform vs non-platform distinction captured (GitHub, ADO, Atlassian, JFrog as platforms; Jenkins/CloudBees not)
- [ ] Decision to add GitLab line item captured
- [ ] Market lens approach for feature selection noted
- [ ] Infographic design philosophy captured (green-only, comparison not attack)
- [ ] Methodology decision about focusing on tier 1 first captured

---

## LLM Judge Rubric

### Criterion 1: Competitor Identification Completeness (Weight: 30%)

**Score 1.0**: All six tier 1 competitors are identified (Azure DevOps, Atlassian, GitHub, Jenkins, JFrog, CloudBees) with accurate tier classification and discussion of the tier system.
**Score 0.75**: Most competitors identified with tier information, missing one or two.
**Score 0.5**: Several competitors identified but tier system not well explained.
**Score 0.25**: Only a few competitors mentioned without classification.
**Score 0.0**: No competitors identified.

### Criterion 2: Strategic Positioning Analysis (Weight: 30%)

**Score 1.0**: Captures the full nuance of GitLab's positioning approach: market lens for features, platform vs. non-platform distinction, green-only infographic for comparison (not attack), adding GitLab row for honest comparison, and the goal of creating a helpful industry resource.
**Score 0.75**: Captures most positioning elements with minor gaps.
**Score 0.5**: Some positioning insights but misses key strategic decisions.
**Score 0.25**: Surface-level mention of competitive positioning.
**Score 0.0**: No positioning analysis.

### Criterion 3: Stage-Specific Mapping (Weight: 20%)

**Score 1.0**: Clearly explains that not all competitors apply to all stages, gives specific examples (e.g., CloudBees/GitHub not relevant for Monitor), and notes the spreadsheet copy-paste issue that was identified.
**Score 0.75**: Good understanding of stage relevance with minor gaps.
**Score 0.5**: Mentions stage relevance but lacks specifics.
**Score 0.25**: Vague reference to stages.
**Score 0.0**: No stage-specific analysis.

### Criterion 4: Methodology Clarity (Weight: 20%)

**Score 1.0**: Clearly documents the agreed methodology: tier 1 focus first, then expand; only relevant competitors per stage; features from market lens; add GitLab for comparison. Presents this as actionable guidance.
**Score 0.75**: Most methodology decisions captured.
**Score 0.5**: Some methodology mentioned but incomplete.
**Score 0.25**: Vague methodology description.
**Score 0.0**: No methodology documented.
