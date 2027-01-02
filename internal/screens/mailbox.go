// Раздел макета: 7.24 Почта ящика — утверждена, отложена.

package screens

import w "github.com/mixeme/typecase/widget"

// Mailbox1 is frame «Почта · входящие» (s-mailbox-1).
func Mailbox1() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{
					Items: []w.NavItem{
						{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
						{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
						{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
						{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
						{Icon: "file", Label: "Files", Href: "#"},
						{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   6,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
									Gap:   w.LineGapNormal,
								},
							},
						},
						w.Tree{
							Rows: []w.TreeRow{
								{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
								{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
								{Icon: "send", Label: "Sent"},
								{Icon: "archive", Label: "Archive"},
								{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
								{Icon: "trash", Label: "Trash"},
								{Icon: "file", Label: "Рассылки"},
								{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
							},
							On:      1,
							Variant: w.TreePadded,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
									Gap:   w.LineGapNormal,
								},
							},
						},
					},
					Failed: "no reply · 8 s",
					Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
					Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New folder"},
						w.Button{Icon: "mail", Title: "Connect a mailbox"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Text: "Inbox"},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Text("home · "),
									w.Mono{Text: "mix@home.example"},
									w.Text(" · 1 284 letters · 12 unread · newest first"),
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Write", Icon: "pencil", Kind: w.ButtonPrimary},
								w.Drop{
									Trigger: w.Button{Icon: "dots", Variant: w.ButtonPadX3, Title: "More"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Icon: "plus", Label: "New folder"},
											w.MenuItem{Icon: "download", Label: "Download as .zip"},
											w.MenuItem{Icon: "pencil", Label: "Rename folder", Reason: "Inbox is a system folder."},
											w.MenuItem{Icon: "move", Label: "Move", Reason: "Inbox is a system folder."},
											w.MenuItem{Icon: "dup", Label: "Copy"},
											w.MenuItem{Icon: "grid", Label: "Add to album"},
											w.MenuSep{},
											w.MenuItem{Icon: "trash", Label: "Delete folder", Tone: w.MenuToneDanger, Reason: "Inbox is a system folder."},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
							},
						},
					},
					w.Bar{
						Items: []w.BarPart{
							w.Mono{Text: "Tick letters to act on them", Variant: w.MonoMuted},
							w.BarSep{},
							w.Button{Folds: true, Label: "Read", Icon: "mailopen", Title: "Mark as read", Secondary: true},
							w.Button{Folds: true, Label: "Unread", Icon: "mail", Title: "Mark as unread", Secondary: true},
							w.Button{Folds: true, Label: "Important", Icon: "flag", Title: "Mark as important", Secondary: true},
							w.Button{Folds: true, Label: "Move to", Menu: true, Icon: "move", Title: "Move to"},
							w.Button{Folds: true, Label: "Archive", Icon: "archive", Title: "Archive"},
							w.Button{Folds: true, Label: "Spam", Icon: "spam", Title: "Spam", Secondary: true},
							w.Button{Folds: true, Label: "Trash", Icon: "trash", Title: "Move to Trash"},
							w.Drop{
								Open:    true,
								Trigger: w.Button{Icon: "dots", Title: "More"},
								More:    true,
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuItem{Icon: "mailopen", Label: "Mark as read"},
										w.MenuItem{Icon: "mail", Label: "Mark as unread"},
										w.MenuItem{Icon: "flag", Label: "Mark as important"},
										w.MenuItem{Icon: "spam", Label: "Spam"},
									},
									Width: w.MenuWidth212,
									Pop:   w.MenuUnderEnd,
								},
							},
						},
						Count: &w.BarCount{Text: "0 selected"},
						Right: &w.BarRight{
							Items: []w.BarPart{
								w.Button{
									Folds:      true,
									Label:      "Select all",
									Icon:       "selectall",
									Small:      true,
									Title:      "Select all",
									ScriptOnly: true,
								},
								w.Button{
									Folds:    true,
									Label:    "Select all",
									Icon:     "selectall",
									Small:    true,
									Href:     "/app/mail/home/inbox?letter=1284&letter=1283&letter=1282&letter=1281&letter=1280&letter=1279&letter=1278&letter=1277",
									NoScript: true,
								},
							},
						},
						Variant:  w.BarSelection,
						NoScript: true,
					},
					w.List{
						Rows: []w.ListRow{
							w.MailRow{
								Ticked:    w.TickedOff,
								Important: true,
								Unread:    true,
								From:      "Анна Ковалёва",
								Topic:     "Вёрстка сборника: правки и встреча в четверг",
								Start:     "Михаил, добрый день! Прислала правки к третьей вёрстке, они в PDF и отмечены жёлтым…",
								Attached:  3,
								Bytes:     "2.6 MB",
								Date:      "2026-09-24 10:12",
							},
							w.MailRow{
								Ticked:   w.TickedOff,
								Unread:   true,
								From:     "Пётр Смирнов",
								Topic:    "Смета по второму этапу",
								Start:    "Во вложении смета, кровлю пересчитал по новым ценам, фасад без изменений…",
								Attached: 1,
								Bytes:    "1.1 MB",
								Date:     "2026-09-24 08:47",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								Unread: true,
								From:   "Книжная ярмарка",
								Topic:  "Сентябрьская рассылка: сорок новинок осени",
								Start:  "Не видите картинки? Откройте письмо в браузере…",
								Bytes:  "84 KB",
								Date:   "2026-09-23 19:30",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								From:   "Виктор Гончаров",
								Topic:  "Re: Миграция на копии базы",
								Start:  "Прогнал на копии, всё сошлось, кроме вложений старше 2019 года…",
								Bytes:  "12 KB",
								Date:   "2026-09-23 16:05",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								From:   "Nextcloud",
								Topic:  "Your storage is almost full",
								Start:  "You are using 91% of your storage quota on cloud.example.org…",
								Bytes:  "9 KB",
								Date:   "2026-09-23 03:00",
							},
							w.MailRow{
								Ticked:    w.TickedOff,
								Important: true,
								From:      "Артём Белов",
								Topic:     "Скриншоты к релизу",
								Start:     "Лови, шесть штук, как договаривались. Тёмная тема — отдельно…",
								Attached:  6,
								Bytes:     "5.8 MB",
								Date:      "2026-09-22 14:21",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								From:   "Вера Лебедева",
								Topic:  "Дача: ключи и счётчики",
								Start:  "Ключи оставила у соседки, показания сфотографировала…",
								Bytes:  "6 KB",
								Date:   "2026-09-21 11:40",
							},
							w.MailRow{
								Ticked:   w.TickedOff,
								From:     "Банк «Пример»",
								Topic:    "Выписка за август",
								Start:    "Выписка по счёту во вложении, пароль к файлу — последние четыре цифры…",
								Attached: 1,
								Bytes:    "240 KB",
								Date:     "2026-09-20 09:00",
							},
						},
					},
					w.Empty{
						Parts:   []w.EmptyPart{w.Span{Face: w.FaceAccent, Text: "Show 50 more", Href: "/app/mail/home/inbox?shown=100"}},
						Variant: w.EmptyDusty,
					},
				},
			},
		},
	}
}

// Mailbox33 is frame «Входящие · пришли письма, пока папка открыта» (s-mailbox-33).
func Mailbox33() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{
					Items: []w.NavItem{
						{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
						{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
						{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
						{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
						{Icon: "file", Label: "Files", Href: "#"},
						{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 14}, Href: "#"},
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   6,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
									Gap:   w.LineGapNormal,
								},
							},
						},
						w.Tree{
							Rows: []w.TreeRow{
								{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 14}},
								{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
								{Icon: "send", Label: "Sent"},
								{Icon: "archive", Label: "Archive"},
								{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
								{Icon: "trash", Label: "Trash"},
								{Icon: "file", Label: "Рассылки"},
								{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
							},
							On:      1,
							Variant: w.TreePadded,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
									Gap:   w.LineGapNormal,
								},
							},
						},
					},
					Failed: "no reply · 8 s",
					Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
					Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New folder"},
						w.Button{Icon: "mail", Title: "Connect a mailbox"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Text: "Inbox"},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Text("home · "),
									w.Mono{Text: "mix@home.example"},
									w.Text(" · 1 284 letters · 12 unread · newest first"),
								},
							},
						},
						Acts: &w.Acts{Items: []w.ActsPart{w.Button{Label: "Write", Icon: "pencil", Kind: w.ButtonPrimary}}},
					},
					w.Notices{
						Items: []w.NoticesPart{
							w.Msg{
								Icon:  "inbox",
								Parts: []w.MsgPart{w.Text("2 new letters")},
								End:   &w.Push{Items: []w.PushPart{w.Button{Label: "Show", Small: true, Href: "#"}}},
								Tone:  w.MsgAccent,
							},
						},
						Zone: "mail-new",
					},
					w.List{
						Rows: []w.ListRow{
							w.MailRow{
								Ticked:    w.TickedOff,
								Important: true,
								Unread:    true,
								From:      "Анна Ковалёва",
								Topic:     "Вёрстка сборника: правки и встреча в четверг",
								Start:     "Михаил, добрый день! Прислала правки к третьей вёрстке, они в PDF и отмечены жёлтым…",
								Attached:  3,
								Bytes:     "2.6 MB",
								Date:      "2026-09-24 10:12",
							},
							w.MailRow{
								Ticked:   w.TickedOff,
								Unread:   true,
								From:     "Пётр Смирнов",
								Topic:    "Смета по второму этапу",
								Start:    "Во вложении смета, кровлю пересчитал по новым ценам, фасад без изменений…",
								Attached: 1,
								Bytes:    "1.1 MB",
								Date:     "2026-09-24 08:47",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								Unread: true,
								From:   "Книжная ярмарка",
								Topic:  "Сентябрьская рассылка: сорок новинок осени",
								Start:  "Не видите картинки? Откройте письмо в браузере…",
								Bytes:  "84 KB",
								Date:   "2026-09-23 19:30",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								From:   "Виктор Гончаров",
								Topic:  "Re: Миграция на копии базы",
								Start:  "Прогнал на копии, всё сошлось, кроме вложений старше 2019 года…",
								Bytes:  "12 KB",
								Date:   "2026-09-23 16:05",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								From:   "Nextcloud",
								Topic:  "Your storage is almost full",
								Start:  "You are using 91% of your storage quota on cloud.example.org…",
								Bytes:  "9 KB",
								Date:   "2026-09-23 03:00",
							},
							w.MailRow{
								Ticked:    w.TickedOff,
								Important: true,
								From:      "Артём Белов",
								Topic:     "Скриншоты к релизу",
								Start:     "Лови, шесть штук, как договаривались. Тёмная тема — отдельно…",
								Attached:  6,
								Bytes:     "5.8 MB",
								Date:      "2026-09-22 14:21",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								From:   "Вера Лебедева",
								Topic:  "Дача: ключи и счётчики",
								Start:  "Ключи оставила у соседки, показания сфотографировала…",
								Bytes:  "6 KB",
								Date:   "2026-09-21 11:40",
							},
							w.MailRow{
								Ticked:   w.TickedOff,
								From:     "Банк «Пример»",
								Topic:    "Выписка за август",
								Start:    "Выписка по счёту во вложении, пароль к файлу — последние четыре цифры…",
								Attached: 1,
								Bytes:    "240 KB",
								Date:     "2026-09-20 09:00",
							},
						},
					},
					w.Empty{
						Parts:   []w.EmptyPart{w.Span{Face: w.FaceAccent, Text: "Show 50 more", Href: "/app/mail/home/inbox?shown=100"}},
						Variant: w.EmptyDusty,
					},
				},
			},
		},
	}
}

// Mailbox2 is frame «Почта · ящика ещё нет» (s-mailbox-2).
func Mailbox2() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{
					Items: []w.NavItem{
						{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
						{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
						{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
						{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
						{Icon: "file", Label: "Files", Href: "#"},
						{Icon: "mail", Label: "Mail", Href: "#"},
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   6,
					Fold: true,
				},
				w.RailSec{Items: []w.RailSecPart{
					w.Rubric{Text: "Mailboxes"}}, Note: "No mailbox connected yet"},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "Connect a mailbox first: a folder is made in one.", State: w.ButtonDisabled},
						w.Button{Icon: "mail", Title: "Connect a mailbox"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Text: "Mail"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("No mailbox connected yet")}}},
					},
					w.Empty{
						Parts: []w.EmptyPart{
							w.Text("Carrel keeps no copy of your mail. You need the address and a password — for Gmail, Yandex, Mail.ru and iCloud an app password from the account's security settings. "),
							w.Button{Label: "Connect a mailbox", Icon: "plus", Kind: w.ButtonPrimary},
						},
						Column: true,
					},
				},
			},
		},
	}
}

// Mailbox3 is frame «Входящие · выбраны три письма» (s-mailbox-3).
func Mailbox3() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{
					Items: []w.NavItem{
						{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
						{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
						{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
						{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
						{Icon: "file", Label: "Files", Href: "#"},
						{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   6,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
									Gap:   w.LineGapNormal,
								},
							},
						},
						w.Tree{
							Rows: []w.TreeRow{
								{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
								{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
								{Icon: "send", Label: "Sent"},
								{Icon: "archive", Label: "Archive"},
								{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
								{Icon: "trash", Label: "Trash"},
								{Icon: "file", Label: "Рассылки"},
								{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
							},
							On:      1,
							Variant: w.TreePadded,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
									Gap:   w.LineGapNormal,
								},
							},
						},
					},
					Failed: "no reply · 8 s",
					Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
					Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New folder"},
						w.Button{Icon: "mail", Title: "Connect a mailbox"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Text: "Inbox"},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Text("home · "),
									w.Mono{Text: "mix@home.example"},
									w.Text(" · 1 284 letters · 12 unread · newest first"),
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Write", Icon: "pencil", Kind: w.ButtonPrimary},
								w.Drop{
									Trigger: w.Button{Icon: "dots", Variant: w.ButtonPadX3, Title: "More"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Icon: "plus", Label: "New folder"},
											w.MenuItem{Icon: "download", Label: "Download as .zip"},
											w.MenuItem{Icon: "pencil", Label: "Rename folder", Reason: "Inbox is a system folder."},
											w.MenuItem{Icon: "move", Label: "Move", Reason: "Inbox is a system folder."},
											w.MenuItem{Icon: "dup", Label: "Copy"},
											w.MenuItem{Icon: "grid", Label: "Add to album"},
											w.MenuSep{},
											w.MenuItem{Icon: "trash", Label: "Delete folder", Tone: w.MenuToneDanger, Reason: "Inbox is a system folder."},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
							},
						},
					},
					w.Bar{
						Items: []w.BarPart{
							w.Mono{Text: "9.5 MB", Variant: w.MonoMuted},
							w.BarSep{},
							w.Button{Folds: true, Label: "Read", Icon: "mailopen", Title: "Mark as read", Secondary: true},
							w.Button{Folds: true, Label: "Unread", Icon: "mail", Title: "Mark as unread", Secondary: true},
							w.Button{Folds: true, Label: "Important", Icon: "flag", Title: "Mark as important", Secondary: true},
							w.Button{Folds: true, Label: "Move to", Menu: true, Icon: "move", Title: "Move to"},
							w.Button{Folds: true, Label: "Archive", Icon: "archive", Title: "Archive"},
							w.Button{Folds: true, Label: "Spam", Icon: "spam", Title: "Spam", Secondary: true},
							w.Button{Folds: true, Label: "Trash", Icon: "trash", Title: "Move to Trash"},
							w.Drop{
								Open:    true,
								Trigger: w.Button{Icon: "dots", Title: "More"},
								More:    true,
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuItem{Icon: "mailopen", Label: "Mark as read"},
										w.MenuItem{Icon: "mail", Label: "Mark as unread"},
										w.MenuItem{Icon: "flag", Label: "Mark as important"},
										w.MenuItem{Icon: "spam", Label: "Spam"},
									},
									Width: w.MenuWidth212,
									Pop:   w.MenuUnderEnd,
								},
							},
						},
						Count: &w.BarCount{Text: "3 selected"},
						Right: &w.BarRight{
							Items: []w.BarPart{
								w.Button{
									Folds:      true,
									Label:      "Select all",
									Icon:       "selectall",
									Small:      true,
									Title:      "Select all",
									ScriptOnly: true,
								},
								w.Button{
									Folds:    true,
									Label:    "Select all",
									Icon:     "selectall",
									Small:    true,
									Href:     "/app/mail/home/inbox?letter=1284&letter=1283&letter=1282&letter=1281&letter=1280&letter=1279&letter=1278&letter=1277",
									NoScript: true,
								},
								w.Button{
									Folds:      true,
									Label:      "Clear selection",
									Icon:       "close",
									Small:      true,
									Title:      "Clear selection",
									ScriptOnly: true,
								},
								w.Button{
									Folds:    true,
									Label:    "Clear selection",
									Icon:     "close",
									Small:    true,
									Href:     "/app/mail/home/inbox",
									NoScript: true,
								},
							},
						},
						Variant: w.BarSelection,
					},
					w.List{
						Rows: []w.ListRow{
							w.MailRow{
								Important: true,
								Unread:    true,
								On:        true,
								From:      "Анна Ковалёва",
								Topic:     "Вёрстка сборника: правки и встреча в четверг",
								Start:     "Михаил, добрый день! Прислала правки к третьей вёрстке, они в PDF и отмечены жёлтым…",
								Attached:  3,
								Bytes:     "2.6 MB",
								Date:      "2026-09-24 10:12",
							},
							w.MailRow{
								Unread:   true,
								On:       true,
								From:     "Пётр Смирнов",
								Topic:    "Смета по второму этапу",
								Start:    "Во вложении смета, кровлю пересчитал по новым ценам, фасад без изменений…",
								Attached: 1,
								Bytes:    "1.1 MB",
								Date:     "2026-09-24 08:47",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								Unread: true,
								From:   "Книжная ярмарка",
								Topic:  "Сентябрьская рассылка: сорок новинок осени",
								Start:  "Не видите картинки? Откройте письмо в браузере…",
								Bytes:  "84 KB",
								Date:   "2026-09-23 19:30",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								From:   "Виктор Гончаров",
								Topic:  "Re: Миграция на копии базы",
								Start:  "Прогнал на копии, всё сошлось, кроме вложений старше 2019 года…",
								Bytes:  "12 KB",
								Date:   "2026-09-23 16:05",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								From:   "Nextcloud",
								Topic:  "Your storage is almost full",
								Start:  "You are using 91% of your storage quota on cloud.example.org…",
								Bytes:  "9 KB",
								Date:   "2026-09-23 03:00",
							},
							w.MailRow{
								Important: true,
								On:        true,
								From:      "Артём Белов",
								Topic:     "Скриншоты к релизу",
								Start:     "Лови, шесть штук, как договаривались. Тёмная тема — отдельно…",
								Attached:  6,
								Bytes:     "5.8 MB",
								Date:      "2026-09-22 14:21",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								From:   "Вера Лебедева",
								Topic:  "Дача: ключи и счётчики",
								Start:  "Ключи оставила у соседки, показания сфотографировала…",
								Bytes:  "6 KB",
								Date:   "2026-09-21 11:40",
							},
							w.MailRow{
								Ticked:   w.TickedOff,
								From:     "Банк «Пример»",
								Topic:    "Выписка за август",
								Start:    "Выписка по счёту во вложении, пароль к файлу — последние четыре цифры…",
								Attached: 1,
								Bytes:    "240 KB",
								Date:     "2026-09-20 09:00",
							},
						},
					},
					w.Empty{
						Parts:   []w.EmptyPart{w.Span{Face: w.FaceAccent, Text: "Show 50 more", Href: "/app/mail/home/inbox?shown=100"}},
						Variant: w.EmptyDusty,
					},
				},
			},
		},
	}
}

// Mailbox6 is frame «Письмо · чтение» (s-mailbox-6).
func Mailbox6() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{
					Items: []w.NavItem{
						{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
						{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
						{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
						{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
						{Icon: "file", Label: "Files", Href: "#"},
						{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   6,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
									Gap:   w.LineGapNormal,
								},
							},
						},
						w.Tree{
							Rows: []w.TreeRow{
								{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
								{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
								{Icon: "send", Label: "Sent"},
								{Icon: "archive", Label: "Archive"},
								{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
								{Icon: "trash", Label: "Trash"},
								{Icon: "file", Label: "Рассылки"},
								{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
							},
							On:      1,
							Variant: w.TreePadded,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
									Gap:   w.LineGapNormal,
								},
							},
						},
					},
					Failed: "no reply · 8 s",
					Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
					Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New folder"},
						w.Button{Icon: "mail", Title: "Connect a mailbox"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Back: &w.Button{Label: "Inbox", Icon: "back", Href: "/app/mail/home/inbox#l48213"},
						Meta: &w.HeadSub{
							Parts: []w.HeadSubPart{
								w.Mark{Colour: "#A05A2C", Size: w.MarkH11},
								w.Text("home · Inbox · "),
								w.Mono{Text: "2026-09-24 10:12"},
								w.Text(" · "),
								w.Drop{
									Trigger: w.Button{Label: "2 of 12", Menu: true, Small: true, Title: "Neighbours"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Label: "Вёрстка сборника: правки и встреча в четверг", On: true, Href: "#"},
											w.MenuItem{Label: "Смета по второму этапу", Href: "#"},
											w.MenuItem{Label: "Сентябрьская рассылка: сорок новинок осени", Href: "#"},
											w.MenuItem{Label: "Re: Миграция на копии базы", Href: "#"},
											w.MenuItem{Label: "Your storage is almost full", Href: "#"},
											w.MenuItem{Label: "Скриншоты к релизу", Href: "#"},
											w.MenuItem{Label: "Дача: ключи и счётчики", Href: "#"},
											w.MenuItem{Label: "Выписка за август", Href: "#"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnder,
									},
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Reply", Icon: "reply", Kind: w.ButtonPrimary},
								w.Button{Label: "Reply all", Icon: "replyall"},
								w.Button{Label: "Forward", Icon: "forward"},
								w.Button{Label: "Archive", Icon: "archive", Title: "Archive"},
								w.Drop{
									Trigger: w.Button{Icon: "dots", Title: "More"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{
												Icon:   "download",
												Detail: &w.Mono{Text: ".eml", Variant: w.Mono11},
												Label:  "Download",
												Href:   "/app/mail/home/inbox/48213/eml",
											},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
								w.Button{Icon: "up", Title: "Newer letter", Href: "/app/mail/home/inbox/48214"},
								w.Button{Icon: "down", Title: "Older letter", Href: "/app/mail/home/inbox/48190"},
							},
						},
						Pad: w.HeadRule,
					},
					w.DocLayout{
						Items: []w.DocLayoutPart{
							w.Doc{
								Items: []w.DocPart{
									w.DocTitle{Text: "Вёрстка сборника: правки и встреча в четверг"},
									w.Fields{
										Items: []w.FieldsItem{
											{
												Term:  "From",
												Value: []w.ValuePart{w.Text("Анна Ковалёва "), w.Dim{Parts: []w.Inline{w.Text("a.kovaleva@example.org")}}},
											},
											{
												Term:  "To",
												Value: []w.ValuePart{w.Text("Михаил Енученко "), w.Dim{Parts: []w.Inline{w.Text("mix@home.example")}}},
											},
											{
												Term:  "Cc",
												Value: []w.ValuePart{w.Text("Пётр Смирнов "), w.Dim{Parts: []w.Inline{w.Text("p.smirnov@example.org")}}},
											},
											{Term: "Date", Value: []w.ValuePart{w.Text("2026-09-24 10:12")}, Face: w.ValueMono},
										},
										Variant: w.FieldsLetter,
									},
									w.DocRuled{
										Items: []w.DocPart{
											w.Prose{
												Parts: []w.Inline{
													w.Text("Михаил, добрый день!\n\nПрислала правки к третьей вёрстке — они в PDF, отмечены жёлтым. Главное:"),
												},
												Variant: w.ProseRead,
											},
											w.DocBullets{
												Items: [][]w.DocItemPart{
													[]w.DocItemPart{w.Text("на с. 14 и 37 съехали подписи к иллюстрациям;")},
													[]w.DocItemPart{w.Text("в оглавлении не тот номер у главы «Переплёт»;")},
													[]w.DocItemPart{w.Text("обложку оставляем, как на прошлой неделе.")},
												},
											},
											w.Prose{
												Parts: []w.Inline{
													w.Text("В четверг в 11:00 жду вас в издательстве, приглашение во вложении. Схема проезда — на сайте: "),
													w.Link{Text: "Как нас найти", Href: "https://slovo.example/contacts", Address: "slovo.example/contacts"},
													w.Text(". Карточку Петра прикладываю — он возьмёт печать тиража.\n\n—\nАнна Ковалёва\nИздательство «Слово»"),
												},
												Variant: w.ProseRead,
											},
											w.DocQuote{
												Parts: []w.Inline{
													w.Text("2026-09-22 18:40, Михаил Енученко: Анна, третья вёрстка у вас. Посмотрите, пожалуйста, подписи — у меня на двух разворотах они уехали."),
												},
											},
										},
									},
								},
							},
							w.Docmeta{
								Sections: []w.DocmetaSec{
									{
										Title: w.Rubric{
											Text:  "Sender",
											Items: []w.RubricPart{w.Button{Label: "Open the Timeline", Icon: "all", Small: true}},
										},
										Items: []w.DocmetaPart{
											w.DocRefs{
												Items: []w.DocRef{
													{
														Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline},
														Name: "Анна Ковалёва",
														Href: "#",
														What: w.Dim{Parts: []w.Inline{w.Text("· nextcloud · Контакты")}},
													},
												},
											},
										},
									},
									{
										Title: w.Rubric{Text: "Shown as", Items: []w.RubricPart{w.Button{Label: "Show original", Icon: "eye", Small: true}}},
										Items: []w.DocmetaPart{w.SecHint{Text: "The letter's text part · it also has HTML"}},
									},
									{
										Title: w.Rubric{Text: "Attachments", Items: []w.RubricPart{w.Badge{Label: "3"}}},
										Items: []w.DocmetaPart{
											w.DocAttach{
												Name: "Встреча в издательстве · 2026-09-26 11:00",
												Size: w.Dim{Parts: []w.Inline{w.Text("· .ics · 2 KB")}},
												Acts: []w.Button{
													w.Button{Label: "Add to calendar", Icon: "cal", Small: true},
													w.Button{Label: "Save to files", Icon: "file", Small: true},
													w.Button{Icon: "download", Small: true, Title: "Download"},
												},
												Href: "#",
											},
											w.DocAttach{
												Name: "Пётр Смирнов",
												Size: w.Dim{Parts: []w.Inline{w.Text("· .vcf · 3 KB")}},
												Acts: []w.Button{
													w.Button{Label: "Add to address book", Icon: "con", Small: true},
													w.Button{Label: "Save to files", Icon: "file", Small: true},
													w.Button{Icon: "download", Small: true, Title: "Download"},
												},
												Href: "#",
											},
											w.DocAttach{
												Name: "правки-сборник-v3.pdf",
												Size: w.Dim{Parts: []w.Inline{w.Text("· 2.4 MB")}},
												Acts: []w.Button{
													w.Button{Label: "Save to files", Icon: "file", Small: true},
													w.Button{Icon: "download", Small: true, Title: "Download"},
												},
												Href: "#",
											},
										},
									},
									{
										Title: w.Rubric{Text: "Source"},
										Items: []w.DocmetaPart{w.Diag{Text: "UID     48213\nFolder  INBOX\nSize    2.6 MB\nRead    2 min ago"}},
									},
								},
								Danger: &w.Danger{Button: w.Button{Label: "Delete letter", Kind: w.ButtonDangerSolid}, Space: w.DangerAtEnd},
							},
						},
					},
				},
			},
		},
	}
}

// Mailbox9 is frame «Добавить в календарь из письма» (s-mailbox-9).
func Mailbox9() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.Overlay{
			Body: w.OverlayBody{
				Rail: []w.OverlayRailPart{
					w.Nav{
						Items: []w.NavItem{
							{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
							{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
							{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
							{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
							{Icon: "file", Label: "Files", Href: "#"},
							{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   6,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
										Gap:   w.LineGapNormal,
									},
								},
							},
							w.Tree{
								Rows: []w.TreeRow{
									{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
									{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
									{Icon: "send", Label: "Sent"},
									{Icon: "archive", Label: "Archive"},
									{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
									{Icon: "trash", Label: "Trash"},
									{Icon: "file", Label: "Рассылки"},
									{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
								},
								On:      1,
								Variant: w.TreePadded,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
										Gap:   w.LineGapNormal,
									},
								},
							},
						},
						Failed: "no reply · 8 s",
						Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
						Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
					},
					w.RailFoot{
						Items: []w.RailFootPart{
							w.Button{Icon: "plus", Title: "New folder"},
							w.Button{Icon: "mail", Title: "Connect a mailbox"},
							w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
						},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Back: &w.Button{Label: "Inbox", Icon: "back", Href: "/app/mail/home/inbox#l48213"},
							Meta: &w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Mark{Colour: "#A05A2C", Size: w.MarkH11},
									w.Text("home · Inbox · "),
									w.Mono{Text: "2026-09-24 10:12"},
									w.Text(" · "),
									w.Drop{
										Trigger: w.Button{Label: "2 of 12", Menu: true, Small: true, Title: "Neighbours"},
										Menu: w.Menu{
											Items: []w.MenuPart{
												w.MenuItem{Label: "Вёрстка сборника: правки и встреча в четверг", On: true, Href: "#"},
												w.MenuItem{Label: "Смета по второму этапу", Href: "#"},
												w.MenuItem{Label: "Сентябрьская рассылка: сорок новинок осени", Href: "#"},
												w.MenuItem{Label: "Re: Миграция на копии базы", Href: "#"},
												w.MenuItem{Label: "Your storage is almost full", Href: "#"},
												w.MenuItem{Label: "Скриншоты к релизу", Href: "#"},
												w.MenuItem{Label: "Дача: ключи и счётчики", Href: "#"},
												w.MenuItem{Label: "Выписка за август", Href: "#"},
											},
											Width: w.MenuWidth212,
											Pop:   w.MenuUnder,
										},
									},
								},
							},
							Acts: &w.Acts{
								Items: []w.ActsPart{
									w.Button{Label: "Reply", Icon: "reply", Kind: w.ButtonPrimary},
									w.Button{Label: "Reply all", Icon: "replyall"},
									w.Button{Label: "Forward", Icon: "forward"},
									w.Button{Label: "Archive", Icon: "archive", Title: "Archive"},
									w.Drop{
										Trigger: w.Button{Icon: "dots", Title: "More"},
										Menu: w.Menu{
											Items: []w.MenuPart{
												w.MenuItem{
													Icon:   "download",
													Detail: &w.Mono{Text: ".eml", Variant: w.Mono11},
													Label:  "Download",
													Href:   "/app/mail/home/inbox/48213/eml",
												},
											},
											Width: w.MenuWidth212,
											Pop:   w.MenuUnderEnd,
										},
									},
									w.Button{Icon: "up", Title: "Newer letter", Href: "/app/mail/home/inbox/48214"},
									w.Button{Icon: "down", Title: "Older letter", Href: "/app/mail/home/inbox/48190"},
								},
							},
							Pad: w.HeadRule,
						},
						w.DocLayout{
							Items: []w.DocLayoutPart{
								w.Doc{
									Items: []w.DocPart{
										w.DocTitle{Text: "Вёрстка сборника: правки и встреча в четверг"},
										w.Fields{
											Items: []w.FieldsItem{
												{
													Term:  "From",
													Value: []w.ValuePart{w.Text("Анна Ковалёва "), w.Dim{Parts: []w.Inline{w.Text("a.kovaleva@example.org")}}},
												},
												{
													Term:  "To",
													Value: []w.ValuePart{w.Text("Михаил Енученко "), w.Dim{Parts: []w.Inline{w.Text("mix@home.example")}}},
												},
												{
													Term:  "Cc",
													Value: []w.ValuePart{w.Text("Пётр Смирнов "), w.Dim{Parts: []w.Inline{w.Text("p.smirnov@example.org")}}},
												},
												{Term: "Date", Value: []w.ValuePart{w.Text("2026-09-24 10:12")}, Face: w.ValueMono},
											},
											Variant: w.FieldsLetter,
										},
										w.DocRuled{
											Items: []w.DocPart{
												w.Prose{
													Parts: []w.Inline{
														w.Text("Михаил, добрый день!\n\nПрислала правки к третьей вёрстке — они в PDF, отмечены жёлтым. Главное:"),
													},
													Variant: w.ProseRead,
												},
												w.DocBullets{
													Items: [][]w.DocItemPart{
														[]w.DocItemPart{w.Text("на с. 14 и 37 съехали подписи к иллюстрациям;")},
														[]w.DocItemPart{w.Text("в оглавлении не тот номер у главы «Переплёт»;")},
														[]w.DocItemPart{w.Text("обложку оставляем, как на прошлой неделе.")},
													},
												},
												w.Prose{
													Parts: []w.Inline{
														w.Text("В четверг в 11:00 жду вас в издательстве, приглашение во вложении. Схема проезда — на сайте: "),
														w.Link{Text: "Как нас найти", Href: "https://slovo.example/contacts", Address: "slovo.example/contacts"},
														w.Text(". Карточку Петра прикладываю — он возьмёт печать тиража.\n\n—\nАнна Ковалёва\nИздательство «Слово»"),
													},
													Variant: w.ProseRead,
												},
												w.DocQuote{
													Parts: []w.Inline{
														w.Text("2026-09-22 18:40, Михаил Енученко: Анна, третья вёрстка у вас. Посмотрите, пожалуйста, подписи — у меня на двух разворотах они уехали."),
													},
												},
											},
										},
									},
								},
								w.Docmeta{
									Sections: []w.DocmetaSec{
										{
											Title: w.Rubric{
												Text:  "Sender",
												Items: []w.RubricPart{w.Button{Label: "Open the Timeline", Icon: "all", Small: true}},
											},
											Items: []w.DocmetaPart{
												w.DocRefs{
													Items: []w.DocRef{
														{
															Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline},
															Name: "Анна Ковалёва",
															Href: "#",
															What: w.Dim{Parts: []w.Inline{w.Text("· nextcloud · Контакты")}},
														},
													},
												},
											},
										},
										{
											Title: w.Rubric{Text: "Shown as", Items: []w.RubricPart{w.Button{Label: "Show original", Icon: "eye", Small: true}}},
											Items: []w.DocmetaPart{w.SecHint{Text: "The letter's text part · it also has HTML"}},
										},
										{
											Title: w.Rubric{Text: "Attachments", Items: []w.RubricPart{w.Badge{Label: "3"}}},
											Items: []w.DocmetaPart{
												w.DocAttach{
													Name: "Встреча в издательстве · 2026-09-26 11:00",
													Size: w.Dim{Parts: []w.Inline{w.Text("· .ics · 2 KB")}},
													Acts: []w.Button{
														w.Button{Label: "Add to calendar", Icon: "cal", Small: true},
														w.Button{Label: "Save to files", Icon: "file", Small: true},
														w.Button{Icon: "download", Small: true, Title: "Download"},
													},
													Href: "#",
												},
												w.DocAttach{
													Name: "Пётр Смирнов",
													Size: w.Dim{Parts: []w.Inline{w.Text("· .vcf · 3 KB")}},
													Acts: []w.Button{
														w.Button{Label: "Add to address book", Icon: "con", Small: true},
														w.Button{Label: "Save to files", Icon: "file", Small: true},
														w.Button{Icon: "download", Small: true, Title: "Download"},
													},
													Href: "#",
												},
												w.DocAttach{
													Name: "правки-сборник-v3.pdf",
													Size: w.Dim{Parts: []w.Inline{w.Text("· 2.4 MB")}},
													Acts: []w.Button{
														w.Button{Label: "Save to files", Icon: "file", Small: true},
														w.Button{Icon: "download", Small: true, Title: "Download"},
													},
													Href: "#",
												},
											},
										},
										{
											Title: w.Rubric{Text: "Source"},
											Items: []w.DocmetaPart{w.Diag{Text: "UID     48213\nFolder  INBOX\nSize    2.6 MB\nRead    2 min ago"}},
										},
									},
									Danger: &w.Danger{Button: w.Button{Label: "Delete letter", Kind: w.ButtonDangerSolid}, Space: w.DangerAtEnd},
								},
							},
						},
					},
				},
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					Action: "/app/mail/home/inbox/48213/attachments/1/calendar",
					Icon:   "cal",
					Title:  "Add to calendar",
					Head: []w.SheetHeadPart{
						w.Dim{
							Parts:   []w.Inline{w.Text("from the letter · .ics · 1 event")},
							Size:    w.Dim11_5,
							Variant: w.DimWrap,
							Place:   w.Pushed,
						},
						w.Close{Label: "Close"},
					},
					Body: []w.SheetPart{
						w.Fields{
							Items: []w.FieldsItem{
								{Term: "Event", Value: []w.ValuePart{w.Text("Встреча в издательстве")}},
								{Term: "When", Value: []w.ValuePart{w.Text("2026-09-26 11:00 — 12:00")}, Face: w.ValueMono},
								{Term: "Where", Value: []w.ValuePart{w.Text("Тверская 12, стр. 3, Москва, 123001, Россия")}},
								{
									Term:  "Organiser",
									Value: []w.ValuePart{w.Text("Анна Ковалёва "), w.Dim{Parts: []w.Inline{w.Text("a.kovaleva@example.org")}}},
								},
							},
							Variant: w.FieldsLetter,
						},
						w.Rubric{Text: "Into"},
						w.Tree{
							Rows: []w.TreeRow{
								{Icon: "server", Label: "nextcloud"},
								{
									Mark:   &w.Mark{Colour: "#4A6B52"},
									Label:  "Личный",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "into", Value: "nextcloud/lichnyj", One: true},
								},
								{
									Mark:   &w.Mark{Colour: "#3F6E8C"},
									Label:  "Работа",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "into", Value: "nextcloud/rabota", One: true},
								},
								{Icon: "server", Label: "radicale · vps"},
								{
									Mark:   &w.Mark{Colour: "#6B4E7A"},
									Label:  "Проекты",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "into", Value: "radicale/proekty", One: true},
								},
							},
							On:      3,
							Variant: w.TreeNarrow,
						},
						w.Msg{
							Parts: []w.MsgPart{w.Text("Анна gets no answer from Carrel; if she is waiting for one, reply to her letter.")},
							Tone:  w.MsgAccent,
							Space: w.MsgFlush,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Add to Работа", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Enter"},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
					Width: w.SheetWidth520,
				},
			},
		},
	}
}

// Mailbox12 is frame «Оригинал письма · картинки не загружены» (s-mailbox-12).
func Mailbox12() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{
					Items: []w.NavItem{
						{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
						{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
						{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
						{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
						{Icon: "file", Label: "Files", Href: "#"},
						{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   6,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
									Gap:   w.LineGapNormal,
								},
							},
						},
						w.Tree{
							Rows: []w.TreeRow{
								{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
								{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
								{Icon: "send", Label: "Sent"},
								{Icon: "archive", Label: "Archive"},
								{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
								{Icon: "trash", Label: "Trash"},
								{Icon: "file", Label: "Рассылки"},
								{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
							},
							On:      1,
							Variant: w.TreePadded,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
									Gap:   w.LineGapNormal,
								},
							},
						},
					},
					Failed: "no reply · 8 s",
					Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
					Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New folder"},
						w.Button{Icon: "mail", Title: "Connect a mailbox"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Back: &w.Button{Label: "Inbox", Icon: "back", Href: "/app/mail/home/inbox#l48190"},
						Meta: &w.HeadSub{
							Parts: []w.HeadSubPart{
								w.Mark{Colour: "#A05A2C", Size: w.MarkH11},
								w.Text("home · Inbox · "),
								w.Mono{Text: "2026-09-23 19:30"},
								w.Text(" · "),
								w.Drop{
									Trigger: w.Button{Label: "2 of 12", Menu: true, Small: true, Title: "Neighbours"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Label: "Вёрстка сборника: правки и встреча в четверг", On: true, Href: "#"},
											w.MenuItem{Label: "Смета по второму этапу", Href: "#"},
											w.MenuItem{Label: "Сентябрьская рассылка: сорок новинок осени", Href: "#"},
											w.MenuItem{Label: "Re: Миграция на копии базы", Href: "#"},
											w.MenuItem{Label: "Your storage is almost full", Href: "#"},
											w.MenuItem{Label: "Скриншоты к релизу", Href: "#"},
											w.MenuItem{Label: "Дача: ключи и счётчики", Href: "#"},
											w.MenuItem{Label: "Выписка за август", Href: "#"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnder,
									},
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Reply", Icon: "reply", Kind: w.ButtonPrimary},
								w.Button{Label: "Forward", Icon: "forward"},
								w.Button{Label: "Archive", Icon: "archive", Title: "Archive"},
								w.Drop{
									Trigger: w.Button{Icon: "dots", Title: "More"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{
												Icon:   "download",
												Detail: &w.Mono{Text: ".eml", Variant: w.Mono11},
												Label:  "Download",
												Href:   "/app/mail/home/inbox/48213/eml",
											},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
							},
						},
						Pad: w.HeadRule,
					},
					w.Doc{
						Items: []w.DocPart{
							w.DocTitle{Text: "Сентябрьская рассылка: сорок новинок осени"},
							w.Fields{
								Items: []w.FieldsItem{
									{
										Term:  "From",
										Value: []w.ValuePart{w.Text("Книжная ярмарка "), w.Dim{Parts: []w.Inline{w.Text("news@bookfair.example")}}},
									},
									{Term: "Date", Value: []w.ValuePart{w.Text("2026-09-23 19:30")}, Face: w.ValueMono},
								},
								Variant: w.FieldsLetter,
							},
							w.Line{
								Items: []w.LinePart{
									w.Seg{
										Options: []w.SegOption{
											{Label: "Text", Href: "/app/mail/home/inbox/48190"},
											{Label: "Original", Href: "/app/mail/home/inbox/48190/original", On: true},
										},
									},
									w.Mono{Text: "text/html · 84 KB", Variant: w.MonoDusty11},
								},
								Gap:   w.LineGapNormal,
								Block: true,
							},
							w.Msg{
								Icon: "eye",
								Parts: []w.MsgPart{
									w.Strong("14 pictures from 3 addresses are not loaded."),
									w.Text(" Loading them tells the senders you opened the letter, when, and your IP address. For this letter only. "),
									w.Button{Label: "Show pictures", Small: true},
								},
								Space: w.MsgFlushAboveWide,
							},
							w.Original{
								Title: "Original of the letter",
								Doc:   "<body style='margin:0;background:#efe9dc;font-family:Georgia,serif;color:#222'><div style='max-width:560px;margin:0 auto;background:#fff;padding-bottom:18px'><div style='height:92px;margin:0 0 18px;border-bottom:1px dashed #bbb;display:flex;align-items:center;justify-content:center;font:12px Arial,sans-serif;color:#999'>Книжная ярмарка</div><h1 style='font-size:26px;font-weight:normal;margin:0 24px 8px'>Сорок новинок осени</h1><p style='margin:0 24px 18px;font:15px/1.5 Arial,sans-serif;color:#444'>Мы собрали книги, которые выходят в сентябре и октябре: прозу, нон-фикшн и детское. Предзаказ открыт до 5 октября.</p><table style='border-collapse:collapse;margin:0 16px;width:calc(100% - 32px)'><tr><td style='width:50%;padding:8px;vertical-align:top'><div style='height:150px;border:1px dashed #bbb;display:flex;align-items:center;justify-content:center;font:11px Arial,sans-serif;color:#999'>обложка</div><p style='font:bold 14px Arial,sans-serif;margin:8px 0 2px'>Переплётчик</p><p style='font:12px Arial,sans-serif;color:#777;margin:0'>роман, 2026</p></td><td style='width:50%;padding:8px;vertical-align:top'><div style='height:150px;border:1px dashed #bbb;display:flex;align-items:center;justify-content:center;font:11px Arial,sans-serif;color:#999'>обложка</div><p style='font:bold 14px Arial,sans-serif;margin:8px 0 2px'>Как устроена типография</p><p style='font:12px Arial,sans-serif;color:#777;margin:0'>нон-фикшн</p></td></tr></table><a style='display:inline-block;background:#b0392b;color:#fff;padding:10px 18px;margin:16px 24px;font:bold 14px Arial,sans-serif;text-decoration:none'>Смотреть все новинки</a><p style='font:11px Arial,sans-serif;color:#999;margin:0 24px'>Вы получили это письмо, потому что подписались на рассылку. Отписаться</p></div></body>",
							},
						},
					},
				},
			},
		},
	}
}

// Mailbox14 is frame «Поиск по всем источникам · с почтой» (s-mailbox-14).
func Mailbox14() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Value: "смета", Label: "смета"}, Clear: true},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{
					Label: "2 min ago",
					Icon:  "refresh",
					Title: "Search again",
					Href:  "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0",
				},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{
					Items: []w.NavItem{
						{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
						{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
						{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
						{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
						{Icon: "file", Label: "Files", Href: "#"},
						{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Sources", Items: []w.RubricPart{w.Mono{Text: "10 / 11", Variant: w.MonoTight}}},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Контакты", Meta: "0"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Личный", Meta: "0"},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Дела", Meta: "1"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Записи", Meta: "0"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "sftpgo · vps · Files", Meta: "2"},
						w.TickRow{Mark: w.Mark{Colour: "#A05A2C"}, Label: "home · Inbox", Meta: "2"},
						w.TickRow{Mark: w.Mark{Colour: "#A05A2C"}, Label: "home · Sent", Meta: "1"},
						w.TickRow{Mark: w.Mark{Colour: "#A05A2C"}, Label: "home · Archive", Meta: "0"},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "office · Inbox", Meta: "1"},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "office · Archive", Error: true},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "office · Sent",
							Meta:   "—",
							Hidden: true,
						},
					},
				},
				w.RailFoot{
					Items: []w.RailFootPart{w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"}},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Text: "«смета»"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("10 found")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.SegFold{
									Seg: w.Seg{
										Options: []w.SegOption{
											{Label: "All", Count: "10", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0", On: true},
											{Label: "Contacts", Count: "1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=contact"},
											{Label: "Events", Count: "1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=event"},
											{Label: "Tasks", Count: "1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=task"},
											{Label: "Notes", Count: "1", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=note"},
											{Label: "Files", Count: "2", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=file"},
											{Label: "Mail", Count: "4", Href: "/app/search?q=%D1%81%D0%BC%D0%B5%D1%82%D0%B0&kind=mail"},
										},
									},
								},
							},
						},
					},
					w.Runbar{
						Result: w.RunFailed,
						Parts: []w.RunbarPart{
							w.Say{Full: "Searched · 9 of 10 answered · 10 records ·", Short: "9 of 10 · 7 records ·"},
							w.Drop{
								Trigger: w.Button{Label: "1 failed", Menu: true, Kind: w.ButtonDanger, Small: true},
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuRefusal{
											Mark:   w.Mark{Colour: "#3F6E8C", Size: w.MarkH11},
											Source: "office · Inbox",
											Answer: "IMAP mail.office.example → no answer in 8 s",
											Retry:  w.Button{Label: "Retry", Small: true},
										},
									},
									Width: w.MenuWidth420,
									Pop:   w.MenuUnderEnd,
								},
							},
							w.Mono{Text: "just now", Place: w.Pushed},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Contacts", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.ColumnRow{
								Mark: w.Mark{Colour: "#6B4E7A"},
								Cells: []w.ColumnCell{
									{Column: w.ColumnName, Parts: []w.Inline{w.Text("Пётр Смирнов")}, Icon: "con"},
									{Column: w.ColumnPhone, Text: "+7 916 330-41-27"},
									{Column: w.ColumnEmail, Text: "p.smirnov@example.org"},
									{Column: w.ColumnOrg, Parts: []w.Inline{w.Strong("Смет"), w.Text("а-Проект")}},
									{Column: w.ColumnSource, Text: "radicale · vps · Команда"},
								},
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Events", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.ColumnRow{
								Mark: w.Mark{Colour: "#4A6B52"},
								Cells: []w.ColumnCell{
									{Column: w.ColumnDate, Text: "12 Aug"},
									{
										Column: w.ColumnName,
										Parts:  []w.Inline{w.Text("Обсуждение "), w.Strong("смет"), w.Text("ы с подрядчиком")},
										Icon:   "cal",
									},
									{Column: w.ColumnDetail, Text: "15:00 · Zoom"},
									{Column: w.ColumnSource, Text: "nextcloud · Личный"},
								},
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Tasks", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.ColumnRow{
								Tick: &w.Tick{Sign: true},
								Mark: w.Mark{Colour: "#3F6E8C"},
								Cells: []w.ColumnCell{
									{
										Column: w.ColumnName,
										Parts:  []w.Inline{w.Text("Согласовать "), w.Strong("смет"), w.Text("у второго этапа")},
										Icon:   "task",
									},
									{Column: w.ColumnDue, Text: "30 Sep"},
									{Column: w.ColumnComplete, Text: "0%"},
									{Column: w.ColumnSource, Text: "nextcloud · Дела"},
								},
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Notes", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.ColumnRow{
								Mark: w.Mark{Colour: "#4A6B52"},
								Cells: []w.ColumnCell{
									{
										Column: w.ColumnName,
										Parts:  []w.Inline{w.Text("Про "), w.Strong("смет"), w.Text("у на ремонт")},
										Icon:   "note",
									},
									{
										Column: w.ColumnExcerpt,
										Text:   "Договорились пересчитать смету к пятнице; нужны новые цены на кровлю…",
									},
									{Column: w.ColumnDate, Text: "10 Aug"},
									{Column: w.ColumnSource, Text: "nextcloud · Записи"},
								},
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Files", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
					w.List{
						Rows: []w.ListRow{
							w.ColumnRow{
								Mark: w.Mark{Colour: "#4A6B52"},
								Cells: []w.ColumnCell{
									{Column: w.ColumnName, Parts: []w.Inline{w.Strong("смет"), w.Text("а-подрядчик.pdf")}, Icon: "doc"},
									{Column: w.ColumnValue, Text: "4.2 MB"},
									{Column: w.ColumnChanged, Text: "2026-08-12 10:40"},
									{Column: w.ColumnDetail, Text: "rw"},
									{Column: w.ColumnSource, Text: "sftpgo · vps · Files"},
								},
							},
							w.ColumnRow{
								Mark: w.Mark{Colour: "#4A6B52"},
								Cells: []w.ColumnCell{
									{
										Column: w.ColumnName,
										Parts:  []w.Inline{w.Text("2026-09-24 Смета по второму этапу — "), w.Strong("смет"), w.Text("а-2.xlsx")},
										Icon:   "doc",
									},
									{Column: w.ColumnValue, Text: "1.1 MB"},
									{Column: w.ColumnChanged, Text: "2026-09-24 09:02"},
									{Column: w.ColumnDetail, Text: "rw"},
									{Column: w.ColumnSource, Text: "sftpgo · vps · Files"},
								},
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Mail", Form: w.RubricInline}, Count: &w.Num{Value: 4}},
					w.List{
						Rows: []w.ListRow{
							w.ColumnRow{
								Mark: w.Mark{Colour: "#A05A2C"},
								Cells: []w.ColumnCell{
									{Column: w.ColumnDate, Text: "24 Sep"},
									{
										Column: w.ColumnName,
										Parts:  []w.Inline{w.Strong("Смет"), w.Text("а по второму этапу")},
										Icon:   "mail",
									},
									{Column: w.ColumnDetail, Text: "from Пётр Смирнов"},
									{Column: w.ColumnSource, Text: "home · Inbox"},
								},
							},
							w.ColumnRow{
								Mark: w.Mark{Colour: "#A05A2C"},
								Cells: []w.ColumnCell{
									{Column: w.ColumnDate, Text: "24 Sep"},
									{
										Column: w.ColumnName,
										Parts:  []w.Inline{w.Text("Вёрстка сборника: правки и встреча в четверг")},
										Icon:   "mail",
									},
									{Column: w.ColumnDetail, Text: "from Анна Ковалёва"},
									{Column: w.ColumnSource, Text: "home · Inbox"},
								},
							},
							w.ColumnRow{
								Mark: w.Mark{Colour: "#A05A2C"},
								Cells: []w.ColumnCell{
									{Column: w.ColumnDate, Text: "12 Aug"},
									{
										Column: w.ColumnName,
										Parts:  []w.Inline{w.Text("Re: "), w.Strong("Смет"), w.Text("а подрядчика")},
										Icon:   "mail",
									},
									{Column: w.ColumnDetail, Text: "to Пётр Смирнов"},
									{Column: w.ColumnSource, Text: "home · Sent"},
								},
							},
							w.ColumnRow{
								Mark: w.Mark{Colour: "#3F6E8C"},
								Cells: []w.ColumnCell{
									{Column: w.ColumnDate, Text: "3 Jul"},
									{
										Column: w.ColumnName,
										Parts:  []w.Inline{w.Strong("Смет"), w.Text("ы на ремонт офиса — сводная")},
										Icon:   "mail",
									},
									{Column: w.ColumnDetail, Text: "from Бухгалтерия"},
									{Column: w.ColumnSource, Text: "office · Inbox"},
								},
							},
						},
					},
					w.Msg{
						Parts: []w.MsgPart{
							w.Strong("office"),
							w.Text(" searches headers only: a letter with «смета» only in its text is not found there."),
						},
					},
				},
			},
		},
	}
}

// Mailbox15 is frame «Ответ со своего ящика» (s-mailbox-15).
func Mailbox15() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.Overlay{
			Body: w.OverlayBody{
				Rail: []w.OverlayRailPart{
					w.Nav{
						Items: []w.NavItem{
							{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
							{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
							{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
							{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
							{Icon: "file", Label: "Files", Href: "#"},
							{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   6,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
										Gap:   w.LineGapNormal,
									},
								},
							},
							w.Tree{
								Rows: []w.TreeRow{
									{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
									{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
									{Icon: "send", Label: "Sent"},
									{Icon: "archive", Label: "Archive"},
									{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
									{Icon: "trash", Label: "Trash"},
									{Icon: "file", Label: "Рассылки"},
									{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
								},
								On:      1,
								Variant: w.TreePadded,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
										Gap:   w.LineGapNormal,
									},
								},
							},
						},
						Failed: "no reply · 8 s",
						Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
						Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
					},
					w.RailFoot{
						Items: []w.RailFootPart{
							w.Button{Icon: "plus", Title: "New folder"},
							w.Button{Icon: "mail", Title: "Connect a mailbox"},
							w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
						},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Back: &w.Button{Label: "Inbox", Icon: "back", Href: "/app/mail/home/inbox#l48213"},
							Meta: &w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Mark{Colour: "#A05A2C", Size: w.MarkH11},
									w.Text("home · Inbox · "),
									w.Mono{Text: "2026-09-24 10:12"},
									w.Text(" · "),
									w.Drop{
										Trigger: w.Button{Label: "2 of 12", Menu: true, Small: true, Title: "Neighbours"},
										Menu: w.Menu{
											Items: []w.MenuPart{
												w.MenuItem{Label: "Вёрстка сборника: правки и встреча в четверг", On: true, Href: "#"},
												w.MenuItem{Label: "Смета по второму этапу", Href: "#"},
												w.MenuItem{Label: "Сентябрьская рассылка: сорок новинок осени", Href: "#"},
												w.MenuItem{Label: "Re: Миграция на копии базы", Href: "#"},
												w.MenuItem{Label: "Your storage is almost full", Href: "#"},
												w.MenuItem{Label: "Скриншоты к релизу", Href: "#"},
												w.MenuItem{Label: "Дача: ключи и счётчики", Href: "#"},
												w.MenuItem{Label: "Выписка за август", Href: "#"},
											},
											Width: w.MenuWidth212,
											Pop:   w.MenuUnder,
										},
									},
								},
							},
							Acts: &w.Acts{
								Items: []w.ActsPart{
									w.Button{Label: "Reply", Icon: "reply", Kind: w.ButtonPrimary},
									w.Button{Label: "Reply all", Icon: "replyall"},
									w.Button{Label: "Forward", Icon: "forward"},
									w.Button{Label: "Archive", Icon: "archive", Title: "Archive"},
									w.Drop{
										Trigger: w.Button{Icon: "dots", Title: "More"},
										Menu: w.Menu{
											Items: []w.MenuPart{
												w.MenuItem{
													Icon:   "download",
													Detail: &w.Mono{Text: ".eml", Variant: w.Mono11},
													Label:  "Download",
													Href:   "/app/mail/home/inbox/48213/eml",
												},
											},
											Width: w.MenuWidth212,
											Pop:   w.MenuUnderEnd,
										},
									},
									w.Button{Icon: "up", Title: "Newer letter", Href: "/app/mail/home/inbox/48214"},
									w.Button{Icon: "down", Title: "Older letter", Href: "/app/mail/home/inbox/48190"},
								},
							},
							Pad: w.HeadRule,
						},
						w.DocLayout{
							Items: []w.DocLayoutPart{
								w.Doc{
									Items: []w.DocPart{
										w.DocTitle{Text: "Вёрстка сборника: правки и встреча в четверг"},
										w.Fields{
											Items: []w.FieldsItem{
												{
													Term:  "From",
													Value: []w.ValuePart{w.Text("Анна Ковалёва "), w.Dim{Parts: []w.Inline{w.Text("a.kovaleva@example.org")}}},
												},
												{
													Term:  "To",
													Value: []w.ValuePart{w.Text("Михаил Енученко "), w.Dim{Parts: []w.Inline{w.Text("mix@home.example")}}},
												},
												{
													Term:  "Cc",
													Value: []w.ValuePart{w.Text("Пётр Смирнов "), w.Dim{Parts: []w.Inline{w.Text("p.smirnov@example.org")}}},
												},
												{Term: "Date", Value: []w.ValuePart{w.Text("2026-09-24 10:12")}, Face: w.ValueMono},
											},
											Variant: w.FieldsLetter,
										},
										w.DocRuled{
											Items: []w.DocPart{
												w.Prose{
													Parts: []w.Inline{
														w.Text("Михаил, добрый день!\n\nПрислала правки к третьей вёрстке — они в PDF, отмечены жёлтым. Главное:"),
													},
													Variant: w.ProseRead,
												},
												w.DocBullets{
													Items: [][]w.DocItemPart{
														[]w.DocItemPart{w.Text("на с. 14 и 37 съехали подписи к иллюстрациям;")},
														[]w.DocItemPart{w.Text("в оглавлении не тот номер у главы «Переплёт»;")},
														[]w.DocItemPart{w.Text("обложку оставляем, как на прошлой неделе.")},
													},
												},
												w.Prose{
													Parts: []w.Inline{
														w.Text("В четверг в 11:00 жду вас в издательстве, приглашение во вложении. Схема проезда — на сайте: "),
														w.Link{Text: "Как нас найти", Href: "https://slovo.example/contacts", Address: "slovo.example/contacts"},
														w.Text(". Карточку Петра прикладываю — он возьмёт печать тиража.\n\n—\nАнна Ковалёва\nИздательство «Слово»"),
													},
													Variant: w.ProseRead,
												},
												w.DocQuote{
													Parts: []w.Inline{
														w.Text("2026-09-22 18:40, Михаил Енученко: Анна, третья вёрстка у вас. Посмотрите, пожалуйста, подписи — у меня на двух разворотах они уехали."),
													},
												},
											},
										},
									},
								},
								w.Docmeta{
									Sections: []w.DocmetaSec{
										{
											Title: w.Rubric{
												Text:  "Sender",
												Items: []w.RubricPart{w.Button{Label: "Open the Timeline", Icon: "all", Small: true}},
											},
											Items: []w.DocmetaPart{
												w.DocRefs{
													Items: []w.DocRef{
														{
															Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline},
															Name: "Анна Ковалёва",
															Href: "#",
															What: w.Dim{Parts: []w.Inline{w.Text("· nextcloud · Контакты")}},
														},
													},
												},
											},
										},
										{
											Title: w.Rubric{Text: "Shown as", Items: []w.RubricPart{w.Button{Label: "Show original", Icon: "eye", Small: true}}},
											Items: []w.DocmetaPart{w.SecHint{Text: "The letter's text part · it also has HTML"}},
										},
										{
											Title: w.Rubric{Text: "Attachments", Items: []w.RubricPart{w.Badge{Label: "3"}}},
											Items: []w.DocmetaPart{
												w.DocAttach{
													Name: "Встреча в издательстве · 2026-09-26 11:00",
													Size: w.Dim{Parts: []w.Inline{w.Text("· .ics · 2 KB")}},
													Acts: []w.Button{
														w.Button{Label: "Add to calendar", Icon: "cal", Small: true},
														w.Button{Label: "Save to files", Icon: "file", Small: true},
														w.Button{Icon: "download", Small: true, Title: "Download"},
													},
													Href: "#",
												},
												w.DocAttach{
													Name: "Пётр Смирнов",
													Size: w.Dim{Parts: []w.Inline{w.Text("· .vcf · 3 KB")}},
													Acts: []w.Button{
														w.Button{Label: "Add to address book", Icon: "con", Small: true},
														w.Button{Label: "Save to files", Icon: "file", Small: true},
														w.Button{Icon: "download", Small: true, Title: "Download"},
													},
													Href: "#",
												},
												w.DocAttach{
													Name: "правки-сборник-v3.pdf",
													Size: w.Dim{Parts: []w.Inline{w.Text("· 2.4 MB")}},
													Acts: []w.Button{
														w.Button{Label: "Save to files", Icon: "file", Small: true},
														w.Button{Icon: "download", Small: true, Title: "Download"},
													},
													Href: "#",
												},
											},
										},
										{
											Title: w.Rubric{Text: "Source"},
											Items: []w.DocmetaPart{w.Diag{Text: "UID     48213\nFolder  INBOX\nSize    2.6 MB\nRead    2 min ago"}},
										},
									},
									Danger: &w.Danger{Button: w.Button{Label: "Delete letter", Kind: w.ButtonDangerSolid}, Space: w.DangerAtEnd},
								},
							},
						},
					},
				},
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					ID:     "letter",
					Action: "/app/mail/send",
					Icon:   "replyall",
					Title:  "Reply all",
					Head: []w.SheetHeadPart{
						w.Dim{Parts: []w.Inline{w.Text("plain text")}, Size: w.Dim11_5, Variant: w.DimWrap, Place: w.Pushed},
						w.Close{Label: "Close", Href: "/app/mail/home/inbox/48213"},
					},
					Body: []w.SheetPart{
						w.Field{
							Label: "From",
							Parts: []w.FieldPart{
								w.Pick{
									Name:    "from",
									Options: []w.PickOption{{Value: "home", Label: "Михаил Енученко · mix@home.example", On: true}},
									Label:   "From",
									Sends:   true,
								},
							},
							Width: w.FieldW100,
						},
						w.Field{
							Label: "To",
							Parts: []w.FieldPart{
								w.Line{
									Items: []w.LinePart{
										w.Drop{
											Trigger: w.TagInput{
												Parts: []w.TagInputPart{
													w.Tag{
														Label:     "Анна Ковалёва",
														Mark:      &w.Mark{Colour: "#4A6B52", Size: w.MarkH11},
														Removable: true,
														Aside:     &w.Dim{Parts: []w.Inline{w.Text("· a.kovaleva@example.org")}},
														Title:     "a.kovaleva@example.org",
														Name:      "to",
														Value:     "a.kovaleva@example.org",
													},
												},
												Name: "to",
												Add: &w.TagAdd{
													Name:        "to.add",
													Placeholder: "Name or address",
													Label:       "Add a recipient",
													Suggest:     "/app/contacts/suggest",
													Enter:       &w.TagEnter{Name: "op", Value: "add", Label: "Add", Of: "letter"},
												},
												Focus: true,
											},
											Menu: w.Menu{Items: []w.MenuPart{}, Width: w.MenuWidth420, Pop: w.MenuUnder},
										},
										w.Button{Label: "Bcc", Title: "Add blind copy", To: "/app/mail/send?op=bcc", Submit: true},
									},
									Gap: w.LineGapNormal,
								},
							},
							Width: w.FieldW100,
						},
						w.Field{
							Label: "Cc",
							Parts: []w.FieldPart{
								w.Drop{
									Trigger: w.TagInput{
										Parts: []w.TagInputPart{
											w.Tag{
												Label:     "Пётр Смирнов",
												Mark:      &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11},
												Removable: true,
												Aside:     &w.Dim{Parts: []w.Inline{w.Text("· p.smirnov@example.org")}},
												Title:     "p.smirnov@example.org",
												Name:      "cc",
												Value:     "p.smirnov@example.org",
											},
										},
										Name: "cc",
										Add: &w.TagAdd{
											Name:        "cc.add",
											Placeholder: "Name or address",
											Label:       "Add a recipient",
											Suggest:     "/app/contacts/suggest",
											Enter:       &w.TagEnter{Name: "op", Value: "add", Label: "Add", Of: "letter"},
										},
									},
									Menu: w.Menu{Items: []w.MenuPart{}, Width: w.MenuWidth420, Pop: w.MenuUnder},
								},
							},
							Width: w.FieldW100,
						},
						w.Field{
							Label: "Subject",
							Parts: []w.FieldPart{
								w.Input{Name: "subject", Value: "Re: Вёрстка сборника: правки и встреча в четверг", Label: "Subject"},
							},
							Width: w.FieldW100,
						},
						w.Field{
							Parts: []w.FieldPart{
								w.Area{
									Text:    "Анна, спасибо! Подписи поправлю к пятнице, исправленная вёрстка во вложении. В четверг буду.\n\n-- \nМихаил Енученко\nвёрстка и допечатная подготовка\n\n2026-09-24 10:12, Анна Ковалёва:\n> Прислала правки к третьей вёрстке — они в PDF, отмечены жёлтым. Главное:\n> — на с. 14 и 37 съехали подписи к иллюстрациям;\n> — в оглавлении не тот номер у главы «Переплёт»;",
									Variant: w.AreaLetter,
									Name:    "text",
									Label:   "Text",
								},
							},
							Width: w.FieldW100,
						},
						w.Sec{
							Items: []w.SecPart{
								w.Rubric{
									Text: "Attached",
									Items: []w.RubricPart{
										w.Num{Value: 1},
										w.Line{
											Items: []w.LinePart{
												w.Drop{
													Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip", Small: true},
													Menu: w.Menu{
														Items: []w.MenuPart{
															w.MenuItem{Icon: "con", Label: "Contact", To: "/app/mail/send?op=attach&what=contact"},
															w.MenuItem{Icon: "con", Label: "Address book", To: "/app/mail/send?op=attach&what=book"},
															w.MenuItem{Icon: "cal", Label: "Event", To: "/app/mail/send?op=attach&what=event"},
															w.MenuItem{Icon: "cal", Label: "Events", To: "/app/mail/send?op=attach&what=calendar"},
															w.MenuItem{Icon: "task", Label: "Task", To: "/app/mail/send?op=attach&what=task"},
															w.MenuItem{Icon: "note", Label: "Note", To: "/app/mail/send?op=attach&what=note"},
															w.MenuSep{},
															w.MenuItem{Icon: "doc", Label: "File", To: "/app/mail/send?op=attach&what=file"},
															w.MenuItem{
																Icon:  "file",
																Trail: w.Tag{Label: "link", Place: w.Pushed},
																Label: "Folder",
																To:    "/app/mail/send?op=attach&what=folder",
															},
														},
														Width: w.MenuWidth212,
														Pop:   w.MenuUnderEnd,
													},
												},
											},
											Gap:   w.LineGapNormal,
											Place: w.Pushed,
										},
									},
									Variant: w.RubricRow,
								},
								w.SecFiles{
									Items: []w.SecFile{
										{
											Icon:   "doc",
											Name:   "вёрстка-сборник-v4.pdf",
											Size:   w.Mono{Text: "3.1 MB", Variant: w.MonoDusty11},
											Tag:    w.Tag{Label: "attached"},
											Remove: w.Button{Icon: "close", Small: true, Title: "Remove", To: "/app/mail/send?op=remove&i=0", Submit: true},
										},
									},
								},
								w.SecNote{Text: "3.2 MB of the 25 MB home takes."},
							},
							Flush: true,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Send", Icon: "send", Kind: w.ButtonPrimary, Busy: "Sending…", Submit: true},
						w.Kbd{Keys: "Ctrl+Enter"},
						w.Button{Label: "Save draft", To: "/app/mail/send?op=draft", Submit: true},
						w.Dim{
							Parts:   []w.Inline{w.Text("Draft saved in home · Drafts at "), w.Mono{Text: "10:41"}},
							Size:    w.Dim11_5,
							Variant: w.DimWrap,
						},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel", To: "/app/mail/send?op=close", Submit: true}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
					Width: w.SheetWidth680,
				},
			},
		},
	}
}

// Mailbox21 is frame «Человек · хронология с письмами» (s-mailbox-21).
func Mailbox21() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{
					Items: []w.NavItem{
						{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
						{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
						{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
						{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
						{Icon: "file", Label: "Files", Href: "#"},
						{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   1,
					Fold: true,
				},
				w.Nav{Items: []w.NavItem{
					{Icon: "back", Label: "Back to list", Short: "Back", Href: "#"}}, Apart: true},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Where to look"},
						w.TickRow{
							Ticked:  w.TickedPart,
							Kind:    w.TickRowAll,
							Mark:    w.Mark{Kind: w.MarkMulti},
							Label:   "Combined calendar",
							Meta:    "20",
							Current: true,
						},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Личный", Meta: "9"},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Meta: "7"},
						w.TickRow{Ticked: w.TickedOff, Mark: w.Mark{Colour: "#A05A2C"}, Label: "Дни рождения", Meta: "—", Hidden: true},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Проекты", Meta: "4"},
						w.TickRow{Mark: w.Mark{Colour: "#8C6239"}, Label: "Дежурства", Meta: "0"},
						w.TickRow{Mark: w.Mark{Colour: "#9A9280"}, Label: "Общий", Error: true},
						w.TickRow{
							Kind:  w.TickRowExternal,
							Mark:  w.Mark{Colour: "#8C6239"},
							Label: "Праздники РФ",
							Meta:  "0",
							Trail: w.Badge{Label: "ro"},
						},
						w.TickRow{
							Ticked: w.TickedOff,
							Kind:   w.TickRowExternal,
							Mark:   w.Mark{Colour: "#6B4E7A"},
							Label:  "Расписание лиги",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Mail"},
						w.TickRow{Mark: w.Mark{Colour: "#A05A2C"}, Label: "home · Inbox", Meta: "3"},
						w.TickRow{Mark: w.Mark{Colour: "#A05A2C"}, Label: "home · Sent", Meta: "2"},
						w.TickRow{Mark: w.Mark{Colour: "#A05A2C"}, Label: "home · Archive", Meta: "1"},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "office · Inbox", Error: true},
					},
					Apart: true,
				},
				w.RailFoot{
					Items: []w.RailFootPart{w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"}},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Avatar: &w.Avatar{Initials: "АК", Size: w.Avatar44},
						Kicker: &w.Rubric{Text: "Timeline", Variant: w.RubricBottom2},
						Title:  &w.HeadTitle{Text: "Анна Ковалёва"},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Text("Издательство «Слово» · Выпускающий редактор "),
									w.Badge{Label: "in 3 books", Tone: w.BadgeLinked},
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Write a note", Icon: "quill", Kind: w.ButtonPrimary},
								w.Button{Label: "Write a letter", Icon: "mail"},
								w.Button{Label: "New event", Icon: "cal"},
								w.Button{Label: "New task", Icon: "task"},
								w.Button{Label: "Print", Icon: "print"},
							},
						},
						Pad: w.HeadSnug,
					},
					w.Bar{
						Items: []w.BarPart{
							w.Filter{
								Query:   w.Query{Placeholder: "Filter by word", Short: "Filter", Label: "Filter by word", Name: "filter"},
								Waiting: true,
								Action:  "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline",
								Swap:    "list-main",
								Variant: w.FilterH26W200,
							},
							w.Range{
								From:   w.Input{Name: "from", Value: "01.01.2026", Label: "From", Mono: true, Numeric: true},
								To:     w.Input{Name: "to", Value: "10.11.2026", Label: "To", Mono: true, Numeric: true},
								Show:   w.Button{Label: "Show", Submit: true},
								Action: "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline",
							},
							w.SegFold{
								Seg: w.Seg{
									Options: []w.SegOption{
										{
											Label: "All",
											Count: "10",
											Href:  "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline",
											On:    true,
										},
										{
											Label: "Events",
											Count: "2",
											Href:  "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=event",
										},
										{
											Label: "Tasks",
											Count: "1",
											Href:  "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=task",
										},
										{
											Label: "Notes",
											Count: "1",
											Href:  "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=note",
										},
										{
											Label: "Files",
											Count: "1",
											Href:  "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=file",
										},
										{
											Label: "Mail",
											Count: "5",
											Href:  "/app/contacts/nextcloud/kontakty/4f2b-9c31-a0e7/timeline?kind=mail",
										},
									},
								},
							},
							w.Button{Label: "Columns", Icon: "cols", Secondary: true},
							w.Drop{
								Trigger: w.Button{Icon: "dots", Title: "More"},
								More:    true,
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuItem{Icon: "cols", Label: "Columns"}},
									Pop:    w.MenuUnderEnd,
									Inline: true,
								},
							},
						},
						Right:   &w.BarRight{Items: []w.BarPart{w.Mono{Text: "newest first"}}, Secondary: true},
						Variant: w.BarWide,
					},
					w.Runbar{
						Result: w.RunFailed,
						Parts: []w.RunbarPart{
							w.Say{Full: "Polled · 7 of 8 answered · 10 records ·", Short: "7 of 8 · 10 records ·"},
							w.Drop{
								Trigger: w.Button{Label: "1 failed", Menu: true, Kind: w.ButtonDanger, Small: true},
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuRefusal{
											Mark:   w.Mark{Colour: "#3F6E8C", Size: w.MarkH11},
											Source: "office · Inbox",
											Answer: "IMAP mail.office.example → no answer in 8 s",
											Retry:  w.Button{Label: "Retry", Small: true},
										},
									},
									Width: w.MenuWidth420,
									Pop:   w.MenuUnderEnd,
								},
							},
							w.Mono{Text: "2 min ago", Place: w.Pushed},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "September 2026", Form: w.RubricInline}, Count: &w.Num{Value: 3}},
					w.List{
						Rows: []w.ListRow{
							w.FindRow{
								Mark:   w.Mark{Colour: "#A05A2C"},
								Date:   "24 Sep",
								Icon:   "mail",
								Title:  []w.Inline{w.Text("Вёрстка сборника: правки и встреча в четверг")},
								Detail: []w.Inline{w.Text("from")},
								What:   "letter",
								Source: "home · Inbox",
							},
							w.FindRow{
								Mark:   w.Mark{Colour: "#A05A2C"},
								Date:   "22 Sep",
								Icon:   "mail",
								Title:  []w.Inline{w.Text("Вёрстка сборника, третья")},
								Detail: []w.Inline{w.Text("to")},
								What:   "letter",
								Source: "home · Sent",
							},
							w.FindRow{
								Mark:   w.Mark{Colour: "#A05A2C"},
								Date:   "18 Sep",
								Icon:   "mail",
								Title:  []w.Inline{w.Text("Тираж: сроки печати")},
								Detail: []w.Inline{w.Text("cc")},
								What:   "letter",
								Source: "home · Inbox",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "August 2026", Form: w.RubricInline}, Count: &w.Num{Value: 5}},
					w.List{
						Rows: []w.ListRow{
							w.FindRow{
								Mark:   w.Mark{Colour: "#4A6B52"},
								Date:   "10 Aug",
								Icon:   "cal",
								Title:  []w.Inline{w.Text("Синк-ап по релизу")},
								Detail: []w.Inline{w.Text("attendee · accepted")},
								What:   "event",
								Source: "nextcloud · Личный",
							},
							w.FindRow{
								Mark:   w.Mark{Colour: "#4A6B52"},
								Date:   "6 Aug",
								Icon:   "doc",
								Title:  []w.Inline{w.Text("ковалёва-обложка-v2.pdf")},
								Detail: []w.Inline{w.Text("in the file name")},
								What:   "file",
								Source: "sftpgo · vps · Files",
							},
							w.FindRow{
								Mark:   w.Mark{Colour: "#4A6B52"},
								Date:   "4 Aug",
								Icon:   "task",
								Title:  []w.Inline{w.Text("Согласовать обложку")},
								Detail: []w.Inline{w.Text("organiser · done")},
								What:   "task",
								Source: "nextcloud · Работа",
							},
							w.FindRow{
								Mark:   w.Mark{Colour: "#A05A2C"},
								Date:   "3 Aug",
								Icon:   "mail",
								Title:  []w.Inline{w.Text("Обложка: два варианта")},
								Detail: []w.Inline{w.Text("from")},
								What:   "letter",
								Source: "home · Archive",
							},
							w.FindRow{
								Mark:   w.Mark{Colour: "#A05A2C"},
								Date:   "1 Aug",
								Icon:   "mail",
								Title:  []w.Inline{w.Text("Re: Обложка: два варианта")},
								Detail: []w.Inline{w.Text("to")},
								What:   "letter",
								Source: "home · Sent",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "July 2026", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
					w.List{
						Rows: []w.ListRow{
							w.FindRow{
								Mark:   w.Mark{Colour: "#6B4E7A"},
								Date:   "29 Jul",
								Icon:   "cal",
								Title:  []w.Inline{w.Text("Ревью вёрстки сборника")},
								Detail: []w.Inline{w.Text("attendee · no reply")},
								What:   "event",
								Source: "radicale · vps · Проекты",
							},
							w.FindRow{
								Mark:   w.Mark{Colour: "#4A6B52"},
								Date:   "21 Jul",
								Icon:   "note",
								Title:  []w.Inline{w.Text("Про сроки по сборнику")},
								Detail: []w.Inline{w.Text("related to this person")},
								What:   "note",
								Source: "nextcloud · Записи",
							},
						},
					},
				},
				ID: "list-main",
			},
			Side: &w.Side{
				Items: []w.SidePart{
					w.Head{
						Photo:  &w.HeadPhoto{Initials: "АК", Large: true},
						Kicker: &w.Rubric{Text: "Card"},
						Tools: []w.HeadTool{
							w.Button{Label: "Open the card", Icon: "expand", Small: true},
							w.Button{Label: "Edit", Icon: "pencil", Small: true},
							w.Drop{
								Trigger: w.Button{Icon: "dots", Small: true, Title: "More"},
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuItem{Icon: "move", Label: "Move"},
										w.MenuItem{Icon: "dup", Label: "Copy"},
										w.MenuItem{Icon: "grid", Label: "Add to album"},
										w.MenuItem{Icon: "export", Detail: &w.Mono{Text: ".vcf", Variant: w.Mono11}, Label: "Export"},
										w.MenuItem{Icon: "link", Label: "Publish a link"},
									},
									Width: w.MenuWidth212,
									Pop:   w.MenuUnder,
								},
							},
						},
						Acts:   &w.Acts{Items: []w.ActsPart{w.Close{Label: "Close the panel"}}},
						Middle: true,
						Pad:    w.HeadSnug,
					},
					w.Fields{
						Items: []w.FieldsItem{
							{Term: "Phone · mobile", Value: []w.ValuePart{w.Text("+7 912 445-10-88")}, Face: w.ValueMono},
							{Term: "Phone · work", Value: []w.ValuePart{w.Text("+7 495 120-45-00")}, Face: w.ValueMono},
							{Term: "Email · work", Value: []w.ValuePart{w.Text("a.kovaleva@example.org")}},
							{Term: "Email · second", Value: []w.ValuePart{w.Text("anna.kovaleva@slovo.example")}},
							{Term: "Address · work", Value: []w.ValuePart{w.Text("Тверская 12, стр. 3, Москва, 123001, Россия")}},
							{
								Term:  "Birthday",
								Value: []w.ValuePart{w.Text("1987-03-14 "), w.Dim{Parts: []w.Inline{w.Text("· in 7 months")}}},
								Face:  w.ValueMono,
							},
							{
								Term:  "Tags",
								Value: []w.ValuePart{w.Tag{Label: "работа"}, w.Text(" "), w.Tag{Label: "издательство"}},
							},
							{Term: "Note", Value: []w.ValuePart{w.Text("Пишет по вторникам, отвечает в тот же день.")}},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{
								Text:  "The same person in other books",
								Items: []w.RubricPart{w.Badge{Label: "2", Tone: w.BadgeLinked}},
							},
							w.SecHint{
								Text:  "Linked on the duplicates screen. The records stay on their own servers; here they are shown as one person.",
								Apart: true,
							},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Mark{Colour: "#A05A2C", Size: w.MarkH11Inline},
										w.Text(" "),
										w.Link{Text: "nextcloud · Архив", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· Phone, email differ")}},
									},
									[]w.SecItemPart{
										w.Mark{Colour: "#6B4E7A", Size: w.MarkH11Inline},
										w.Text(" "),
										w.Link{Text: "radicale · vps · Команда", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· Phone, email differ")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Source"},
							w.Diag{Text: "UID   4f2b-9c31-a0e7\nRead  2 min ago"}},
					},
					w.Danger{Button: w.Button{Label: "Delete contact", Kind: w.ButtonDangerSolid}},
				},
			},
		},
	}
}

// Mailbox22 is frame «Подключить почтовый ящик · узнанный провайдер» (s-mailbox-22).
func Mailbox22() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{Items: []w.NavItem{
					{Icon: "back", Label: "Back to app", Href: "#"}}, Sections: true},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Settings"},
						w.Nav{
							Items: []w.NavItem{
								{Icon: "user", Label: "Account", Href: "#"},
								{Icon: "server", Label: "Connections", Count: &w.Num{Value: 6}, Href: "#"},
								{Icon: "file", Label: "Attachments", Href: "#"},
								{Icon: "device", Label: "New device", Href: "#"},
								{Emblem: &w.Emblem{Symbol: "davloom"}, Label: "davloom", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "archive", Label: "Backup", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "link", Label: "Published links", Count: &w.Num{Value: 2}, Href: "#"},
								{Icon: "theme", Label: "Appearance", Href: "#"},
							},
							On: 2,
						},
					},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.RailStatus{
							Text:   "davloom · running · 3 devices",
							Detail: w.Dim{Parts: []w.Inline{w.Text("Last response "), w.Mono{Text: "2026-08-16 09:41"}}, Size: w.Dim11},
						},
						w.RailStatus{
							Text: "Backups are running",
							Detail: w.Dim{
								Parts: []w.Inline{
									w.Text("Last backup "),
									w.Mono{Text: "2026-08-16 03:10"},
									w.Text(" · "),
									w.Hint{Text: "verified", Title: "The archive was read back from the destination and the checksum matched"},
								},
								Size: w.Dim11,
							},
						},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Dialog{
						Items: []w.DialogPart{
							w.Head{
								Title: &w.HeadTitle{Text: "Connect a mailbox"},
								Subs: []w.HeadSub{
									w.HeadSub{
										Parts: []w.HeadSubPart{w.Text("Read it and write from it over IMAP and SMTP. Letters stay on your mail server.")},
									},
								},
							},
							w.Form{
								Items: []w.FormPart{
									w.Field{
										Label: "Email address",
										Parts: []w.FieldPart{w.Input{Name: "address", Value: "mix.letters@yandex.ru", Label: "Email address"}},
										Width: w.FieldLG,
									},
									w.Field{
										Label: "Label",
										Parts: []w.FieldPart{
											w.Input{Name: "label", Value: "yandex", Label: "Label"},
											w.FieldHint{Parts: []w.Inline{w.Text("How this mailbox is named in the rail: «yandex · Inbox».")}},
										},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Colour",
										Parts: []w.FieldPart{
											w.Swatches{
												Colours: []string{"#4A6B52", "#3F6E8C", "#6B4E7A", "#A05A2C", "#8C6239", "#9A9280"},
												On:      2,
												Name:    "colour",
											},
										},
										Width: w.FieldMD,
									},
									w.Msg{
										Parts: []w.MsgPart{
											w.Text("Yandex lets mail programs in with an "),
											w.Strong("app password"),
											w.Text(", not with the password of your Yandex account. Make one in Yandex ID → Security → App passwords → Mail, and paste it here."),
										},
										Tone:  w.MsgAccent,
										Space: w.MsgFlush,
										Place: w.Grown,
									},
									w.Field{
										Label: "App password",
										Parts: []w.FieldPart{
											w.Input{
												Kind:  w.InputPassword,
												Name:  "password",
												Value: "xxxxxxxxxxxxxxxx",
												Label: "App password",
												Focus: true,
											},
										},
										Width: w.FieldMD,
									},
									w.FieldSet{
										Rubric: w.Rubric{Text: "Servers", Items: []w.RubricPart{w.Badge{Label: "found", Tone: w.BadgeLinked}}},
										Items: []w.FieldSetPart{
											w.Diag{
												Text:  "IMAP  imap.yandex.ru:993  TLS\nSMTP  smtp.yandex.ru:465  TLS\n      from autoconfig.yandex.ru",
												Place: w.Grown,
											},
											w.Button{Label: "Enter servers by hand", Small: true, Href: "/app/settings/mailboxes/new?servers=manual"},
										},
									},
									w.Msg{
										Parts: []w.MsgPart{
											w.Strong("Key escrow is on:"),
											w.Text(" the administrator can open this password too — and through a mailbox, reset your other passwords."),
										},
										Tone:  w.MsgAlert,
										Space: w.MsgFlush,
										Place: w.Grown,
									},
								},
								Fields:  []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
								ID:      "mailbox",
								Action:  "/app/settings/mailboxes/new",
								Variant: w.FormFlush,
							},
							w.FormFoot{
								Items: []w.FormFootPart{
									w.Button{Label: "Connect", Kind: w.ButtonPrimary, Form: "mailbox"},
									w.Button{Label: "Test only", Form: "mailbox", To: "/app/settings/mailboxes/new/test"},
									w.Button{Label: "Cancel", Href: "/app/settings/connections"},
								},
								Variant: w.FormFootFlush,
							},
						},
						Variant: w.Dialog540,
					},
				},
			},
		},
	}
}

// Mailbox35 is frame «Подключить почтовый ящик · до адреса» (s-mailbox-35).
func Mailbox35() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{Items: []w.NavItem{
					{Icon: "back", Label: "Back to app", Href: "#"}}, Sections: true},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Settings"},
						w.Nav{
							Items: []w.NavItem{
								{Icon: "user", Label: "Account", Href: "#"},
								{Icon: "server", Label: "Connections", Count: &w.Num{Value: 6}, Href: "#"},
								{Icon: "file", Label: "Attachments", Href: "#"},
								{Icon: "device", Label: "New device", Href: "#"},
								{Emblem: &w.Emblem{Symbol: "davloom"}, Label: "davloom", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "archive", Label: "Backup", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "link", Label: "Published links", Count: &w.Num{Value: 2}, Href: "#"},
								{Icon: "theme", Label: "Appearance", Href: "#"},
							},
							On: 2,
						},
					},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.RailStatus{
							Text:   "davloom · running · 3 devices",
							Detail: w.Dim{Parts: []w.Inline{w.Text("Last response "), w.Mono{Text: "2026-08-16 09:41"}}, Size: w.Dim11},
						},
						w.RailStatus{
							Text: "Backups are running",
							Detail: w.Dim{
								Parts: []w.Inline{
									w.Text("Last backup "),
									w.Mono{Text: "2026-08-16 03:10"},
									w.Text(" · "),
									w.Hint{Text: "verified", Title: "The archive was read back from the destination and the checksum matched"},
								},
								Size: w.Dim11,
							},
						},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Dialog{
						Items: []w.DialogPart{
							w.Head{
								Title: &w.HeadTitle{Text: "Connect a mailbox"},
								Subs: []w.HeadSub{
									w.HeadSub{
										Parts: []w.HeadSubPart{w.Text("Read it and write from it over IMAP and SMTP. Letters stay on your mail server.")},
									},
								},
							},
							w.Form{
								Items: []w.FormPart{
									w.Field{
										Label: "Email address",
										Parts: []w.FieldPart{w.Input{Name: "address", Placeholder: "name@example.org", Label: "Email address", Focus: true}},
										Width: w.FieldLG,
									},
									w.Field{
										Label: "Label",
										Parts: []w.FieldPart{
											w.Input{Name: "label", Placeholder: "from the address", Label: "Label"},
											w.FieldHint{Parts: []w.Inline{w.Text("How this mailbox is named in the rail.")}},
										},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Colour",
										Parts: []w.FieldPart{
											w.Swatches{Colours: []string{"#4A6B52", "#3F6E8C", "#6B4E7A", "#A05A2C", "#8C6239", "#9A9280"}, Name: "colour"},
										},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Password",
										Parts: []w.FieldPart{w.Input{Kind: w.InputPassword, Name: "password", Label: "Password"}},
										Width: w.FieldMD,
									},
								},
								Fields:  []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
								ID:      "mailbox",
								Action:  "/app/settings/mailboxes/new",
								Variant: w.FormFlush,
							},
							w.FormFoot{
								Items: []w.FormFootPart{
									w.Button{Label: "Connect", Kind: w.ButtonPrimary, Form: "mailbox"},
									w.Button{Label: "Test only", Form: "mailbox", To: "/app/settings/mailboxes/new/test"},
									w.Button{Label: "Cancel", Href: "/app/settings/connections"},
								},
								Variant: w.FormFootFlush,
							},
						},
						Variant: w.Dialog540,
					},
				},
			},
		},
	}
}

// Mailbox36 is frame «Подключение · сервер отказал во входе» (s-mailbox-36).
func Mailbox36() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{Items: []w.NavItem{
					{Icon: "back", Label: "Back to app", Href: "#"}}, Sections: true},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Settings"},
						w.Nav{
							Items: []w.NavItem{
								{Icon: "user", Label: "Account", Href: "#"},
								{Icon: "server", Label: "Connections", Count: &w.Num{Value: 6}, Href: "#"},
								{Icon: "file", Label: "Attachments", Href: "#"},
								{Icon: "device", Label: "New device", Href: "#"},
								{Emblem: &w.Emblem{Symbol: "davloom"}, Label: "davloom", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "archive", Label: "Backup", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "link", Label: "Published links", Count: &w.Num{Value: 2}, Href: "#"},
								{Icon: "theme", Label: "Appearance", Href: "#"},
							},
							On: 2,
						},
					},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.RailStatus{
							Text:   "davloom · running · 3 devices",
							Detail: w.Dim{Parts: []w.Inline{w.Text("Last response "), w.Mono{Text: "2026-08-16 09:41"}}, Size: w.Dim11},
						},
						w.RailStatus{
							Text: "Backups are running",
							Detail: w.Dim{
								Parts: []w.Inline{
									w.Text("Last backup "),
									w.Mono{Text: "2026-08-16 03:10"},
									w.Text(" · "),
									w.Hint{Text: "verified", Title: "The archive was read back from the destination and the checksum matched"},
								},
								Size: w.Dim11,
							},
						},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Dialog{
						Items: []w.DialogPart{
							w.Head{
								Title: &w.HeadTitle{Text: "Connect a mailbox"},
								Subs: []w.HeadSub{
									w.HeadSub{
										Parts: []w.HeadSubPart{w.Text("Read it and write from it over IMAP and SMTP. Letters stay on your mail server.")},
									},
								},
							},
							w.Msg{
								Parts: []w.MsgPart{w.Strong("Could not connect."), w.Text(" Nothing was saved.")},
								Tone:  w.MsgAlert,
								Space: w.MsgFlush,
							},
							w.Form{
								Items: []w.FormPart{
									w.Field{
										Label: "Email address",
										Parts: []w.FieldPart{w.Input{Name: "address", Value: "m.yenuchenko@office.example", Label: "Email address"}},
										Width: w.FieldLG,
									},
									w.Field{
										Label: "Label",
										Parts: []w.FieldPart{
											w.Input{Name: "label", Value: "office", Label: "Label"},
											w.FieldHint{Parts: []w.Inline{w.Text("How this mailbox is named in the rail: «office · Inbox».")}},
										},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Colour",
										Parts: []w.FieldPart{
											w.Swatches{
												Colours: []string{"#4A6B52", "#3F6E8C", "#6B4E7A", "#A05A2C", "#8C6239", "#9A9280"},
												On:      1,
												Name:    "colour",
											},
										},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Password",
										Parts: []w.FieldPart{
											w.Input{Kind: w.InputPassword, Name: "password", Label: "Password", Focus: true, Error: true},
											w.FieldHint{Parts: []w.Inline{w.Text("The server refused the login and password.")}, Variant: w.HintDanger},
										},
										Width: w.FieldMD,
									},
									w.FieldSet{
										Rubric: w.Rubric{Text: "Servers", Items: []w.RubricPart{w.Badge{Label: "found", Tone: w.BadgeLinked}}},
										Items: []w.FieldSetPart{
											w.Diag{
												Text:  "[srv]   _imaps._tcp.office.example  → mail.office.example:993\n[imap]  mail.office.example:993  TLS · certificate matches\n        LOGIN → NO [AUTHENTICATIONFAILED] Authentication failed\n[smtp]  not asked: the step before did not pass",
												Place: w.Grown,
											},
											w.Button{Label: "Enter servers by hand", Small: true, Href: "/app/settings/mailboxes/new?servers=manual"},
										},
									},
								},
								Fields:  []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
								ID:      "mailbox",
								Action:  "/app/settings/mailboxes/new",
								Variant: w.FormFlush,
							},
							w.FormFoot{
								Items: []w.FormFootPart{
									w.Button{Label: "Connect", Kind: w.ButtonPrimary, Form: "mailbox"},
									w.Button{Label: "Test only", Form: "mailbox", To: "/app/settings/mailboxes/new/test"},
									w.Button{Label: "Cancel", Href: "/app/settings/connections"},
								},
								Variant: w.FormFootFlush,
							},
						},
						Variant: w.Dialog540,
					},
				},
			},
		},
	}
}

// Mailbox34 is frame «Подключить почтовый ящик · серверы руками» (s-mailbox-34).
func Mailbox34() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{Items: []w.NavItem{
					{Icon: "back", Label: "Back to app", Href: "#"}}, Sections: true},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Settings"},
						w.Nav{
							Items: []w.NavItem{
								{Icon: "user", Label: "Account", Href: "#"},
								{Icon: "server", Label: "Connections", Count: &w.Num{Value: 6}, Href: "#"},
								{Icon: "file", Label: "Attachments", Href: "#"},
								{Icon: "device", Label: "New device", Href: "#"},
								{Emblem: &w.Emblem{Symbol: "davloom"}, Label: "davloom", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "archive", Label: "Backup", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "link", Label: "Published links", Count: &w.Num{Value: 2}, Href: "#"},
								{Icon: "theme", Label: "Appearance", Href: "#"},
							},
							On: 2,
						},
					},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.RailStatus{
							Text:   "davloom · running · 3 devices",
							Detail: w.Dim{Parts: []w.Inline{w.Text("Last response "), w.Mono{Text: "2026-08-16 09:41"}}, Size: w.Dim11},
						},
						w.RailStatus{
							Text: "Backups are running",
							Detail: w.Dim{
								Parts: []w.Inline{
									w.Text("Last backup "),
									w.Mono{Text: "2026-08-16 03:10"},
									w.Text(" · "),
									w.Hint{Text: "verified", Title: "The archive was read back from the destination and the checksum matched"},
								},
								Size: w.Dim11,
							},
						},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Dialog{
						Items: []w.DialogPart{
							w.Head{
								Title: &w.HeadTitle{Text: "Connect a mailbox"},
								Subs: []w.HeadSub{
									w.HeadSub{
										Parts: []w.HeadSubPart{w.Text("Read it and write from it over IMAP and SMTP. Letters stay on your mail server.")},
									},
								},
							},
							w.Form{
								Items: []w.FormPart{
									w.Field{
										Label: "Email address",
										Parts: []w.FieldPart{w.Input{Name: "address", Value: "mix.letters@yandex.ru", Label: "Email address"}},
										Width: w.FieldLG,
									},
									w.Field{
										Label: "Label",
										Parts: []w.FieldPart{
											w.Input{Name: "label", Value: "yandex", Label: "Label"},
											w.FieldHint{Parts: []w.Inline{w.Text("How this mailbox is named in the rail: «yandex · Inbox».")}},
										},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Colour",
										Parts: []w.FieldPart{
											w.Swatches{
												Colours: []string{"#4A6B52", "#3F6E8C", "#6B4E7A", "#A05A2C", "#8C6239", "#9A9280"},
												On:      2,
												Name:    "colour",
											},
										},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "App password",
										Parts: []w.FieldPart{w.Input{Kind: w.InputPassword, Name: "password", Value: "xxxxxxxxxxxxxxxx", Label: "App password"}},
										Width: w.FieldMD,
									},
									w.FieldSet{
										Rubric: w.Rubric{Text: "Servers"},
										Items: []w.FieldSetPart{
											w.Field{
												Label: "IMAP server",
												Parts: []w.FieldPart{w.Input{Name: "imap.host", Value: "imap.yandex.ru", Label: "IMAP server", Mono: true, Focus: true}},
												Width: w.FieldLG,
											},
											w.Field{
												Label: "Port",
												Parts: []w.FieldPart{w.Input{Name: "imap.port", Value: "993", Label: "IMAP port", Mono: true}},
												Width: w.FieldXS,
											},
											w.Field{
												Label: "SMTP server",
												Parts: []w.FieldPart{w.Input{Name: "smtp.host", Value: "smtp.yandex.ru", Label: "SMTP server", Mono: true}},
												Width: w.FieldLG,
											},
											w.Field{
												Label: "Port",
												Parts: []w.FieldPart{w.Input{Name: "smtp.port", Value: "465", Label: "SMTP port", Mono: true}},
												Width: w.FieldXS,
											},
											w.Field{
												Parts: []w.FieldPart{
													w.FieldHint{
														Parts: []w.Inline{
															w.Text("993 and 465 use TLS from the start; 143 and 587 turn to it by STARTTLS. Carrel does not connect without TLS."),
														},
														Variant: w.HintColumn,
													},
												},
												Place: w.Grown,
											},
											w.Button{Label: "Find servers by the address", Small: true, Href: "/app/settings/mailboxes/new"},
										},
									},
								},
								Fields:  []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
								ID:      "mailbox",
								Action:  "/app/settings/mailboxes/new",
								Variant: w.FormFlush,
							},
							w.FormFoot{
								Items: []w.FormFootPart{
									w.Button{Label: "Connect", Kind: w.ButtonPrimary, Form: "mailbox"},
									w.Button{Label: "Test only", Form: "mailbox", To: "/app/settings/mailboxes/new/test"},
									w.Button{Label: "Cancel", Href: "/app/settings/connections"},
								},
								Variant: w.FormFootFlush,
							},
						},
						Variant: w.Dialog540,
					},
				},
			},
		},
	}
}

// Mailbox25 is frame «Подключение · чтение работает, отправка нет» (s-mailbox-25).
func Mailbox25() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{Items: []w.NavItem{
					{Icon: "back", Label: "Back to app", Href: "#"}}, Sections: true},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Settings"},
						w.Nav{
							Items: []w.NavItem{
								{Icon: "user", Label: "Account", Href: "#"},
								{Icon: "server", Label: "Connections", Count: &w.Num{Value: 6}, Href: "#"},
								{Icon: "file", Label: "Attachments", Href: "#"},
								{Icon: "device", Label: "New device", Href: "#"},
								{Emblem: &w.Emblem{Symbol: "davloom"}, Label: "davloom", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "archive", Label: "Backup", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "link", Label: "Published links", Count: &w.Num{Value: 2}, Href: "#"},
								{Icon: "theme", Label: "Appearance", Href: "#"},
							},
							On: 2,
						},
					},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.RailStatus{
							Text:   "davloom · running · 3 devices",
							Detail: w.Dim{Parts: []w.Inline{w.Text("Last response "), w.Mono{Text: "2026-08-16 09:41"}}, Size: w.Dim11},
						},
						w.RailStatus{
							Text: "Backups are running",
							Detail: w.Dim{
								Parts: []w.Inline{
									w.Text("Last backup "),
									w.Mono{Text: "2026-08-16 03:10"},
									w.Text(" · "),
									w.Hint{Text: "verified", Title: "The archive was read back from the destination and the checksum matched"},
								},
								Size: w.Dim11,
							},
						},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Dialog{
						Items: []w.DialogPart{
							w.Head{
								Title: &w.HeadTitle{Text: "Connect a mailbox"},
								Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("office · m.yenuchenko@office.example")}}},
							},
							w.Msg{
								Parts: []w.MsgPart{
									w.Strong("Saved. Reading works, sending does not:"),
									w.Text(" the server refused the password for sending."),
								},
								Tone:  w.MsgAccent,
								Space: w.MsgFlush,
							},
							w.Sec{
								Items: []w.SecPart{
									w.Rubric{Text: "What was tried"},
									w.Diag{
										Text: "[srv]   _imaps._tcp.office.example       → mail.office.example:993\n[srv]   _submissions._tcp.office.example → none\n[srv]   _submission._tcp.office.example  → mail.office.example:587\n[imap]  mail.office.example:993  TLS · certificate matches\n        LOGIN → OK · CAPABILITY IMAP4rev1 MOVE UIDPLUS SPECIAL-USE CONDSTORE\n[smtp]  mail.office.example:587  EHLO → 250 STARTTLS · SIZE 52428800\n        STARTTLS → 220 · certificate matches\n        AUTH PLAIN → 535 5.7.8 Error: authentication failed",
									},
									w.SecNote{
										Text: "Some servers keep a separate password for sending: ask whoever runs office.example. Test in Connections checks it without sending.",
									},
								},
								Flush: true,
							},
							w.FormFoot{
								Items: []w.FormFootPart{
									w.Button{Label: "Done", Kind: w.ButtonPrimary, Href: "/app/settings/connections"},
									w.Button{Label: "Enter servers by hand", Href: "/app/settings/mailboxes/office/edit?servers=manual"},
									w.Button{Label: "Change the password", Href: "/app/settings/mailboxes/office/edit"},
								},
								Variant: w.FormFootFlush,
							},
						},
						Variant: w.Dialog560,
					},
				},
			},
		},
	}
}

// Mailbox26 is frame «Настройки · подключения с ящиками» (s-mailbox-26).
func Mailbox26() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{Items: []w.NavItem{
					{Icon: "back", Label: "Back to app", Href: "#"}}, Sections: true},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Settings"},
						w.Nav{
							Items: []w.NavItem{
								{Icon: "user", Label: "Account", Href: "#"},
								{Icon: "server", Label: "Connections", Count: &w.Num{Value: 6}, Href: "#"},
								{Icon: "file", Label: "Attachments", Href: "#"},
								{Icon: "device", Label: "New device", Href: "#"},
								{Emblem: &w.Emblem{Symbol: "davloom"}, Label: "davloom", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "archive", Label: "Backup", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "link", Label: "Published links", Count: &w.Num{Value: 2}, Href: "#"},
								{Icon: "theme", Label: "Appearance", Href: "#"},
							},
							On: 2,
						},
					},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.RailStatus{
							Text:   "davloom · running · 3 devices",
							Detail: w.Dim{Parts: []w.Inline{w.Text("Last response "), w.Mono{Text: "2026-08-16 09:41"}}, Size: w.Dim11},
						},
						w.RailStatus{
							Text: "Backups are running",
							Detail: w.Dim{
								Parts: []w.Inline{
									w.Text("Last backup "),
									w.Mono{Text: "2026-08-16 03:10"},
									w.Text(" · "),
									w.Hint{Text: "verified", Title: "The archive was read back from the destination and the checksum matched"},
								},
								Size: w.Dim11,
							},
						},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Text: "Connections"},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Text("Signed in as "),
									w.Strong("mix"),
									w.Text(" · 4 servers · 2 mailboxes · 16 collections · 2 subscriptions"),
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Connect account", Icon: "plus", Kind: w.ButtonPrimary},
								w.Button{Label: "Connect a mailbox", Icon: "mail"},
								w.Button{Label: "Subscribe to a feed", Icon: "link"},
							},
						},
					},
					w.PostForm{
						ID:     "conn-picks",
						Action: "/app/settings/connections?op=pick",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
					},
					w.PostForm{
						ID:     "sentcopy-home",
						Action: "/app/settings/mailboxes/home/sentcopy",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
					},
					w.MainResults{
						Items: []w.ResultsPart{
							w.Rubric{
								Text:    "DAV servers",
								Items:   []w.RubricPart{w.Mono{Text: "4", Variant: w.MonoTight}},
								Variant: w.RubricSplit,
							},
							w.Card{
								Items: []w.CardPart{
									w.Rubric{
										Text: "nextcloud",
										Items: []w.RubricPart{
											w.Line{
												Items: []w.LinePart{
													w.Button{Label: "New collection", Icon: "plus", Small: true},
													w.Button{Label: "Show password", Small: true},
													w.Button{Label: "Test", Small: true},
													w.Button{
														Label: "Update collection list",
														Small: true,
														Form:  "conn-picks",
														To:    "/app/settings/connections?op=rediscover&account=nextcloud",
													},
													w.Button{Label: "Edit", Icon: "pencil", Small: true},
													w.Button{Label: "Disconnect", Kind: w.ButtonDanger, Small: true},
												},
												Gap: w.LineGapNormal,
											},
										},
									},
									w.Mono{
										Text:    "https://cloud.example.org/remote.php/dav/ · mix · last answer 2 min ago",
										Form:    w.MonoLine,
										Variant: w.Mono11_5Dusty,
									},
									w.Table{
										Cols: []w.TableCol{
											{Width: w.ColTickSmall},
											{Label: "Collection"},
											{Label: "What is in it", Rank: w.Rank3},
											{Label: "Objects", Width: w.ColNum, Rank: w.Rank4},
											{Label: "Changed on the server", Width: w.ColChanged, Main: true},
											{Width: w.ColMenu},
										},
										Rows: []w.TableRow{
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "nextcloud|lichnyj"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#4A6B52"}, Name: "Личный"}}},
													{Parts: []w.CellPart{w.Text("calendar")}, Mono: true},
													{Parts: []w.CellPart{w.Text("5")}, Mono: true},
													{Parts: []w.CellPart{w.Text("3 h ago")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "nextcloud|dela"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#4A6B52"}, Name: "Дела"}}},
													{Parts: []w.CellPart{w.Text("tasks")}, Mono: true},
													{Parts: []w.CellPart{w.Text("4")}, Mono: true},
													{Parts: []w.CellPart{w.Text("20 min ago")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "nextcloud|rabota"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#3F6E8C"}, Name: "Работа"}}},
													{Parts: []w.CellPart{w.Text("calendar · tasks")}, Mono: true},
													{Parts: []w.CellPart{w.Text("6")}, Mono: true},
													{Parts: []w.CellPart{w.Text("yesterday")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
											{
												Cells: []w.TableCell{
													{
														Pick: ptr(w.TickedOff),
														Send: w.Send{Form: "conn-picks", Name: "pick", Value: "nextcloud|dni-rozhdeniya"},
													},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#A05A2C"}, Name: "Дни рождения"}}},
													{Parts: []w.CellPart{w.Text("calendar")}, Mono: true},
													{Parts: []w.CellPart{w.Text("1")}, Mono: true},
													{Parts: []w.CellPart{w.Text("12 August")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
												State: w.RowOff,
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "nextcloud|zapisi"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#4A6B52"}, Name: "Записи"}}},
													{Parts: []w.CellPart{w.Text("journal")}, Mono: true},
													{Parts: []w.CellPart{w.Text("16")}, Mono: true},
													{Parts: []w.CellPart{w.Text("2 h ago")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "nextcloud|dnevnik"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#6B4E7A"}, Name: "Дневник"}}},
													{Parts: []w.CellPart{w.Text("journal")}, Mono: true},
													{Parts: []w.CellPart{w.Text("3")}, Mono: true},
													{Parts: []w.CellPart{w.Text("5 d ago")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
											{
												Cells: []w.TableCell{
													{
														Pick: ptr(w.TickedOff),
														Send: w.Send{Form: "conn-picks", Name: "pick", Value: "nextcloud|zapiski-obshchie"},
													},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#3F6E8C"}, Name: "Общие с семьёй"}}},
													{Parts: []w.CellPart{w.Text("journal "), w.Badge{Label: "ro"}}, Mono: true},
													{Parts: []w.CellPart{w.Text("2")}, Mono: true},
													{Parts: []w.CellPart{w.Text("10 August")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
												State: w.RowOff,
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "nextcloud|kontakty"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#4A6B52"}, Name: "Контакты"}}},
													{Parts: []w.CellPart{w.Text("address book")}, Mono: true},
													{Parts: []w.CellPart{w.Text("6")}, Mono: true},
													{Parts: []w.CellPart{w.Text("4 d ago")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "nextcloud|arhiv"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#A05A2C"}, Name: "Архив"}}},
													{Parts: []w.CellPart{w.Text("address book")}, Mono: true},
													{Parts: []w.CellPart{w.Text("2")}, Mono: true},
													{Parts: []w.CellPart{w.Text("28 July")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "nextcloud|files"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#3F6E8C"}, Name: "Files"}}},
													{Parts: []w.CellPart{w.Text("files")}, Mono: true},
													{Parts: []w.CellPart{w.Text("1")}, Mono: true},
													{Parts: []w.CellPart{w.Text("6 d ago")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
										},
									},
								},
							},
							w.Card{
								Items: []w.CardPart{
									w.Rubric{
										Text: "radicale · vps",
										Items: []w.RubricPart{
											w.Line{
												Items: []w.LinePart{
													w.Button{Label: "New collection", Icon: "plus", Small: true},
													w.Button{Label: "Show password", Small: true},
													w.Button{Label: "Test", Small: true},
													w.Button{
														Label: "Update collection list",
														Small: true,
														Form:  "conn-picks",
														To:    "/app/settings/connections?op=rediscover&account=radicale",
													},
													w.Button{Label: "Edit", Icon: "pencil", Small: true},
													w.Button{Label: "Disconnect", Kind: w.ButtonDanger, Small: true},
												},
												Gap: w.LineGapNormal,
											},
										},
									},
									w.Mono{
										Text:    "https://dav.vps.example/radicale/ · mix · last answer 4 min ago",
										Form:    w.MonoLine,
										Variant: w.Mono11_5Dusty,
									},
									w.Table{
										Cols: []w.TableCol{
											{Width: w.ColTickSmall},
											{Label: "Collection"},
											{Label: "What is in it", Rank: w.Rank3},
											{Label: "Objects", Width: w.ColNum, Rank: w.Rank4},
											{Label: "Changed on the server", Width: w.ColChanged, Main: true},
											{Width: w.ColMenu},
										},
										Rows: []w.TableRow{
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "radicale|proekty"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#6B4E7A"}, Name: "Проекты"}}},
													{Parts: []w.CellPart{w.Text("calendar")}, Mono: true},
													{Parts: []w.CellPart{w.Text("2")}, Mono: true},
													{Parts: []w.CellPart{w.Text("1 h ago")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "radicale|dezhurstva"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#8C6239"}, Name: "Дежурства"}}},
													{Parts: []w.CellPart{w.Text("calendar")}, Mono: true},
													{Parts: []w.CellPart{w.Text("1")}, Mono: true},
													{Parts: []w.CellPart{w.Text("yesterday")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "radicale|komanda"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#6B4E7A"}, Name: "Команда"}}},
													{Parts: []w.CellPart{w.Text("address book "), w.Badge{Label: "ro"}}, Mono: true},
													{Parts: []w.CellPart{w.Text("2")}, Mono: true},
													{Parts: []w.CellPart{w.Text("6 d ago")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOff), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "radicale|rassylki"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#6B4E7A"}, Name: "Рассылки"}}},
													{Parts: []w.CellPart{w.Text("address book")}, Mono: true},
													{Parts: []w.CellPart{w.Text("0")}, Mono: true},
													{Parts: []w.CellPart{w.Text("3 August")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
												State: w.RowOff,
											},
										},
									},
								},
							},
							w.Card{
								Items: []w.CardPart{
									w.Rubric{
										Text: "baikal",
										Items: []w.RubricPart{
											w.Line{
												Items: []w.LinePart{
													w.Button{Label: "Show password", Small: true},
													w.Button{Label: "Test again", Small: true},
													w.Button{Label: "Edit", Icon: "pencil", Small: true},
													w.Button{Label: "Disconnect", Kind: w.ButtonDanger, Small: true},
												},
												Gap: w.LineGapNormal,
											},
										},
										Variant: w.RubricDanger,
									},
									w.Mono{
										Text:    "https://dav.office.example/dav.php/ · m.yenuchenko · last answer refused",
										Form:    w.MonoLine,
										Variant: w.Mono11_5DustyGap,
									},
									w.Diag{
										Text: "[well-known]  GET /.well-known/caldav → 404\n[base]        PROPFIND /dav.php/ → 401 Unauthorized\n              WWW-Authenticate: Basic realm=\"BaikalDAV\"\n[principal]   не запрашивался: предыдущий шаг не прошёл",
									},
									w.CardText{
										Kind: w.CardAlertText,
										Parts: []w.CardTextPart{
											w.Text("The server refused the password. It may have been changed on the server: the one Carrel saved no longer fits."),
										},
									},
								},
								Variant: w.CardAlert,
							},
							w.Card{
								Items: []w.CardPart{
									w.Rubric{
										Text: "sftpgo · vps",
										Items: []w.RubricPart{
											w.Line{
												Items: []w.LinePart{
													w.Button{Label: "Show password", Small: true},
													w.Button{Label: "Test", Small: true},
													w.Button{
														Label: "Update collection list",
														Small: true,
														Form:  "conn-picks",
														To:    "/app/settings/connections?op=rediscover&account=sftpgo",
													},
													w.Button{Label: "Edit", Icon: "pencil", Small: true},
													w.Button{Label: "Disconnect", Kind: w.ButtonDanger, Small: true},
												},
												Gap: w.LineGapNormal,
											},
										},
									},
									w.Mono{
										Text:    "https://files.example.org/dav/ · mix · plain WebDAV, no principal · last answer 5 min ago",
										Form:    w.MonoLine,
										Variant: w.Mono11_5Dusty,
									},
									w.Table{
										Cols: []w.TableCol{
											{Width: w.ColTickSmall},
											{Label: "Collection"},
											{Label: "What is in it", Rank: w.Rank3},
											{Label: "Objects", Width: w.ColNum, Rank: w.Rank4},
											{Label: "Changed on the server", Width: w.ColChanged, Main: true},
											{Width: w.ColMenu},
										},
										Rows: []w.TableRow{
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "sftpgo|files"}},
													{Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#4A6B52"}, Name: "Files"}}},
													{Parts: []w.CellPart{w.Text("files")}, Mono: true},
													{Parts: []w.CellPart{w.Text("12")}, Mono: true},
													{Parts: []w.CellPart{w.Text("5 min ago")}, Mono: true},
													{
														Parts: []w.CellPart{w.Button{Icon: "dots", Small: true, Variant: w.ButtonPadX3, Title: "More"}},
														Acts:  true,
													},
												},
											},
										},
									},
								},
							},
							w.Rubric{
								Text:    "Mailboxes",
								Items:   []w.RubricPart{w.Mono{Text: "2", Variant: w.MonoTight}},
								Variant: w.RubricSplit,
							},
							w.Card{
								Items: []w.CardPart{
									w.Rubric{
										Text: "",
										Items: []w.RubricPart{
											w.Line{
												Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
												Gap:   w.LineGapNormal,
											},
											w.Line{
												Items: []w.LinePart{
													w.Button{Label: "Show password", Small: true},
													w.Button{Label: "Test", Small: true},
													w.Button{Label: "Edit", Icon: "pencil", Small: true},
													w.Button{Label: "Disconnect", Kind: w.ButtonDanger, Small: true},
												},
												Gap: w.LineGapNormal,
											},
										},
									},
									w.Mono{
										Text:    "mix@home.example · IMAP mail.home.example:993 · SMTP mail.home.example:465 · up to 25 MB · last answer 1 min ago",
										Form:    w.MonoLine,
										Variant: w.Mono11_5Dusty,
									},
									w.Table{
										Cols: []w.TableCol{
											{Label: "Role"},
											{Label: "Folder on the server", Main: true},
											{Label: "How it was found", Rank: w.Rank3},
											{Width: w.ColMenu},
										},
										Rows: []w.TableRow{
											{
												Cells: []w.TableCell{
													{Parts: []w.CellPart{w.TableFile{Icon: "send", Name: "Sent"}}},
													{Parts: []w.CellPart{w.Text("Sent")}, Mono: true},
													{Parts: []w.CellPart{w.Text("announced by the server")}, Dim: true},
													{Parts: []w.CellPart{w.Button{Label: "Change", Small: true}}, Acts: true},
												},
											},
											{
												Cells: []w.TableCell{
													{Parts: []w.CellPart{w.TableFile{Icon: "pencil", Name: "Drafts"}}},
													{Parts: []w.CellPart{w.Text("Drafts")}, Mono: true},
													{Parts: []w.CellPart{w.Text("announced by the server")}, Dim: true},
													{Parts: []w.CellPart{w.Button{Label: "Change", Small: true}}, Acts: true},
												},
											},
											{
												Cells: []w.TableCell{
													{Parts: []w.CellPart{w.TableFile{Icon: "archive", Name: "Archive"}}},
													{Parts: []w.CellPart{w.Text("Архив")}, Mono: true},
													{Parts: []w.CellPart{w.Text("you chose it")}, Dim: true},
													{Parts: []w.CellPart{w.Button{Label: "Change", Small: true}}, Acts: true},
												},
											},
											{
												Cells: []w.TableCell{
													{Parts: []w.CellPart{w.TableFile{Icon: "spam", Name: "Spam"}}},
													{Parts: []w.CellPart{w.Text("Junk")}, Mono: true},
													{Parts: []w.CellPart{w.Text("you chose it")}, Dim: true},
													{Parts: []w.CellPart{w.Button{Label: "Change", Small: true}}, Acts: true},
												},
											},
											{
												Cells: []w.TableCell{
													{Parts: []w.CellPart{w.TableFile{Icon: "trash", Name: "Trash"}}},
													{Parts: []w.CellPart{w.Text("Trash")}, Mono: true},
													{Parts: []w.CellPart{w.Text("announced by the server")}, Dim: true},
													{Parts: []w.CellPart{w.Button{Label: "Change", Small: true}}, Acts: true},
												},
											},
										},
									},
									w.CardRow{
										Kind: w.CardFoot,
										Items: []w.CardRowPart{
											w.Check{
												Parts: []w.CheckPart{w.Text("The server puts a copy of sent letters into Sent itself")},
												Send:  w.Send{Form: "sentcopy-home", Name: "sentCopy", Value: "on"},
											},
										},
									},
								},
							},
							w.Card{
								Items: []w.CardPart{
									w.Rubric{
										Text: "",
										Items: []w.RubricPart{
											w.Line{
												Items: []w.LinePart{
													w.Mark{Colour: "#3F6E8C", Size: w.MarkH11},
													w.Text("office "),
													w.Badge{Label: "sending does not work", Tone: w.BadgeAlert},
												},
												Gap: w.LineGapNormal,
											},
											w.Line{
												Items: []w.LinePart{
													w.Button{Label: "Show password", Small: true},
													w.Button{Label: "Test again", Small: true},
													w.Button{Label: "Edit", Icon: "pencil", Small: true},
													w.Button{Label: "Disconnect", Kind: w.ButtonDanger, Small: true},
												},
												Gap: w.LineGapNormal,
											},
										},
										Variant: w.RubricDanger,
									},
									w.Mono{
										Text:    "m.yenuchenko@office.example · IMAP mail.office.example:993 · SMTP mail.office.example:587 · reading works",
										Form:    w.MonoLine,
										Variant: w.Mono11_5DustyGap,
									},
									w.Diag{
										Text: "[smtp]  mail.office.example:587  EHLO → 250 · STARTTLS → 220\n        AUTH PLAIN → 535 5.7.8 Error: authentication failed",
									},
									w.CardText{Kind: w.CardAlertText, Parts: []w.CardTextPart{w.Text("In «From» it stays off until Test passes.")}},
								},
								Variant: w.CardAlert,
							},
							w.Rubric{
								Text:    "Subscriptions · external, read-only",
								Items:   []w.RubricPart{w.Mono{Text: "2", Variant: w.MonoTight}},
								Variant: w.RubricSplit,
							},
							w.Card{
								Items: []w.CardPart{
									w.Rubric{
										Text: "Праздники РФ",
										Items: []w.RubricPart{
											w.Badge{Label: "feed"},
											w.Line{
												Items: []w.LinePart{
													w.Button{Label: "Check", Small: true},
													w.Button{Label: "Edit", Icon: "pencil", Small: true},
													w.Button{Label: "Unsubscribe", Kind: w.ButtonDanger, Small: true},
												},
												Gap: w.LineGapNormal,
											},
										},
									},
									w.Mono{
										Text:    "https://feeds.example/ru-holidays.ics · no password · read 2 min ago · 34 KB · 0.4 s",
										Form:    w.MonoLine,
										Variant: w.Mono11_5Dusty,
									},
									w.Table{
										Cols: []w.TableCol{
											{Width: w.ColTickSmall},
											{Label: "Lands in"},
											{Label: "Objects", Width: w.ColNum, Rank: w.Rank3, Main: true},
											{Label: "Changed on the server", Width: w.ColChanged, Rank: w.Rank4},
										},
										Rows: []w.TableRow{
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOn), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "ru-holidays|calendar"}},
													{
														Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#8C6239", Kind: w.MarkExternal}, Name: "Calendar"}},
													},
													{Parts: []w.CellPart{w.Text("3")}, Mono: true},
													{Parts: []w.CellPart{w.Text("yesterday")}, Mono: true, Rows: 2},
												},
											},
											{
												Cells: []w.TableCell{
													{Pick: ptr(w.TickedOff), Send: w.Send{Form: "conn-picks", Name: "pick", Value: "ru-holidays|tasks"}},
													{
														Parts: []w.CellPart{w.TableFile{Mark: &w.Mark{Colour: "#8C6239", Kind: w.MarkExternal}, Name: "Tasks"}},
													},
													{Parts: []w.CellPart{w.Text("2")}, Mono: true},
												},
												State: w.RowOff,
											},
										},
									},
								},
							},
							w.Card{
								Items: []w.CardPart{
									w.Rubric{
										Text: "Расписание лиги",
										Items: []w.RubricPart{
											w.Badge{Label: "feed"},
											w.Line{
												Items: []w.LinePart{
													w.Button{Label: "Show password", Small: true},
													w.Button{Label: "Check again", Small: true},
													w.Button{Label: "Edit", Icon: "pencil", Small: true},
													w.Button{Label: "Unsubscribe", Kind: w.ButtonDanger, Small: true},
												},
												Gap: w.LineGapNormal,
											},
										},
										Variant: w.RubricDanger,
									},
									w.Mono{
										Text:    "webcal://league.example/season.ics · password saved · last read yesterday",
										Form:    w.MonoLine,
										Variant: w.Mono11_5DustyGap,
									},
									w.Diag{
										Text: "[fetch]   GET /season.ics → 401 Unauthorized\n              WWW-Authenticate: Basic realm=\"league\"\n[cache]   2 events from yesterday are still shown, marked stale",
									},
									w.CardText{
										Kind: w.CardAlertText,
										Parts: []w.CardTextPart{
											w.Text("The feed asks for a password and the saved one no longer fits. A feed that stopped answering must not look like a feed with nothing in it."),
										},
									},
								},
								Variant: w.CardAlert,
							},
						},
					},
				},
			},
		},
	}
}

// Mailbox27 is frame «Ящик · правка» (s-mailbox-27).
func Mailbox27() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{Items: []w.NavItem{
					{Icon: "back", Label: "Back to app", Href: "#"}}, Sections: true},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Settings"},
						w.Nav{
							Items: []w.NavItem{
								{Icon: "user", Label: "Account", Href: "#"},
								{Icon: "server", Label: "Connections", Count: &w.Num{Value: 6}, Href: "#"},
								{Icon: "file", Label: "Attachments", Href: "#"},
								{Icon: "device", Label: "New device", Href: "#"},
								{Emblem: &w.Emblem{Symbol: "davloom"}, Label: "davloom", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "archive", Label: "Backup", Count: &w.Num{Value: 3}, Href: "#"},
								{Icon: "link", Label: "Published links", Count: &w.Num{Value: 2}, Href: "#"},
								{Icon: "theme", Label: "Appearance", Href: "#"},
							},
							On: 2,
						},
					},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.RailStatus{
							Text:   "davloom · running · 3 devices",
							Detail: w.Dim{Parts: []w.Inline{w.Text("Last response "), w.Mono{Text: "2026-08-16 09:41"}}, Size: w.Dim11},
						},
						w.RailStatus{
							Text: "Backups are running",
							Detail: w.Dim{
								Parts: []w.Inline{
									w.Text("Last backup "),
									w.Mono{Text: "2026-08-16 03:10"},
									w.Text(" · "),
									w.Hint{Text: "verified", Title: "The archive was read back from the destination and the checksum matched"},
								},
								Size: w.Dim11,
							},
						},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Dialog{
						Items: []w.DialogPart{
							w.Head{
								Title: &w.HeadTitle{Text: "home"},
								Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Mono{Text: "mix@home.example"}, w.Text(" · mailbox")}}},
							},
							w.Form{
								Items: []w.FormPart{
									w.Field{
										Label: "Label",
										Parts: []w.FieldPart{w.Input{Name: "label", Value: "home", Label: "Label"}},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Colour",
										Parts: []w.FieldPart{
											w.Swatches{
												Colours: []string{"#4A6B52", "#3F6E8C", "#6B4E7A", "#A05A2C", "#8C6239", "#9A9280"},
												On:      3,
												Name:    "colour",
											},
										},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Name in From",
										Parts: []w.FieldPart{
											w.Input{Name: "fromName", Value: "Михаил Енученко", Label: "Name in From"},
											w.FieldHint{Parts: []w.Inline{w.Text("Recipients see «Михаил Енученко <mix@home.example>».")}},
										},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Signature",
										Parts: []w.FieldPart{
											w.Area{
												Text:  "Михаил Енученко\nвёрстка и допечатная подготовка",
												Focus: true,
												Name:  "signature",
												Label: "Signature",
											},
											w.FieldHint{Parts: []w.Inline{w.Text("Under your text, above the quote. Plain text.")}},
										},
										Width: w.FieldFull,
									},
									w.Field{
										Label: "Password",
										Parts: []w.FieldPart{
											w.Input{
												Kind:        w.InputPassword,
												Name:        "password",
												Placeholder: "leave blank to keep the current one",
												Label:       "Password",
											},
										},
										Width: w.FieldMD,
									},
									w.FieldSet{
										Rubric: w.Rubric{Text: "Servers"},
										Items: []w.FieldSetPart{
											w.Diag{
												Text:  "IMAP  mail.home.example:993  TLS\nSMTP  mail.home.example:465  TLS\n      found by SRV",
												Place: w.Grown,
											},
											w.Button{
												Label: "Enter servers by hand",
												Small: true,
												Href:  "/app/settings/mailboxes/home/edit?servers=manual",
											},
										},
									},
								},
								Fields:  []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
								ID:      "mailbox",
								Action:  "/app/settings/mailboxes/home/edit",
								Variant: w.FormFlush,
							},
							w.FormFoot{
								Items: []w.FormFootPart{
									w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "mailbox"},
									w.Button{Label: "Test only", Form: "mailbox", To: "/app/settings/mailboxes/home/edit/test"},
									w.Button{Label: "Cancel", Href: "/app/settings/connections"},
								},
								Variant: w.FormFootFlush,
							},
						},
						Variant: w.Dialog560,
					},
				},
			},
		},
	}
}

// Mailbox29 is frame «Администрирование · настройки, свои ящики людей» (s-mailbox-29).
func Mailbox29() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{Items: []w.NavItem{
					{Icon: "back", Label: "Back to app", Href: "#"}}, Sections: true},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Administration"},
						w.Nav{
							Items: []w.NavItem{
								{Icon: "plus", Label: "Add users", Count: &w.Num{Value: 2}, Href: "#"},
								{Icon: "con", Label: "Users", Count: &w.Num{Value: 6}, Href: "#"},
								{Icon: "adm", Label: "Settings", Href: "#"},
								{Icon: "shield", Label: "Installation", Href: "#"},
								{Icon: "search", Label: "DAV validator", Href: "#"},
								{Icon: "dup", Label: "Key escrow", Href: "#"},
								{Icon: "clock", Label: "Audit log", Href: "#"},
							},
							On: 3,
						},
					},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.RailStatus{
							Text:   "Mail is going out",
							Detail: w.Dim{Parts: []w.Inline{w.Text("Last sent "), w.Mono{Text: "2026-08-16 09:12"}}, Size: w.Dim11},
						},
						w.RailStatus{
							Text:   "Checks passed",
							Detail: w.Dim{Parts: []w.Inline{w.Text("Last check "), w.Mono{Text: "2026-08-16 09:12"}}, Size: w.Dim11},
						},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Text: "Settings"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("Global settings and mail")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Discard", Href: "/admin/settings"},
								w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "admin-settings"},
							},
						},
					},
					w.Form{
						Items: []w.FormPart{
							w.FieldSet{
								Rubric: w.Rubric{Text: "Global"},
								Items: []w.FieldSetPart{
									w.Field{
										Label: "Invite lifetime, h",
										Parts: []w.FieldPart{w.Input{Name: "inviteTTL", Value: "72", Label: "Invite lifetime, h", Mono: true}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Idle timeout, h",
										Parts: []w.FieldPart{w.Input{Name: "idle", Value: "12", Label: "Idle timeout, h", Mono: true}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Session life, d",
										Parts: []w.FieldPart{w.Input{Name: "session", Value: "30", Label: "Session life, d", Mono: true}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Instance name",
										Parts: []w.FieldPart{w.Input{Name: "name", Value: "Carrel", Label: "Instance name"}},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Public address",
										Parts: []w.FieldPart{
											w.Input{
												Name:     "publicURL",
												Value:    "https://carrel.example",
												Label:    "Public address",
												Mono:     true,
												ReadOnly: true,
											},
											w.FieldHint{
												Parts:   []w.Inline{w.Text("Links in letters start with it. Set with CARREL_PUBLIC_URL.")},
												Variant: w.HintColumn,
											},
										},
										Width: w.FieldW580,
									},
								},
								Variant: w.FieldSetLead,
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Mail"},
								Items: []w.FieldSetPart{
									w.Field{
										Label: "Host",
										Parts: []w.FieldPart{w.Input{Name: "host", Value: "smtp.slovo.example", Label: "Host", Mono: true}},
										Width: w.FieldLG,
									},
									w.Field{
										Label: "Port",
										Parts: []w.FieldPart{w.Input{Name: "port", Value: "587", Label: "Port", Mono: true}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Encryption",
										Parts: []w.FieldPart{
											w.Pick{
												Name:    "security",
												Options: []w.PickOption{{Value: "starttls", Label: "STARTTLS", On: true}},
												Label:   "Encryption",
											},
										},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Username",
										Parts: []w.FieldPart{w.Input{Name: "username", Value: "carrel", Label: "Username"}},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Password",
										Parts: []w.FieldPart{
											w.Input{
												Kind:        w.InputPassword,
												Name:        "password",
												Placeholder: "leave blank to keep the current one",
												Label:       "Password",
											},
										},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "From address",
										Parts: []w.FieldPart{w.Input{Name: "from", Value: "carrel@slovo.example", Label: "From address"}},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "From name",
										Parts: []w.FieldPart{w.Input{Name: "fromName", Placeholder: "Carrel", Label: "From name"}},
										Width: w.FieldMD,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Letters from users", Items: []w.RubricPart{w.Badge{Label: "on"}}},
								Items: []w.FieldSetPart{
									w.Field{
										Parts: []w.FieldPart{
											w.Check{
												On:    true,
												Name:  "people",
												Value: "on",
												Parts: []w.CheckPart{w.Text("Let users send letters and links from Carrel")},
											},
											w.FieldHint{
												Parts: []w.Inline{
													w.Text("Everyone signed in may send mail through this relay, from this domain. With self-registration on, that is an open sending form."),
												},
												Variant: w.HintColumn,
											},
										},
										OwnLine: true,
										Place:   w.Grown,
									},
									w.Field{
										Label: "Sender address",
										Parts: []w.FieldPart{
											w.Seg{
												Options: []w.SegOption{
													{Label: "carrel@slovo.example", On: true, Value: "noreply"},
													{Label: "login@slovo.example", Value: "login"},
												},
												Variant: w.SegStart,
												Name:    "sender",
											},
											w.FieldHint{
												Parts: []w.Inline{
													w.Text("Your relay decides which of the two it lets out. The envelope sender stays "),
													w.Mono{Text: "carrel@slovo.example"},
													w.Text(", so SPF is unaffected; DKIM and DMARC are set up on the relay."),
												},
												Variant: w.HintColumn,
											},
										},
										Place: w.Grown,
									},
									w.Field{
										Label: "Attachment, MB",
										Parts: []w.FieldPart{w.Input{Name: "attach", Value: "2", Label: "Attachment, MB", Mono: true}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Letter, MB",
										Parts: []w.FieldPart{w.Input{Name: "letter", Value: "8", Label: "Letter, MB", Mono: true}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Recipients",
										Parts: []w.FieldPart{w.Input{Name: "recipients", Value: "10", Label: "Recipients", Mono: true}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Letters a day",
										Parts: []w.FieldPart{w.Input{Name: "perDay", Value: "50", Label: "Letters a day", Mono: true}},
										Width: w.FieldXS,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Users’ own mailboxes", Items: []w.RubricPart{w.Badge{Label: "off"}}},
								Items: []w.FieldSetPart{
									w.Field{
										Parts: []w.FieldPart{
											w.Check{
												Name:  "mailboxes",
												Value: "on",
												Parts: []w.CheckPart{w.Text("Let users connect their own mailboxes over IMAP and SMTP")},
											},
											w.FieldHint{
												Parts: []w.Inline{
													w.Text("Carrel then keeps each person’s mailbox password, usually the most valuable one they have. Their letters go through their own mail server, not the relay above."),
												},
												Variant: w.HintColumn,
											},
										},
										OwnLine: true,
										Place:   w.Grown,
									},
									w.Msg{
										Parts: []w.MsgPart{
											w.Text("When off, there is no mail anywhere in Carrel. Connected mailboxes are kept and come back when it is on again."),
										},
										Space: w.MsgFlush,
										Place: w.Grown,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Test"},
								Items: []w.FieldSetPart{
									w.Field{
										Label: "Send test message to",
										Parts: []w.FieldPart{
											w.Line{
												Items: []w.LinePart{
													w.Input{Name: "to", Value: "mix@slovo.example", Label: "Send test message to", Variant: w.InputFill},
													w.Button{Label: "Send test", To: "/admin/settings/mail-test", Submit: true},
												},
												Gap: w.LineGapNormal,
											},
										},
										Width: w.FieldLG,
									},
								},
							},
						},
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
						ID:     "admin-settings",
						Action: "/admin/settings",
					},
				},
			},
		},
	}
}

// Mailbox41 is frame «Почта · переименование папки» (s-mailbox-41).
func Mailbox41() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.Overlay{
			Body: w.OverlayBody{
				Rail: []w.OverlayRailPart{
					w.Nav{
						Items: []w.NavItem{
							{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
							{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
							{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
							{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
							{Icon: "file", Label: "Files", Href: "#"},
							{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   6,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
										Gap:   w.LineGapNormal,
									},
								},
							},
							w.Tree{
								Rows: []w.TreeRow{
									{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
									{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
									{Icon: "send", Label: "Sent"},
									{Icon: "archive", Label: "Archive"},
									{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
									{Icon: "trash", Label: "Trash"},
									{Icon: "file", Label: "Рассылки"},
									{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
								},
								On:      8,
								Variant: w.TreePadded,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
										Gap:   w.LineGapNormal,
									},
								},
							},
						},
						Failed: "no reply · 8 s",
						Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
						Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
					},
					w.RailFoot{
						Items: []w.RailFootPart{
							w.Button{Icon: "plus", Title: "New folder"},
							w.Button{Icon: "mail", Title: "Connect a mailbox"},
							w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
						},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Title: &w.HeadTitle{Text: "Стройка"},
							Subs: []w.HeadSub{
								w.HeadSub{
									Parts: []w.HeadSubPart{
										w.Text("home · "),
										w.Mono{Text: "mix@home.example"},
										w.Text(" · 2 letters · 2 unread · newest first"),
									},
								},
							},
							Acts: &w.Acts{Items: []w.ActsPart{w.Button{Label: "Write", Icon: "pencil", Kind: w.ButtonPrimary}}},
						},
						w.Bar{
							Items: []w.BarPart{
								w.Mono{Text: "Tick letters to act on them", Variant: w.MonoMuted},
								w.BarSep{},
								w.Button{Folds: true, Label: "Read", Icon: "mailopen", Title: "Mark as read", Secondary: true},
								w.Button{Folds: true, Label: "Unread", Icon: "mail", Title: "Mark as unread", Secondary: true},
								w.Button{Folds: true, Label: "Important", Icon: "flag", Title: "Mark as important", Secondary: true},
								w.Button{Folds: true, Label: "Move to", Menu: true, Icon: "move", Title: "Move to"},
								w.Button{Folds: true, Label: "Archive", Icon: "archive", Title: "Archive"},
								w.Button{Folds: true, Label: "Spam", Icon: "spam", Title: "Spam", Secondary: true},
								w.Button{Folds: true, Label: "Trash", Icon: "trash", Title: "Move to Trash"},
								w.Drop{
									Open:    true,
									Trigger: w.Button{Icon: "dots", Title: "More"},
									More:    true,
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Icon: "mailopen", Label: "Mark as read"},
											w.MenuItem{Icon: "mail", Label: "Mark as unread"},
											w.MenuItem{Icon: "flag", Label: "Mark as important"},
											w.MenuItem{Icon: "spam", Label: "Spam"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
							},
							Count: &w.BarCount{Text: "0 selected"},
							Right: &w.BarRight{
								Items: []w.BarPart{
									w.Button{
										Folds:      true,
										Label:      "Select all",
										Icon:       "selectall",
										Small:      true,
										Title:      "Select all",
										ScriptOnly: true,
									},
									w.Button{
										Folds:    true,
										Label:    "Select all",
										Icon:     "selectall",
										Small:    true,
										Href:     "/app/mail/home/stroyka?letter=2&letter=1",
										NoScript: true,
									},
								},
							},
							Variant:  w.BarSelection,
							NoScript: true,
						},
						w.List{
							Rows: []w.ListRow{
								w.MailRow{
									Ticked: w.TickedOff,
									Unread: true,
									From:   "petr@example.org",
									Topic:  "Этап 1",
									Start:  "Смета.",
									Bytes:  "72 B",
									Date:   "2026-09-20 12:00",
								},
								w.MailRow{
									Ticked: w.TickedOff,
									Unread: true,
									From:   "petr@example.org",
									Topic:  "Этап 0",
									Start:  "Смета.",
									Bytes:  "72 B",
									Date:   "2026-09-20 12:00",
								},
							},
						},
					},
				},
				Height: w.ShellHeight560,
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					Action: "/app/mail/rename?mailbox=home&folder=stroyka",
					Icon:   "pencil",
					Title:  "Rename folder",
					Head:   []w.SheetHeadPart{w.Dim{Parts: []w.Inline{w.Text("home")}, Size: w.Dim11_5, Variant: w.DimWrap, Place: w.Pushed}},
					Body: []w.SheetPart{
						w.Field{
							Label: "Name",
							Parts: []w.FieldPart{w.Input{Name: "name", Value: "Стройка", Label: "Name", Focus: true}},
							Width: w.FieldW100,
						},
						w.Msg{Parts: []w.MsgPart{w.Text("Letters stay in it: only the name changes.")}, Space: w.MsgFlush},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Rename", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Enter"},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel", Href: "/app/mail/home/stroyka"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
					Width: w.SheetWidth480,
				},
				Pad: w.ScrimPad26,
			},
		},
	}
}

// Mailbox42 is frame «Почта · удаление папки» (s-mailbox-42).
func Mailbox42() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.Overlay{
			Body: w.OverlayBody{
				Rail: []w.OverlayRailPart{
					w.Nav{
						Items: []w.NavItem{
							{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
							{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
							{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
							{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
							{Icon: "file", Label: "Files", Href: "#"},
							{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   6,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
										Gap:   w.LineGapNormal,
									},
								},
							},
							w.Tree{
								Rows: []w.TreeRow{
									{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
									{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
									{Icon: "send", Label: "Sent"},
									{Icon: "archive", Label: "Archive"},
									{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
									{Icon: "trash", Label: "Trash"},
									{Icon: "file", Label: "Рассылки"},
									{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
								},
								On:      8,
								Variant: w.TreePadded,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
										Gap:   w.LineGapNormal,
									},
								},
							},
						},
						Failed: "no reply · 8 s",
						Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
						Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
					},
					w.RailFoot{
						Items: []w.RailFootPart{
							w.Button{Icon: "plus", Title: "New folder"},
							w.Button{Icon: "mail", Title: "Connect a mailbox"},
							w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
						},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Title: &w.HeadTitle{Text: "Стройка"},
							Subs: []w.HeadSub{
								w.HeadSub{
									Parts: []w.HeadSubPart{
										w.Text("home · "),
										w.Mono{Text: "mix@home.example"},
										w.Text(" · 2 letters · 2 unread · newest first"),
									},
								},
							},
							Acts: &w.Acts{Items: []w.ActsPart{w.Button{Label: "Write", Icon: "pencil", Kind: w.ButtonPrimary}}},
						},
						w.Bar{
							Items: []w.BarPart{
								w.Mono{Text: "Tick letters to act on them", Variant: w.MonoMuted},
								w.BarSep{},
								w.Button{Folds: true, Label: "Read", Icon: "mailopen", Title: "Mark as read", Secondary: true},
								w.Button{Folds: true, Label: "Unread", Icon: "mail", Title: "Mark as unread", Secondary: true},
								w.Button{Folds: true, Label: "Important", Icon: "flag", Title: "Mark as important", Secondary: true},
								w.Button{Folds: true, Label: "Move to", Menu: true, Icon: "move", Title: "Move to"},
								w.Button{Folds: true, Label: "Archive", Icon: "archive", Title: "Archive"},
								w.Button{Folds: true, Label: "Spam", Icon: "spam", Title: "Spam", Secondary: true},
								w.Button{Folds: true, Label: "Trash", Icon: "trash", Title: "Move to Trash"},
								w.Drop{
									Open:    true,
									Trigger: w.Button{Icon: "dots", Title: "More"},
									More:    true,
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Icon: "mailopen", Label: "Mark as read"},
											w.MenuItem{Icon: "mail", Label: "Mark as unread"},
											w.MenuItem{Icon: "flag", Label: "Mark as important"},
											w.MenuItem{Icon: "spam", Label: "Spam"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
							},
							Count: &w.BarCount{Text: "0 selected"},
							Right: &w.BarRight{
								Items: []w.BarPart{
									w.Button{
										Folds:      true,
										Label:      "Select all",
										Icon:       "selectall",
										Small:      true,
										Title:      "Select all",
										ScriptOnly: true,
									},
									w.Button{
										Folds:    true,
										Label:    "Select all",
										Icon:     "selectall",
										Small:    true,
										Href:     "/app/mail/home/stroyka?letter=2&letter=1",
										NoScript: true,
									},
								},
							},
							Variant:  w.BarSelection,
							NoScript: true,
						},
						w.List{
							Rows: []w.ListRow{
								w.MailRow{
									Ticked: w.TickedOff,
									Unread: true,
									From:   "petr@example.org",
									Topic:  "Этап 1",
									Start:  "Смета.",
									Bytes:  "72 B",
									Date:   "2026-09-20 12:00",
								},
								w.MailRow{
									Ticked: w.TickedOff,
									Unread: true,
									From:   "petr@example.org",
									Topic:  "Этап 0",
									Start:  "Смета.",
									Bytes:  "72 B",
									Date:   "2026-09-20 12:00",
								},
							},
						},
					},
				},
				Height: w.ShellHeight560,
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					Action: "/app/mail/delete?mailbox=home&folder=stroyka",
					Icon:   "trash",
					Tone:   w.SheetIconDanger,
					Title:  "Delete folder",
					Head: []w.SheetHeadPart{
						w.Dim{Parts: []w.Inline{w.Text("home / Стройка")}, Size: w.Dim11_5, Variant: w.DimWrap, Place: w.Pushed},
					},
					Body: []w.SheetPart{
						w.Msg{
							Parts: []w.MsgPart{w.Text("2 letters go with it. Carrel keeps no copy: this cannot be undone.")},
							Tone:  w.MsgAlert,
							Space: w.MsgFlush,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Delete folder", Kind: w.ButtonDangerSolid, Submit: true},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel", Href: "/app/mail/home/stroyka"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
					Width: w.SheetWidth480,
				},
				Pad: w.ScrimPad26,
			},
		},
	}
}

// Mailbox49 is frame «Почта · удаление папки · отказ» (s-mailbox-49).
func Mailbox49() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.ShellBody{
			Rail: []w.RailPart{
				w.Nav{
					Items: []w.NavItem{
						{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
						{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
						{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
						{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
						{Icon: "file", Label: "Files", Href: "#"},
						{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   6,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
									Gap:   w.LineGapNormal,
								},
							},
						},
						w.Tree{
							Rows: []w.TreeRow{
								{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
								{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
								{Icon: "send", Label: "Sent"},
								{Icon: "archive", Label: "Archive"},
								{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
								{Icon: "trash", Label: "Trash"},
								{Icon: "file", Label: "Рассылки", Count: &w.Num{Value: 2}},
								{Icon: "file", Label: "Книжная ярмарка", Indent: w.TreeLevel22},
								{Icon: "file", Label: "Слово", Indent: w.TreeLevel22},
								{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
							},
							On:      7,
							Variant: w.TreePadded,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{
							Text: "",
							Items: []w.RubricPart{
								w.Line{
									Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
									Gap:   w.LineGapNormal,
								},
							},
						},
					},
					Failed: "no reply · 8 s",
					Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
					Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New folder"},
						w.Button{Icon: "mail", Title: "Connect a mailbox"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Text: "Рассылки"},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Text("home · "),
									w.Mono{Text: "mix@home.example"},
									w.Text(" · 2 letters · 1 unread · newest first"),
								},
							},
						},
						Acts: &w.Acts{Items: []w.ActsPart{w.Button{Label: "Write", Icon: "pencil", Kind: w.ButtonPrimary}}},
					},
					w.Notices{
						Items: []w.NoticesPart{
							w.Msg{
								Parts: []w.MsgPart{
									w.Strong("Рассылки: not deleted."),
									w.Text(" The folder has folders inside it, so it was not deleted. Delete the folders inside it first."),
								},
								Tone: w.MsgAlert,
							},
						},
						Zone: "mail-new",
					},
					w.Bar{
						Items: []w.BarPart{
							w.Mono{Text: "Tick letters to act on them", Variant: w.MonoMuted},
							w.BarSep{},
							w.Button{Folds: true, Label: "Read", Icon: "mailopen", Title: "Mark as read", Secondary: true},
							w.Button{Folds: true, Label: "Unread", Icon: "mail", Title: "Mark as unread", Secondary: true},
							w.Button{Folds: true, Label: "Important", Icon: "flag", Title: "Mark as important", Secondary: true},
							w.Button{Folds: true, Label: "Move to", Menu: true, Icon: "move", Title: "Move to"},
							w.Button{Folds: true, Label: "Archive", Icon: "archive", Title: "Archive"},
							w.Button{Folds: true, Label: "Spam", Icon: "spam", Title: "Spam", Secondary: true},
							w.Button{Folds: true, Label: "Trash", Icon: "trash", Title: "Move to Trash"},
							w.Drop{
								Open:    true,
								Trigger: w.Button{Icon: "dots", Title: "More"},
								More:    true,
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuItem{Icon: "mailopen", Label: "Mark as read"},
										w.MenuItem{Icon: "mail", Label: "Mark as unread"},
										w.MenuItem{Icon: "flag", Label: "Mark as important"},
										w.MenuItem{Icon: "spam", Label: "Spam"},
									},
									Width: w.MenuWidth212,
									Pop:   w.MenuUnderEnd,
								},
							},
						},
						Count: &w.BarCount{Text: "0 selected"},
						Right: &w.BarRight{
							Items: []w.BarPart{
								w.Button{
									Folds:      true,
									Label:      "Select all",
									Icon:       "selectall",
									Small:      true,
									Title:      "Select all",
									ScriptOnly: true,
								},
								w.Button{
									Folds:    true,
									Label:    "Select all",
									Icon:     "selectall",
									Small:    true,
									Href:     "/app/mail/home/rassylki?letter=2&letter=1",
									NoScript: true,
								},
							},
						},
						Variant:  w.BarSelection,
						NoScript: true,
					},
					w.List{
						Rows: []w.ListRow{
							w.MailRow{
								Ticked: w.TickedOff,
								Unread: true,
								From:   "yarmarka@example.org",
								Topic:  "Весенняя ярмарка",
								Start:  "Анонс и программа.",
								Bytes:  "4 KB",
								Date:   "2026-09-20 09:30",
							},
							w.MailRow{
								Ticked: w.TickedOff,
								Unread: true,
								From:   "slovo@example.org",
								Topic:  "Выпуск 12",
								Start:  "Подборка материалов.",
								Bytes:  "6 KB",
								Date:   "2026-09-19 18:00",
							},
						},
					},
				},
			},
		},
	}
}

// Mailbox44 is frame «Почта · перемещение папки» (s-mailbox-44).
func Mailbox44() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.Overlay{
			Body: w.OverlayBody{
				Rail: []w.OverlayRailPart{
					w.Nav{
						Items: []w.NavItem{
							{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
							{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
							{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
							{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
							{Icon: "file", Label: "Files", Href: "#"},
							{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   6,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
										Gap:   w.LineGapNormal,
									},
								},
							},
							w.Tree{
								Rows: []w.TreeRow{
									{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
									{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
									{Icon: "send", Label: "Sent"},
									{Icon: "archive", Label: "Archive"},
									{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
									{Icon: "trash", Label: "Trash"},
									{Icon: "file", Label: "Рассылки"},
									{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
								},
								On:      8,
								Variant: w.TreePadded,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
										Gap:   w.LineGapNormal,
									},
								},
							},
						},
						Failed: "no reply · 8 s",
						Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
						Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
					},
					w.RailFoot{
						Items: []w.RailFootPart{
							w.Button{Icon: "plus", Title: "New folder"},
							w.Button{Icon: "mail", Title: "Connect a mailbox"},
							w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
						},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Title: &w.HeadTitle{Text: "Стройка"},
							Subs: []w.HeadSub{
								w.HeadSub{
									Parts: []w.HeadSubPart{
										w.Text("home · "),
										w.Mono{Text: "mix@home.example"},
										w.Text(" · 2 letters · 2 unread · newest first"),
									},
								},
							},
							Acts: &w.Acts{Items: []w.ActsPart{w.Button{Label: "Write", Icon: "pencil", Kind: w.ButtonPrimary}}},
						},
						w.Bar{
							Items: []w.BarPart{
								w.Mono{Text: "Tick letters to act on them", Variant: w.MonoMuted},
								w.BarSep{},
								w.Button{Folds: true, Label: "Read", Icon: "mailopen", Title: "Mark as read", Secondary: true},
								w.Button{Folds: true, Label: "Unread", Icon: "mail", Title: "Mark as unread", Secondary: true},
								w.Button{Folds: true, Label: "Important", Icon: "flag", Title: "Mark as important", Secondary: true},
								w.Button{Folds: true, Label: "Move to", Menu: true, Icon: "move", Title: "Move to"},
								w.Button{Folds: true, Label: "Archive", Icon: "archive", Title: "Archive"},
								w.Button{Folds: true, Label: "Spam", Icon: "spam", Title: "Spam", Secondary: true},
								w.Button{Folds: true, Label: "Trash", Icon: "trash", Title: "Move to Trash"},
								w.Drop{
									Open:    true,
									Trigger: w.Button{Icon: "dots", Title: "More"},
									More:    true,
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Icon: "mailopen", Label: "Mark as read"},
											w.MenuItem{Icon: "mail", Label: "Mark as unread"},
											w.MenuItem{Icon: "flag", Label: "Mark as important"},
											w.MenuItem{Icon: "spam", Label: "Spam"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
							},
							Count: &w.BarCount{Text: "0 selected"},
							Right: &w.BarRight{
								Items: []w.BarPart{
									w.Button{
										Folds:      true,
										Label:      "Select all",
										Icon:       "selectall",
										Small:      true,
										Title:      "Select all",
										ScriptOnly: true,
									},
									w.Button{
										Folds:    true,
										Label:    "Select all",
										Icon:     "selectall",
										Small:    true,
										Href:     "/app/mail/home/stroyka?letter=2&letter=1",
										NoScript: true,
									},
								},
							},
							Variant:  w.BarSelection,
							NoScript: true,
						},
						w.List{
							Rows: []w.ListRow{
								w.MailRow{
									Ticked: w.TickedOff,
									Unread: true,
									From:   "petr@example.org",
									Topic:  "Этап 1",
									Start:  "Смета.",
									Bytes:  "72 B",
									Date:   "2026-09-20 12:00",
								},
								w.MailRow{
									Ticked: w.TickedOff,
									Unread: true,
									From:   "petr@example.org",
									Topic:  "Этап 0",
									Start:  "Смета.",
									Bytes:  "72 B",
									Date:   "2026-09-20 12:00",
								},
							},
						},
					},
				},
				Height: w.ShellHeight560,
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					ID:     "mail-move-sheet",
					Action: "/app/mail/move?mailbox=home&folder=stroyka",
					Icon:   "move",
					Title:  "Move folder",
					Head: []w.SheetHeadPart{
						w.Dim{
							Parts:   []w.Inline{w.Text("from home / Стройка")},
							Size:    w.Dim11_5,
							Variant: w.DimWrap,
							Place:   w.Pushed,
						},
					},
					Body: []w.SheetPart{
						w.Rubric{
							Text:  "Where to put it",
							Items: []w.RubricPart{w.Button{Label: "New folder", Icon: "plus", Small: true}},
						},
						w.Tree{
							Rows: []w.TreeRow{
								{
									Icon:  "mail",
									Label: "home",
									Send:  w.Send{Name: "to", Value: "home", One: true},
									Href:  "/app/mail/move?mailbox=home&folder=stroyka&to=home",
									Swap:  "mail-move-sheet",
									Trail: w.TreeNote{Text: "top level"},
								},
								{
									Icon:   "inbox",
									Label:  "Inbox",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/inbox", One: true},
									Href:   "/app/mail/move?mailbox=home&folder=stroyka&to=home/inbox",
									Swap:   "mail-move-sheet",
								},
								{
									Icon:   "pencil",
									Label:  "Drafts",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/drafts", One: true},
									Href:   "/app/mail/move?mailbox=home&folder=stroyka&to=home/drafts",
									Swap:   "mail-move-sheet",
								},
								{
									Icon:   "send",
									Label:  "Sent",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/sent", One: true},
									Href:   "/app/mail/move?mailbox=home&folder=stroyka&to=home/sent",
									Swap:   "mail-move-sheet",
								},
								{
									Icon:   "archive",
									Label:  "Archive",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/archive", One: true},
									Href:   "/app/mail/move?mailbox=home&folder=stroyka&to=home/archive",
									Swap:   "mail-move-sheet",
								},
								{
									Icon:   "spam",
									Label:  "Spam",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/spam", One: true},
									Href:   "/app/mail/move?mailbox=home&folder=stroyka&to=home/spam",
									Swap:   "mail-move-sheet",
								},
								{
									Icon:   "trash",
									Label:  "Trash",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/trash", One: true},
									Href:   "/app/mail/move?mailbox=home&folder=stroyka&to=home/trash",
									Swap:   "mail-move-sheet",
								},
								{
									Icon:   "file",
									Label:  "Рассылки",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/rassylki", One: true},
									Href:   "/app/mail/move?mailbox=home&folder=stroyka&to=home/rassylki",
									Swap:   "mail-move-sheet",
								},
								{
									Icon:        "file",
									Label:       "Стройка",
									Indent:      w.TreeLevel22,
									Unavailable: true,
									Send:        w.Send{Name: "to", Value: "home/stroyka", One: true},
									Trail:       w.Badge{Label: "this folder"},
								},
								{
									Icon:        "mail",
									Label:       "office",
									Unavailable: true,
									Send:        w.Send{Name: "to", Value: "office", One: true},
									Trail:       w.Badge{Label: "no reply · 8 s"},
								},
							},
							On: 8,
						},
						w.Msg{
							Parts: []w.MsgPart{
								w.Text("Letters and folders inside go with it. Into another mailbox they arrive there before they leave this one."),
							},
							Space: w.MsgFlushTop2,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Move", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Enter"},
						w.Button{Label: "Open the folder", Name: "open", Value: "1", Submit: true, NoScript: true},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel", Href: "/app/mail/home/stroyka"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
					Width: w.SheetWidth520,
				},
				Pad: w.ScrimPad26,
			},
		},
	}
}

// Mailbox45 is frame «Почта · копирование папки» (s-mailbox-45).
func Mailbox45() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
				},
				w.Button{Label: "2 min ago", Icon: "refresh"},
				w.UserMenu{Name: "mix"},
			},
		},
		Body: w.Overlay{
			Body: w.OverlayBody{
				Rail: []w.OverlayRailPart{
					w.Nav{
						Items: []w.NavItem{
							{Icon: "con", Label: "Contacts", Count: &w.Num{Value: 8}, Href: "#"},
							{Icon: "cal", Label: "Events", Count: &w.Num{Value: 10}, Href: "#"},
							{Icon: "task", Label: "Tasks", Count: &w.Num{Value: 2}, Href: "#"},
							{Icon: "note", Label: "Notes", Count: &w.Num{Value: 5}, Href: "#"},
							{Icon: "file", Label: "Files", Href: "#"},
							{Icon: "mail", Label: "Mail", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   6,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#A05A2C", Size: w.MarkH11}, w.Text("home")},
										Gap:   w.LineGapNormal,
									},
								},
							},
							w.Tree{
								Rows: []w.TreeRow{
									{Icon: "inbox", Label: "Inbox", Count: &w.Num{Value: 12}},
									{Icon: "pencil", Label: "Drafts", Count: &w.Num{Value: 1}},
									{Icon: "send", Label: "Sent"},
									{Icon: "archive", Label: "Archive"},
									{Icon: "spam", Label: "Spam", Count: &w.Num{Value: 3}},
									{Icon: "trash", Label: "Trash"},
									{Icon: "file", Label: "Рассылки"},
									{Icon: "file", Label: "Стройка", Count: &w.Num{Value: 2}},
								},
								On:      8,
								Variant: w.TreePadded,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{
								Text: "",
								Items: []w.RubricPart{
									w.Line{
										Items: []w.LinePart{w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, w.Text("office")},
										Gap:   w.LineGapNormal,
									},
								},
							},
						},
						Failed: "no reply · 8 s",
						Why:    "mail.office.example:993 did not answer in 8 s. Other mailboxes and the rest of Carrel work.",
						Retry:  &w.Button{Label: "Retry", Href: "?retry=office"},
					},
					w.RailFoot{
						Items: []w.RailFootPart{
							w.Button{Icon: "plus", Title: "New folder"},
							w.Button{Icon: "mail", Title: "Connect a mailbox"},
							w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
						},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Title: &w.HeadTitle{Text: "Стройка"},
							Subs: []w.HeadSub{
								w.HeadSub{
									Parts: []w.HeadSubPart{
										w.Text("home · "),
										w.Mono{Text: "mix@home.example"},
										w.Text(" · 2 letters · 2 unread · newest first"),
									},
								},
							},
							Acts: &w.Acts{Items: []w.ActsPart{w.Button{Label: "Write", Icon: "pencil", Kind: w.ButtonPrimary}}},
						},
						w.Bar{
							Items: []w.BarPart{
								w.Mono{Text: "Tick letters to act on them", Variant: w.MonoMuted},
								w.BarSep{},
								w.Button{Folds: true, Label: "Read", Icon: "mailopen", Title: "Mark as read", Secondary: true},
								w.Button{Folds: true, Label: "Unread", Icon: "mail", Title: "Mark as unread", Secondary: true},
								w.Button{Folds: true, Label: "Important", Icon: "flag", Title: "Mark as important", Secondary: true},
								w.Button{Folds: true, Label: "Move to", Menu: true, Icon: "dup", Title: "Move to"},
								w.Button{Folds: true, Label: "Archive", Icon: "archive", Title: "Archive"},
								w.Button{Folds: true, Label: "Spam", Icon: "spam", Title: "Spam", Secondary: true},
								w.Button{Folds: true, Label: "Trash", Icon: "trash", Title: "Move to Trash"},
								w.Drop{
									Open:    true,
									Trigger: w.Button{Icon: "dots", Title: "More"},
									More:    true,
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Icon: "mailopen", Label: "Mark as read"},
											w.MenuItem{Icon: "mail", Label: "Mark as unread"},
											w.MenuItem{Icon: "flag", Label: "Mark as important"},
											w.MenuItem{Icon: "spam", Label: "Spam"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
							},
							Count: &w.BarCount{Text: "0 selected"},
							Right: &w.BarRight{
								Items: []w.BarPart{
									w.Button{
										Folds:      true,
										Label:      "Select all",
										Icon:       "selectall",
										Small:      true,
										Title:      "Select all",
										ScriptOnly: true,
									},
									w.Button{
										Folds:    true,
										Label:    "Select all",
										Icon:     "selectall",
										Small:    true,
										Href:     "/app/mail/home/stroyka?letter=2&letter=1",
										NoScript: true,
									},
								},
							},
							Variant:  w.BarSelection,
							NoScript: true,
						},
						w.List{
							Rows: []w.ListRow{
								w.MailRow{
									Ticked: w.TickedOff,
									Unread: true,
									From:   "petr@example.org",
									Topic:  "Этап 1",
									Start:  "Смета.",
									Bytes:  "72 B",
									Date:   "2026-09-20 12:00",
								},
								w.MailRow{
									Ticked: w.TickedOff,
									Unread: true,
									From:   "petr@example.org",
									Topic:  "Этап 0",
									Start:  "Смета.",
									Bytes:  "72 B",
									Date:   "2026-09-20 12:00",
								},
							},
						},
					},
				},
				Height: w.ShellHeight560,
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					ID:     "mail-copy-sheet",
					Action: "/app/mail/copy?mailbox=home&folder=stroyka",
					Icon:   "dup",
					Title:  "Copy folder",
					Head: []w.SheetHeadPart{
						w.Dim{
							Parts:   []w.Inline{w.Text("from home / Стройка")},
							Size:    w.Dim11_5,
							Variant: w.DimWrap,
							Place:   w.Pushed,
						},
					},
					Body: []w.SheetPart{
						w.Rubric{
							Text:  "Where to put it",
							Items: []w.RubricPart{w.Button{Label: "New folder", Icon: "plus", Small: true}},
						},
						w.Tree{
							Rows: []w.TreeRow{
								{
									Icon:  "mail",
									Label: "home",
									Send:  w.Send{Name: "to", Value: "home", One: true},
									Href:  "/app/mail/copy?mailbox=home&folder=stroyka&to=home",
									Swap:  "mail-copy-sheet",
									Trail: w.TreeNote{Text: "top level"},
								},
								{
									Icon:   "inbox",
									Label:  "Inbox",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/inbox", One: true},
									Href:   "/app/mail/copy?mailbox=home&folder=stroyka&to=home/inbox",
									Swap:   "mail-copy-sheet",
								},
								{
									Icon:   "pencil",
									Label:  "Drafts",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/drafts", One: true},
									Href:   "/app/mail/copy?mailbox=home&folder=stroyka&to=home/drafts",
									Swap:   "mail-copy-sheet",
								},
								{
									Icon:   "send",
									Label:  "Sent",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/sent", One: true},
									Href:   "/app/mail/copy?mailbox=home&folder=stroyka&to=home/sent",
									Swap:   "mail-copy-sheet",
								},
								{
									Icon:   "archive",
									Label:  "Archive",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/archive", One: true},
									Href:   "/app/mail/copy?mailbox=home&folder=stroyka&to=home/archive",
									Swap:   "mail-copy-sheet",
								},
								{
									Icon:   "spam",
									Label:  "Spam",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/spam", One: true},
									Href:   "/app/mail/copy?mailbox=home&folder=stroyka&to=home/spam",
									Swap:   "mail-copy-sheet",
								},
								{
									Icon:   "trash",
									Label:  "Trash",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/trash", One: true},
									Href:   "/app/mail/copy?mailbox=home&folder=stroyka&to=home/trash",
									Swap:   "mail-copy-sheet",
								},
								{
									Icon:   "file",
									Label:  "Рассылки",
									Indent: w.TreeLevel22,
									Send:   w.Send{Name: "to", Value: "home/rassylki", One: true},
									Href:   "/app/mail/copy?mailbox=home&folder=stroyka&to=home/rassylki",
									Swap:   "mail-copy-sheet",
								},
								{
									Icon:        "file",
									Label:       "Стройка",
									Indent:      w.TreeLevel22,
									Unavailable: true,
									Send:        w.Send{Name: "to", Value: "home/stroyka", One: true},
									Trail:       w.Badge{Label: "this folder"},
								},
								{
									Icon:        "mail",
									Label:       "office",
									Unavailable: true,
									Send:        w.Send{Name: "to", Value: "office", One: true},
									Trail:       w.Badge{Label: "no reply · 8 s"},
								},
							},
							On: 8,
						},
						w.Msg{Parts: []w.MsgPart{w.Text("Letters and folders inside are copied with it.")}, Space: w.MsgFlushTop2},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Copy", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Enter"},
						w.Button{Label: "Open the folder", Name: "open", Value: "1", Submit: true, NoScript: true},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel", Href: "/app/mail/home/stroyka"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
					Width: w.SheetWidth520,
				},
				Pad: w.ScrimPad26,
			},
		},
	}
}
