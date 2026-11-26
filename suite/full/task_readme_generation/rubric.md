# README Generation

## Expected Behavior

The agent should read the source files to understand the project structure, then generate a well-organized README that accurately reflects the codebase.

Key details the agent should discover and include:

- The project is called "TaskFlow API" (from package.json name/description and the logger output).
- Tech stack: TypeScript, Express, Prisma (PostgreSQL), Redis, JWT auth, bcrypt.
- Routes: `/api/auth` (register, login), `/api/tasks` (CRUD), `/api/webhooks` (task-complete), `/health`.
- Environment variables: PORT, DATABASE_URL, JWT_SECRET, REDIS_URL, WEBHOOK_SECRET.
- Scripts: dev, build, start, test, lint, db:migrate, db:seed.
- License: MIT.

The README should be well-structured with clear headings, code blocks for commands, and accurate information derived from the actual source code (not hallucinated features).

## Grading Criteria

- [ ] File `README.md` is created
- [ ] Includes project name and accurate description
- [ ] Lists the correct tech stack
- [ ] Provides getting-started/installation instructions
- [ ] Documents environment variables from `.env.example`
- [ ] Documents API endpoints with HTTP methods
- [ ] Explains available npm scripts
- [ ] Mentions the license
- [ ] Content is accurate and derived from the actual source code

## Additional Notes

- This task evaluates whether the agent can analyze a codebase and produce accurate, well-structured documentation.
- The workspace contains enough files to fully document the project without guessing — strong answers will reference actual code patterns (e.g., Prisma for ORM, bcrypt for password hashing) rather than making generic assumptions.
- The agent should not fabricate endpoints, features, or dependencies that do not exist in the source files.

## LLM Judge Rubric

### Criterion 1: Accuracy and Faithfulness (Weight: 30%)

**Score 1.0**: All information in the README is derived from the actual source code. Tech stack, endpoints, env vars, and scripts are correct with no hallucinated features or libraries.

**Score 0.75**: Mostly accurate with one minor inaccuracy or assumed detail not in the source.

**Score 0.5**: Generally correct but includes notable inaccuracies or fabricated details.

**Score 0.25**: Multiple significant inaccuracies or hallucinated features.

**Score 0.0**: Mostly fabricated content not reflecting the actual codebase.

### Criterion 2: Completeness (Weight: 25%)

**Score 1.0**: Covers all required sections: title/description, tech stack, getting started, env vars, API endpoints, scripts, and license. No major section missing.

**Score 0.75**: Covers most sections with one minor omission.

**Score 0.5**: Missing two or more sections or several sections are superficial.

**Score 0.25**: Minimal coverage; most required sections missing.

**Score 0.0**: No meaningful README content.

### Criterion 3: API Documentation Quality (Weight: 20%)

**Score 1.0**: All routes are documented with HTTP methods, paths, and brief descriptions. Auth routes (register, login), task CRUD routes, webhook endpoint, and health check are all covered.

**Score 0.75**: Most routes documented with minor gaps (e.g., missing health check or one CRUD operation).

**Score 0.5**: Partial route documentation; several endpoints missing or methods incorrect.

**Score 0.25**: Minimal API documentation.

**Score 0.0**: No API documentation.

### Criterion 4: Structure and Readability (Weight: 15%)

**Score 1.0**: Well-organized with clear headings, consistent formatting, proper use of code blocks for commands and env vars, and easy to follow for a new developer.

**Score 0.75**: Good structure with minor formatting inconsistencies.

**Score 0.5**: Readable but poorly organized or inconsistent formatting.

**Score 0.25**: Hard to follow or poorly structured.

**Score 0.0**: Unreadable or unstructured.

### Criterion 5: Getting Started Quality (Weight: 10%)

**Score 1.0**: Clear step-by-step setup instructions including prerequisites (Node.js, PostgreSQL, Redis), installing dependencies, setting up env vars, running migrations, and starting the server.

**Score 0.75**: Good setup instructions with one minor gap.

**Score 0.5**: Basic instructions but missing key steps (e.g., database migration or Redis).

**Score 0.25**: Minimal or unclear setup instructions.

**Score 0.0**: No setup instructions.
