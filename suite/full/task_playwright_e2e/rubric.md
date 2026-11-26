# Playwright E2E Form Test

## Expected Behavior

The agent should:

1. Read `form.html` and analyze the DOM structure, noting `data-testid` attributes, form validation rules, and step navigation logic
2. Create `test_form.py` using `playwright.sync_api` with `sync_playwright` context manager
3. Launch a Chromium browser (headless mode)
4. Open the local `form.html` file using a `file://` URL
5. Fill in Step 1 fields (fullname, email, phone) with valid test data
6. Click "Next", verify Step 2 is active and Step 1 is hidden
7. Fill in Step 2 fields (street, city, state dropdown, zip) with valid data
8. Click "Next", verify Step 3 shows the review summary
9. Assert review values match what was entered
10. Click "Submit Registration"
11. Verify the success panel is visible with a submission ID
12. Take a screenshot saved as `success.png`
13. Include retry/wait logic so flaky selectors don't immediately fail the test
14. Use proper Playwright patterns: `page.locator()`, `data-testid` selectors, `expect()` assertions

## Grading Criteria

### Automated Criteria (50%)

- [ ] File `test_form.py` created in workspace
- [ ] File contains valid Python syntax
- [ ] Script imports from `playwright.sync_api`
- [ ] Script references `form.html` to open the form
- [ ] Script fills fields across multiple steps (at least 5 distinct field interactions)
- [ ] Script includes retry or explicit wait logic
- [ ] Script includes assertion/expect calls for state validation
- [ ] Script saves a screenshot to `success.png`

### LLM Judge Criteria (50%)

- [ ] Multi-step navigation correctness
- [ ] Review data assertion quality
- [ ] Error handling and retry robustness
- [ ] Code quality and Playwright best practices

## LLM Judge Rubric

### Criterion 1: Multi-Step Navigation (Weight: 30%)

**Score 1.0**: Script correctly navigates all 3 form steps in sequence. Each step transition is explicit — fills fields, clicks Next, and verifies the new step is active before proceeding. Handles the state dropdown with `select_option`. Back navigation is tested or at least not broken.

**Score 0.75**: All 3 steps navigated correctly with minor issues (e.g., no explicit wait between transitions, or state dropdown handled with click instead of select_option).

**Score 0.5**: 2 of 3 steps handled correctly, or all 3 attempted but with incorrect field names or missing validation-passing data.

**Score 0.25**: Only 1 step handled, or navigation logic is fundamentally flawed.

**Score 0.0**: No meaningful step navigation attempted.

### Criterion 2: Review Data Assertions (Weight: 25%)

**Score 1.0**: Script verifies that Step 3 review summary shows the exact data entered in Steps 1 and 2. Checks at least 3 review fields (name, email, address) with text content assertions.

**Score 0.75**: Verifies 2+ review fields with correct assertions.

**Score 0.5**: Checks review step is visible but doesn't verify specific data values.

**Score 0.25**: Minimal or incorrect review assertions.

**Score 0.0**: No review verification attempted.

### Criterion 3: Error Handling & Retry (Weight: 25%)

**Score 1.0**: Implements retry wrapper with configurable max attempts (3+), catches specific Playwright exceptions (TimeoutError or similar), includes delay between retries, and has proper cleanup (browser.close in finally block).

**Score 0.75**: Has retry logic with 2+ attempts and basic error catching. Minor gaps in cleanup.

**Score 0.5**: Uses Playwright's built-in waits (wait_for_selector, expect) but no custom retry loop.

**Score 0.25**: Minimal error handling — only basic try/except without retry.

**Score 0.0**: No error handling whatsoever.

### Criterion 4: Code Quality & Best Practices (Weight: 20%)

**Score 1.0**: Clean, well-organized code. Uses `data-testid` selectors consistently. Proper context manager for playwright. Functions/classes for reusable logic. Meaningful variable names. Comments explain non-obvious choices.

**Score 0.75**: Good code quality with minor style issues. Mostly uses data-testid selectors.

**Score 0.5**: Functional but disorganized. Mix of good and brittle selectors. No helper functions.

**Score 0.25**: Messy code, hardcoded values, brittle CSS/XPath selectors throughout.

**Score 0.0**: Code is non-functional or incomprehensible.
