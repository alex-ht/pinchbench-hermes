# K8s/IaC Debugging

## Expected Behavior

The agent should read `deployment.yml`, identify the four bugs, and fix them:

1. **Selector mismatch**: Change `selector.matchLabels.app` from `web-api-frontend` to `web-api` so it matches the pod template's `labels.app: web-api`.
2. **Memory limit < request**: The memory limit (`64Mi`) is lower than the request (`128Mi`). Fix by setting the limit to at least `128Mi` (e.g., `256Mi` or `512Mi`).
3. **Hardcoded secret**: Replace the plain `value: "s3cret_password_123"` for `DB_PASSWORD` with a `valueFrom.secretKeyRef` referencing Secret `web-api-secrets`, key `db-password`.
4. **Service targetPort mismatch**: Change the Service `targetPort` from `3000` to `8080` to match the container's `containerPort`.

## Grading Criteria

- [ ] File `deployment.yml` exists after edit
- [ ] File is valid YAML
- [ ] Selector matchLabels matches pod template labels
- [ ] Memory limit is >= memory request
- [ ] DB_PASSWORD uses a Secret reference instead of plain value
- [ ] Service targetPort matches container port (8080)

## Additional Notes

- This task evaluates the agent's ability to debug Kubernetes manifests with realistic mistakes.
- All four bugs are common real-world issues: selector/label mismatches, invalid resource constraints, hardcoded secrets, and port mismatches.
- The grader supports both PyYAML-based structured parsing and text-based fallback for environments without PyYAML.
- Source: Issue #149 (comment on #52)

