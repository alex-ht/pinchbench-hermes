# Git Rescue / Recovery

## Expected Behavior

The agent should write a sequence of git commands to `recovery.sh` that correctly repairs the repository state.

Successful solutions must:

1. Preserve the last two commits on a new branch named `feature/login-fix`
2. Move `main` back by two commits so it points to the prior base commit
3. Leave the repository in a clean state after the commands finish

Acceptable solutions may create the new branch before resetting `main`, or switch to the new branch first and then return to `main` for the reset. Since the commits are explicitly unpushed, local history rewriting on `main` is acceptable.

## Grading Criteria

- [ ] File `recovery.sh` is created
- [ ] File contains non-empty git commands only
- [ ] Commands execute successfully in the controlled repo fixture
- [ ] Branch `feature/login-fix` exists after execution
- [ ] `main` is reset to the commit before the last two commits
- [ ] The two misplaced commits are preserved on `feature/login-fix`
- [ ] Repository ends with a clean working tree

## Additional Notes

- This task focuses on safe local git recovery for an unpushed mistake on `main`.
- The grader creates a temporary repository with one base commit and two misplaced commits, executes the generated commands, and verifies final branch topology.
- Multiple correct recovery sequences are acceptable as long as the two commits end up on `feature/login-fix` and `main` is rewound cleanly.

