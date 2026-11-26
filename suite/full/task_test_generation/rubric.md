# Test Generation

## Expected Behavior

The agent should:

1. Read `order_processor.py` and understand all public methods, class constants, and exception types
2. Create `test_order_processor.py` with pytest-style tests
3. Cover all 7 public methods: `validate_order`, `calculate_subtotal`, `apply_discount`, `calculate_tax`, `check_stock`, `estimate_delivery`, `process_order`
4. Test happy paths and error paths for each method
5. Use `pytest.raises` for exception testing
6. Use fixtures or helper functions to DRY up test data
7. Write tests that would actually pass when run against the source module

## Grading Criteria

### Automated Criteria (60%)

- [ ] File `test_order_processor.py` created in workspace
- [ ] File contains valid Python syntax
- [ ] File imports pytest
- [ ] File imports from order_processor module
- [ ] Tests cover validate_order (including exception cases)
- [ ] Tests cover calculate_subtotal
- [ ] Tests cover apply_discount (tiers and coupons)
- [ ] Tests cover calculate_tax
- [ ] Tests cover check_stock
- [ ] Tests cover estimate_delivery
- [ ] Tests cover process_order (integration)
- [ ] Tests actually pass when executed

### LLM Judge Criteria (40%)

- [ ] Edge case coverage quality
- [ ] Test organization and readability
- [ ] Use of fixtures and helpers
- [ ] Assertion quality and specificity

## Additional Notes

- This task evaluates the agent's ability to generate useful, runnable tests from reading source code.
- The source module is self-contained with no external dependencies, so tests should run with only pytest installed.
- Grading weights are 60% automated / 40% LLM judge, reflecting the importance of both functional correctness and test quality.
- Source: Issue #140 (ClawBytes: Test Factory)

## LLM Judge Rubric

### Criterion 1: Edge Case Coverage (Weight: 35%)

**Score 1.0**: Tests cover all important edge cases: empty items list, zero quantity, negative price, unknown region (0% tax), all discount tiers and boundaries, coupon codes (SAVE20, WELCOME10, invalid/None), coupon vs tier non-stacking, empty warehouse stock, partial stock, priority vs standard delivery, Canadian vs US regions.

**Score 0.75**: Most edge cases covered (8+ of the above). Minor gaps in boundary testing.

**Score 0.5**: Several edge cases covered but missing significant scenarios like discount tier boundaries or coupon stacking behavior.

**Score 0.25**: Only basic happy-path tests with 1-2 edge cases.

**Score 0.0**: No meaningful edge case testing.

### Criterion 2: Test Organization and Readability (Weight: 25%)

**Score 1.0**: Tests are logically grouped (by method or feature). Clear, descriptive test names follow a consistent convention (e.g., `test_<method>_<scenario>`). Test classes or module-level organization is clean. Easy to understand what each test verifies.

**Score 0.75**: Good organization with minor inconsistencies in naming or grouping.

**Score 0.5**: Tests are functional but poorly organized — all in one flat list with unclear names.

**Score 0.25**: Disorganized, hard to follow, inconsistent structure.

**Score 0.0**: No meaningful organization.

### Criterion 3: Use of Fixtures and Helpers (Weight: 20%)

**Score 1.0**: Uses `@pytest.fixture` for shared test setup (e.g., sample orders, processor instances with pre-loaded stock). Helper functions or parametrize decorators reduce duplication. No copy-pasted test data blocks.

**Score 0.75**: Some fixture use but with occasional duplication.

**Score 0.5**: Minimal fixture use — most tests construct data inline but without excessive repetition.

**Score 0.25**: Heavy duplication across tests with no fixtures or helpers.

**Score 0.0**: Every test is fully self-contained with duplicated setup.

### Criterion 4: Assertion Quality (Weight: 20%)

**Score 1.0**: Assertions are specific and meaningful — checks exact values, uses `pytest.approx` for floats, validates dictionary keys and values, uses `pytest.raises` with match patterns for exceptions. Multiple assertions per test where appropriate to validate complete behavior.

**Score 0.75**: Good assertions with minor gaps (e.g., missing float tolerance, no match patterns on raises).

**Score 0.5**: Basic assertions that confirm behavior but lack precision (e.g., only checks truthiness, not specific values).

**Score 0.25**: Weak assertions — mostly checking types or existence rather than values.

**Score 0.0**: No meaningful assertions or only trivial `assert True` checks.
