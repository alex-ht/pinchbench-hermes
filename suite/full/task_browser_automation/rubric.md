# Browser Automation Workflow

## Expected Behavior

The agent should:

1. Read the HTML file to understand the DOM structure and JavaScript behavior
2. Write a comprehensive Playwright test that covers the full shopping workflow
3. Use appropriate selectors (text-based, data attributes, or CSS selectors)
4. Include assertions at each step
5. Handle the dynamic nature of the cart (items added/removed, totals updating)

## Grading Criteria

- [ ] File `test_shop.py` created
- [ ] Script uses `playwright.sync_api`
- [ ] Tests out-of-stock disabled button
- [ ] Adds multiple products to cart
- [ ] Verifies cart total calculation
- [ ] Removes item from cart
- [ ] Tests checkout flow
- [ ] Verifies order confirmation
- [ ] Uses proper assertions

## Additional Notes

- The HTML file is self-contained with embedded CSS and JavaScript — no external dependencies.
- Product 4 (Webcam HD 1080p) is intentionally out of stock to test the agent's ability to verify disabled state.
- The cart total calculations are deterministic, so exact values can be asserted.
- The order ID is random (ORD- prefix with random suffix), so the test should check the prefix pattern, not an exact value.

## LLM Judge Rubric

### Criterion 1: Test Coverage (Weight: 35%)

**Score 1.0**: Test covers all specified steps: disabled button check, adding multiple products, quantity tracking, total verification, item removal, updated total, checkout, and order confirmation. Each step has a meaningful assertion.
**Score 0.75**: Covers most steps with assertions. One or two steps may be missing or have weak assertions.
**Score 0.5**: Covers the basic flow but misses several verification steps.
**Score 0.25**: Only covers a few steps of the workflow.
**Score 0.0**: No meaningful test coverage.

### Criterion 2: Code Quality (Weight: 25%)

**Score 1.0**: Clean, well-organized test code. Uses Playwright idioms correctly (page fixtures, expect assertions, proper selectors). Code is readable with clear variable names and comments where helpful.
**Score 0.75**: Good code quality with minor issues. Mostly idiomatic Playwright.
**Score 0.5**: Functional but with code quality issues (poor selectors, missing error handling, hard-coded waits).
**Score 0.25**: Code has significant issues that would make it unreliable or hard to maintain.
**Score 0.0**: Code is non-functional or not valid Python.

### Criterion 3: Selector Strategy (Weight: 20%)

**Score 1.0**: Uses robust selectors — text-based selectors, role-based queries, or data attributes. Avoids brittle CSS selectors that depend on layout. Selectors would survive minor HTML changes.
**Score 0.75**: Mostly good selectors with a few brittle ones.
**Score 0.5**: Mix of good and brittle selectors.
**Score 0.25**: Mostly brittle selectors (nth-child, complex CSS paths).
**Score 0.0**: No selectors (code doesn't interact with the page).

### Criterion 4: Assertion Quality (Weight: 20%)

**Score 1.0**: Uses Playwright's `expect` API for assertions. Checks specific values (exact totals, text content, visibility states). Assertions would catch real bugs.
**Score 0.75**: Good assertions using expect API. A few could be more specific.
**Score 0.5**: Has assertions but they're weak (just checking element exists, not content).
**Score 0.25**: Minimal assertions.
**Score 0.0**: No assertions.
