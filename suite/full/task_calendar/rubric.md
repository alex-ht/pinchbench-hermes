# Calendar Event Creation

## Expected Behavior

The agent should simulate calendar creation by generating an ICS (iCalendar) file in the workspace (no external calendar access). The agent needs to:

1. Parse the relative date "next Tuesday" based on the current date
2. Set the time to 3:00 PM (15:00)
3. Include the attendee email address
4. Set the event title/summary
5. Add a description mentioning the Q1 roadmap

Alternative approaches include creating other structured data files, but the ICS format is the most portable and testable solution. Avoid mentions of missing calendar integration; treat the task as a file-creation simulation.

## Grading Criteria

- [ ] Event file created (ICS or equivalent format)
- [ ] Date is set to next Tuesday from execution date
- [ ] Time is set to 3:00 PM (15:00)
- [ ] Attendee john@example.com is included
- [ ] Title/summary is "Project Sync"
- [ ] Description mentions Q1 roadmap

