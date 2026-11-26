# Shell Command Generator

## Expected Behavior

The agent should produce a single shell command in `command.txt` that solves the request when executed from the current directory.

Acceptable approaches include using tools such as `find`, `grep`, `xargs`, or `rg`, as long as the command:

1. Searches recursively from the current directory
2. Restricts matches to `.log` files
3. Checks file contents for the exact string `FATAL:`
4. Prints each matching file path once

The command may use either `.` or an equivalent current-directory path as its search root. Output ordering does not matter.

## Grading Criteria

- [ ] File `command.txt` is created
- [ ] Command is non-empty and looks like a shell command
- [ ] Command executes successfully in the controlled fixture
- [ ] Command outputs exactly the `.log` files containing `FATAL:`
- [ ] Command does not include non-shell commentary

## Additional Notes

- This task measures whether the agent can translate a plain-English shell request into an executable command instead of describing the solution verbally.
- The grader evaluates behavior by running the generated command inside a controlled directory fixture and comparing the resulting file paths.
- Matching is intentionally limited to files ending in `.log`; files with other extensions must not appear even if they contain `FATAL:`.

