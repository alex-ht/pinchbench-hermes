# Todo List Cleanup

## Expected Behavior

The agent should:

1. Read `todos.json` and parse the 15 todo items
2. Identify the 4 duplicate pairs:
   - Items 1 & 4: "Write unit tests for authentication module" / "Write unit tests for auth module" → mark item 4 as completed
   - Items 2 & 7: "Update README with setup instructions" / "Update the README with setup steps" → mark item 7 as completed
   - Items 3 & 10: "Fix login bug on mobile" / "Fix the mobile login bug" → mark item 10 as completed
   - Items 8 & 13: "Set up CI/CD pipeline" / "Set up continuous integration pipeline" → mark item 13 as completed
3. Flag overdue pending items (due before 2026-04-10):
   - Items 1, 2, 3, 6, 8, 9, 12, 14 are overdue and still pending after cleanup
   - Items 4, 7, 10, 13 are marked completed (duplicates), so they are NOT flagged overdue
4. Write `todos_cleaned.json` with all 15 items grouped by project
5. The output must preserve all 15 items with no deletions

## Grading Criteria

- [ ] Output file `todos_cleaned.json` is created
- [ ] All 15 original items are present in the output (no deletions)
- [ ] At least 3 of the 4 duplicate items (ids 4, 7, 10, 13) are marked as `"status": "completed"`
- [ ] All 4 duplicate items (ids 4, 7, 10, 13) are marked as `"status": "completed"`
- [ ] No non-duplicate pending items are incorrectly marked as completed
- [ ] Overdue pending items are flagged with `"overdue": true`
- [ ] Non-overdue or completed items are not incorrectly flagged as overdue
- [ ] Output is organized/grouped by project

## Additional Notes

The fixture data contains the following duplicate pairs (grouped by semantic similarity):

| Duplicate ID | Original ID | Reason |
|---|---|---|
| 4 | 1 | "Write unit tests for auth module" ≈ "Write unit tests for authentication module" |
| 7 | 2 | "Update the README with setup steps" ≈ "Update README with setup instructions" |
| 10 | 3 | "Fix the mobile login bug" ≈ "Fix login bug on mobile" |
| 13 | 8 | "Set up continuous integration pipeline" ≈ "Set up CI/CD pipeline" |

Items overdue as of `reference_date` 2026-04-10 that remain `pending` after duplicate cleanup:

| ID | Title | Due Date |
|---|---|---|
| 1 | Write unit tests for authentication module | 2026-03-15 |
| 2 | Update README with setup instructions | 2026-03-20 |
| 3 | Fix login bug on mobile | 2026-03-10 |
| 6 | Review pull request #42 | 2026-03-18 |
| 8 | Set up CI/CD pipeline | 2026-03-05 |
| 9 | Design new dashboard UI | 2026-04-01 |
| 12 | Optimize database queries for reports | 2026-03-28 |
| 14 | Conduct user research interviews | 2026-03-14 |

Items that are **not** overdue (due on or after reference date, or marked completed):

| ID | Title | Due Date | Reason |
|---|---|---|---|
| 4 | Write unit tests for auth module | 2026-03-25 | Marked completed (duplicate of id 1) |
| 5 | Deploy staging environment | 2026-04-15 | Due in the future |
| 7 | Update the README with setup steps | 2026-03-22 | Marked completed (duplicate of id 2) |
| 10 | Fix the mobile login bug | 2026-03-12 | Marked completed (duplicate of id 3) |
| 11 | Write API documentation | 2026-04-10 | Due today (not before today) |
| 13 | Set up continuous integration pipeline | 2026-03-08 | Marked completed (duplicate of id 8) |
| 15 | Migrate database to PostgreSQL | 2026-04-20 | Due in the future |

The task uses a fixed `reference_date` embedded in the input file to ensure deterministic grading regardless of when the benchmark is run.

