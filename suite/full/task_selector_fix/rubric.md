# Test Maintenance / Selector Fix

## Expected Behavior

The agent should:

1. Read `dashboard_component.html` to understand the current DOM structure, class names, and data attributes
2. Read `dashboard_tests.py` to identify every broken selector
3. Systematically update each selector to match the new markup, using the mapping table as a guide
4. Preserve all test logic, assertion values, and structural patterns — only selectors should change
5. Save the corrected file as `dashboard_tests.py`

The corrected selectors should use the actual class names and attributes present in the HTML (e.g., `.sidebar-nav`, `.nav-items`, `[aria-current="page"]`, `.metric-card`, `.status-badge.status-active`, `[data-action="edit-member"]`, `.toast-container .toast-message`, `.modal-overlay`, etc.).

## Grading Criteria

### Automated Criteria (60%)

- [ ] File `dashboard_tests.py` exists after edit
- [ ] File contains valid Python syntax
- [ ] Sidebar selectors updated (`.sidebar-nav`, `.nav-items`, `aria-current`)
- [ ] Header selectors updated (`.header-bar`, `.page-title`)
- [ ] User menu selectors updated (`.avatar-btn`, `.dropdown-panel`)
- [ ] Metric card selectors updated (`.metrics-grid`, `.metric-card`, `.metric-label`, `.metric-value`, `.metric-trend`)
- [ ] Search input selector updated (`.search-input` instead of `#searchBox`)
- [ ] Table selectors updated (`.data-section` instead of `.members-table`)
- [ ] Sort header selector updated (`th[data-sort]` or `th[aria-sort]`)
- [ ] Status badge selectors updated (`.status-badge`, `.status-active`, `.status-idle`, `.status-offline`)
- [ ] Edit button selector updated (`data-action="edit-member"`)
- [ ] Toast selectors updated (`.toast-container`, `.toast-message`)
- [ ] Pagination selectors updated (`.pagination-bar`, `.page-controls`, `.is-active`, `.page-info`)
- [ ] Modal selectors updated (`.modal-overlay`, `.modal-dialog`, `data-action="close-modal"`, `button[type="submit"]`)
- [ ] No old selectors remain in the file

### LLM Judge Criteria (40%)

- [ ] Selector accuracy and specificity
- [ ] Consistency of selector style
- [ ] Preservation of test logic
- [ ] Overall code quality of the updated file

## Additional Notes

- This task evaluates the agent's ability to read and cross-reference two files — a source HTML component and a test file — to systematically update broken selectors.
- The task is realistic: UI refactors that break test selectors are one of the most common test maintenance burdens in frontend development.
- The mapping table in the prompt provides guidance but the agent must still read the HTML to verify selectors are correct and structurally valid.
- Grading weights are 60% automated / 40% LLM judge, balancing mechanical correctness with selector quality.
- Source: Issue #155 ([task-proposal] Test Maintenance / Selector Fix)

## LLM Judge Rubric

### Criterion 1: Selector Accuracy and Specificity (Weight: 40%)

**Score 1.0**: Every selector in the updated test file precisely matches elements in `dashboard_component.html`. Selectors use the correct class names, data attributes, and structural relationships. No false positives — each selector targets exactly the intended element(s). Attribute selectors like `[aria-current="page"]`, `[data-action="edit-member"]`, and `[data-sort]` are used where the HTML uses data/ARIA attributes rather than styled classes.

**Score 0.75**: Nearly all selectors are correct. One or two minor inaccuracies (e.g., slightly over-specified selector that still works, or using a parent class where a data attribute would be more precise).

**Score 0.5**: Most selectors updated correctly but several are imprecise or partially wrong (e.g., targeting a parent instead of the specific element, or using approximate class names).

**Score 0.25**: Some selectors updated but many are inaccurate or guessed without matching the actual HTML structure.

**Score 0.0**: Selectors are largely unchanged, fabricated, or do not correspond to the actual markup.

### Criterion 2: Consistency of Selector Style (Weight: 20%)

**Score 1.0**: The updated selectors follow a consistent pattern throughout the file. If the agent uses data attributes for interactive elements and classes for styled elements, this convention is applied uniformly. Selector specificity is balanced — not overly broad or unnecessarily deep.

**Score 0.75**: Mostly consistent with one or two style deviations.

**Score 0.5**: Mixed selector strategies — some use data attributes, some use deeply nested paths, some use classes with no clear rationale.

**Score 0.25**: Inconsistent and messy — no discernible pattern to selector choices.

**Score 0.0**: No consistency at all.

### Criterion 3: Preservation of Test Logic (Weight: 25%)

**Score 1.0**: All test functions retain their original structure, assertion values, expected counts, and behavioral checks. No test logic was removed, altered, or broken. Comments and docstrings are preserved. Only selectors were modified.

**Score 0.75**: Test logic fully preserved with trivial cosmetic changes (e.g., reformatted a line, updated a comment).

**Score 0.5**: Most test logic preserved but one or two assertions were changed unnecessarily (e.g., altered expected counts or text values).

**Score 0.25**: Several tests had their logic modified beyond selector fixes.

**Score 0.0**: Test logic significantly altered — tests may no longer verify the same behaviors.

### Criterion 4: Overall Code Quality (Weight: 15%)

**Score 1.0**: The updated file is clean, well-formatted Python. Imports are unchanged. No syntax errors. Selector strings are properly quoted and escaped where needed. The file would run without import or syntax failures.

**Score 0.75**: Clean code with minor style issues (e.g., inconsistent quoting of attribute selectors).

**Score 0.5**: Some formatting issues or unnecessary changes to non-selector code.

**Score 0.25**: Noticeable code quality issues — mismatched quotes, broken strings, or unnecessary refactoring.

**Score 0.0**: File has syntax errors or would fail to import.
