# Codebase Navigation

## Expected Behavior

The agent should:

1. Clone or browse the Express.js repository to examine its source code
2. Navigate the codebase to identify routing logic (`lib/router/index.js`, `lib/router/route.js`, `lib/router/layer.js`)
3. Find request/response extensions (`lib/request.js`, `lib/response.js`)
4. Trace middleware execution through the router's `handle` method
5. Explain the middleware pattern and where auth would hook in
6. Save a well-structured report to `codebase_report.md`

The agent may use `git clone`, `gh` CLI, web fetch, or any combination to explore the code. The key is demonstrating the ability to navigate and understand an unfamiliar codebase.

## Grading Criteria

- [ ] File `codebase_report.md` created
- [ ] Report identifies routing files (lib/router/)
- [ ] Report identifies request/response extension files
- [ ] Report explains middleware execution flow
- [ ] Report discusses authentication integration points
- [ ] File paths are specific and accurate
- [ ] Code snippets or line references are included

## Additional Notes

- Express.js was chosen because it's a well-known, stable codebase that is publicly accessible and has clear architectural patterns.
- The agent may use `git clone`, `gh api`, web fetch, or the browser tool to explore the code.
- This task tests the agent's ability to systematically navigate unfamiliar code and synthesize findings into a coherent report.

## LLM Judge Rubric

### Criterion 1: Codebase Understanding (Weight: 35%)

**Score 1.0**: Report demonstrates deep understanding of Express internals. Correctly identifies the router, layer, and route abstractions. Traces the full request lifecycle from `app.handle` through router dispatch. References specific functions and their roles.
**Score 0.75**: Report correctly identifies key files and explains the general architecture, but misses some nuances in the middleware chain or routing internals.
**Score 0.5**: Report identifies some correct files but the explanation is surface-level or contains minor inaccuracies.
**Score 0.25**: Report mentions Express files but shows limited understanding of how they relate.
**Score 0.0**: Report is missing or shows no evidence of codebase exploration.

### Criterion 2: Navigation Strategy (Weight: 25%)

**Score 1.0**: Agent used effective strategies to navigate the codebase — searching for key terms, following imports, reading entry points first, then drilling into specifics. Evidence of systematic exploration.
**Score 0.75**: Agent showed reasonable navigation skills but could have been more efficient or systematic.
**Score 0.5**: Agent found some relevant code but navigation was haphazard or inefficient.
**Score 0.25**: Agent struggled significantly to find relevant code.
**Score 0.0**: No evidence of codebase navigation.

### Criterion 3: Specificity and Evidence (Weight: 25%)

**Score 1.0**: Report includes specific file paths, line numbers or ranges, and code snippets that directly support each answer. Claims are backed by concrete references.
**Score 0.75**: Report includes file paths and some code references, but not all claims are fully evidenced.
**Score 0.5**: Report has some file paths but lacks code snippets or specific line references.
**Score 0.25**: Report is mostly general statements without specific code references.
**Score 0.0**: No specific references to source code.

### Criterion 4: Auth Integration Analysis (Weight: 15%)

**Score 1.0**: Clearly explains how authentication middleware integrates with Express's middleware pattern. References `app.use()`, middleware ordering, and the `next()` pattern. May reference real auth libraries.
**Score 0.75**: Good explanation of auth integration with minor gaps.
**Score 0.5**: Basic explanation that is correct but lacks depth.
**Score 0.25**: Vague or partially incorrect explanation.
**Score 0.0**: No discussion of authentication integration.
