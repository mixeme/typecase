package refs

import w "gitea.mixdep.ru/mix/typecase/widget"

func document(state string, fixture Renderer, frame, class string) Entry {
	return e("document", state, fixture, ref(frame, class))
}

var _ = add(
	document("initials", w.Doc{Items: []w.DocPart{
		w.DocPhoto{Photo: &w.HeadPhoto{Initials: "РС", Large: true}, Title: &w.DocTitle{Text: "Редакция «Слово»"}, Sub: &w.DocSub{Parts: []w.DocSubPart{w.Text("Group · 4 members")}}},
		w.Fields{Items: []w.FieldsItem{
			{Term: "Email · work", Value: []w.ValuePart{w.Text("redaktsiya@slovo.example")}, Href: "mailto:redaktsiya@slovo.example"},
			{Term: "Note", Value: []w.ValuePart{w.Text("Кто готовит сборник к печати.")}}}, Variant: w.FieldsLetter},
		w.ListGroup{Title: w.Rubric{Text: "Members", Form: w.RubricInline}, Count: &w.Num{Value: 4}},
		w.List{Rows: []w.ListRow{
			w.FaceRow{Mark: w.Mark{Colour: "#4A6B52"}, Avatar: w.Avatar{Initials: "АК"}, Title: []w.Inline{w.Text("Анна Ковалёва")}, Subtitle: "+7 912 445-10-88", Detail: "a.kovaleva@example.org", Caption: "Издательство «Слово»", Source: "nextcloud · Контакты"},
			w.FaceRow{Mark: w.Mark{Colour: "#4A6B52"}, Avatar: w.Avatar{Initials: "ПК"}, Title: []w.Inline{w.Text("Пётр Ковалёв")}, Subtitle: "+7 912 445-10-89", Detail: "p.kovalev@example.org", Caption: "Издательство «Слово»", Source: "nextcloud · Контакты"},
			w.FaceRow{Mark: w.Mark{Colour: "#6B4E7A"}, Avatar: w.Avatar{Photo: true}, Title: []w.Inline{w.Text("Артём Белов")}, Subtitle: "+7 903 118-22-04", Detail: "a.belov@example.org", Caption: "Тензор", Source: "radicale · vps · Команда"},
			w.FaceRow{Mark: w.Mark{Colour: "#4A6B52"}, Avatar: w.Avatar{Initials: "ВС"}, Title: []w.Inline{w.Text("Виктор Смирнов")}, Subtitle: "—", Detail: "v.smirnov@slovo.example", Caption: "Издательство «Слово»", Source: "nextcloud · Контакты"}}}}}, "mentions-9", "tc-doc"),
	document("read", w.Doc{Items: []w.DocPart{
		w.DocPhoto{Photo: &w.HeadPhoto{Large: true}, Title: &w.DocTitle{Text: "Анна Ковалёва"}, Sub: &w.DocSub{Parts: []w.DocSubPart{w.Text("Издательство «Слово» · Выпускающий редактор")}}},
		w.Fields{Items: []w.FieldsItem{
			{Term: "Phone · mobile", Value: []w.ValuePart{w.Text("+7 912 445-10-88")}, Face: w.ValueMono, Href: "tel:+79124451088"},
			{Term: "Phone · work", Value: []w.ValuePart{w.Text("+7 495 120-45-00")}, Face: w.ValueMono, Href: "tel:+74951204500", After: []w.ValuePart{w.Badge{Label: "linked", Tone: w.BadgeLinked}}},
			{Term: "Email · work", Value: []w.ValuePart{w.Text("a.kovaleva@example.org")}, Href: "mailto:a.kovaleva@example.org"},
			{Term: "Email · second", Value: []w.ValuePart{w.Text("anna.kovaleva@slovo.example")}, Href: "mailto:anna.kovaleva@slovo.example", After: []w.ValuePart{w.Badge{Label: "linked", Tone: w.BadgeLinked}}},
			{Term: "Address · work", Value: []w.ValuePart{w.Text("Тверская 12, стр. 3, Москва, 123001, Россия")}},
			{Term: "Birthday", Value: []w.ValuePart{w.Text("1987-03-14 "), w.Dim{Parts: []w.Inline{w.Text("· in 7 months")}}}, Face: w.ValueMono},
			{Term: "Tags", Value: []w.ValuePart{w.Tag{Label: "работа"}, w.Text(" "), w.Tag{Label: "издательство"}}},
			{Term: "Note", Value: []w.ValuePart{w.Text("Пишет по вторникам, отвечает в тот же день.")}}}, Variant: w.FieldsLetter}}}, "s-contacts-6", "tc-doc"),
	// tc-prose
	document("mail", w.Prose{Parts: []w.Inline{w.Text("В четверг в 11:00 жду вас в издательстве, приглашение во вложении. Схема проезда — на сайте: "), w.Link{Text: "Как нас найти", Href: "https://slovo.example/contacts", Address: "slovo.example/contacts"}, w.Text(". Карточку Петра прикладываю — он возьмёт печать тиража.\n\n—\nАнна Ковалёва\nИздательство «Слово»")}, Variant: w.ProseRead}, "s-mailbox-6", "tc-prose"),
	document("mail", w.Prose{Parts: []w.Inline{w.Text("Вы получили это письмо, потому что подписались на рассылку. "), w.Link{Text: "Отписаться", Href: "https://click.mailer.example/u/8f3a", Address: "click.mailer.example/u/8f3a…"}}, Variant: w.ProseMuted}, "s-mailbox-11", "tc-prose"),
	document("mail", w.Prose{Parts: []w.Inline{w.Link{Text: "Смотреть все новинки", Href: "https://click.mailer.example/c/8f3a/all", Address: "click.mailer.example/c/8f3a…/all"}}, Variant: w.ProseRead}, "s-mailbox-11", "tc-prose"),
	document("inline", w.Prose{Parts: []w.Inline{w.Text("Итоги созвона в "), w.Em("четверг"), w.Text(": релиз держат две вещи, обе — до пятницы. Миграцию гоняем только с "), w.Mono{Text: "--dry-run", Variant: w.MonoChip}, w.Text(", подробности — в "), w.Link{Text: "заметке о схеме", Href: "#"}, w.Text(".")}, Variant: w.ProseRead}, "s-notes-25", "tc-prose"),
	document("muted", w.Prose{Parts: []w.Inline{w.Text("This login has no confirmed email — an address that was entered but never confirmed does not count. There is no letter we can send, and there is no password reset that would keep your data.\n\nIf you deposited the encryption key, ask the administrator in person. Otherwise this account cannot be recovered from the sign-in screen.")}, Variant: w.ProseMuted}, "s-auth-7", "tc-prose"),
	document("plain", w.Prose{Parts: []w.Inline{w.Text("Календарь на осень: три события в «Личный», одно в «Работа». Связанные — Анна и смета.")}}, "components-29", "tc-prose"),
	document("size", w.Prose{Parts: []w.Inline{w.Text("Обсудить оставшиеся блокеры, дату заморозки и кто пишет письмо пользователям.")}, Variant: w.Prose13}, "s-agenda-1", "tc-prose"),
	document("lead", w.Prose{Parts: []w.Inline{w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.")}, Variant: w.ProseLead}, "s-notes-2", "tc-prose"),
	document("muted", w.Prose{Parts: []w.Inline{w.Text("Enter the login or the confirmed email of the account. There is no way to set a new password and keep the data stored here: the encryption key is derived from the password, and the server never has that key.")}, Variant: w.ProseMutedClose}, "s-auth-5", "tc-prose"),
	document("lead", w.Prose{Parts: []w.Inline{w.Text("Перенос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.")}, Variant: w.ProseLeadAfter}, "s-notes-2", "tc-prose"),
	document("size", w.Prose{Parts: []w.Inline{w.Text("Анна, Артём — вот карточка подрядчика и смета, которую он прислал. Договор в папке, ссылка ниже.\n\n-- \nМихаил Енученко")}, Variant: w.Prose13Card}, "s-mail-7", "tc-prose"),
	document("rich", w.Prose{Parts: []w.Inline{w.Text("Account "), w.Strong("mix"), w.Text(" has a confirmed email. A silent password reset does not exist: a new password would be a new key, and everything stored under the old one would be lost anyway.")}, Variant: w.ProseMuted}, "s-auth-6", "tc-prose"),
	document("read", w.Prose{Parts: []w.Inline{w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.")}, Variant: w.ProseRead}, "s-notes-1", "tc-prose"),
	document("top", w.Prose{Parts: []w.Inline{w.Text("This is a connection point for clients, not a page to read. Enter the address in anything that speaks CalDAV, CardDAV or WebDAV — DAVx5, Thunderbird, Calendar and Contacts on Apple, a file manager mounting a network drive. The user name is your Carrel one; the password is the device password issued in Carrel.")}, Variant: w.ProseTop}, "s-davloom-4", "tc-prose"),
	document("rich", w.Prose{Parts: []w.Inline{w.Text("The letter went to "), w.Mono{Text: "v@example.org"}, w.Text(". The account cannot be used until you open the link in it.\n\nSending again with the same login and address, while the account is unconfirmed, simply replaces the letter and the password.")}, Variant: w.ProseMuted}, "s-auth-3", "tc-prose"),
	document("rich", w.Prose{Parts: []w.Inline{w.Text("Договорились заморозить ветку в среду. Письмо пользователям пишет "), w.Link{Text: "@Анна Ковалёва", Href: "#"}, w.Text(", черновик к вечеру вторника; сверку данных делает "), w.Mention{Name: "@Пётр Ковалёв"}, w.Text(".")}}, "mentions-4", "tc-prose"),
	document("read", w.Prose{Parts: []w.Inline{w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника.")}, Variant: w.ProseReadTop}, "phone-7", "tc-prose"),

	// tc-doc
	document("original", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Сентябрьская рассылка: сорок новинок осени"},
		w.Fields{Items: []w.FieldsItem{
			{Term: "From", Value: []w.ValuePart{w.Text("Книжная ярмарка "), w.Dim{Parts: []w.Inline{w.Text("news@bookfair.example")}}}},
			{Term: "Date", Value: []w.ValuePart{w.Text("2026-09-23 19:30")}, Face: w.ValueMono}}, Variant: w.FieldsLetter},
		w.Line{Items: []w.LinePart{w.Seg{Options: []w.SegOption{{Label: "Text", Href: "/app/mail/home/inbox/48190"}, {Label: "Original", Href: "/app/mail/home/inbox/48190/original", On: true}}}, w.Mono{Text: "text/html · 84 KB", Variant: w.MonoDusty11}}, Gap: w.LineGapNormal, Block: true},
		w.Msg{Icon: "eye", Parts: []w.MsgPart{w.Strong("14 pictures from 3 addresses are not loaded."), w.Text(" Loading them tells the senders you opened the letter, when, and your IP address. For this letter only. "), w.Button{Label: "Show pictures", Small: true}}, Space: w.MsgFlushAboveWide},
		w.Original{Title: "Original of the letter", Doc: "<body style='margin:0;background:#efe9dc;font-family:Georgia,serif;color:#222'><div style='max-width:560px;margin:0 auto;background:#fff;padding-bottom:18px'><div style='height:92px;margin:0 0 18px;border-bottom:1px dashed #bbb;display:flex;align-items:center;justify-content:center;font:12px Arial,sans-serif;color:#999'>Книжная ярмарка</div><h1 style='font-size:26px;font-weight:normal;margin:0 24px 8px'>Сорок новинок осени</h1><p style='margin:0 24px 18px;font:15px/1.5 Arial,sans-serif;color:#444'>Мы собрали книги, которые выходят в сентябре и октябре: прозу, нон-фикшн и детское. Предзаказ открыт до 5 октября.</p><table style='border-collapse:collapse;margin:0 16px;width:calc(100% - 32px)'><tr><td style='width:50%;padding:8px;vertical-align:top'><div style='height:150px;border:1px dashed #bbb;display:flex;align-items:center;justify-content:center;font:11px Arial,sans-serif;color:#999'>обложка</div><p style='font:bold 14px Arial,sans-serif;margin:8px 0 2px'>Переплётчик</p><p style='font:12px Arial,sans-serif;color:#777;margin:0'>роман, 2026</p></td><td style='width:50%;padding:8px;vertical-align:top'><div style='height:150px;border:1px dashed #bbb;display:flex;align-items:center;justify-content:center;font:11px Arial,sans-serif;color:#999'>обложка</div><p style='font:bold 14px Arial,sans-serif;margin:8px 0 2px'>Как устроена типография</p><p style='font:12px Arial,sans-serif;color:#777;margin:0'>нон-фикшн</p></td></tr></table><a style='display:inline-block;background:#b0392b;color:#fff;padding:10px 18px;margin:16px 24px;font:bold 14px Arial,sans-serif;text-decoration:none'>Смотреть все новинки</a><p style='font:11px Arial,sans-serif;color:#999;margin:0 24px'>Вы получили это письмо, потому что подписались на рассылку. Отписаться</p></div></body>"}}}, "s-mailbox-12", "tc-doc"),
	document("read", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Синк-ап по релизу"},
		w.Fields{Items: []w.FieldsItem{
			{Term: "When", Value: []w.ValuePart{w.Mono{Text: "10:00 – 11:00"}, w.Text(", Monday, 10 August "), w.Badge{Label: "created 12:00 Asia/Yekaterinburg", Title: "Created in another time zone"}}},
			{Term: "Repeats", Value: []w.ValuePart{w.Text("Weekly on Mon "), w.Badge{Label: "until 28 December"}}},
			{Term: "Reminders", Value: []w.ValuePart{w.Text("10 minutes before · 2 days before")}},
			{Term: "Where", Value: []w.ValuePart{w.Text("Переговорная 2 "), w.Badge{Label: "linked", Tone: w.BadgeLinked}}},
			{Term: "Status", Value: []w.ValuePart{w.Text("Confirmed")}},
			{Term: "Tags", Value: []w.ValuePart{w.Tag{Label: "релиз"}, w.Text(" "), w.Tag{Label: "работа"}}}}, Variant: w.FieldsLetter},
		w.DocHeading{Text: "Description"},
		w.Prose{Parts: []w.Inline{w.Text("Обсудить оставшиеся блокеры, дату заморозки и кто пишет письмо пользователям.")}}}}, "s-agenda-2", "tc-doc"),
	document("mail", w.Doc{Items: []w.DocPart{
		w.Msg{Parts: []w.MsgPart{w.Text("Carrel does not know the charset "), w.Mono{Text: "x-mac-ukrainian"}, w.Text(": some characters may be wrong.")}, Space: w.MsgFlushBelowWide},
		w.Prose{Parts: []w.Inline{w.Text("Добрий день! Надсилаю звіт за ї»ень — таблиця у вкладенні, підсумки в кінці листа…\n\n…")}, Variant: w.ProseRead},
		w.Msg{Parts: []w.MsgPart{w.Text("The text is cut at 1 MB: the rest of the letter is still on the server."), w.Break{}, w.Button{Label: "Show original", Icon: "eye", Small: true}, w.Text(" "), w.Button{Label: "Download .eml", Icon: "download", Small: true}}, Space: w.MsgFlushAboveWide}}}, "s-mailbox-8", "tc-doc"),
	document("mail", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Вёрстка сборника: правки и встреча в четверг"},
		w.Fields{Items: []w.FieldsItem{
			{Term: "From", Value: []w.ValuePart{w.Text("Анна Ковалёва "), w.Dim{Parts: []w.Inline{w.Text("a.kovaleva@example.org")}}}},
			{Term: "To", Value: []w.ValuePart{w.Text("Михаил Енученко "), w.Dim{Parts: []w.Inline{w.Text("mix@home.example")}}}},
			{Term: "Cc", Value: []w.ValuePart{w.Text("Пётр Смирнов "), w.Dim{Parts: []w.Inline{w.Text("p.smirnov@example.org")}}}},
			{Term: "Date", Value: []w.ValuePart{w.Text("2026-09-24 10:12")}, Face: w.ValueMono}}, Variant: w.FieldsLetter},
		w.DocRuled{Items: []w.DocPart{
			w.Prose{Parts: []w.Inline{w.Text("Михаил, добрый день!\n\nПрислала правки к третьей вёрстке — они в PDF, отмечены жёлтым. Главное:")}, Variant: w.ProseRead},
			w.DocBullets{Items: [][]w.DocItemPart{[]w.DocItemPart{w.Text("на с. 14 и 37 съехали подписи к иллюстрациям;")}, []w.DocItemPart{w.Text("в оглавлении не тот номер у главы «Переплёт»;")}, []w.DocItemPart{w.Text("обложку оставляем, как на прошлой неделе.")}}},
			w.Prose{Parts: []w.Inline{w.Text("В четверг в 11:00 жду вас в издательстве, приглашение во вложении. Схема проезда — на сайте: "), w.Link{Text: "Как нас найти", Href: "https://slovo.example/contacts", Address: "slovo.example/contacts"}, w.Text(". Карточку Петра прикладываю — он возьмёт печать тиража.\n\n—\nАнна Ковалёва\nИздательство «Слово»")}, Variant: w.ProseRead},
			w.DocQuote{Parts: []w.Inline{w.Text("2026-09-22 18:40, Михаил Енученко: Анна, третья вёрстка у вас. Посмотрите, пожалуйста, подписи — у меня на двух разворотах они уехали.")}}}}}}, "s-mailbox-6", "tc-doc"),
	document("mail", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Сентябрьская рассылка: сорок новинок осени"},
		w.Fields{Items: []w.FieldsItem{
			{Term: "From", Value: []w.ValuePart{w.Text("Книжная ярмарка "), w.Dim{Parts: []w.Inline{w.Text("news@bookfair.example")}}}},
			{Term: "Date", Value: []w.ValuePart{w.Text("2026-09-23 19:30")}, Face: w.ValueMono}}, Variant: w.FieldsLetter},
		w.Msg{Icon: "doc", Parts: []w.MsgPart{w.Text("The letter came only as HTML: shown as text, without styles and pictures. "), w.Button{Label: "Show original", Icon: "eye", Small: true}}, Space: w.MsgFlushAboveWide},
		w.DocRuled{Items: []w.DocPart{
			w.Prose{Parts: []w.Inline{w.Text("Сорок новинок осени\n\nМы собрали книги, которые выходят в сентябре и октябре: прозу, нон-фикшн и детское. Предзаказ открыт до 5 октября.")}, Variant: w.ProseRead},
			w.DocBullets{Items: [][]w.DocItemPart{[]w.DocItemPart{w.Link{Text: "«Переплётчик»", Href: "https://bookfair.example/b/1182", Address: "bookfair.example/b/1182"}, w.Text(" — роман, 2026")}, []w.DocItemPart{w.Link{Text: "«Как устроена типография»", Href: "https://bookfair.example/b/1190", Address: "bookfair.example/b/1190"}, w.Text(" — нон-фикшн")}}},
			w.Prose{Parts: []w.Inline{w.Link{Text: "Смотреть все новинки", Href: "https://click.mailer.example/c/8f3a/all", Address: "click.mailer.example/c/8f3a…/all"}}, Variant: w.ProseRead},
			w.Prose{Parts: []w.Inline{w.Text("Вы получили это письмо, потому что подписались на рассылку. "), w.Link{Text: "Отписаться", Href: "https://click.mailer.example/u/8f3a", Address: "click.mailer.example/u/8f3a…"}}, Variant: w.ProseMuted}}}}}, "s-mailbox-11", "tc-doc"),
	document("aside", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Заметка со встречи 10.08"},
		w.DocSub{Parts: []w.DocSubPart{w.Mono{Text: "10 August 2026, 11:05"}}},
		w.Prose{Parts: []w.Inline{w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.")}, Variant: w.ProseLead},
		w.DocTasks{Title: "Что делаем", Items: []w.DocTask{{Tick: w.Tick{Variant: w.TickNudge, Sign: true}, Text: "проверить changelog"}, {Tick: w.Tick{Done: true, Variant: w.TickNudge, Sign: true}, Text: "попросить у Артёма скриншоты"}}},
		w.Prose{Parts: []w.Inline{w.Text("Перенос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.")}, Variant: w.ProseLeadAfter},
		w.DocNote{Parts: []w.Inline{w.Text("2 attached files are not published.")}}}}, "s-publish-23", "tc-doc"),
	document("read", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Заметка со встречи 10.08"},
		w.Prose{Parts: []w.Inline{w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.")}, Variant: w.ProseLead},
		w.DocTasks{Title: "Что делаем", Items: []w.DocTask{{Tick: w.Tick{Variant: w.TickNudge, Sign: true}, Text: "проверить changelog"}, {Tick: w.Tick{Done: true, Variant: w.TickNudge, Sign: true}, Text: "попросить у Артёма скриншоты"}}},
		w.Prose{Parts: []w.Inline{w.Text("Перенос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.")}, Variant: w.ProseLeadAfter}}}, "s-notes-32", "tc-doc"),
	document("edit", w.Doc{Items: []w.DocPart{
		w.Area{Text: "", Variant: w.AreaTitle, Focus: true, Name: "summary", Label: "Text"},
		w.DocFields{Items: []w.Field{w.Field{Label: "Date", Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "dtstart.date", Value: "2026-08-10", Label: "Date", Mono: true}}, Width: w.FieldFix150}, w.Field{Label: "Time", Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "dtstart.time", Value: "11:05", Label: "Time", Mono: true}}, Width: w.FieldFix130}, w.Field{Label: "Tags", Parts: []w.FieldPart{w.Input{Name: "categories", Placeholder: "—", Label: "Tags"}}, Width: w.FieldFlex3_320}, w.Field{Label: "Link", Parts: []w.FieldPart{w.Input{Name: "url", Placeholder: "optional", Label: "Link"}}, Width: w.FieldFlex2_280}, w.Field{Label: "Related to", Parts: []w.FieldPart{w.TagInput{Parts: []w.TagInputPart{}, Add: &w.TagAdd{Name: "related.add", Placeholder: "Title or UID", Label: "Add a link"}}}, Width: w.FieldW100}}},
		w.Area{Text: "", Variant: w.AreaBody, Name: "description", Label: "Text"}}, ID: "note-new", Action: "/app/notes/nextcloud/zapisi/new", Multipart: true}, "s-notes-30", "tc-doc"),
	document("source", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Заметка со встречи 10.08"},
		w.DocCode{Text: "Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.\n\n## Что делаем\n\n- [ ] проверить changelog\n- [x] попросить у Артёма скриншоты\n\nПеренос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.", Wrap: true}}, Text: true}, "s-notes-27", "tc-doc"),
	document("parts", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Разбор релиза 0.3"},
		w.Prose{Parts: []w.Inline{w.Text("Итоги созвона в "), w.Em("четверг"), w.Text(": релиз держат две вещи, обе — до пятницы. Миграцию гоняем только с "), w.Mono{Text: "--dry-run", Variant: w.MonoChip}, w.Text(", подробности — в "), w.Link{Text: "заметке о схеме", Href: "#"}, w.Text(".")}, Variant: w.ProseRead},
		w.DocHeading{Text: "Что держит"},
		w.DocBullets{Items: [][]w.DocItemPart{[]w.DocItemPart{w.Text("миграция схемы — "), w.Link{Text: "задача у Виктора", Href: "#"}}, []w.DocItemPart{w.Text("тесты"), w.DocBullets{Items: [][]w.DocItemPart{[]w.DocItemPart{w.Mono{Text: "go test -race ./...", Variant: w.MonoChip}, w.Text(" — зелёный")}, []w.DocItemPart{w.Text("нагрузочный — после 20.08")}}}}}},
		w.DocQuote{Parts: []w.Inline{w.Text("Не выпускаем, пока не прогоним миграцию на копии базы.")}},
		w.DocHeading{Text: "Как проверить"},
		w.DocCode{Text: "make db-copy\n./carrel migrate --dry-run --from 0.2 --to 0.3 --database ./copy/carrel.db"}}, Text: true}, "s-notes-25", "tc-doc"),
	document("table", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Сборы в Казань"},
		w.Prose{Parts: []w.Inline{w.Text("Что купить до четверга и кто за что отвечает.")}, Variant: w.ProseLead},
		w.DocTable{Head: [][]w.Inline{[]w.Inline{w.Text("Что")}, []w.Inline{w.Text("Кто")}, []w.Inline{w.Text("Когда")}, []w.Inline{w.Text("Сколько")}, []w.Inline{w.Text("Где")}, []w.Inline{w.Text("Статус")}, []w.Inline{w.Text("Заметка")}}, Rows: [][][]w.Inline{{[]w.Inline{w.Text("Чемодан на колёсах, большой")}, []w.Inline{w.Text("Анна")}, []w.Inline{w.Text("12.08")}, []w.Inline{w.Text("4 500")}, []w.Inline{w.Link{Text: "ozon.ru/t/chemodan", Href: "#"}}, []w.Inline{w.Text("заказан")}, []w.Inline{w.Text("синий, не чёрный")}}, {[]w.Inline{w.Text("Билеты до Казани, туда и обратно")}, []w.Inline{w.Strong("Виктор")}, []w.Inline{w.Text("до 10.08")}, []w.Inline{w.Text("11 200")}, []w.Inline{}, []w.Inline{w.Text("ждём")}, []w.Inline{w.Text("поезд, не самолёт")}}, {[]w.Inline{w.Text("Страховка")}, []w.Inline{w.Text("Анна")}, []w.Inline{}, []w.Inline{w.Text("1 350")}, []w.Inline{w.Mono{Text: "alfastrah"}}, []w.Inline{w.Text("куплена")}, []w.Inline{}}}, Align: []w.DocAlign{w.DocAlignStart, w.DocAlignStart, w.DocAlignCenter, w.DocAlignEnd, w.DocAlignStart, w.DocAlignStart, w.DocAlignStart}, Switch: w.Seg{Options: []w.SegOption{{Label: "Wrap"}, {Label: "One line", On: true}}, Variant: w.SegCompactSmall}},
		w.Prose{Parts: []w.Inline{w.Text("Остальное — на месте.")}, Variant: w.ProseLeadAfter}}}, "s-notes-22", "tc-doc"),
	document("table", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Сборы в Казань"},
		w.Prose{Parts: []w.Inline{w.Text("Что купить до четверга и кто за что отвечает.")}, Variant: w.ProseLead},
		w.DocTable{Head: [][]w.Inline{[]w.Inline{w.Text("Что")}, []w.Inline{w.Text("Кто")}, []w.Inline{w.Text("Когда")}, []w.Inline{w.Text("Сколько")}, []w.Inline{w.Text("Где")}, []w.Inline{w.Text("Статус")}, []w.Inline{w.Text("Заметка")}}, Rows: [][][]w.Inline{{[]w.Inline{w.Text("Чемодан на колёсах, большой")}, []w.Inline{w.Text("Анна")}, []w.Inline{w.Text("12.08")}, []w.Inline{w.Text("4 500")}, []w.Inline{w.Link{Text: "ozon.ru/t/chemodan", Href: "#"}}, []w.Inline{w.Text("заказан")}, []w.Inline{w.Text("синий, не чёрный")}}, {[]w.Inline{w.Text("Билеты до Казани, туда и обратно")}, []w.Inline{w.Strong("Виктор")}, []w.Inline{w.Text("до 10.08")}, []w.Inline{w.Text("11 200")}, []w.Inline{}, []w.Inline{w.Text("ждём")}, []w.Inline{w.Text("поезд, не самолёт")}}, {[]w.Inline{w.Text("Страховка")}, []w.Inline{w.Text("Анна")}, []w.Inline{}, []w.Inline{w.Text("1 350")}, []w.Inline{w.Mono{Text: "alfastrah"}}, []w.Inline{w.Text("куплена")}, []w.Inline{}}}, Align: []w.DocAlign{w.DocAlignStart, w.DocAlignStart, w.DocAlignCenter, w.DocAlignEnd, w.DocAlignStart, w.DocAlignStart, w.DocAlignStart}, Switch: w.Seg{Options: []w.SegOption{{Label: "Wrap", On: true}, {Label: "One line"}}, Variant: w.SegCompactSmall}},
		w.Prose{Parts: []w.Inline{w.Text("Остальное — на месте.")}, Variant: w.ProseLeadAfter}}}, "s-notes-21", "tc-doc"),
	document("foreign", w.Doc{Items: []w.DocPart{
		w.Area{Text: "Заметка со встречи 10.08", Variant: w.AreaTitle, Focus: true, Name: "summary", Label: "Text"},
		w.DocFields{Items: []w.Field{w.Field{Label: "Date", Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "dtstart.date", Value: "2026-08-10", Label: "Date", Mono: true}}, Width: w.FieldFix150}, w.Field{Label: "Time", Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "dtstart.time", Value: "11:05", Label: "Time", Mono: true}}, Width: w.FieldFix130}, w.Field{Label: "Tags", Parts: []w.FieldPart{w.Input{Name: "categories", Value: "встречи, релиз", Label: "Tags"}}, Width: w.FieldFlex3_320}, w.Field{Label: "Link", Parts: []w.FieldPart{w.Input{Name: "url", Placeholder: "optional", Label: "Link"}}, Width: w.FieldFlex2_280}, w.Field{Label: "Related to", Parts: []w.FieldPart{w.Drop{Open: true, Trigger: w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Синк-ап по релизу", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true}, w.Tag{Label: "Дописать раздел про кэш", Mark: &w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, Removable: true}}, Add: &w.TagAdd{Name: "related.add", Value: "ковал", Placeholder: "Title or UID", Label: "Add a link"}, Focus: true}, Menu: w.Menu{Items: []w.MenuPart{
			w.MenuItem{Mark: &w.Mark{Colour: "#4A6B52"}, Trail: w.Dim{Parts: []w.Inline{w.Text("event · 10 Aug")}, Size: w.Dim11, Place: w.Pushed}, Label: "Звонок с Ковалёвой", On: true},
			w.MenuItem{Mark: &w.Mark{Colour: "#3F6E8C"}, Trail: w.Dim{Parts: []w.Inline{w.Text("task · 14 Aug")}, Size: w.Dim11, Place: w.Pushed}, Label: "Ответить Анне по смете"},
			w.MenuItem{Mark: &w.Mark{Colour: "#4A6B52"}, Trail: w.Dim{Parts: []w.Inline{w.Text("contact")}, Size: w.Dim11, Place: w.Pushed}, Label: "Анна Ковалёва"},
			w.MenuSep{},
			w.MenuItem{Label: "By UID…", Tone: w.MenuToneDusty}}, Width: w.MenuWidthFull, Pop: w.MenuUnder}}}, Width: w.FieldW100}}},
		w.Area{Text: "Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.\n\n## Что делаем\n\n- [ ] проверить changelog\n- [x] попросить у Артёма скриншоты\n\nПеренос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.", Variant: w.AreaBody, Name: "description", Label: "Text"},
		w.DocNote{Parts: []w.Inline{w.Text("Properties Carrel does not know — "), w.Mono{Text: "X-JTX-COLOR"}, w.Text(" and two more — are kept unchanged and not shown here.")}}}, ID: "note-edit", Action: "/app/notes/nextcloud/zapisi/9e31-40b7-c012", Multipart: true}, "s-notes-4", "tc-doc"),
	document("read", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Заметка со встречи 10.08"},
		w.Prose{Parts: []w.Inline{w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.")}, Variant: w.ProseLead},
		w.DocTasks{Title: "Что делаем", Items: []w.DocTask{{Tick: w.Tick{Variant: w.TickNudge, Sign: true}, Text: "проверить changelog"}, {Tick: w.Tick{Done: true, Variant: w.TickNudge, Sign: true}, Text: "попросить у Артёма скриншоты"}}},
		w.Prose{Parts: []w.Inline{w.Text("Перенос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.")}, Variant: w.ProseLeadAfter}}}, "s-notes-2", "tc-doc"),
	document("edit", w.Doc{Items: []w.DocPart{
		w.Area{Text: "Заметка со встречи 10.08", Variant: w.AreaTitle, Name: "summary", Label: "Text"},
		w.DocFields{Items: []w.Field{w.Field{Label: "Date", Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "dtstart.date", Value: "2026-08-10", Label: "Date", Mono: true}}, Width: w.FieldFix150}, w.Field{Label: "Time", Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "dtstart.time", Value: "11:05", Label: "Time", Mono: true}}, Width: w.FieldFix130}, w.Field{Label: "Tags", Parts: []w.FieldPart{w.Input{Name: "categories", Value: "встречи, релиз", Label: "Tags"}}, Width: w.FieldFlex3_320}, w.Field{Label: "Link", Parts: []w.FieldPart{w.Input{Name: "url", Placeholder: "optional", Label: "Link"}}, Width: w.FieldFlex2_280}, w.Field{Label: "Related to", Parts: []w.FieldPart{w.TagInput{Parts: []w.TagInputPart{w.Tag{Label: "Синк-ап по релизу", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true}, w.Tag{Label: "Дописать раздел про кэш", Mark: &w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, Removable: true}}, Add: &w.TagAdd{Name: "related.add", Placeholder: "Title or UID", Label: "Add a link"}}}, Width: w.FieldW100}}},
		w.Area{Text: "Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.\n\n## Что делаем\n\n- [ ] проверить changelog\n- [x] попросить у Артёма скриншоты\n\nПеренос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.", Variant: w.AreaBody, Focus: true, Name: "description", Label: "Text"},
		w.DocNote{Parts: []w.Inline{w.Text("Properties Carrel does not know — "), w.Mono{Text: "X-JTX-COLOR"}, w.Text(" and two more — are kept unchanged and not shown here.")}}}, ID: "note-edit", Action: "/app/notes/nextcloud/zapisi/9e31-40b7-c012", Multipart: true}, "s-notes-20", "tc-doc"),
	document("public", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Заметка со встречи 10.08"},
		w.DocSub{Parts: []w.DocSubPart{w.Mono{Text: "10 August 2026, 11:05"}}},
		w.Prose{Parts: []w.Inline{w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.")}, Variant: w.ProseLead},
		w.DocTasks{Title: "Что делаем", Items: []w.DocTask{{Tick: w.Tick{Variant: w.TickNudge, Sign: true}, Text: "проверить changelog"}, {Tick: w.Tick{Done: true, Variant: w.TickNudge, Sign: true}, Text: "попросить у Артёма скриншоты"}}},
		w.Prose{Parts: []w.Inline{w.Text("Перенос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.")}, Variant: w.ProseLeadAfter},
		w.DocFiles{Title: w.Rubric{Text: "Attachments", Variant: w.RubricBelow}, Items: []w.DocFile{{Name: "2026-08-10-sync-board.png", Size: w.Dim{Parts: []w.Inline{w.Text("· 412 KB")}}, Href: "/p/Bn4q7Zs1Wd2e"}, {Name: "запись-встречи.m4a", Size: w.Dim{Parts: []w.Inline{w.Text("· 24 MB")}}, Href: "/p/Kd9x3Pq6Tr1m"}}}}}, "s-publish-8", "tc-doc"),
	document("text", w.Doc{Items: []w.DocPart{
		w.DocHeading{Text: "Перед заморозкой"},
		w.DocBullets{Items: [][]w.DocItemPart{[]w.DocItemPart{w.Text("прогнать "), w.Mono{Text: "go test -race ./...", Variant: w.MonoChip}}, []w.DocItemPart{w.Text("проверить changelog")}, []w.DocItemPart{w.Text("письмо пользователям — черновик у Анны")}}},
		w.DocHeading{Text: "После"},
		w.DocBody{Text: "Тег ставит Виктор. Образ собирается вручную до появления CI."}}, Text: true}, "s-publish-10", "tc-doc"),
	document("phone", w.Doc{Items: []w.DocPart{
		w.DocTitle{Text: "Заметка со встречи 10.08"},
		w.DocSub{Parts: []w.DocSubPart{w.Mono{Text: "10 August, 11:05"}, w.Text(" · "), w.Tag{Label: "встречи"}}},
		w.Prose{Parts: []w.Inline{w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника.")}, Variant: w.ProseReadTop},
		w.DocTasks{Title: "Что делаем", Items: []w.DocTask{{Tick: w.Tick{Variant: w.TickNudge, Sign: true}, Text: "проверить changelog"}, {Tick: w.Tick{Done: true, Variant: w.TickNudge, Sign: true}, Text: "попросить скриншоты"}}, Phone: true},
		w.DocRelated{Title: w.Rubric{Text: "Related to", Variant: w.RubricBelow}, Name: "Синк-ап по релизу", What: w.Dim{Parts: []w.Inline{w.Text("· event")}}}}}, "phone-7", "tc-doc"),

	// tc-docbar
	document("autosave-on", w.Docbar{Items: []w.DocbarPart{w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "note-edit"}, w.Button{Label: "Cancel", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012"}, w.Field{Parts: []w.FieldPart{w.Drop{Trigger: w.Pick{Value: "nextcloud · Записи", Mark: &w.Mark{Colour: "#4A6B52"}}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Mark: &w.Mark{Colour: "#4A6B52"}, Label: "nextcloud · Записи", On: true, Name: "notebook", Value: "nextcloud/zapisi", Of: "note-edit"},
		w.MenuItem{Mark: &w.Mark{Colour: "#6B4E7A"}, Label: "nextcloud · Дневник", Name: "notebook", Value: "nextcloud/dnevnik", Of: "note-edit"},
		w.MenuItem{Mark: &w.Mark{Colour: "#3F6E8C"}, Trail: w.Badge{Label: "ro", Place: w.Pushed}, Label: "nextcloud · Общие с семьёй", Reason: "Read-only: this account cannot write here", Name: "notebook", Value: "nextcloud/semya", Of: "note-edit"}}, Width: w.MenuWidth290, Pop: w.MenuUnder}}}, Width: w.FieldMD}, w.BarSep{}, w.Button{Label: "B", Bold: true, Marks: w.MarkBold}, w.Button{Label: "I", Variant: w.ButtonItalic, Marks: w.MarkItalic}, w.Button{Label: "H2", Tertiary: true, Marks: w.MarkHeading}, w.Button{Label: "• list", Tertiary: true, Marks: w.MarkList}, w.Button{Folds: true, Label: "task", Icon: "task", Title: "Task", Tertiary: true, Marks: w.MarkTick}, w.Button{Icon: "link", Title: "Link", Tertiary: true, Marks: w.MarkLink}, w.Drop{Trigger: w.Button{Folds: true, Label: "Attach", Menu: true, Icon: "clip", Title: "Attach"}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Icon: "upload", File: &w.FileField{Form: "note-edit", Name: "file", Label: "From this computer", List: "note-attachments"}, Row: w.DocAttach{Name: "{name}", Size: w.Dim{Parts: []w.Inline{w.Text("· {size}")}}, Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true}}, Label: "From this computer"},
		w.MenuItem{Icon: "file", Label: "From Files"}}, Width: w.MenuWidth212, Pop: w.MenuUnder}}}, More: &w.Button{Icon: "dots", Title: "More"}, End: []w.DocbarEnd{w.Check{On: true, Parts: []w.CheckPart{w.Text("Auto-save")}, Tertiary: true, AutoSave: "notes"}, w.DraftNote{Text: "Saved ·", Time: w.Mono{Text: "11:44"}, Saved: "Saved", Secondary: true}, w.Kbd{Keys: "Ctrl+S", Secondary: true}, w.Seg{Options: []w.SegOption{{Label: "Full width", On: true}, {Label: "Reading width"}}, Secondary: true}, w.Button{Folds: true, Label: "Focus", Icon: "focus", Title: "Focus", Focuses: true}}, Edit: true}, "s-notes-36", "tc-docbar"),
	document("edit", w.Docbar{Items: []w.DocbarPart{w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "note-new"}, w.Button{Label: "Cancel", Href: "/app/notes/nextcloud/zapisi"}, w.Field{Parts: []w.FieldPart{w.Drop{Trigger: w.Pick{Value: "nextcloud · Записи", Mark: &w.Mark{Colour: "#4A6B52"}}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Mark: &w.Mark{Colour: "#4A6B52"}, Label: "nextcloud · Записи", On: true, Name: "notebook", Value: "nextcloud/zapisi", Of: "note-new"},
		w.MenuItem{Mark: &w.Mark{Colour: "#6B4E7A"}, Label: "nextcloud · Дневник", Name: "notebook", Value: "nextcloud/dnevnik", Of: "note-new"},
		w.MenuItem{Mark: &w.Mark{Colour: "#3F6E8C"}, Trail: w.Badge{Label: "ro", Place: w.Pushed}, Label: "nextcloud · Общие с семьёй", Reason: "Read-only: this account cannot write here", Name: "notebook", Value: "nextcloud/semya", Of: "note-new"}}, Width: w.MenuWidth290, Pop: w.MenuUnder}}}, Width: w.FieldMD}, w.BarSep{}, w.Button{Label: "B", Bold: true}, w.Button{Label: "I", Variant: w.ButtonItalic}, w.Button{Label: "H2", Tertiary: true}, w.Button{Label: "• list", Tertiary: true}, w.Button{Folds: true, Label: "task", Icon: "task", Title: "Task", Tertiary: true}, w.Button{Icon: "link", Title: "Link", Tertiary: true}, w.Drop{Trigger: w.Button{Folds: true, Label: "Attach", Menu: true, Icon: "clip", Title: "Attach"}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Icon: "upload", File: &w.FileField{Form: "note-new", Name: "file", Label: "From this computer", List: "note-new-attachments"}, Row: w.DocAttach{Name: "{name}", Size: w.Dim{Parts: []w.Inline{w.Text("· {size}")}}, Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true}}, Label: "From this computer"},
		w.MenuItem{Icon: "file", Label: "From Files"}}, Width: w.MenuWidth212, Pop: w.MenuUnder}}}, More: &w.Button{Icon: "dots", Title: "More"}, End: []w.DocbarEnd{w.Check{Parts: []w.CheckPart{w.Text("Auto-save")}, Tertiary: true}, w.Kbd{Keys: "Ctrl+S", Secondary: true}, w.Seg{Options: []w.SegOption{{Label: "Full width", On: true}, {Label: "Reading width"}}, Secondary: true}, w.Button{Folds: true, Label: "Focus", Icon: "focus", Title: "Focus"}}, Edit: true}, "s-notes-30", "tc-docbar"),
	document("plain", w.Docbar{Items: []w.DocbarPart{w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "note-edit"}, w.Button{Label: "Cancel", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012"}, w.Field{Parts: []w.FieldPart{w.Drop{Trigger: w.Pick{Value: "nextcloud · Записи", Mark: &w.Mark{Colour: "#4A6B52"}}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Mark: &w.Mark{Colour: "#4A6B52"}, Label: "nextcloud · Записи", On: true, Name: "notebook", Value: "nextcloud/zapisi", Of: "note-edit"},
		w.MenuItem{Mark: &w.Mark{Colour: "#6B4E7A"}, Label: "nextcloud · Дневник", Name: "notebook", Value: "nextcloud/dnevnik", Of: "note-edit"},
		w.MenuItem{Mark: &w.Mark{Colour: "#3F6E8C"}, Trail: w.Badge{Label: "ro", Place: w.Pushed}, Label: "nextcloud · Общие с семьёй", Reason: "Read-only: this account cannot write here", Name: "notebook", Value: "nextcloud/semya", Of: "note-edit"}}, Width: w.MenuWidth290, Pop: w.MenuUnder}}}, Width: w.FieldMD}, w.BarSep{}, w.Button{Label: "B", Bold: true}, w.Button{Label: "I", Variant: w.ButtonItalic}, w.Button{Label: "H2", Tertiary: true}, w.Button{Label: "• list", Tertiary: true}, w.Button{Folds: true, Label: "task", Icon: "task", Title: "Task", Tertiary: true}, w.Button{Icon: "link", Title: "Link", Tertiary: true}, w.Drop{Trigger: w.Button{Folds: true, Label: "Attach", Menu: true, Icon: "clip", Title: "Attach"}, Menu: w.Menu{Items: []w.MenuPart{
		w.MenuItem{Icon: "upload", File: &w.FileField{Form: "note-edit", Name: "file", Label: "From this computer", List: "note-attachments"}, Row: w.DocAttach{Name: "{name}", Size: w.Dim{Parts: []w.Inline{w.Text("· {size}")}}, Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true}}, Label: "From this computer"},
		w.MenuItem{Icon: "file", Label: "From Files"}}, Width: w.MenuWidth212, Pop: w.MenuUnder}}}, More: &w.Button{Icon: "dots", Title: "More"}, End: []w.DocbarEnd{w.Check{Parts: []w.CheckPart{w.Text("Auto-save")}, Tertiary: true}, w.DraftNote{Text: "Draft in this window ·", Time: w.Mono{Text: "11:42"}, Secondary: true}, w.Kbd{Keys: "Ctrl+S", Secondary: true}, w.Seg{Options: []w.SegOption{{Label: "Full width", On: true}, {Label: "Reading width"}}, Secondary: true}, w.Button{Folds: true, Label: "Focus", Icon: "focus", Title: "Focus"}}, Edit: true}, "s-notes-20", "tc-docbar"),
	document("rule", w.Docbar{Items: []w.DocbarPart{w.Button{Label: "Save", Kind: w.ButtonPrimary}, w.Button{Label: "Cancel"}, w.BarSep{}, w.Button{Label: "B", Bold: true}}, End: []w.DocbarEnd{w.Kbd{Keys: "Ctrl+S"}}, Rule: true}, "components-29", "tc-docbar"),

	// tc-docmeta

)

func init() {
	Widgets = append(Widgets, w.Prose{}, w.Doc{}, w.Docbar{})
	Parts = append(Parts, w.Link{}, w.DocTitle{}, w.DocSub{}, w.DocTask{}, w.DocTasks{}, w.DocFile{}, w.DocFiles{}, w.DocRelated{},
		w.DocFields{}, w.DocNote{}, w.DocHeading{}, w.DocBullets{}, w.DocBody{}, w.DocTable{}, w.DraftNote{}, w.DocLayout{}, w.Hero{},
		w.DocRuled{}, w.DocAttached{}, w.DocAttachment{}, w.Original{})
}
