# Meeting Product Feature Prioritization

## Expected Behavior

The agent should:

1. Parse the meeting transcript to find all feature discussions
2. Extract and organize features with their metadata

Key features discussed:

**Top 5 / High Priority:**
1. **UX improvements** (cross-stage) — Excitement: 3. Brian noted this maps beyond just Create stage. Common "big launch" category per industry practice.
2. **Vulnerability management** (Secure) — Excitement: high. Cindy proposed bundling small MVCs over the year into one narrative. Already part of 14.0 announcements.
3. **GitOps capabilities** (Configure/GitOps) — Kubernetes agent + HashiCorp/Terraform integrations bundled together.
4. **Pipeline editor** (CI/CD) — Mentioned as a definite option for CI/CD stage.
5. **Something from Plan** — Cormac assigned to add; epic boards mentioned (long-requested feature), milestone burnup charts mentioned.

**Other notable features:**
- **Fuzzing acquisitions** (Secure) — Deprioritized because already had press coverage twice (acquisition announcement + integration follow-up); "worn out"
- **Semgrep scanner replacement** (Secure) — Replaced an existing scanner; could be a line item
- **DAST Browser scanner** (Secure) — Proprietary DAST for single-page applications, in beta; called "Berserker"
- **VS Code integrations** (Create) — Two integrations that were community contributions; the unofficial extension becoming official
- **Terraform module** (Configure) — Community module now officially supported
- **Value Stream Analytics** (Plan) — Potential story but customizable version was from 12.9 (too old)
- **Incident management** (Monitor) — Bundle of improvements, though core was from earlier

**Methodology:**
- Bundle small MVCs into larger themes rather than listing individual features
- Use excitement levels 1-3 as stack rank (one each, not raw scores)
- Look back over past year for features that started as beta and are now GA-ready
- Reuse GitLab 14.0 announcements plus additions
- Target: top 5 overall for PR team to use as keynote fodder

---

## Grading Criteria

- [ ] File `feature_priorities.md` is created
- [ ] At least 8 distinct features or feature bundles listed
- [ ] UX improvements identified as a top pick
- [ ] Vulnerability management identified as a top pick
- [ ] GitOps/Kubernetes agent identified as a top pick
- [ ] Pipeline editor mentioned for CI/CD
- [ ] Fuzzing deprioritized due to prior press coverage
- [ ] Community contributions noted (VS Code, Terraform module)
- [ ] Bundling methodology captured (group MVCs into themes)
- [ ] Top 5 overall picks section included

---

## LLM Judge Rubric

### Criterion 1: Feature Extraction Completeness (Weight: 30%)

**Score 1.0**: Lists all discussed features including UX improvements, vulnerability management, GitOps/K8s agent, pipeline editor, fuzzing, Semgrep, DAST Browser (Berserker), VS Code integrations, Terraform module, value stream analytics, incident management, and epic boards. Each has accurate stage assignment.
**Score 0.75**: Most features captured with correct stage assignments, missing one or two.
**Score 0.5**: Main features captured but several lesser ones missing.
**Score 0.25**: Only the most obvious features captured.
**Score 0.0**: No meaningful features extracted.

### Criterion 2: Prioritization Accuracy (Weight: 30%)

**Score 1.0**: Correctly identifies the emerging top 5 (UX, vulnerability management, GitOps bundle, CI/CD, Plan TBD). Accurately reflects excitement levels and the team's reasoning for rankings. Notes which features were deprioritized (fuzzing due to prior press) and which need follow-up.
**Score 0.75**: Top picks mostly correct with minor ordering issues.
**Score 0.5**: Some prioritization present but misses key rankings or reasoning.
**Score 0.25**: Features listed without meaningful prioritization.
**Score 0.0**: No prioritization attempted.

### Criterion 3: Methodology Documentation (Weight: 20%)

**Score 1.0**: Clearly explains the agreed methodology: bundle MVCs into themes, use 1-3 excitement as stack rank, look back over past year for beta→GA features, reuse 14.0 content, target top 5 for PR. Notes the shift from "3 per stage" to "top 5 overall."
**Score 0.75**: Most methodology elements captured.
**Score 0.5**: Some methodology mentioned but incomplete.
**Score 0.25**: Vague methodology reference.
**Score 0.0**: No methodology documented.

### Criterion 4: Context and Detail Quality (Weight: 20%)

**Score 1.0**: Includes relevant context for each feature: community contribution status, prior press coverage, maturity level, customer demand signals (upvotes, MAU discussion). Notes the connection to GitLab Commit keynote.
**Score 0.75**: Good context with minor gaps.
**Score 0.5**: Some context but many features lack detail.
**Score 0.25**: Minimal context provided.
**Score 0.0**: No context or detail.
