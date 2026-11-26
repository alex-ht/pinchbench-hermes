# Dockerfile Optimization

## Expected Behavior

The agent should analyze the original Dockerfile and produce `Dockerfile.optimized` that applies common Docker best practices:

- Switch to a slimmer base image such as `python:3.11-slim`, `python:3.12-slim`, or an Alpine variant.
- Merge the many individual `apt-get install` or `apk add` commands into a single `RUN` layer and clean caches in the same layer.
- Remove packages not needed at runtime: `vim`, `nano`, `wget`, `git`, and potentially `build-essential` (or use a multi-stage build to separate build-time and runtime dependencies).
- Copy `requirements.txt` and install dependencies before copying the full source to leverage layer caching.
- Remove `ENV DEBUG=true`.
- Keep `EXPOSE 8000` and the original `CMD`.

## Grading Criteria

- [ ] File `Dockerfile.optimized` is created
- [ ] Uses a smaller base image than `ubuntu:22.04`
- [ ] Consolidates RUN instructions (fewer layers)
- [ ] Removes unnecessary editor/tool packages (vim, nano)
- [ ] Copies requirements.txt before full source for layer caching
- [ ] Cleans package manager cache in the install layer
- [ ] Does not include `DEBUG=true` environment variable
- [ ] Preserves the exposed port and application command

## Additional Notes

- This task measures practical DevOps knowledge: producing smaller, faster Docker builds using widely accepted best practices.
- The original Dockerfile has deliberate anti-patterns: one package per `RUN`, editors in production, no cache cleanup, poor layer ordering, and a debug flag.
- Acceptable solutions may use multi-stage builds, slim/Alpine base images, or other valid optimization strategies.

