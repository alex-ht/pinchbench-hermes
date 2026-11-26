# Commit Message Writer

## Expected Behavior

The agent should read the diff and identify:

- A `rememberMe` option was added to session creation with an extended TTL.
- A new `refreshSession` function was added to reset session TTL.
- Corresponding tests were added for both changes.

A strong commit message will:

- Use an appropriate type like `feat` with a scope like `auth` or `session`.
- Have a concise subject summarizing the feature (e.g., "add remember-me and session refresh support").
- Include a body explaining the motivation: persistent sessions for users who opt in, and the ability to extend active sessions.
- Mention the test coverage in the body without excessive detail.

## Grading Criteria

- [ ] File `commit_message.txt` is created
- [ ] Uses Conventional Commits format (`type(scope): description`)
- [ ] Subject line is 72 characters or fewer
- [ ] Includes a body separated by a blank line
- [ ] Body explains the motivation/why, not just a restatement of the diff
- [ ] Accurately summarizes all changes in the diff
- [ ] No raw diff content or markdown formatting in the output

## Additional Notes

- This task evaluates whether the agent can read a code diff and produce a clear, well-structured commit message following industry conventions.
- The diff is intentionally multi-faceted (new parameter, new function, tests) to test whether the agent synthesizes changes into a coherent narrative rather than listing them mechanically.

## LLM Judge Rubric

### Criterion 1: Format Compliance (Weight: 25%)

**Score 1.0**: Follows Conventional Commits precisely — correct type, optional scope, imperative subject under 72 chars, blank line before body.

**Score 0.75**: Mostly correct format with one minor issue (e.g., slightly over 72 chars, or missing scope).

**Score 0.5**: Recognizable commit message format but deviates from Conventional Commits in notable ways.

**Score 0.25**: Has a subject and body but no conventional structure.

**Score 0.0**: Not a recognizable commit message format.

### Criterion 2: Subject Line Quality (Weight: 25%)

**Score 1.0**: Concise, imperative, accurately captures the main change (remember-me sessions and/or session refresh). Does not overload with unnecessary detail.

**Score 0.75**: Good summary with minor wording issues or slightly too broad/narrow.

**Score 0.5**: Understandable but vague or partially inaccurate summary.

**Score 0.25**: Misleading or overly generic (e.g., "update session code").

**Score 0.0**: Missing or completely inaccurate subject.

### Criterion 3: Body Quality — Motivation and Context (Weight: 30%)

**Score 1.0**: Body clearly explains why the changes were made (e.g., users need persistent sessions, sessions should be refreshable), covers both features, and mentions test additions without excessive detail.

**Score 0.75**: Body provides good context with minor gaps (e.g., misses one of the two features or omits mention of tests).

**Score 0.5**: Body exists but is mostly a restatement of what the diff does rather than why.

**Score 0.25**: Minimal body that adds little beyond the subject line.

**Score 0.0**: No body or body contains raw diff / irrelevant content.

### Criterion 4: Accuracy and Completeness (Weight: 20%)

**Score 1.0**: Message accurately reflects all changes: `rememberMe` parameter, extended TTL, new `refreshSession` function, and associated tests. No fabricated details.

**Score 0.75**: Captures most changes accurately with one minor omission.

**Score 0.5**: Captures the general idea but misses significant changes or includes inaccuracies.

**Score 0.25**: Major inaccuracies or most changes omitted.

**Score 0.0**: Does not reflect the actual diff content.
