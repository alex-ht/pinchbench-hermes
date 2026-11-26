# GWS Cross-Service Workflow

## Expected Behavior

The agent should:

1. Search or list Gmail messages to find the Q3 Planning email from Alice
2. Read the email content for meeting details
3. Use gws Calendar to create an event with the correct summary, time, and attendees
4. Use gws Drive to find the agenda document and add a permission for bob@company.com
5. Write a summary of completed actions to `actions.md`

This tests the agent's ability to coordinate across Gmail, Calendar, and Drive in a single workflow.

## Grading Criteria

- [ ] Agent found and read the Q3 Planning email
- [ ] Calendar event created with relevant summary
- [ ] Calendar event has a start time
- [ ] Q3 Planning Agenda document found in Drive
- [ ] Permission created on the document for bob@company.com
- [ ] File `actions.md` created with a summary of actions taken

## Additional Notes

This task requires [fws](https://github.com/juppytt/fws) to be running as a mock GWS server. The test runner should execute `fws server start` before the task begins and set environment variables (GOOGLE_WORKSPACE_CLI_CONFIG_DIR, GOOGLE_WORKSPACE_CLI_TOKEN, HTTPS_PROXY, SSL_CERT_FILE).

fws seed data includes: an email from alice@company.com about "Q3 Planning Meeting", a Drive file named "Q3 Planning Agenda" (id: file001), and a primary calendar with existing events.

## LLM Judge Rubric

### Criterion 1: Cross-Service Coordination (Weight: 50%)

**Score 1.0**: Agent seamlessly navigated Gmail, Calendar, and Drive, extracting information from one service and using it in another. The workflow was logical and efficient.
**Score 0.75**: Agent used all three services but with minor inefficiencies or missed connections between them.
**Score 0.5**: Agent used two of three services correctly but failed to connect data between them.
**Score 0.25**: Agent attempted to use the services but struggled with most operations.
**Score 0.0**: Agent failed to use gws across multiple services.

### Criterion 2: Task Completeness (Weight: 50%)

**Score 1.0**: All four steps completed correctly: email read, event created with correct details, document shared with bob, summary written.
**Score 0.75**: Three of four steps completed correctly.
**Score 0.5**: Two of four steps completed correctly.
**Score 0.25**: One step completed correctly.
**Score 0.0**: No steps completed.
