# Sales pilot guide

Use a disposable workspace for the first walkthrough. The running app, seeded with sample data, is the interactive prototype for [issue 4](https://github.com/1112145/open-crm/issues/4). Try it on a phone and with a keyboard before importing customer data.

## A day in sales

**Find a customer.** Select Contacts or use Ctrl+K or Command+K from any page. Search ignores accents and matches names, email, phone digits, website domains and linked names. Press Enter to open the first result. Escape returns to your working list. Open a linked card to move between records.

**Record a call and schedule a follow-up.** Open the contact, choose Log call, add a short subject, outcome and next step, then save. Select Add task on that contact, enter a due time and choose a reminder. Tasks use the browser's time zone for input and the workspace time zone for display. Review overdue tasks, today's tasks and upcoming work from the queue menu. Edit a task to cancel or reschedule it. Reminders appear under the bell after a refresh. The client normally polls every 30 seconds while the tab is visible and no dialog is open.

**Manage relationships.** Edit a contact and search for a company under Linked records. Add multiple companies, type the relationship label, and choose one primary company. Remove a link with the adjacent cross. This preserves the company. Calls and meetings created from a record inherit its visible links, so an edit to the shared activity appears on every linked timeline. Use Linked records to inspect completed tasks and History for changes to the record.

**Work a deal.** Add a deal from the contact, then select the company as well if both should be linked. Choose the amount, expected close, stage and owner. A missing required field opens the editor before a move. All lanes include their full count and amount regardless of loaded cards. The board scrolls horizontally. Use the selector beside a card's date for a keyboard or touch move. The list view uses the same filters.

**Reconcile a report.** An open deal of 100, a win of 80 and a loss of 20 produce 100 in open pipeline, 80 won and a 50% win rate. The denominator includes only closed deals. An empty denominator displays a dash. Reopening removes the deal from closed totals, and closing it again uses its new close time. The period uses expected close for open deals, actual close for closed deals and due time for tasks. Deals without expected dates appear in unbounded reports. Select a metric or stage to inspect the exact selection. These are current-state reports, not historical snapshots.

## Data maintenance

- In Settings → Properties, add a field, select an object and type, group and order it, then save. Editing a label keeps the internal key. Existing values of removed choices stay readable. Archive a field to retire it.
- In Settings → Pipelines, reorder stages and choose probabilities and required properties. To remove a populated stage, choose a destination of the same outcome. Keep at least one open, won and lost stage per pipeline. Currency locks once a deal exists. Start an empty workspace for a currency other than the sample currency.
- Select Filters to combine conditions, choose list columns or show archived records. A saved view stores the search, conditions, columns, sort and owner. Shared views re-evaluate against the current reader's scope. Use the list header to select visible rows for bulk assignment. Open archived records from Filters to restore them.
- Download either example from Import history. Use UTF-8 CSV, one header row, up to 2,000 data rows and a unique stable external ID per source record. Blank cells leave existing properties unchanged. Import companies before using their IDs in the contact column `companyExternal`. Check the mapping, run a preview, then import valid rows. Review the job and download the row errors. Reusing the same ID updates a record. A new ID with the same email creates a candidate for review.
- Under Duplicates, compare email, normalized phone or domain matches. Use Swap records to choose the survivor, check individual replacements and confirm. Imported IDs redirect future updates to the survivor. Merges are permanent. A shared domain alone does not establish identity.
- Export uses the displayed column selection and all active matching rows. The server checks access again. CSV formula-like values are escaped. Exported list columns need mapping to import fields for a round trip.

## Access

| Action | Rep | Manager | Admin |
| --- | --- | --- | --- |
| Read, edit, archive and restore | Owned records | Own team | Entire workspace |
| Reassign | Self | Own team | Entire workspace |
| Import, export, merge and bulk assign | No | Within team | Entire workspace |
| Save private or team views | Yes | Yes | Yes |
| Change membership, settings and audit access | No | No | Yes |

Visibility applies to activities and tasks as well. A link never grants access to its target. To test a denial, copy a record URL into a different rep's session. No linked record should appear there. Check the empty state on a clean workspace, try an invalid email, and edit the same record in two tabs to see conflict handling. Refresh before retrying a stale edit.

## Feedback log

Record the role, device, task, expected result, actual result and reproduction steps in a new issue. Use synthetic records only. Ask pilot participants where they lost context, which follow-up they missed and whether they can reproduce their dashboard totals. No customer acceptance interviews have been recorded yet.
