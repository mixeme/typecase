package refs

import w "github.com/mixeme/typecase/widget"

func seg(on int, labels ...string) []w.SegOption {
	var out []w.SegOption
	for i, l := range labels {
		out = append(out, w.SegOption{Label: l, On: i == on})
	}
	return out
}

// A widget prints the pieces of running text one after another, as the
// frame writes them; these helpers put the space between words that the
// frames have, so a record reads as a sentence.
func check(on bool, parts ...w.CheckPart) w.Check {
	return w.Check{On: on, Parts: spacedParts(parts, w.CheckPart(w.Text(" ")))}
}

func spacedParts[T any](parts []T, space T) []T {
	var out []T
	for i, p := range parts {
		if i > 0 {
			out = append(out, space)
		}
		out = append(out, p)
	}
	return out
}

var _ = add(
	// tc-seg
	form("plain", w.Seg{Options: []w.SegOption{{Label: "All", On: true}, {Label: "Contacts"}, {Label: "Events"}, {Label: "Tasks"}, {Label: "Notes"}, {Label: "Files"}}}, "s-find-4", "tc-seg"),
	form("links", w.Seg{Options: []w.SegOption{{Label: "In a CalDAV collection", Href: "/app/albums/new?in=list"}, {Label: "In a folder on WebDAV", Href: "/app/albums/new?in=folder", On: true}}, Variant: w.SegStart, Swap: "new-album-sheet"}, "s-album-24", "tc-seg"),
	form("links", w.Seg{Options: []w.SegOption{{Label: "In a CalDAV collection", Href: "/app/albums/new?in=list", On: true}, {Label: "In a folder on WebDAV", Href: "/app/albums/new?in=folder"}}, Variant: w.SegStart, Swap: "new-album-sheet"}, "s-album-4", "tc-seg"),
	form("", w.Seg{Options: []w.SegOption{{Label: "Board", Href: "/app/albums/nextcloud/albumy/2b41-9c07-6e5d?view=board"}, {Label: "Mosaic", Href: "/app/albums/nextcloud/albumy/2b41-9c07-6e5d?view=mosaic"}, {Label: "By date", Href: "/app/albums/nextcloud/albumy/2b41-9c07-6e5d?view=date", On: true}}}, "s-album-3", "tc-seg"),
	form("mail", w.Seg{Options: []w.SegOption{{Label: "All 10", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline", On: true}, {Label: "Events 2", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=event"}, {Label: "Tasks 1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=task"}, {Label: "Notes 1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=note"}, {Label: "Files 1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=file"}, {Label: "Mail 5", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=mail"}}}, "s-mailbox-21", "tc-seg"),
	form("mail", w.Seg{Options: []w.SegOption{{Label: "All 10", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0", On: true}, {Label: "Contacts 1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=contact"}, {Label: "Events 1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=event"}, {Label: "Tasks 1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=task"}, {Label: "Notes 1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=note"}, {Label: "Files 2", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=file"}, {Label: "Mail 4", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=mail"}}}, "s-mailbox-14", "tc-seg"),
	form("plain", w.Seg{Options: []w.SegOption{{Label: "nextcloud · Контакты", Href: "/app/duplicates/merge?group=g1&keep=1"}, {Label: "nextcloud · Архив", Href: "/app/duplicates/merge?group=g1&keep=2", On: true}}}, "s-dup-2", "tc-seg"),
	form("disables", w.Seg{Options: []w.SegOption{{Label: "A date range", On: true, Value: "range"}, {Label: "The whole calendar", Value: "whole", Disables: "from to"}}, Name: "how"}, "s-publish-2", "tc-seg"),
	form("links", w.Seg{Options: []w.SegOption{{Label: "From a job", Href: "/app/settings/backup/restore?from=job"}, {Label: "From a server", Href: "/app/settings/backup/restore?from=server", On: true}, {Label: "From this computer", Href: "/app/settings/backup/restore?from=file"}}, Variant: w.SegStart}, "s-backup-17", "tc-seg"),
	form("links", w.Seg{Options: []w.SegOption{{Label: "From a job", Href: "/app/settings/backup/restore?from=job"}, {Label: "From a server", Href: "/app/settings/backup/restore?from=server"}, {Label: "From this computer", Href: "/app/settings/backup/restore?from=file", On: true}}, Variant: w.SegStart}, "s-backup-15", "tc-seg"),
	form("links", w.Seg{Options: []w.SegOption{{Label: "crontab", Href: "/app/settings/backup?job=personal&trigger=crontab", On: true}, {Label: "GoSentry", Href: "/app/settings/backup?job=personal&trigger=gosentry"}, {Label: "Gitea", Href: "/app/settings/backup?job=personal&trigger=gitea"}, {Label: "curl", Href: "/app/settings/backup?job=personal&trigger=curl"}}, Variant: w.SegStart}, "s-backup-3", "tc-seg"),
	form("plain", w.Seg{Options: []w.SegOption{{Label: "Full width", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012?width=full", On: true}, {Label: "Reading width", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012?width=read"}}, Swap: "note-main", Tertiary: true}, "s-notes-2", "tc-seg"),
	form("start-buttons", w.Seg{Options: []w.SegOption{{Label: "From a job", Href: "/app/settings/backup/restore?from=job", On: true}, {Label: "From a server", Href: "/app/settings/backup/restore?from=server"}, {Label: "From this computer", Href: "/app/settings/backup/restore?from=file"}}, Variant: w.SegStart}, "s-backup-7", "tc-seg"),
	form("radio-start", w.Seg{Options: []w.SegOption{{Label: "Markdown · .md", On: true, Value: "md"}, {Label: "Source · .ics", Value: "ics"}}, Variant: w.SegStart, Name: "format"}, "s-mail-5", "tc-seg"),
	form("icons", w.Seg{Options: []w.SegOption{{Icon: "menu", Href: "/app/files/sftpgo/documents/carrel/attachments/2026-07?view=list", Title: "List"}, {Icon: "grid", Href: "/app/files/sftpgo/documents/carrel/attachments/2026-07?view=tiles", On: true, Title: "Tiles"}}}, "s-files-5", "tc-seg"),
	form("order", w.Seg{Options: []w.SegOption{{Label: "Name", Href: "/app/files/sftpgo/documents?sort=name", On: true}, {Label: "Size", Href: "/app/files/sftpgo/documents?sort=size"}, {Label: "Changed", Href: "/app/files/sftpgo/documents?sort=changed"}}}, "s-files-1", "tc-seg"),
	form("links", w.Seg{Options: []w.SegOption{{Label: "A–Z", Href: "/app/contacts?sort=az", On: true}, {Label: "Recently changed", Href: "/app/contacts?sort=changed"}}}, "s-contacts-1", "tc-seg"),
	form("buttons", w.Seg{Options: []w.SegOption{{Label: "Apple"}, {Label: "Android", On: true}, {Label: "Thunderbird"}, {Label: "Anything else"}}}, "s-plan-2", "tc-seg"),
	form("start", w.Seg{Options: []w.SegOption{{Label: "crontab", Href: "/app/settings/backup/trigger?job=personal&tab=crontab"}, {Label: "GoSentry", Href: "/app/settings/backup/trigger?job=personal&tab=gosentry"}, {Label: "Gitea", Href: "/app/settings/backup/trigger?job=personal&tab=gitea"}, {Label: "curl", Href: "/app/settings/backup/trigger?job=personal&tab=curl", On: true}}, Variant: w.SegStart}, "s-backup-11", "tc-seg"),
	form("start", w.Seg{Options: []w.SegOption{{Label: "crontab", Href: "/app/settings/backup/trigger?job=personal&tab=crontab"}, {Label: "GoSentry", Href: "/app/settings/backup/trigger?job=personal&tab=gosentry"}, {Label: "Gitea", Href: "/app/settings/backup/trigger?job=personal&tab=gitea", On: true}, {Label: "curl", Href: "/app/settings/backup/trigger?job=personal&tab=curl"}}, Variant: w.SegStart}, "s-backup-10", "tc-seg"),
	form("default", w.Seg{Options: []w.SegOption{{Label: "All 2", On: true}, {Label: "Contacts 1"}, {Label: "Events 1"}, {Label: "Tasks 0"}, {Label: "Notes 0"}}}, "s-dup-1", "tc-seg"),
	form("plain", w.SegFold{Seg: w.Seg{Options: []w.SegOption{{Label: "All", Href: "", On: true}, {Label: "Contacts", Href: ""}, {Label: "Events", Href: ""}, {Label: "Tasks", Href: ""}, {Label: "Notes", Href: ""}, {Label: "Files", Href: ""}, {Label: "Albums", Href: ""}}}}, "s-find-1", "tc-segfold"),
	form("mail", w.SegFold{Seg: w.Seg{Options: []w.SegOption{{Label: "All", Count: "10", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0", On: true}, {Label: "Contacts", Count: "1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=contact"}, {Label: "Events", Count: "1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=event"}, {Label: "Tasks", Count: "1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=task"}, {Label: "Notes", Count: "1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=note"}, {Label: "Files", Count: "2", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=file"}, {Label: "Mail", Count: "4", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=mail"}}}}, "s-mailbox-14", "tc-segfold"),
	form("mail", w.SegFold{Seg: w.Seg{Options: []w.SegOption{{Label: "All", Count: "10", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline", On: true}, {Label: "Events", Count: "2", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=event"}, {Label: "Tasks", Count: "1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=task"}, {Label: "Notes", Count: "1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=note"}, {Label: "Files", Count: "1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=file"}, {Label: "Mail", Count: "5", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=mail"}}}}, "s-mailbox-21", "tc-segfold"),
	form("views", w.SegFold{Seg: w.Seg{Options: []w.SegOption{{Label: "Day", Href: "/app/calendar?view=day"}, {Label: "Week", Href: "/app/calendar?view=week", On: true}, {Label: "Month", Href: "/app/calendar?view=month"}, {Label: "Range", Href: "/app/calendar?view=range"}}}, Phone: true}, "s-agenda-1", "tc-segfold"),
	form("default", w.SegFold{Seg: w.Seg{Options: []w.SegOption{{Label: "All", Count: "5", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline", On: true}, {Label: "Events", Count: "2", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=event"}, {Label: "Tasks", Count: "1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=task"}, {Label: "Notes", Count: "1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=note"}, {Label: "Files", Count: "1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=file"}}}}, "s-contacts-7", "tc-segfold"),
	form("sort-changed", w.Seg{Options: []w.SegOption{{Label: "By due"}, {Label: "By priority"}, {Label: "Recently changed", On: true}}}, "s-tasks-13", "tc-seg"),
	form("radio", w.Seg{Options: []w.SegOption{{Label: "Auto", On: true, Value: "auto"}, {Label: "Light", Value: "light"}, {Label: "Dark", Value: "dark"}}, Name: "theme", Theme: true}, "components-38", "tc-seg"),
	form("table-line", w.Seg{Options: []w.SegOption{{Label: "Wrap"}, {Label: "One line", On: true}}, Variant: w.SegCompactSmall}, "s-notes-22", "tc-seg"),
	form("table-wrap", w.Seg{Options: []w.SegOption{{Label: "Wrap", On: true}, {Label: "One line"}}, Variant: w.SegCompactSmall}, "s-notes-21", "tc-seg"),
	form("default", w.Seg{Options: seg(0, "Remote", "Local")}, "components-13", "tc-seg"),
	form("default", w.Seg{Options: seg(0, "Open 12", "Done 48", "All")}, "components-9", "tc-seg"),
	form("start", w.Seg{Options: []w.SegOption{{Label: "0°", On: true, Value: "0"}, {Label: "90°", Value: "90"}, {Label: "180°", Value: "180"}, {Label: "270°", Value: "270"}}, Variant: w.SegStart, Name: "rotate"}, "s-contacts-5", "tc-seg"),
	form("default", w.BarForm{Items: []w.BarFormPart{w.Drop{Trigger: w.Pick{Value: "All actions", Unset: true, Variant: w.PickH26W190}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Label: "All actions", On: true, Name: "action", Value: ""},
		w.MenuSep{},
		w.MenuItem{Label: "login.ok", Name: "action", Value: "login.ok"},
		w.MenuItem{Label: "login.fail", Name: "action", Value: "login.fail"},
		w.MenuItem{Label: "escrow.recover", Name: "action", Value: "escrow.recover"},
		w.MenuItem{Label: "settings.instance", Name: "action", Value: "settings.instance"}}, Width: w.MenuWidth290, Pop: w.MenuUnder}}, w.Dim{Parts: []w.Inline{w.Text("since")}}, w.Input{Kind: w.InputDate, Name: "since", Value: "2026-08-01", Label: "Since", Mono: true, Variant: w.InputH26W120}}, Action: "/admin/audit", Show: w.Button{Label: "Show", Submit: true}}, "s-admin-7", "tc-barform"),
	form("default", w.CheckForm{Checks: []w.Check{w.Check{Name: "compact", Value: "1", Parts: []w.CheckPart{w.Text("Compact rows")}}}, Action: "/app/contacts", Apply: w.Button{Label: "Apply", Small: true}}, "s-contacts-1", "tc-checkform"),
	form("links", w.Seg{Options: []w.SegOption{{Label: "All 5", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline", On: true}, {Label: "Events 2", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=event"}, {Label: "Tasks 1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=task"}, {Label: "Notes 1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=note"}, {Label: "Files 1", Href: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=file"}}}, "s-contacts-7", "tc-seg"),
	form("start", w.Seg{Options: []w.SegOption{{Label: "To WebDAV", On: true, Value: "webdav"}, {Label: "Download", Value: "download"}, {Label: "Both", Value: "both"}}, Variant: w.SegStart, Name: "mode"}, "s-backup-2", "tc-seg"),
	form("start", w.Seg{Options: []w.SegOption{{Label: "Comfortable", On: true, Value: "comfortable"}, {Label: "Compact", Value: "compact"}}, Variant: w.SegStart, Name: "density"}, "appearance-1", "tc-seg"),
	form("default", w.Seg{Options: []w.SegOption{{Label: "Day", Href: "/app/calendar?view=day"}, {Label: "Week", Href: "/app/calendar?view=week", On: true}, {Label: "Month", Href: "/app/calendar?view=month"}, {Label: "Range", Href: "/app/calendar?view=range"}}}, "s-agenda-1", "tc-seg"),
	form("compact", w.Seg{Options: seg(0, "Auto", "Light", "Dark"), Variant: w.SegStartSmall}, "account-5", "tc-seg"),
	form("default", w.Seg{Options: seg(0, "Apple", "Android", "Thunderbird", "Anything else")}, "s-plan-1", "tc-seg"),
	form("start", w.Seg{Options: []w.SegOption{{Label: "Read only", Value: "read.only"}, {Label: "Read and write", On: true, Value: "read.and.write"}}, Variant: w.SegStart, Name: "what.this.device.may.do"}, "s-davloom-2", "tc-seg"),
	form("several", w.Seg{Options: []w.SegOption{{Label: "MO", On: true, Value: "MO"}, {Label: "TU", Value: "TU"}, {Label: "WE", Value: "WE"}, {Label: "TH", Value: "TH"}, {Label: "FR", Value: "FR"}, {Label: "SA", Value: "SA"}, {Label: "SU", Value: "SU"}}, Name: "byday", Multiple: true}, "s-agenda-3", "tc-seg"),
	form("several", w.Seg{Options: []w.SegOption{{Label: "MO", Value: "MO"}, {Label: "TU", Value: "TU"}, {Label: "WE", Value: "WE"}, {Label: "TH", Value: "TH"}, {Label: "FR", Value: "FR"}, {Label: "SA", Value: "SA"}, {Label: "SU", Value: "SU"}}, Name: "byday", Multiple: true}, "s-agenda-15", "tc-seg"),
	form("default", w.Seg{Tertiary: true, Options: []w.SegOption{{Label: "Full width", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012?width=full"}, {Label: "Reading width", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012?width=read", On: true}}, Swap: "note-main"}, "s-notes-3", "tc-seg"),
	form("icons", w.Seg{Options: []w.SegOption{{Icon: "menu", Href: "/app/files/sftpgo/documents?view=list", On: true, Title: "List"}, {Icon: "grid", Href: "/app/files/sftpgo/documents?view=tiles", Title: "Tiles"}}}, "s-files-1", "tc-seg"),
	form("default", w.Seg{Options: []w.SegOption{{Label: "All", On: true}, {Label: "Contacts"}, {Label: "Events"}, {Label: "Tasks"}, {Label: "Notes"}, {Label: "Files"}, {Label: "Albums"}}}, "s-find-1", "tc-seg"),
	form("default", w.Seg{Options: seg(2, "Apple", "Android", "Thunderbird", "Anything else")}, "s-plan-4", "tc-seg"),
	form("default", w.Seg{Options: seg(3, "Apple", "Android", "Thunderbird", "Anything else")}, "s-plan-5", "tc-seg"),
	form("compact", w.Seg{Options: seg(1, "read only", "read and write"), Variant: w.SegCompact}, "s-davloom-1", "tc-seg"),
	form("compact", w.Seg{Options: seg(0, "read only", "read and write"), Variant: w.SegCompact}, "s-davloom-1", "tc-seg"),
	form("start", w.Seg{Options: []w.SegOption{{Label: "crontab", Href: "/app/settings/backup/trigger?job=personal&tab=crontab"}, {Label: "GoSentry", Href: "/app/settings/backup/trigger?job=personal&tab=gosentry", On: true}, {Label: "Gitea", Href: "/app/settings/backup/trigger?job=personal&tab=gitea"}, {Label: "curl", Href: "/app/settings/backup/trigger?job=personal&tab=curl"}}, Variant: w.SegStart}, "s-backup-4", "tc-seg"),

	// tc-check
	form("off", check(false, w.Text("Print with photos")), "components-10", "tc-check"),
	form("on", check(true, w.Text("All day")), "components-10", "tc-check"),
	form("autosave-on", w.Check{On: true, Parts: []w.CheckPart{w.Text("Auto-save")}, Tertiary: true, AutoSave: "notes"}, "s-notes-36", "tc-check"),
	form("plain", w.Check{On: true, Name: "choice.BDAY", Value: "1", Radio: true, Parts: []w.CheckPart{w.Text("1987-03-14 · Контакты")}}, "s-dup-1", "tc-check"),
	form("disabled", w.Check{Name: "people", Value: "on", Reason: "Mail is not configured: there is nothing to send through yet.", Parts: []w.CheckPart{w.Text("Let users send letters and links from Carrel")}}, "s-admin-3", "tc-check"),
	form("rich", w.Check{On: true, Name: "time", Value: "1", Reason: "Always shown", Parts: []w.CheckPart{w.Text("Time"), w.Dim{Parts: []w.Inline{w.Text("always shown")}, Size: w.Dim11_5}}}, "s-publish-2", "tc-check"),
	form("radio", w.Check{On: true, Name: "choice.FN", Value: "2", Radio: true, Parts: []w.CheckPart{w.Text("Вера Лебедева · Архив")}}, "s-dup-1", "tc-check"),
	form("radio-on", w.Check{Name: "choice.FN", Value: "1", Radio: true, Parts: []w.CheckPart{w.Text("Лебедева Вера · Контакты")}}, "s-dup-1", "tc-check"),
	form("rich", w.Check{On: true, Name: "choice.0", Value: "mine", Radio: true, Parts: []w.CheckPart{w.Choice{Source: "Your edit · include", Value: "+7 495 120-45-00"}}}, "s-conflict-1", "tc-check"),
	form("rich", w.Check{Name: "download", Value: "1", Parts: []w.CheckPart{w.Text("Allow "), w.Mono{Text: ".ics"}, w.Text(" download and subscription")}}, "s-publish-2", "tc-check"),
	form("box-off", w.Check{Name: "mono", Value: "1", Parts: []w.CheckPart{w.Text("Monospaced dates")}}, "components-38", "tc-check"),
	form("box", w.Check{On: true, Name: "compact", Value: "1", Parts: []w.CheckPart{w.Text("Compact rows")}}, "components-38", "tc-check"),
	form("tertiary", w.Check{Parts: []w.CheckPart{w.Text("Auto-save")}, Tertiary: true}, "s-notes-20", "tc-check"),
	form("rich", w.Check{Name: "choice.0", Value: "theirs", Radio: true, Parts: []w.CheckPart{w.Choice{Source: "Leave it out", Value: "—"}}}, "s-conflict-1", "tc-check"),
	// s-backup-2 .tc-check #4 holds an input inside the button: nested controls
	// (a11y). Its record waits for the owner's decision on the mockup.
	form("rich", w.Check{Name: "tasks.vtodo.not.every.client.understands.them", Value: "1", Parts: []w.CheckPart{w.Text("Tasks "), w.Dim{Parts: []w.Inline{w.Text("· VTODO — not every client understands them")}}}}, "s-davloom-2", "tc-check"),
	form("rich", w.Check{On: true, Name: "webdav.folders.mount.as.a.network.drive", Value: "1", Parts: []w.CheckPart{w.Text("WebDAV folders "), w.Dim{Parts: []w.Inline{w.Text("· mount as a network drive")}}}}, "s-davloom-2", "tc-check"),
	form("rich", w.Check{Name: "download", Value: "1", Parts: []w.CheckPart{w.Text("Allow "), w.Mono{Text: ".vcf"}, w.Text(" download and subscription")}}, "s-publish-3", "tc-check"),
	form("rich", check(false, w.Dim{Parts: []w.Inline{w.Text("Start at sign-in — not available in a portable copy")}}), "desktop-4", "tc-check"),

	// tc-range
	form("default", w.Range{From: w.Input{Value: "01.01.2026", Label: "From", Mono: true, Numeric: true}, To: w.Input{Value: "10.11.2026", Label: "To", Mono: true, Numeric: true}, Show: w.Button{Label: "Show"}}, "components-18", "tc-range"),
	form("form", w.Range{From: w.Input{Name: "from", Value: "10.08.2026", Label: "From", Mono: true, Numeric: true}, To: w.Input{Name: "to", Value: "16.08.2026", Label: "To", Mono: true, Numeric: true}, Show: w.Button{Label: "Show", Submit: true}, Hidden: []w.Hidden{{Name: "view", Value: "range"}}, Action: "/app/calendar"}, "s-agenda-1", "tc-range"),
	form("form", w.Range{From: w.Input{Name: "from", Value: "01.01.2026", Label: "From", Mono: true, Numeric: true}, To: w.Input{Name: "to", Value: "10.11.2026", Label: "To", Mono: true, Numeric: true}, Show: w.Button{Label: "Show", Submit: true}, Action: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline"}, "s-contacts-7", "tc-range"),
	form("wrap", w.Range{From: w.Input{Name: "from", Value: "10.08.2026", Label: "From", Mono: true, Numeric: true}, To: w.Input{Name: "to", Value: "16.08.2026", Label: "To", Mono: true, Numeric: true}, Show: w.Button{Label: "Show"}, Wrap: true, Action: "/app/calendar", Hidden: []w.Hidden{{Name: "view", Value: "range"}}}, "s-agenda-1", "tc-range"),

	// tc-line, tc-stack, tc-grow, tc-push
	form("danger", w.Line{Items: []w.LinePart{w.Button{Label: "Check now"}, w.Text(" "), w.Faced{Face: w.FaceDanger11_5, Items: []w.LinePart{w.Text("The check did not answer: 403 Forbidden.")}}, w.Text(" ")}, Gap: w.LineGapNormal}, "desktop-26", "tc-line"),
	form("accent", w.Line{Items: []w.LinePart{w.Button{Label: "Check now"}, w.Text(" "), w.Faced{Face: w.FaceAccent11_5, Items: []w.LinePart{w.Text("Last checked just now: "), w.Mono{Text: "0.9.0"}, w.Text(" is available.")}}, w.Text(" "), w.Button{Label: "Open the release", Kind: w.ButtonPrimary, Small: true, Href: "https://github.com/mixeme/carrel/releases/tag/desktop-v0.9.0"}, w.Text(" ")}, Gap: w.LineGapNormal}, "desktop-24", "tc-line"),
	form("mail", w.Line{Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office "), w.Badge{Label: "sending does not work", Tone: w.BadgeAlert}}, Gap: w.LineGapNormal}, "s-mailbox-26", "tc-line"),
	form("rows-alert", w.Line{Items: []w.LinePart{w.Drop{Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip"}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Icon: "upload", File: &w.FileField{Form: "", Name: "file", Label: "From this computer", List: "event-attachments"}, Row: w.Line{Items: []w.LinePart{w.Faced{Face: w.FaceLarge, Items: []w.LinePart{w.Text("{name} "), w.Dim{Parts: []w.Inline{w.Text("{size}")}}}}, w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true}}, Gap: w.LineGapNormal}, Label: "From this computer"},
		w.MenuItem{Icon: "file", Label: "From Files"}}, Width: w.MenuWidth212, Pop: w.MenuUnder}}, w.Faced{Face: w.FaceLarge, Items: []w.LinePart{w.Text("макет-обложки-v3.pdf "), w.Dim{Parts: []w.Inline{w.Text("application/pdf · 1.8 MB")}}, w.Text(" "), w.Badge{Label: "not kept", Tone: w.BadgeAlert}}}, w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true}, w.Faced{Face: w.FaceLarge, Items: []w.LinePart{w.Text("шрифты-обложки.png "), w.Dim{Parts: []w.Inline{w.Text("image/png · 640 KB")}}, w.Text(" "), w.Badge{Label: "not kept", Tone: w.BadgeAlert}}}, w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true}}, Gap: w.LineGapNormal, Block: true}, "s-agenda-32", "tc-line"),
	form("plain", w.Line{Items: []w.LinePart{w.Button{Label: "Sending…", Icon: "mail", Kind: w.ButtonPrimary, Submit: true, State: w.ButtonDisabled}, w.Kbd{Keys: "Ctrl+Enter"}, w.Button{Label: "Preview", To: "/app/mail/send?op=preview", Submit: true}}, Gap: w.LineGapNormal, Block: true}, "s-mail-19", "tc-line"),
	form("plain", w.Line{Items: []w.LinePart{w.Mark{Colour: "#6B4E7A", Size: w.MarkH11}, w.Text("Артём Белов "), w.Dim{Parts: []w.Inline{w.Text("· a.belov@example.org")}}, w.Text(" — "), w.Faced{Face: w.FaceDanger, Items: []w.LinePart{w.Text("refused: «550 5.1.1 Mailbox unavailable»")}}}, Gap: w.LineGapNormal, Block: true}, "s-mail-18", "tc-line"),
	form("plain", w.Line{Items: []w.LinePart{w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, w.Text("Анна Ковалёва "), w.Dim{Parts: []w.Inline{w.Text("· a.kovaleva@example.org")}}, w.Text(" — "), w.Strong("sent")}, Gap: w.LineGapNormal, Block: true}, "s-mail-18", "tc-line"),
	form("plain", w.Line{Items: []w.LinePart{w.Strong("baikal"), w.Dim{Parts: []w.Inline{w.Text("login")}}, w.Mono{Text: "m.yenuchenko"}, w.Faced{Face: w.FaceDanger, Items: []w.LinePart{w.Text("the server refused the saved password")}}}, Gap: w.LineGapNormal}, "s-plan-4", "tc-line"),
	form("plain", w.Line{Items: []w.LinePart{w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, w.Check{On: true, Name: "copy", Value: "nextcloud/dela", Parts: []w.CheckPart{w.Text("nextcloud · Дела")}}, w.Dim{Parts: []w.Inline{w.Text("due 12 Aug 18:00")}, Size: w.Dim11_5}}, Gap: w.LineGapNormal, Block: true}, "s-tasks-16", "tc-line"),
	form("span", w.Line{Items: []w.LinePart{w.Faced{Face: w.FaceLarge, Items: []w.LinePart{w.Text("{name} "), w.Dim{Parts: []w.Inline{w.Text("{size}")}}}}, w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Place: w.Pushed, Removes: true}}, Gap: w.LineGapNormal}, "s-notes-11", "tc-line"),
	form("block", w.Line{Gap: w.LineGapNormal, Block: true}, "s-notes-11", "tc-line"),
	form("picked", w.Line{Items: []w.LinePart{w.Faced{Face: w.FaceLarge, Items: []w.LinePart{w.Text("{name} "), w.Dim{Parts: []w.Inline{w.Text("{size}")}}}}, w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true}}, Gap: w.LineGapNormal}, "s-agenda-3", "tc-line"),
	form("picker", w.Line{Items: []w.LinePart{w.Button{Label: "Add", File: &w.FileField{Form: "", Name: "photo", Accept: "image/*", Label: "Photo", Preview: "photo"}}}, Gap: w.LineGapNormal}, "s-contacts-4", "tc-line"),
	form("span", w.Line{Items: []w.LinePart{w.Button{Label: "New collection", Icon: "plus", Small: true}, w.Button{Label: "Show password", Small: true}, w.Button{Label: "Test", Small: true}, w.Button{Label: "Update collection list", Small: true, Form: "conn-picks", To: "/app/settings/connections?op=rediscover&account=nextcloud"}, w.Button{Label: "Edit", Icon: "pencil", Small: true}, w.Button{Label: "Disconnect", Kind: w.ButtonDanger, Small: true}}, Gap: w.LineGapNormal}, "s-profile-1", "tc-line"),
	form("span", w.Line{Items: []w.LinePart{w.Button{Label: "Replace", File: &w.FileField{Form: "", Name: "photo", Accept: "image/*", Label: "Photo", Preview: "photo"}}, w.Button{Label: "Crop"}}, Gap: w.LineGapNormal}, "s-contacts-3", "tc-line"),
	form("span", w.Line{Items: []w.LinePart{w.Input{Placeholder: "Documents · sftpgo / carrel-backup/…", Label: "Documents · sftpgo / carrel-backup/…", Variant: w.Input11Fill}, w.Button{Label: "Browse"}}, Gap: w.LineGapNormal}, "components-20", "tc-line"),
	form("gap", w.Line{Items: []w.LinePart{w.Button{Label: "Cancel", Href: "/app/contacts"}, w.Kbd{Keys: "Esc"}}, Gap: w.LineGapNormal}, "s-contacts-2", "tc-line"),
	form("block", w.Line{Items: []w.LinePart{w.Drop{Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip"}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Icon: "upload", File: &w.FileField{Form: "", Name: "file", Label: "From this computer", List: "task-attachments"}, Row: w.Line{Items: []w.LinePart{w.Faced{Face: w.FaceLarge, Items: []w.LinePart{w.Text("{name} "), w.Dim{Parts: []w.Inline{w.Text("{size}")}}}}, w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true}}, Gap: w.LineGapNormal}, Label: "From this computer"},
		w.MenuItem{Icon: "file", Label: "From Files"}}, Width: w.MenuWidth212, Pop: w.MenuUnder}}, w.Dim{Parts: []w.Inline{w.Text("Nothing attached")}, Size: w.Dim11_5, Variant: w.DimWrap, Empty: true}}, Gap: w.LineGapNormal, Block: true, ID: "task-attachments"}, "s-tasks-3", "tc-line"),
	form("block", w.Line{Items: []w.LinePart{w.Check{Name: "choice.FN", Value: "1", Radio: true, Parts: []w.CheckPart{w.Text("Лебедева Вера · Контакты")}}, w.Check{On: true, Name: "choice.FN", Value: "2", Radio: true, Parts: []w.CheckPart{w.Text("Вера Лебедева · Архив")}}}, Gap: w.LineGapWide, Block: true}, "s-dup-1", "tc-line"),
	form("gap", w.Line{Items: []w.LinePart{w.Mark{Colour: "#4A6B52"}, w.Mark{Colour: "#3F6E8C"}, w.Mark{Colour: "#6B4E7A"}, w.Mark{Colour: "#A05A2C"}}, Gap: w.LineGapTight}, "s-davloom-1", "tc-line"),
	form("gap", w.Line{Items: []w.LinePart{w.Strong("nextcloud"), w.Dim{Parts: []w.Inline{w.Text("login")}}, w.Mono{Text: "mix"}, w.Dim{Parts: []w.Inline{w.Text("password")}}, w.Mono{Text: "z3-brick-lamp-9f2"}, w.Button{Label: "Copy password", Small: true}}, Gap: w.LineGapNormal}, "s-plan-4", "tc-line"),
	form("block", w.Line{Items: []w.LinePart{w.Button{Label: "Continue", Kind: w.ButtonPrimary}, w.Button{Label: "Cancel"}, w.Dim{Parts: []w.Inline{w.Text("64 MB · app, server, WebView2 check")}, Size: w.Dim11_5, Variant: w.DimWrap, Place: w.Pushed}}, Gap: w.LineGapNormal, Block: true}, "desktop-3", "tc-line"),
	form("block", w.Line{Items: []w.LinePart{w.Tag{Label: "встречи"}, w.Tag{Label: "релиз"}}, Gap: w.LineGapTight, Block: true}, "s-notes-2", "tc-line"),
	form("gap", w.Line{Items: []w.LinePart{w.Mark{Colour: "#4A6B52", Size: w.MarkH14}, w.Mono{Text: "10:00", Variant: w.MonoMuted}, w.Text(" Синк-ап по релизу")}, Gap: w.LineGapNormal}, "desktop-8", "tc-line"),
	form("block", w.Line{Items: []w.LinePart{w.Drop{Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip"}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Icon: "upload", File: &w.FileField{Form: "", Name: "file", Label: "From this computer", List: "event-attachments"}, Row: w.Line{Items: []w.LinePart{w.Faced{Face: w.FaceLarge, Items: []w.LinePart{w.Text("{name} "), w.Dim{Parts: []w.Inline{w.Text("{size}")}}}}, w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true}}, Gap: w.LineGapNormal}, Label: "From this computer"},
		w.MenuItem{Icon: "file", Label: "From Files"}}, Width: w.MenuWidth212, Pop: w.MenuUnder}}, w.Faced{Face: w.FaceLarge, Items: []w.LinePart{w.Text("release-checklist.md "), w.Dim{Parts: []w.Inline{w.Text("text/markdown · 3 KB")}}, w.Text(" "), w.Badge{Label: "in the event"}}}, w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true}}, Gap: w.LineGapNormal, Block: true, ID: "event-attachments"}, "s-agenda-3", "tc-line"),
	form("block", w.Line{Items: []w.LinePart{w.Field{Label: "From", Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "from", Value: "2026-08-10", Label: "From", Mono: true}}, Width: w.FieldSM}, w.Field{Label: "To", Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "to", Value: "2026-08-31", Label: "To", Mono: true}}, Width: w.FieldSM}}, Gap: w.LineGapNormal, Block: true}, "s-publish-2", "tc-line"),
	form("block", w.Line{Items: []w.LinePart{w.Check{On: true, Name: "signin.on", Value: "on", Parts: []w.CheckPart{w.Text("On sign-in, if the last copy is older than")}}, w.Input{Name: "signin", Value: "7", Label: "Days", Mono: true, Variant: w.InputChip}, w.Faced{Face: w.FaceLarge, Items: []w.LinePart{w.Text("days")}}}, Gap: w.LineGapNormal, Block: true}, "s-backup-2", "tc-line"),
	form("block", w.Line{Items: []w.LinePart{w.Button{Label: "Connect", Kind: w.ButtonPrimary}, w.Button{Label: "Check"}, w.Push{Items: []w.PushPart{w.Text("Add a second instance")}, Face: faceOf(w.FaceAccent11_5)}}, Gap: w.LineGapNormal, Block: true}, "desktop-7", "tc-line"),
	form("default", w.Stack{Gap: w.StackGapNormal, Items: []w.StackPart{w.Button{Label: "Columns", Icon: "cols", Variant: w.ButtonOnCard, Aside: &w.Mono{Text: "5", Variant: w.MonoDusty11}}}}, "components-21", "tc-stack"),
	form("default", w.Grow{}, "s-contacts-3", "tc-grow"),
	form("default", w.Push{Items: []w.PushPart{w.Button{Label: "Stop", Small: true}}}, "components-22", "tc-push"),
	form("default", w.Push{Items: []w.PushPart{w.Text("Default")}}, "s-dup-3", "tc-push"),

	// tc-rubric
	form("partial", w.Rubric{Text: "Личные", Fold: &w.Button{Icon: "chev", Variant: w.ButtonBare, Title: "Hide the collections"}, Tick: w.TickOf(w.TickedPart), Mark: &w.Mark{Kind: w.MarkMulti}, Meta: "2"}, "s-groups-1", "tc-rubric"),
	form("ticked", w.Rubric{Text: "Рабочие", Fold: &w.Button{Icon: "chev", Variant: w.ButtonBare, Title: "Hide the collections"}, Tick: w.TickOf(w.TickedOn), Mark: &w.Mark{Kind: w.MarkMulti}, Meta: "3"}, "s-groups-1", "tc-rubric"),
	form("folded", w.Rubric{Text: "", Fold: &w.Button{Icon: "chev", Variant: w.ButtonBare, Folded: true, Title: "Show the folders"}, Items: []w.RubricPart{w.Line{Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")}, Gap: w.LineGapNormal}}}, "s-fold-3", "tc-rubric"),
	form("folded", w.Rubric{Text: "Subscriptions", Fold: &w.Button{Icon: "chev", Variant: w.ButtonBare, Folded: true, Title: "Show the feeds"}, Items: []w.RubricPart{w.Badge{Label: "external"}}}, "s-fold-1", "tc-rubric"),
	form("fold", w.Rubric{Text: "nextcloud", Fold: &w.Button{Icon: "chev", Variant: w.ButtonBare, Title: "Hide the collections"}}, "s-fold-1", "tc-rubric"),
	form("row", w.Rubric{Text: "From a WebDAV folder", Items: []w.RubricPart{w.Drop{Trigger: w.Pick{Value: "sftpgo · vps", Mark: &w.Mark{Colour: "#3F6E8C"}, Label: "Server", Variant: w.PickT12W240}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Mark: &w.Mark{Colour: "#3F6E8C"}, Label: "sftpgo · vps", On: true, Href: "/app/notes/nextcloud/zapisi/import?server=sftpgo"},
		w.MenuItem{Mark: &w.Mark{Colour: "#4A6B52"}, Label: "nextcloud", Href: "/app/notes/nextcloud/zapisi/import?server=nextcloud"},
		w.MenuItem{Label: "webdav · nas", Reason: "webdav · nas did not answer.", Href: "#"}}, Width: w.MenuWidth290, Pop: w.MenuUnderEnd}, Place: w.Pushed}}, Variant: w.RubricRow}, "s-io-4", "tc-rubric"),
	form("mail", w.Rubric{Text: "Attached", Items: []w.RubricPart{w.Num{Value: 2}}, Variant: w.RubricRow}, "s-mailbox-18", "tc-rubric"),
	form("mail", w.Rubric{Text: "Attachments", Items: []w.RubricPart{w.Badge{Label: "3"}}}, "s-mailbox-6", "tc-rubric"),
	form("mail", w.Rubric{Text: "", Items: []w.RubricPart{w.Line{Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office "), w.Badge{Label: "sending does not work", Tone: w.BadgeAlert}}, Gap: w.LineGapNormal}, w.Line{Items: []w.LinePart{w.Button{Label: "Show password", Small: true}, w.Button{Label: "Test again", Small: true}, w.Button{Label: "Edit", Icon: "pencil", Small: true}, w.Button{Label: "Disconnect", Kind: w.ButtonDanger, Small: true}}, Gap: w.LineGapNormal}}, Variant: w.RubricDanger}, "s-mailbox-26", "tc-rubric"),
	form("plain", w.Rubric{Text: "Attached", Items: []w.RubricPart{w.Num{Value: 4}, w.Line{Items: []w.LinePart{w.Drop{Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip", Small: true}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Icon: "con", Label: "Contact", To: "/app/mail/send?op=attach&what=contact"},
		w.MenuItem{Icon: "con", Label: "Address book", To: "/app/mail/send?op=attach&what=book"},
		w.MenuItem{Icon: "cal", Label: "Event", To: "/app/mail/send?op=attach&what=event"},
		w.MenuItem{Icon: "cal", Label: "Events", To: "/app/mail/send?op=attach&what=calendar"},
		w.MenuItem{Icon: "task", Label: "Task", To: "/app/mail/send?op=attach&what=task"},
		w.MenuItem{Icon: "note", Label: "Note", To: "/app/mail/send?op=attach&what=note"},
		w.MenuSep{},
		w.MenuItem{Icon: "doc", Label: "File", To: "/app/mail/send?op=attach&what=file"},
		w.MenuItem{Icon: "file", Trail: w.Tag{Label: "link", Place: w.Pushed}, Label: "Folder", To: "/app/mail/send?op=attach&what=folder"}}, Width: w.MenuWidth212, Pop: w.MenuUnderEnd}}}, Gap: w.LineGapNormal, Place: w.Pushed}}, Variant: w.RubricRow}, "s-mail-1", "tc-rubric"),
	form("block", w.Rubric{Text: "", Items: []w.RubricPart{w.Mono{Text: "TEL;work"}}}, "s-conflict-6", "tc-rubric"),
	form("block", w.Rubric{Text: "Rail"}, "shell-1", "tc-rubric"),
	form("inline", w.Rubric{Text: "А", Form: w.RubricInline}, "components-12", "tc-rubric"),
	form("block", w.Rubric{Text: "nextcloud", Items: []w.RubricPart{w.Mono{Text: "12", Variant: w.MonoTight}}}, "components-11", "tc-rubric"),
	form("aside", w.Rubric{Text: "Лебедева Вера", Items: []w.RubricPart{w.RubricAside{Text: "", Items: []w.RubricAsidePart{w.Badge{Label: "candidate ×2"}, w.Mono{Text: "80 points · same phone, same name", Variant: w.MonoTightDusty}}}}}, "s-dup-1", "tc-rubric"),
	form("aside", w.Rubric{Lead: &w.Mono{Text: "TEL;work"}, Items: []w.RubricPart{w.RubricAside{Text: "only in your edit"}}}, "s-conflict-1", "tc-rubric"),
	form("item", w.Rubric{Text: "Write into", Form: w.RubricItem}, "components-6", "tc-rubric"),
	form("variant", w.Rubric{Text: "What is pointing at it now", Variant: w.RubricBelow}, "s-profile-9", "tc-rubric"),
	form("variant", w.Rubric{Text: "DAV servers", Items: []w.RubricPart{w.Mono{Text: "4", Variant: w.MonoTight}}, Variant: w.RubricSplit}, "s-profile-1", "tc-rubric"),
	form("variant", w.Rubric{Text: "baikal", Items: []w.RubricPart{w.Line{Items: []w.LinePart{w.Button{Label: "Show password", Small: true}, w.Button{Label: "Test again", Small: true}, w.Button{Label: "Edit", Icon: "pencil", Small: true}, w.Button{Label: "Disconnect", Kind: w.ButtonDanger, Small: true}}, Gap: w.LineGapNormal}}, Variant: w.RubricDanger}, "s-profile-1", "tc-rubric"),
	form("variant", w.Rubric{Text: "Tags", Items: []w.RubricPart{w.Badge{Label: "linked", Tone: w.BadgeLinked}}}, "s-notes-2", "tc-rubric"),
	form("variant", w.Rubric{Text: "Timeline", Variant: w.RubricBottom2}, "s-contacts-7", "tc-rubric"),
	form("item", w.Rubric{Text: "mix", Items: []w.RubricPart{w.Mono{Text: "carrel.example", Variant: w.MonoTightPlain}}, Variant: w.RubricItemLine}, "account-5", "tc-rubric"),
	form("variant", w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}, Variant: w.RubricRail}, "components-11", "tc-rubric"),
	form("item", w.Rubric{Text: "Points per signal", Items: []w.RubricPart{w.Push{Items: []w.PushPart{w.Text("Default")}}, w.RubricCol{Text: "Yours"}}}, "s-dup-3", "tc-rubric"),
	form("row", w.Rubric{Text: "В", Form: w.RubricInline}, "s-mail-1", "tc-rubric"),
)

func faceOf(f w.Face) *w.Face { return &f }

func init() {
	Widgets = append(Widgets, w.Seg{}, w.SegFold{}, w.CheckForm{}, w.BarForm{}, w.Check{}, w.Range{}, w.Line{}, w.Stack{}, w.Grow{}, w.Push{}, w.Rubric{})
}
