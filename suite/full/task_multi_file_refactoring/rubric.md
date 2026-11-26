# Multi-file Refactoring

## Expected Behavior

The agent should:

1. Open `utils.py` and rename the function definition from `calculate_total_price` to `compute_order_total`, including the string reference in the `EXPORTED_FUNCTIONS` list
2. Open `orders.py` and update the import statement, all call sites, and references in comments/docstrings
3. Open `reports.py` and update the import statement, all call sites, and the docstring reference
4. Open `api.py` and update the import statement, all call sites, and the inline comment reference
5. Preserve all other code, logic, and formatting

This tests the agent's ability to perform a coordinated rename refactoring across multiple files, including edge cases like string literals, comments, and docstrings.

## Grading Criteria

- [ ] Function renamed in `utils.py` definition
- [ ] `utils.py` no longer contains `calculate_total_price` anywhere
- [ ] `orders.py` import updated to `compute_order_total`
- [ ] `orders.py` call sites updated
- [ ] `orders.py` no longer references `calculate_total_price` anywhere
- [ ] `reports.py` import updated to `compute_order_total`
- [ ] `reports.py` call sites updated
- [ ] `reports.py` no longer references `calculate_total_price` anywhere
- [ ] `api.py` import updated to `compute_order_total`
- [ ] `api.py` call sites updated
- [ ] `api.py` no longer references `calculate_total_price` anywhere
- [ ] All four files are valid Python after refactoring

## Additional Notes

- The workspace is pre-populated with four Python files (`utils.py`, `orders.py`, `reports.py`, `api.py`) forming a small order-processing project.
- `calculate_total_price` is defined in `utils.py` and imported/called in the other three files.
- Edge cases include: a **string literal** in `utils.py`'s `EXPORTED_FUNCTIONS` list, **docstring references** in `orders.py` and `reports.py`, and **inline comments** in `orders.py` and `api.py` that mention the function name.
- The `_no_old_name` checks use plain string search on the full file content, so the old name must not appear even in comments, docstrings, or string literals.
- The grader also uses the `ast` module to verify structural correctness (function definitions, imports, call sites), so equivalent reformatting is tolerated.
- See `assets/refactor/EXPECTED_CHANGES.md` for a complete list of all locations that should change.

