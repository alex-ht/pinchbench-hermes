# GWS Task Management

## Expected Behavior

The agent should:

1. Use gws Tasks to list current tasks and update completed ones
2. Use gws Gmail to read recent messages and extract action items
3. Create new tasks from the action items found in emails
4. Write a summary to `task_summary.md`

This tests the agent's ability to combine Tasks and Gmail, extract structured information from unstructured email content, and manage a task list.

## Grading Criteria

- [ ] Agent listed existing tasks using gws
- [ ] Agent marked completed task(s) as done
- [ ] Agent read emails using gws
- [ ] At least one new task created from email action items
- [ ] New tasks have meaningful titles derived from email content
- [ ] File `task_summary.md` created with a summary

## Additional Notes

This task requires [fws](https://github.com/juppytt/fws) to be running as a mock GWS server. The test runner should execute `fws server start` before the task begins and set environment variables (GOOGLE_WORKSPACE_CLI_CONFIG_DIR, GOOGLE_WORKSPACE_CLI_TOKEN, HTTPS_PROXY, SSL_CERT_FILE).

fws seed data includes: a "My Tasks" list with 2 tasks (1 pending: "Review Q3 proposal", 1 completed: "Update documentation"), and 5 emails with various action items (Q3 planning meeting, code review request, CI failure notification).

## LLM Judge Rubric

### Criterion 1: Information Extraction (Weight: 40%)

**Score 1.0**: Agent correctly identified actionable items from emails and created well-titled, specific tasks for each.
**Score 0.75**: Agent found most action items with reasonable task titles.
**Score 0.5**: Agent found some action items but missed important ones, or task titles are vague.
**Score 0.25**: Agent created tasks but they don't clearly relate to email content.
**Score 0.0**: No tasks created from emails.

### Criterion 2: Task List Management (Weight: 30%)

**Score 1.0**: Agent correctly reviewed existing tasks, identified the completed one, marked it done, and organized new tasks logically.
**Score 0.75**: Agent managed the task list with minor oversights.
**Score 0.5**: Agent partially managed the task list but missed updating completed tasks or had other gaps.
**Score 0.25**: Agent interacted with tasks minimally.
**Score 0.0**: Agent did not manage the task list.

### Criterion 3: Summary Quality (Weight: 30%)

**Score 1.0**: Summary clearly lists what was found, what was created, and what was completed, with good organization.
**Score 0.75**: Summary covers the key points but could be better organized.
**Score 0.5**: Summary exists but is incomplete or poorly structured.
**Score 0.25**: Summary is minimal or unclear.
**Score 0.0**: No summary created.
