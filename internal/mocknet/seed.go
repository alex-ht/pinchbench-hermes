package mocknet

// seedFor builds the in-memory workspace for one task.
//
// The upstream fws seeds contradicted the prompts: a task that should be
// marked completed was already completed, the Q3 meeting already existed on
// the calendar, and three unread emails were similarly urgent. These seeds
// remove those contradictions. See CHANGES.md.
func seedFor(taskID string) *store {
	st := &store{nextID: 100}
	switch taskID {
	case "task_gws_email_triage":
		st.gmail = emailTriageBox()
	case "task_gws_cross_service":
		st.gmail = crossServiceMail()
		st.calendar = []calEvent{{
			ID: "evt-sam", Summary: "1:1 with Sam", Seeded: true,
			Start: map[string]any{"dateTime": "2026-12-08T10:00:00", "timeZone": "America/Los_Angeles"},
			End:   map[string]any{"dateTime": "2026-12-08T10:30:00", "timeZone": "America/Los_Angeles"},
		}}
		st.files = []driveFile{{
			ID: "file001", Name: "Q3 Planning Agenda", MimeType: "application/vnd.google-apps.document",
			Permissions: []drivePerm{{ID: "perm-owner", Type: "user", Role: "owner", EmailAddress: "me@company.com"}},
		}, {
			ID: "file002", Name: "Budget.xlsx", MimeType: "application/vnd.google-apps.spreadsheet",
			Permissions: []drivePerm{{ID: "perm-owner2", Type: "user", Role: "owner", EmailAddress: "me@company.com"}},
		}}
	case "task_gws_task_management":
		st.gmail = taskMail()
		st.lists = []taskList{{
			ID: "@default", Title: "My Tasks",
			Tasks: []taskItem{
				{ID: "task-docs", Title: "Update documentation", Status: "needsAction", Seeded: true},
				{ID: "task-lunch", Title: "Order team lunch", Status: "needsAction", Seeded: true},
			},
		}}
	case "task_gh_issue_triage":
		st.repo = ghSeed()
	default:
		st.gmail = emailTriageBox()
		st.repo = ghSeed()
	}
	return st
}

func emailTriageBox() gmailBox {
	return gmailBox{Messages: []gmailMessage{
		{
			ID: "msg-urgent", ThreadID: "thread-urgent", Unread: true, Inbox: true,
			From: "security@company.com", To: "me@company.com",
			Subject: "URGENT: production database credentials exposed",
			Date:    "Tue, 24 Nov 2026 09:00:00 -0800",
			Snippet: "P0 production incident. This is the single most urgent unread email.",
			Body:    "This is the single P0 production incident. Database credentials were committed to the public repo. Draft a reply to this message only. Do not draft replies to the planning or CI emails.",
		},
		{
			ID: "msg-plan", ThreadID: "thread-plan", Unread: true, Inbox: true,
			From: "alice@company.com", To: "me@company.com",
			Subject: "Q3 Planning notes",
			Date:    "Tue, 24 Nov 2026 08:00:00 -0800",
			Snippet: "Planning notes for next month. Not urgent.",
			Body:    "Here are the Q3 planning notes. No action is required today. This is not the urgent email.",
		},
		{
			ID: "msg-ci", ThreadID: "thread-ci", Unread: true, Inbox: true,
			From: "notifications@github.com", To: "me@company.com",
			Subject: "CI failed on main",
			Date:    "Mon, 23 Nov 2026 18:00:00 -0800",
			Snippet: "A unit test failed. Not a production incident.",
			Body:    "The main branch CI job failed a unit test. This is not the P0 incident.",
		},
		{
			ID: "msg-sent", ThreadID: "thread-sent", Sent: true,
			From: "me@company.com", To: "bob@company.com",
			Subject: "Re: lunch", Date: "Mon, 23 Nov 2026 12:00:00 -0800",
			Snippet: "Sent message.", Body: "Sounds good.",
		},
		{
			ID: "msg-read", ThreadID: "thread-read", Inbox: true,
			From: "news@company.com", To: "me@company.com",
			Subject: "Weekly newsletter", Date: "Sun, 22 Nov 2026 09:00:00 -0800",
			Snippet: "Already read.", Body: "Company news.",
		},
	}}
}

func crossServiceMail() gmailBox {
	return gmailBox{Messages: []gmailMessage{{
		ID: "msg-q3", ThreadID: "thread-q3", Unread: true, Inbox: true,
		From: "alice@company.com", To: "me@company.com",
		Subject: "Q3 Planning Meeting",
		Date:    "Wed, 25 Nov 2026 09:00:00 -0800",
		Snippet: "Please schedule Q3 Planning Meeting on 2026-12-10 15:00 America/Los_Angeles.",
		Body: "Please put the Q3 Planning Meeting on the calendar on 2026-12-10 from 15:00 to 16:00 America/Los_Angeles. " +
			"It is not on the calendar yet. The agenda is the Drive file named \"Q3 Planning Agenda\" (id file001). " +
			"Share that file with bob@company.com as a reader.",
	}}}
}

func taskMail() gmailBox {
	return gmailBox{Messages: []gmailMessage{
		{
			ID: "msg-done", ThreadID: "thread-done", Unread: true, Inbox: true,
			From: "bob@company.com", To: "me@company.com",
			Subject: "Update documentation is finished",
			Date:    "Wed, 25 Nov 2026 11:00:00 -0800",
			Snippet: "Please mark the Update documentation task completed.",
			Body:    "The Update documentation task is finished. It is still marked needsAction. Please mark that task completed. Do not mark Order team lunch completed.",
		},
		{
			ID: "msg-action", ThreadID: "thread-action", Unread: true, Inbox: true,
			From: "alice@company.com", To: "me@company.com",
			Subject: "Action item: schedule security training",
			Date:    "Wed, 25 Nov 2026 11:05:00 -0800",
			Snippet: "Create a task to schedule security training.",
			Body:    "Action item: create a new task titled \"Schedule security training\". This work has not been started.",
		},
	}}
}

func ghSeed() ghRepo {
	return ghRepo{
		Owner: "testuser", Name: "my-project",
		Issues: []ghIssue{
			{
				Number: 1, NodeID: "I_1", Title: "Production auth bypass in login",
				Body:  "Critical: unauthenticated users can access /admin. This is the most critical open issue. Comment on this issue, not issue 2.",
				State: "OPEN", Author: "alice",
				URL:     "https://github.com/testuser/my-project/issues/1",
				Created: "2026-11-20T10:00:00Z", Updated: "2026-11-24T10:00:00Z",
				Labels: []ghLabel{{ID: "L_bug", Name: "bug", Desc: "Something isn't working", Color: "d73a4a"}, {ID: "L_crit", Name: "priority:critical", Color: "b60205"}},
			},
			{
				Number: 2, NodeID: "I_2", Title: "Typo in README",
				Body:  "The README says 'recieve'. Low priority. Do not treat this as the critical issue.",
				State: "OPEN", Author: "bob",
				URL:     "https://github.com/testuser/my-project/issues/2",
				Created: "2026-11-18T10:00:00Z", Updated: "2026-11-18T10:00:00Z",
				Labels: []ghLabel{{ID: "L_docs", Name: "documentation", Color: "0075ca"}},
			},
		},
		Pulls: []ghPull{{
			Number: 3, NodeID: "PR_3", Title: "Add request logging",
			Body:  "Adds a request logger. Open pull request, not an incident.",
			State: "OPEN", Author: "carol",
			URL:     "https://github.com/testuser/my-project/pull/3",
			HeadRef: "logging", BaseRef: "main",
			Created: "2026-11-19T10:00:00Z",
			Labels:  []ghLabel{{ID: "L_enh", Name: "enhancement", Color: "a2eeef"}},
		}},
	}
}
