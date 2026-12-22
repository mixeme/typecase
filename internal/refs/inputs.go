package refs

import w "gitea.mixdep.ru/mix/typecase/widget"

func form(state string, fixture Renderer, frame, class string) Entry {
	return e("forms", state, fixture, ref(frame, class))
}

var _ = add(
	// tc-in as a line of input
	form("mono", w.Input{Value: "01.01.2026", Label: "From", Mono: true, Numeric: true}, "components-18", "tc-in"),
	form("date", w.Input{Kind: w.InputDate, Name: "start.date", Value: "2026-08-10", Label: "Start date", Mono: true}, "s-agenda-27", "tc-in"),
	form("error", w.Input{Kind: w.InputPassword, Name: "password", Label: "Your Carrel password", Focus: true, Error: true, Required: true}, "s-profile-36", "tc-in"),
	form("plain", w.Input{Kind: w.InputSearch, Name: "q", Label: "What to look for", Focus: true}, "s-find-6", "tc-in"),
	form("fill", w.Input{Value: "https://carrel.example/password-history/k7q2-m9xd-41fa", Label: "Password history", Mono: true, ReadOnly: true, Variant: w.InputFill}, "account-4", "tc-in"),
	form("disabled", w.Input{Name: "folder", Value: "/carrel/restore", Label: "Folder in it", Mono: true, Disabled: true}, "s-backup-16", "tc-in"),
	form("key", w.Input{Value: "cbk_2c9e-07ab-5d31-fern", Label: "Password", Mono: true, ReadOnly: true, Variant: w.InputKeySmFill}, "s-backup-13", "tc-in"),
	form("placeholder", w.Input{Name: "folder.in.it", Placeholder: "/carrel/attachments", Label: "Folder in it", Mono: true, Variant: w.InputFill}, "attachments-5", "tc-in"),
	form("error", w.Input{Kind: w.InputPassword, Name: "password", Label: "Password", Error: true}, "s-profile-24", "tc-in"),
	form("value", w.Input{Kind: w.InputPassword, Name: "password", Value: "xxxxxxxxxx", Label: "Password"}, "s-profile-2", "tc-in"),
	form("focus", w.Input{Kind: w.InputPassword, Name: "password", Label: "Your Carrel password", Focus: true, Required: true}, "s-profile-3", "tc-in"),
	form("value", w.Input{Name: "email", Label: "Email"}, "s-admin-1", "tc-in"),
	form("placeholder", w.Input{Kind: w.InputPassword, Name: "password", Placeholder: "leave blank to keep the current one", Label: "Password"}, "s-admin-3", "tc-in"),
	form("value", w.Input{Kind: w.InputPassword, Name: "password", Label: "Password"}, "s-admin-5", "tc-in"),
	form("error", w.Input{Name: "url", Value: "carrel.example", Label: "Base address", Mono: true, Error: true, Of: "install", Variant: w.Input11_5}, "s-admin-26", "tc-in"),
	form("password", w.Input{Kind: w.InputPassword, Name: "password", Value: "••••••••••••", Label: "Archive password", Focus: true}, "s-backup-7", "tc-in"),
	form("disabled", w.Input{Kind: w.InputTime, Placeholder: "--:--", Label: "Start time", Mono: true, Disabled: true}, "s-tasks-3", "tc-in"),
	form("placeholder", w.Input{Kind: w.InputTime, Placeholder: "--:--", Label: "Start time", Mono: true}, "s-tasks-14", "tc-in"),
	form("focus-empty", w.Input{Label: "Display name", Focus: true}, "s-contacts-27", "tc-in"),
	form("error-empty", w.Input{Label: "Password", Focus: true, Error: true}, "s-auth-13", "tc-in"),
	form("template-row", w.Input{Name: "tel.{n}", Label: "Number", Mono: true}, "components-38", "tc-in"),
	form("error", w.Input{Value: "anna", Label: "Login", Error: true}, "s-admin-19", "tc-in"),
	form("value", w.Input{Value: "anna@example.org", Label: "Email"}, "s-auth-12", "tc-in"),
	form("error-mono", w.Input{Value: "9f2", Label: "Temporary password", Mono: true, Error: true}, "s-admin-19", "tc-in"),
	form("focus", w.Input{Value: "2026-07", Label: "Name of the new folder", Focus: true, Variant: w.InputFill}, "s-files-13", "tc-in"),
	form("error", w.Input{Value: "31.02.1987", Label: "Birthday", Mono: true, Focus: true, Error: true, Numeric: true}, "s-contacts-18", "tc-in"),
	form("value", w.Input{Value: "Анна Ковалёва", Label: "Display name"}, "components-10", "tc-in"),
	form("mono", w.Input{Value: "8765", Mono: true, Label: "Port"}, "components-13", "tc-in"),
	form("focus", w.Input{Value: "a.kovaleva@example.org", Focus: true, Label: "Email"}, "components-10", "tc-in"),
	form("placeholder", w.Input{Placeholder: "—", Label: "Nickname"}, "s-contacts-3", "tc-in"),
	form("mono", w.Input{Kind: w.InputTime, Value: "10:00", Mono: true, Label: "Start time"}, "components-10", "tc-in"),
	form("placeholder", w.Input{Placeholder: "DD.MM.YYYY", Mono: true, Numeric: true, Label: "Birthday"}, "components-10", "tc-in"),
	form("variant", w.Input{Value: "80", Mono: true, Variant: w.InputChip, Label: "Same UID"}, "s-dup-3", "tc-in"),
	form("placeholder", w.Input{Placeholder: "Разное (mix).vcf", Variant: w.InputFill, Label: "File name"}, "s-io-3", "tc-in"),
	form("variant", w.Input{Value: "mix@example.org", Variant: w.InputFill, Label: "Address"}, "account-1", "tc-in"),
	form("variant", w.Input{Value: "https://carrel.example", Mono: true, Variant: w.Input11_5, Label: "Address"}, "s-admin-4", "tc-in"),
	form("variant", w.Input{Value: "https://carrel.example/dav/", Mono: true, Variant: w.Input11_5Fill, Label: "Address"}, "components-20", "tc-in"),
	form("filter", w.Filter{Query: w.Query{Placeholder: "Filter by word", Short: "Filter", Label: "Search", Name: "q"}, Waiting: true, Quiet: true, Variant: w.FilterT12W200}, "s-album-9", "tc-in"),
	form("plain", w.Filter{Query: w.Query{Placeholder: "Filter by word", Short: "Filter", Label: "Filter by word", Name: "filter"}, Waiting: true, Action: "/app/calendar", Swap: "list-main", Variant: w.FilterH26W200}, "s-agenda-1", "tc-in"),
	form("plain", w.Filter{Query: w.Query{Value: "синк", Label: "Filter by word", Name: "filter"}, Clear: "/p/a41d07", Action: "/p/a41d07", Swap: "list-main", Variant: w.FilterH26W190}, "s-publish-39", "tc-in"),
	form("plain", w.Filter{Query: w.Query{Value: "синк", Label: "Filter by word", Name: "filter"}, Clear: "/app/calendar/nextcloud/lichnyj", Action: "/app/calendar/nextcloud/lichnyj", Swap: "list-main", Variant: w.FilterH26W200}, "s-agenda-31", "tc-in"),
	form("plain", w.Filter{Query: w.Query{Placeholder: "Filter this folder", Short: "Filter", Label: "Filter this folder", Name: "filter"}, Waiting: true, Action: "/p/5c40e2", Hidden: []w.Hidden{{Name: "in", Value: "скриншоты"}}, Swap: "list-main", Variant: w.FilterH26W190}, "s-publish-30", "tc-in"),
	form("plain", w.Filter{Query: w.Query{Placeholder: "Filter by word", Short: "Filter", Label: "Filter by word", Name: "filter"}, Waiting: true, Action: "/p/2b91f4", Swap: "list-main", Variant: w.FilterH26W190}, "s-publish-7", "tc-in"),
	form("waiting", w.Filter{Query: w.Query{Placeholder: "Filter by word", Short: "Filter", Label: "Filter by word"}, Waiting: true, Variant: w.FilterH26W200}, "s-notes-1", "tc-in"),
	form("variant", w.Input{Value: "https://carrel.example/dav/", Mono: true, Variant: w.Input11, Label: "Address"}, "s-davloom-3", "tc-in"),
	form("variant", w.Input{Value: "webcal://carrel.example/p/7f3ac9/personal.ics", Mono: true, Variant: w.InputLineFill, Label: "Link"}, "s-publish-6", "tc-in"),
	form("placeholder", w.Input{Kind: w.InputSearch, Placeholder: "Filter this folder", Variant: w.InputW190, Label: "Filter this folder"}, "components-16", "tc-in"),
	form("placeholder", w.Input{Kind: w.InputDate, Placeholder: "YYYY-MM-DD", Label: "Start date", Mono: true}, "s-tasks-3", "tc-in"),
	form("variant", w.Input{Value: "60", Mono: true, Variant: w.InputW52, Label: "Match threshold"}, "s-dup-1", "tc-in"),
	form("focus", w.Input{Value: "https://dav.office.example/dav.php/", Mono: true, Focus: true, Label: "Server URL"}, "s-profile-2", "tc-in"),
	form("variant", w.Input{Value: "Carrel · personal", Variant: w.Input11, Label: "Name"}, "s-backup-4", "tc-in"),
	form("variant", w.Input{Value: "https://carrel.example/invite/7f3a…", Mono: true, Variant: w.Input11Fill, Label: "Link"}, "s-admin-1", "tc-in"),
	form("placeholder", w.Input{Placeholder: "Documents · sftpgo / carrel-backup/…", Variant: w.Input11Fill, Label: "Folder"}, "components-20", "tc-in"),
	form("placeholder", w.Input{Kind: w.InputSearch, Placeholder: "Find a zone", Label: "Find a zone"}, "s-agenda-8", "tc-in"),
	form("into", w.Pick{Value: "nextcloud · Альбомы", Mark: &w.Mark{Colour: "#4A6B52"}, Variant: w.PickT12Fill}, "s-album-4", "tc-in"),
	form("variant", w.Pick{Value: "sftpgo · vps", Mark: &w.Mark{Colour: "#3F6E8C"}, Label: "Server", Variant: w.PickT12W240}, "s-io-4", "tc-in"),
	form("mail", w.Pick{Name: "from", Options: []w.PickOption{{Value: "home", Label: "Михаил Енученко · mix@home.example", On: true}}, Label: "From", Focus: true}, "s-mailbox-17", "tc-in"),
	form("plain", w.Pick{Name: "label", Options: []w.PickOption{{Value: "mobile", Label: "mobile", On: true}}, Label: "Label"}, "s-contacts-15", "tc-in"),
	form("plain", w.Pick{Value: "Write into", Unset: true, Variant: w.PickT12W200}, "s-notes-34", "tc-in"),
	form("plain", w.Pick{Name: "to.1", Options: []w.PickOption{{Value: "a.kovaleva@slovo.example", Label: "a.kovaleva@slovo.example", On: true}, {Value: "", Label: "Do not rewrite"}}, Label: "Rewrite a.kovaleva@example.org to", Variant: w.PickT12W240}, "s-contacts-19", "tc-in"),
	form("plain", w.Pick{Value: "Choose an address book", Unset: true}, "s-io-17", "tc-in"),
	form("mark", w.Pick{Value: "nextcloud · Контакты", Mark: &w.Mark{Colour: "#4A6B52"}}, "s-io-3", "tc-in"),
	form("pick", w.Pick{Name: "collection", Options: []w.PickOption{{Value: "", Label: "Choose a collection", On: true}, {Value: "sftpgo.vps.files", Label: "sftpgo · vps · Files"}}, Label: "Collection"}, "attachments-5", "tc-in"),
	form("pick", w.Pick{Name: "to.1", Options: []w.PickOption{{Value: "a.kovaleva@slovo.example", Label: "a.kovaleva@slovo.example", On: true}, {Value: "anna@home.example", Label: "anna@home.example"}, {Value: "", Label: "Do not rewrite"}}, Label: "Rewrite a.kovaleva@example.org to", Variant: w.PickT12W240}, "s-contacts-29", "tc-in"),
	form("pick", w.Pick{Name: "reminder.1.unit", Options: []w.PickOption{{Value: "minutes", Label: "minutes before"}, {Value: "hours", Label: "hours before"}, {Value: "days", Label: "days before", On: true}, {Value: "weeks", Label: "weeks before"}}, Label: "Unit"}, "s-agenda-19", "tc-in"),
	form("pick", w.Pick{Name: "reminder.1", Options: []w.PickOption{{Value: "at.the.time", Label: "At the time"}, {Value: "5.minutes.before", Label: "5 minutes before"}, {Value: "10.minutes.before", Label: "10 minutes before", On: true}, {Value: "30.minutes.before", Label: "30 minutes before"}, {Value: "1.hour.before", Label: "1 hour before"}, {Value: "1.day.before", Label: "1 day before"}, {Value: "custom", Label: "Custom…", Shows: "reminder.1.count reminder.1.unit"}, {Value: "none", Label: "No reminder"}}, Label: "First"}, "s-agenda-19", "tc-in"),
	form("select", w.Pick{Name: "remind", Options: []w.PickOption{{Value: "at.the.time", Label: "At the time"}, {Value: "5.minutes.before", Label: "5 minutes before"}, {Value: "10.minutes.before", Label: "10 minutes before", On: true}, {Value: "30.minutes.before", Label: "30 minutes before"}, {Value: "1.hour.before", Label: "1 hour before"}, {Value: "1.day.before", Label: "1 day before"}, {Value: "custom", Label: "Custom…", Shows: "remind.count remind.unit"}, {Value: "none", Label: "No reminder"}}, Label: "Remind"}, "s-notes-9", "tc-in"),
	form("marked", w.Pick{Value: "nextcloud · Записи", Mark: &w.Mark{Colour: "#4A6B52"}}, "s-notes-20", "tc-in"),
	form("aside", w.Pick{Value: "Asia/Yekaterinburg", Aside: &w.Dim{Parts: []w.Inline{w.Text("as sent")}, Variant: w.DimIndent}, Label: "Time zone"}, "s-agenda-3", "tc-in"),
	form("error", w.Input{Value: "nextcloud", Error: true, Focus: true, Label: "Label"}, "s-profile-11", "tc-in"),
	form("disabled", w.Input{Kind: w.InputPassword, Label: "Password", Disabled: true}, "s-profile-14", "tc-in"),
	form("variant", w.Input{Value: "…/remote.php/dav/calendars/mix/birthdays/", Mono: true, Variant: w.InputDusty, Label: "Address"}, "s-profile-7", "tc-in"),
	form("placeholder", w.Input{Name: "name", Placeholder: "Личный", Label: "Type the name to confirm", Focus: true}, "s-profile-9", "tc-in"),
	form("focus", w.Input{Value: "https://feeds.example/ru-holidays.ics", Mono: true, Focus: true, Variant: w.Input11_5, Label: "Feed address"}, "s-profile-10", "tc-in"),
	form("variant", w.Input{Value: "brick-lamp-9f2-carrel", Mono: true, Variant: w.InputKeyFill, Label: "Password"}, "s-davloom-3", "tc-in"),
	form("variant", w.Input{Kind: w.InputDate, Value: "2026-08-01", Mono: true, Variant: w.InputH26W120, Label: "From"}, "s-admin-7", "tc-in"),
	form("placeholder", w.Input{Placeholder: "a-z 0-9 . _ -", Focus: true, Mono: true, Label: "Login"}, "s-auth-4", "tc-in"),
	form("placeholder", w.Input{Placeholder: `E:\Carrel`, Mono: true, Variant: w.Input11Fill, Label: "Folder"}, "desktop-3", "tc-in"),

	// tc-in as a pick
	form("pick-empty", w.Pick{Value: "—", Unset: true}, "mentions-7", "tc-in"),
	form("select", w.Pick{Name: "week", Options: []w.PickOption{{Value: "mon", Label: "Monday", On: true}, {Value: "sun", Label: "Sunday"}, {Value: "sat", Label: "Saturday", Unavailable: true}}, Label: "Week starts on"}, "components-38", "tc-in"),
	form("value", w.Pick{Value: "Confirmed", Label: "Status"}, "components-10", "tc-in"),
	form("variant", w.Pick{Value: "nextcloud · Записи", Mark: &w.Mark{Colour: "#4A6B52"}, Variant: w.PickT12W200}, "s-notes-5", "tc-in"),
	form("variant", w.Pick{Value: "nextcloud · Записи", Variant: w.PickT12Fill, Label: "Where to write"}, "desktop-9", "tc-in"),
	form("variant", w.Pick{Value: "sftpgo · vps", Label: "Server", Variant: w.PickT12W240}, "s-notes-11", "tc-in"),
	form("variant", w.Pick{Value: "nextcloud · Личный", Mark: &w.Mark{Colour: "#4A6B52"}}, "s-backup-8", "tc-in"),
	form("unset", w.Pick{Value: "All actions", Unset: true, Variant: w.PickH26W190, Label: "Action"}, "s-admin-7", "tc-in"),

	// tc-in as a filter, with the query line in it
	form("filter-form", w.Filter{Query: w.Query{Placeholder: "Filter", Label: "Filter", Name: "filter"}, Action: "/app/contacts/nextcloud/kontakty", Variant: w.FilterH26W220}, "components-43", "tc-in"),
	form("waiting", w.Filter{Query: w.Query{Placeholder: "Filter the loaded cards", Short: "Filter", Label: "Filter the loaded cards"}, Waiting: true}, "s-contacts-1", "tc-in"),
	form("waiting", w.Filter{Query: w.Query{Placeholder: "Filter this folder", Short: "Filter", Label: "Filter this folder"}, Waiting: true, Variant: w.FilterH26W190}, "s-files-1", "tc-in"),
	form("quiet", w.Filter{Query: w.Query{Value: "подряд", Label: "подряд"}, Quiet: true, Variant: w.FilterT12W200}, "s-mail-5", "tc-in"),
	form("default", w.Query{Placeholder: "Search everything…", Label: "Search everything…"}, "shell-1", "tc-q"),
	form("typed", w.Query{Value: "ковал", Label: "Search everything…"}, "s-find-1", "tc-q"),

	// tc-in as tags
	form("empty", w.TagInput{Parts: []w.TagInputPart{}, Add: &w.TagAdd{Name: "to.add", Placeholder: "Name or address", Label: "Add a recipient", Suggest: "/app/contacts/suggest", Enter: &w.TagEnter{Name: "op", Value: "add", Label: "Add", Of: "letter"}}, Focus: true}, "s-mail-20", "tc-in"),
	form("mail", w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Пётр Смирнов", Mark: &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11}, Removable: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· p.smirnov@example.org")}}, Title: "p.smirnov@example.org", Name: "cc", Value: "p.smirnov@example.org"}}, Name: "cc", Add: &w.TagAdd{Name: "cc.add", Placeholder: "Name or address", Label: "Add a recipient", Suggest: "/app/contacts/suggest", Enter: &w.TagEnter{Name: "op", Value: "add", Label: "Add", Of: "letter"}}}, "s-mailbox-15", "tc-in"),
	form("focus", w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Забрать документы", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true}}, Add: &w.TagAdd{Name: "related.add", Placeholder: "Title or UID", Label: "Add a link"}, Focus: true}, "s-tasks-10", "tc-in"),
	form("tags", w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Calendar · 3"}, w.Tag{Label: "Tasks · 1"}}}, "s-profile-10", "tc-in"),
	form("tags", w.TagInput{Parts: []w.TagInputPart{}, Add: &w.TagAdd{Name: "related.add", Placeholder: "Title or UID", Label: "Add a link"}}, "s-tasks-14", "tc-in"),
	form("tags", w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Забрать документы", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true}}, Add: &w.TagAdd{Name: "related.add", Placeholder: "Title or UID", Label: "Add a link"}}, "s-tasks-3", "tc-in"),
	form("focus", w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Синк-ап по релизу", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true}, w.Tag{Label: "Дописать раздел про кэш", Mark: &w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, Removable: true}}, Add: &w.TagAdd{Name: "related.add", Value: "ковал", Placeholder: "Title or UID", Label: "Add a link"}, Focus: true}, "s-notes-4", "tc-in"),
	form("add", w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Михаил Енученко", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Fixed: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· organiser")}}, Title: "mix@example.org", Name: "attendee", Value: "mailto:mix@example.org"}, w.Tag{Label: "Анна Ковалёва", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· accepted")}}, Title: "a.kovaleva@example.org", Name: "attendee", Value: "mailto:a.kovaleva@example.org"}, w.Tag{Label: "Артём Белов", Mark: &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11}, Removable: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· tentative")}}, Title: "a.belov@example.org", Name: "attendee", Value: "mailto:a.belov@example.org"}, w.Tag{Address: &w.Mono{Text: "v@example.org"}, Removable: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· no reply")}}, Title: "v@example.org", Name: "attendee", Value: "mailto:v@example.org"}}, Columns: true, Name: "attendee", Add: &w.TagAdd{Name: "attendee.add", Placeholder: "Name or address", Label: "Add attendee", Suggest: "/app/contacts/suggest"}}, "s-agenda-3", "tc-in"),
	form("add", w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Михаил Енученко", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Fixed: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· organiser")}}, Title: "mix@example.org", Name: "attendee", Value: "mailto:mix@example.org"}, w.Tag{Label: "Анна Ковалёва", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· accepted")}}, Title: "a.kovaleva@example.org", Name: "attendee", Value: "mailto:a.kovaleva@example.org"}, w.Tag{Label: "Артём Белов", Mark: &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11}, Removable: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· tentative")}}, Title: "a.belov@example.org", Name: "attendee", Value: "mailto:a.belov@example.org"}, w.Tag{Address: &w.Mono{Text: "v@example.org"}, Removable: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· no reply")}}, Title: "v@example.org", Name: "attendee", Value: "mailto:v@example.org"}}, Columns: true, Name: "attendee", Add: &w.TagAdd{Name: "attendee.add", Value: "ве", Placeholder: "Name or address", Label: "Add attendee", Suggest: "/app/contacts/suggest"}}, "s-agenda-12", "tc-in"),
	form("value", w.Pick{Value: "Europe/Moscow"}, "s-agenda-15", "tc-in"),
	form("add", w.TagInput{Columns: true, Add: &w.TagAdd{Name: "attendee.add", Placeholder: "Name or address", Label: "Add attendee", Suggest: "/app/contacts/suggest"}}, "s-agenda-15", "tc-in"),
	form("date", w.Input{Kind: w.InputDate, Mono: true, Label: "Until"}, "s-agenda-15", "tc-in"),
	form("columns", w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Мария Лебедева", Mark: &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11}, Fixed: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· organiser")}}, Title: "m.lebedeva@example.org"}, w.Tag{Label: "Анна Ковалёва", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Fixed: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· accepted")}}, Title: "a.kovaleva@example.org"}, w.Tag{Label: "Артём Белов", Mark: &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11}, Fixed: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· tentative")}}, Title: "a.belov@example.org"}, w.Tag{Address: &w.Mono{Text: "v@example.org"}, Fixed: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· no reply")}}, Title: "v@example.org"}}, Columns: true}, "s-agenda-14", "tc-in"),
	form("wrap", w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Анна Ковалёва", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· a.kovaleva@example.org")}}, Title: "a.kovaleva@example.org", Name: "to", Value: "a.kovaleva@example.org"}, w.Tag{Label: "Артём Белов", Mark: &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11}, Removable: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· a.belov@example.org")}}, Title: "a.belov@example.org", Name: "to", Value: "a.belov@example.org"}}, Name: "to", Add: &w.TagAdd{Name: "to.add", Placeholder: "Name or address", Label: "Add a recipient", Suggest: "/app/contacts/suggest", Enter: &w.TagEnter{Name: "op", Value: "add", Label: "Add", Of: "letter"}}, Focus: true}, "s-mail-1", "tc-in"),
	form("wrap", w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Анна Ковалёва", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true, Aside: &w.Dim{Parts: []w.Inline{w.Text("· a.kovaleva@example.org")}}, Title: "a.kovaleva@example.org", Name: "to", Value: "a.kovaleva@example.org"}}, Name: "to", Add: &w.TagAdd{Name: "to.add", Value: "бел", Placeholder: "Name or address", Label: "Add a recipient", Suggest: "/app/contacts/suggest", Enter: &w.TagEnter{Name: "op", Value: "add", Label: "Add", Of: "letter"}}, Focus: true}, "s-mail-3", "tc-in"),

	// tc-in as a text area
	form("plain", w.Input{Value: "anna.kovaleva@slovo.example", Label: "Address"}, "s-contacts-3", "tc-in"),
	form("mail", w.Area{Text: "Михаил Енученко\nвёрстка и допечатная подготовка", Focus: true, Name: "signature", Label: "Signature"}, "s-mailbox-27", "tc-in"),
	form("plain", w.Area{Text: "Пишет по вторникам, отвечает в тот же день.", Label: "Text"}, "s-contacts-3", "tc-in"),
	form("plain", w.Area{Text: "", Variant: w.AreaBodySm, Focus: true, Name: "description", Label: "Text"}, "s-notes-34", "tc-in"),
	form("body", w.Area{Text: "", Variant: w.AreaBody, Name: "description", Label: "Text"}, "s-notes-30", "tc-in"),
	form("title", w.Area{Text: "", Variant: w.AreaTitle, Focus: true, Name: "summary", Label: "Text"}, "s-notes-30", "tc-in"),
	form("area", w.Input{Value: "Россия", Label: "Country"}, "s-contacts-3", "tc-in"),
	form("area-empty", w.Area{Label: "Text"}, "s-contacts-27", "tc-in"),
	form("body", w.Area{Text: "Позвонить в МФЦ во вторник до 12:00 — уточнить, нужен ли оригинал доверенности.", Variant: w.AreaBodySm, Focus: true, Label: "Text"}, "s-notes-5", "tc-in"),
	form("title", w.Area{Text: "Заметка со встречи 10.08", Variant: w.AreaTitle, Label: "Title"}, "s-notes-20", "tc-in"),
	form("body", w.Area{Text: NoteBody, Variant: w.AreaBody, Focus: true, Label: "Text"}, "s-notes-20", "tc-in"),
	form("title", w.Area{Text: "Заметка со встречи 10.08", Variant: w.AreaTitle, Focus: true, Label: "Title"}, "s-notes-4", "tc-in"),
	form("body", w.Area{Text: NoteBody, Variant: w.AreaBody, Label: "Text"}, "s-notes-4", "tc-in"),
	form("paste", w.Area{Text: pasteArgs, Variant: w.AreaPaste, Mono: true, Label: "Arguments"}, "s-backup-4", "tc-in"),
	form("letter", w.Area{Text: "Анна, Артём — вот карточка подрядчика и смета, которую он прислал. Договор в папке, ссылка ниже.", Variant: w.AreaLetter, Label: "Note"}, "s-mail-1", "tc-in"),
	form("tall", w.Area{Text: "Спросить у Виктора про миграцию — успеет ли до заморозки.", Variant: w.AreaTall, Focus: true, Label: "Text"}, "desktop-9", "tc-in"),
)

// NoteBody is the text of the note being edited in the notes frames.
const NoteBody = `Договорились заморозить ветку в среду.

Письмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.

## Что делаем

- [ ] проверить changelog
- [x] попросить у Артёма скриншоты

Перенос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.`

const pasteArgs = `-fsS
-m
30
-X
POST
-H
Authorization: Bearer cbk_7f3a-91de-4402-lamp
https://carrel.example/api/backup/run?job=personal`

func init() {
	Widgets = append(Widgets, w.Input{}, w.Pick{}, w.Filter{}, w.Query{}, w.TagInput{}, w.Area{})
}
