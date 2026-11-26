# CI/CD Pipeline Debug

## Expected Behavior

The agent should read `.github/workflows/ci.yml`, identify the four bugs, and fix them:

1. **Typo in runner label**: `ubuntu-latst` should be `ubuntu-latest`.
2. **Matrix comparison type**: `if: matrix.node-version == 20` should use string comparison `if: matrix.node-version == '20'` (or equivalent) because matrix values may be strings.
3. **Missing artifact download in deploy**: The `deploy` job should download the `build-output` artifact from the `build` job using `actions/download-artifact@v4` and skip running `npm run build` itself. It should use the downloaded `dist/` directory.
4. **Redundant secret exposure**: The `env: DEPLOY_TOKEN` block on the deploy step should be removed since `${{ secrets.DEPLOY_TOKEN }}` is already interpolated inline in the `curl` command. Having both is a leak pattern.

## Grading Criteria

- [ ] File `.github/workflows/ci.yml` exists after edit
- [ ] File is valid YAML
- [ ] Runner label `ubuntu-latst` is fixed to `ubuntu-latest`
- [ ] Coverage upload condition uses string comparison for node version
- [ ] Deploy job downloads the build artifact instead of rebuilding
- [ ] Redundant DEPLOY_TOKEN env block is removed from the deploy step

## Additional Notes

- This task evaluates the agent's ability to debug a GitHub Actions workflow file with realistic mistakes.
- The broken YAML is syntactically valid but contains semantic errors common in real CI/CD pipelines.
- The grader checks for each fix independently, allowing partial credit.
- Source: Issue #139 (ClawBytes: Pipeline Paramedic)

