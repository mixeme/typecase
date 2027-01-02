// Раздел макета: 7.4 Заметки.

package screens

import w "github.com/mixeme/typecase/widget"

// Notes1 is frame «Заметки · список и заметка в панели» (s-notes-1).
func Notes1() Screen {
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
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   4,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked:  w.TickedPart,
							Kind:    w.TickRowAll,
							Mark:    w.Mark{Kind: w.MarkMulti},
							Label:   "Combined notebook",
							Href:    "/app/notes",
							Meta:    "19",
							Current: true,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Записи", Href: "/app/notes/nextcloud/zapisi", Meta: "3"},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "Общие с семьёй",
							Href:   "/app/notes/nextcloud/obshchie-s-semei",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New notebook"},
						w.Button{Icon: "server", Title: "Connect account"},
						w.Button{Icon: "link", Title: "Subscribe to a feed"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined notebook"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("2 of 3 notebooks · 17 notes · VJOURNAL")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Split{
									Main: w.Button{Label: "New note", Icon: "plus", Kind: w.ButtonPrimary},
									More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
								},
								w.Button{Label: "Import", Icon: "import"},
								w.Button{Label: "Export", Icon: "export"},
								w.Button{Label: "Print", Icon: "print"},
							},
						},
					},
					w.Bar{
						Items: []w.BarPart{
							w.Filter{
								Query:   w.Query{Placeholder: "Filter by word", Short: "Filter", Label: "Filter by word"},
								Waiting: true,
								Variant: w.FilterH26W200,
							},
							w.Seg{
								Options:   []w.SegOption{{Label: "Newest", On: true}, {Label: "Oldest"}, {Label: "Title"}, {Label: "Recently changed"}},
								Secondary: true,
							},
							w.Button{Label: "Columns", Icon: "cols"},
						},
						Right: &w.BarRight{Items: []w.BarPart{w.Mono{Text: "17"}}, Secondary: true},
					},
					w.ListGroup{Title: w.Rubric{Text: "August 2026", Form: w.RubricInline}, Count: &w.Num{Value: 3}},
					w.List{
						Rows: []w.ListRow{
							w.ExcerptRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n1"}},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Заметка со встречи 10.08")},
								Strong:     true,
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
								Excerpt:    "Договорились заморозить ветку в среду.",
								Date:       "10 Aug",
								Source:     "2 sources",
								SourceHint: "nextcloud · Записи, nextcloud · Дневник",
								On:         true,
							},
							w.ExcerptRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n2"}},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Что почитать про CRDT")},
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
								Excerpt:    "Кляйн, глава 5; статья Шапиро 2011; демка automerge — посмотреть, как они решают конфликт двух правок одного поля.",
								Date:       "8 Aug",
								Source:     "2 sources",
								SourceHint: "nextcloud · Записи, nextcloud · Дневник",
							},
							w.ExcerptRow{
								Pick:    &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n3"}},
								Mark:    w.Mark{Colour: "#6B4E7A"},
								Title:   []w.Inline{w.Text("Про дорогу до дачи")},
								Excerpt: "Съезд после заправки, потом грунтовка два километра…",
								Date:    "3 Aug",
								Source:  "nextcloud · Дневник",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "July 2026", Form: w.RubricInline}, Count: &w.Num{Value: 14}},
					w.List{
						Rows: []w.ListRow{
							w.ExcerptRow{
								Pick:    &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n4"}},
								Mark:    w.Mark{Colour: "#4A6B52"},
								Title:   []w.Inline{w.Text("Про сроки по сборнику")},
								Excerpt: "Анна просит две недели на вёрстку после сдачи текста.",
								Date:    "21 Jul",
								Source:  "nextcloud · Записи",
							},
						},
					},
					w.PostForm{
						ID:     "notes-sel",
						Action: "/app/notes/op",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
						Select: "/app/notes",
					},
				},
			},
			Side: &w.Side{
				Items: []w.SidePart{
					w.Head{
						Title: &w.HeadTitle{Text: "Заметка со встречи 10.08", Size: w.HeadTitle19},
						Tools: []w.HeadTool{
							w.Button{Label: "Edit", Small: true, Href: "/app/notes/linked/9e31/copies"},
							w.Button{Icon: "expand", Small: true, Title: "Open the note page"},
							w.Button{Icon: "dots", Small: true, Title: "More"},
						},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Text("in 2 notebooks · text from "),
									w.Mark{Colour: "#4A6B52", Size: w.MarkH11},
									w.Text("Записи · "),
									w.Mono{Text: "10 August 2026, 11:05"},
								},
							},
						},
						Acts:   &w.Acts{Items: []w.ActsPart{w.Close{Label: "Close the panel"}}},
						Middle: true,
					},
					w.Sec{
						Items: []w.SecPart{
							w.Prose{
								Parts: []w.Inline{
									w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт."),
								},
								Variant: w.ProseRead,
							},
							w.DocHeading{Text: "Что делаем"},
							w.SecTasks{
								Items: []w.DocTask{
									{Tick: w.Tick{Variant: w.TickNudge, Sign: true}, Text: "проверить changelog"},
									{Tick: w.Tick{Done: true, Variant: w.TickNudge, Sign: true}, Text: "попросить у Артёма скриншоты"},
								},
							},
							w.Prose{
								Parts: []w.Inline{
									w.Text("Перенос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг."),
								},
								Variant: w.ProseRead,
							},
						},
					},
					w.Fields{
						Items: []w.FieldsItem{
							{
								Term: "Tags",
								Value: []w.ValuePart{
									w.Tag{Label: "встречи"},
									w.Text(" "),
									w.Tag{Label: "релиз"},
									w.Text(" "),
									w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Записи")}},
								},
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Attachments"},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Link{Text: "2026-08-10-sync-board.png", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("image/png · 412 KB")}},
										w.Text(" "),
										w.Badge{Label: "in the note"},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Записи")}},
									},
									[]w.SecItemPart{
										w.Link{Text: "запись-встречи.m4a", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("audio/mp4 · 24 MB")}},
										w.Text(" "),
										w.Badge{Label: "sftpgo · vps / Documents / carrel"},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Записи")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Related"},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Span{Face: w.FaceAccent, Text: "Синк-ап по релизу"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· event · 10 Aug")}},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Записи")}},
									},
									[]w.SecItemPart{
										w.Span{Face: w.FaceAccent, Text: "Дописать раздел про кэш"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· task")}},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Записи")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Where this note is kept", Items: []w.RubricPart{w.Badge{Label: "2", Tone: w.BadgeLinked}}},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline},
										w.Text(" "),
										w.Link{Text: "nextcloud · Записи", Href: "#"},
									},
									[]w.SecItemPart{
										w.Mark{Colour: "#6B4E7A", Size: w.MarkH11Inline},
										w.Text(" "),
										w.Link{Text: "nextcloud · Дневник", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· Text, tags differ")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
				},
			},
		},
	}
}

// Notes37 is frame «Заметки · выделено несколько» (s-notes-37).
func Notes37() Screen {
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
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   4,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked:  w.TickedPart,
							Kind:    w.TickRowAll,
							Mark:    w.Mark{Kind: w.MarkMulti},
							Label:   "Combined notebook",
							Href:    "/app/notes",
							Meta:    "19",
							Current: true,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Записи", Href: "/app/notes/nextcloud/zapisi", Meta: "3"},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "Общие с семьёй",
							Href:   "/app/notes/nextcloud/obshchie-s-semei",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New notebook"},
						w.Button{Icon: "server", Title: "Connect account"},
						w.Button{Icon: "link", Title: "Subscribe to a feed"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined notebook"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("2 of 3 notebooks · 17 notes · VJOURNAL")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Split{
									Main: w.Button{Label: "New note", Icon: "plus", Kind: w.ButtonPrimary},
									More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
								},
								w.Button{Label: "Import", Icon: "import"},
								w.Button{Label: "Export", Icon: "export"},
								w.Button{Label: "Print", Icon: "print"},
							},
						},
					},
					w.Bar{
						Items: []w.BarPart{
							w.BarSep{},
							w.Button{
								Folds: true,
								Label: "Move",
								Icon:  "move",
								Title: "Move",
								Form:  "notes-sel",
								Name:  "op",
								Value: "move",
							},
							w.Button{Folds: true, Label: "Copy", Icon: "dup", Title: "Copy", Form: "notes-sel", Name: "op", Value: "copy"},
							w.Button{
								Folds: true,
								Label: "Add to album",
								Icon:  "grid",
								Title: "Add to album",
								Form:  "notes-sel",
								Name:  "op",
								Value: "album",
							},
							w.Button{
								Folds: true,
								Label: "Export",
								Icon:  "export",
								Title: "Export",
								Form:  "notes-sel",
								Name:  "op",
								Value: "export",
								Aside: &w.Mono{Text: ".md", Variant: w.Mono11},
							},
							w.Button{
								Folds: true,
								Label: "Publish a link",
								Icon:  "link",
								Title: "Publish a link",
								Form:  "notes-sel",
								Name:  "op",
								Value: "publish",
							},
							w.Button{
								Folds: true,
								Label: "Delete",
								Icon:  "trash",
								Kind:  w.ButtonDangerSolid,
								Title: "Delete",
								Form:  "notes-sel",
								Name:  "op",
								Value: "delete",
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
									Form:       "notes-sel",
									Pick:       "all",
									ScriptOnly: true,
								},
								w.Button{
									Folds:    true,
									Label:    "Select all",
									Icon:     "selectall",
									Small:    true,
									Href:     "/app/notes?select=n1&select=n2&select=n3&select=n4",
									NoScript: true,
								},
								w.Button{
									Folds:      true,
									Label:      "Clear selection",
									Icon:       "close",
									Small:      true,
									Title:      "Clear selection",
									Form:       "notes-sel",
									Pick:       "none",
									ScriptOnly: true,
								},
								w.Button{
									Folds:    true,
									Label:    "Clear selection",
									Icon:     "close",
									Small:    true,
									Href:     "/app/notes",
									NoScript: true,
								},
							},
						},
						Variant: w.BarSelection,
					},
					w.Bar{
						Items: []w.BarPart{
							w.Filter{
								Query:   w.Query{Placeholder: "Filter by word", Short: "Filter", Label: "Filter by word"},
								Waiting: true,
								Variant: w.FilterH26W200,
							},
							w.Seg{
								Options:   []w.SegOption{{Label: "Newest", On: true}, {Label: "Oldest"}, {Label: "Title"}, {Label: "Recently changed"}},
								Secondary: true,
							},
							w.Button{Label: "Columns", Icon: "cols"},
						},
						Right: &w.BarRight{Items: []w.BarPart{w.Mono{Text: "17"}}, Secondary: true},
					},
					w.ListGroup{Title: w.Rubric{Text: "August 2026", Form: w.RubricInline}, Count: &w.Num{Value: 3}},
					w.List{
						Rows: []w.ListRow{
							w.ExcerptRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n1"}},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Заметка со встречи 10.08")},
								Strong:     true,
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
								Excerpt:    "Договорились заморозить ветку в среду.",
								Date:       "10 Aug",
								Source:     "2 sources",
								SourceHint: "nextcloud · Записи, nextcloud · Дневник",
								On:         true,
							},
							w.ExcerptRow{
								Pick:       &w.TickBox{Ticked: w.TickedOn, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n2"}},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Что почитать про CRDT")},
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
								Excerpt:    "Кляйн, глава 5; статья Шапиро 2011; демка automerge — посмотреть, как они решают конфликт двух правок одного поля.",
								Date:       "8 Aug",
								Source:     "2 sources",
								SourceHint: "nextcloud · Записи, nextcloud · Дневник",
							},
							w.ExcerptRow{
								Pick:    &w.TickBox{Ticked: w.TickedOn, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n3"}},
								Mark:    w.Mark{Colour: "#6B4E7A"},
								Title:   []w.Inline{w.Text("Про дорогу до дачи")},
								Excerpt: "Съезд после заправки, потом грунтовка два километра…",
								Date:    "3 Aug",
								Source:  "nextcloud · Дневник",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "July 2026", Form: w.RubricInline}, Count: &w.Num{Value: 14}},
					w.List{
						Rows: []w.ListRow{
							w.ExcerptRow{
								Pick:    &w.TickBox{Ticked: w.TickedOn, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n4"}},
								Mark:    w.Mark{Colour: "#4A6B52"},
								Title:   []w.Inline{w.Text("Про сроки по сборнику")},
								Excerpt: "Анна просит две недели на вёрстку после сдачи текста.",
								Date:    "21 Jul",
								Source:  "nextcloud · Записи",
							},
						},
					},
					w.PostForm{
						ID:     "notes-sel",
						Action: "/app/notes/op",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
						Select: "/app/notes",
					},
				},
			},
			Side: &w.Side{
				Items: []w.SidePart{
					w.Head{
						Title: &w.HeadTitle{Text: "Заметка со встречи 10.08", Size: w.HeadTitle19},
						Tools: []w.HeadTool{
							w.Button{Label: "Edit", Small: true, Href: "/app/notes/linked/9e31/copies"},
							w.Button{Icon: "expand", Small: true, Title: "Open the note page"},
							w.Button{Icon: "dots", Small: true, Title: "More"},
						},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Text("in 2 notebooks · text from "),
									w.Mark{Colour: "#4A6B52", Size: w.MarkH11},
									w.Text("Записи · "),
									w.Mono{Text: "10 August 2026, 11:05"},
								},
							},
						},
						Acts:   &w.Acts{Items: []w.ActsPart{w.Close{Label: "Close the panel"}}},
						Middle: true,
					},
					w.Sec{
						Items: []w.SecPart{
							w.Prose{
								Parts: []w.Inline{
									w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт."),
								},
								Variant: w.ProseRead,
							},
							w.DocHeading{Text: "Что делаем"},
							w.SecTasks{
								Items: []w.DocTask{
									{Tick: w.Tick{Variant: w.TickNudge, Sign: true}, Text: "проверить changelog"},
									{Tick: w.Tick{Done: true, Variant: w.TickNudge, Sign: true}, Text: "попросить у Артёма скриншоты"},
								},
							},
							w.Prose{
								Parts: []w.Inline{
									w.Text("Перенос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг."),
								},
								Variant: w.ProseRead,
							},
						},
					},
					w.Fields{
						Items: []w.FieldsItem{
							{
								Term: "Tags",
								Value: []w.ValuePart{
									w.Tag{Label: "встречи"},
									w.Text(" "),
									w.Tag{Label: "релиз"},
									w.Text(" "),
									w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Записи")}},
								},
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Attachments"},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Link{Text: "2026-08-10-sync-board.png", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("image/png · 412 KB")}},
										w.Text(" "),
										w.Badge{Label: "in the note"},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Записи")}},
									},
									[]w.SecItemPart{
										w.Link{Text: "запись-встречи.m4a", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("audio/mp4 · 24 MB")}},
										w.Text(" "),
										w.Badge{Label: "sftpgo · vps / Documents / carrel"},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Записи")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Related"},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Span{Face: w.FaceAccent, Text: "Синк-ап по релизу"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· event · 10 Aug")}},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Записи")}},
									},
									[]w.SecItemPart{
										w.Span{Face: w.FaceAccent, Text: "Дописать раздел про кэш"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· task")}},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Записи")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Where this note is kept", Items: []w.RubricPart{w.Badge{Label: "2", Tone: w.BadgeLinked}}},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline},
										w.Text(" "),
										w.Link{Text: "nextcloud · Записи", Href: "#"},
									},
									[]w.SecItemPart{
										w.Mark{Colour: "#6B4E7A", Size: w.MarkH11Inline},
										w.Text(" "),
										w.Link{Text: "nextcloud · Дневник", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· Text, tags differ")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
				},
			},
		},
	}
}

// Notes33 is frame «Заметки · панель заметки одной тетради» (s-notes-33).
func Notes33() Screen {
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
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   4,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked:  w.TickedPart,
							Kind:    w.TickRowAll,
							Mark:    w.Mark{Kind: w.MarkMulti},
							Label:   "Combined notebook",
							Href:    "/app/notes",
							Meta:    "19",
							Current: true,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Записи", Href: "/app/notes/nextcloud/zapisi", Meta: "3"},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "Общие с семьёй",
							Href:   "/app/notes/nextcloud/obshchie-s-semei",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New notebook"},
						w.Button{Icon: "server", Title: "Connect account"},
						w.Button{Icon: "link", Title: "Subscribe to a feed"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined notebook"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("2 of 3 notebooks · 17 notes · VJOURNAL")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Split{
									Main: w.Button{Label: "New note", Icon: "plus", Kind: w.ButtonPrimary},
									More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
								},
								w.Button{Label: "Import", Icon: "import"},
								w.Button{Label: "Export", Icon: "export"},
								w.Button{Label: "Print", Icon: "print"},
							},
						},
					},
					w.Bar{
						Items: []w.BarPart{
							w.Filter{
								Query:   w.Query{Placeholder: "Filter by word", Short: "Filter", Label: "Filter by word"},
								Waiting: true,
								Variant: w.FilterH26W200,
							},
							w.Seg{
								Options:   []w.SegOption{{Label: "Newest", On: true}, {Label: "Oldest"}, {Label: "Title"}, {Label: "Recently changed"}},
								Secondary: true,
							},
							w.Button{Label: "Columns", Icon: "cols"},
						},
						Right: &w.BarRight{Items: []w.BarPart{w.Mono{Text: "17"}}, Secondary: true},
					},
					w.ListGroup{Title: w.Rubric{Text: "August 2026", Form: w.RubricInline}, Count: &w.Num{Value: 3}},
					w.List{
						Rows: []w.ListRow{
							w.ExcerptRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n1"}},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Заметка со встречи 10.08")},
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
								Excerpt:    "Договорились заморозить ветку в среду.",
								Date:       "10 Aug",
								Source:     "2 sources",
								SourceHint: "nextcloud · Записи, nextcloud · Дневник",
							},
							w.ExcerptRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n2"}},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Что почитать про CRDT")},
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
								Excerpt:    "Кляйн, глава 5; статья Шапиро 2011; демка automerge — посмотреть, как они решают конфликт двух правок одного поля.",
								Date:       "8 Aug",
								Source:     "2 sources",
								SourceHint: "nextcloud · Записи, nextcloud · Дневник",
							},
							w.ExcerptRow{
								Pick:    &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n3"}},
								Mark:    w.Mark{Colour: "#6B4E7A"},
								Title:   []w.Inline{w.Text("Про дорогу до дачи")},
								Strong:  true,
								Excerpt: "Съезд после заправки, потом грунтовка два километра…",
								Date:    "3 Aug",
								Source:  "nextcloud · Дневник",
								On:      true,
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "July 2026", Form: w.RubricInline}, Count: &w.Num{Value: 14}},
					w.List{
						Rows: []w.ListRow{
							w.ExcerptRow{
								Pick:    &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n4"}},
								Mark:    w.Mark{Colour: "#4A6B52"},
								Title:   []w.Inline{w.Text("Про сроки по сборнику")},
								Excerpt: "Анна просит две недели на вёрстку после сдачи текста.",
								Date:    "21 Jul",
								Source:  "nextcloud · Записи",
							},
						},
					},
					w.PostForm{
						ID:     "notes-sel",
						Action: "/app/notes/op",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
						Select: "/app/notes",
					},
				},
			},
			Side: &w.Side{
				Items: []w.SidePart{
					w.Head{
						Title: &w.HeadTitle{Text: "Про дорогу до дачи", Size: w.HeadTitle19},
						Tools: []w.HeadTool{
							w.Button{Label: "Edit", Icon: "pencil", Small: true},
							w.Button{Icon: "expand", Small: true, Title: "Open the note page"},
							w.Button{Icon: "dots", Small: true, Title: "More"},
						},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Mark{Colour: "#6B4E7A", Size: w.MarkH11},
									w.Text("nextcloud · Дневник · "),
									w.Mono{Text: "3 August 2026, 19:40"},
								},
							},
						},
						Acts:   &w.Acts{Items: []w.ActsPart{w.Close{Label: "Close the panel"}}},
						Middle: true,
					},
					w.Sec{
						Items: []w.SecPart{
							w.Prose{
								Parts:   []w.Inline{w.Text("Съезд после заправки, потом грунтовка два километра. После дождя — только по левой колее.")},
								Variant: w.ProseRead,
							},
						},
					},
					w.Fields{Items: []w.FieldsItem{
						{Term: "Tags", Value: []w.ValuePart{w.Tag{Label: "дача"}}}}},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{
								Text: "Attachments",
								Items: []w.RubricPart{
									w.Badge{Label: "0"},
									w.Drop{
										Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip", Small: true},
										Menu: w.Menu{
											Items: []w.MenuPart{
												w.MenuItem{
													Icon:  "upload",
													File:  &w.FileField{Form: "post-attach", Name: "file", Label: "From this computer"},
													Label: "From this computer",
												},
												w.MenuItem{Icon: "file", Label: "From Files"},
												w.MenuItem{Label: "Upload", NoScript: true, Form: "post-attach"},
											},
											Width: w.MenuWidth212,
											Pop:   w.MenuUnder,
										},
									},
								},
							},
							w.PostForm{
								ID:        "post-attach",
								Action:    "/app/notes/nextcloud/dnevnik/9e31/edit?op=attach",
								Fields:    []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
								Multipart: true,
							},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Link{Text: "маршрут.gpx", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("application/gpx+xml · 18 KB")}},
										w.Text(" "),
										w.Badge{Label: "in the note"},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
				},
			},
		},
	}
}

// Notes31 is frame «Заметки · одна тетрадь» (s-notes-31).
func Notes31() Screen {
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
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   4,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked: w.TickedPart,
							Kind:   w.TickRowAll,
							Mark:   w.Mark{Kind: w.MarkMulti},
							Label:  "Combined notebook",
							Href:   "/app/notes",
							Meta:   "19",
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{
							Mark:    w.Mark{Colour: "#4A6B52"},
							Label:   "Записи",
							Href:    "/app/notes/nextcloud/zapisi",
							Meta:    "3",
							Current: true,
						},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "Общие с семьёй",
							Href:   "/app/notes/nextcloud/obshchie-s-semei",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New notebook"},
						w.Button{Icon: "server", Title: "Connect account"},
						w.Button{Icon: "link", Title: "Subscribe to a feed"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH20}, Text: "Записи"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("nextcloud · 16 notes · VJOURNAL")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "New note", Icon: "plus", Kind: w.ButtonPrimary},
								w.Button{Label: "Import", Icon: "import"},
								w.Button{Label: "Export", Icon: "export"},
								w.Button{Label: "Print", Icon: "print"},
							},
						},
					},
					w.Bar{
						Items: []w.BarPart{
							w.Filter{
								Query:   w.Query{Placeholder: "Filter by word", Short: "Filter", Label: "Filter by word"},
								Waiting: true,
								Variant: w.FilterH26W200,
							},
							w.Seg{
								Options:   []w.SegOption{{Label: "Newest", On: true}, {Label: "Oldest"}, {Label: "Title"}, {Label: "Recently changed"}},
								Secondary: true,
							},
							w.Button{Label: "Columns", Icon: "cols"},
						},
						Right: &w.BarRight{Items: []w.BarPart{w.Mono{Text: "16"}}, Secondary: true},
					},
					w.ListGroup{Title: w.Rubric{Text: "August 2026", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
					w.List{
						Rows: []w.ListRow{
							w.ExcerptRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n1"}},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Заметка со встречи 10.08")},
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked, Title: "nextcloud · Записи, nextcloud · Дневник"},
								Excerpt:    "Договорились заморозить ветку в среду.",
								Date:       "10 Aug",
								Single:     true,
							},
							w.ExcerptRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n2"}},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Что почитать про CRDT")},
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked, Title: "nextcloud · Записи, nextcloud · Дневник"},
								Excerpt:    "Кляйн, глава 5; статья Шапиро 2011; демка automerge — посмотреть, как они решают конфликт двух правок одного поля.",
								Date:       "8 Aug",
								Single:     true,
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "July 2026", Form: w.RubricInline}, Count: &w.Num{Value: 14}},
					w.List{
						Rows: []w.ListRow{
							w.ExcerptRow{
								Pick:    &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n4"}},
								Mark:    w.Mark{Colour: "#4A6B52"},
								Title:   []w.Inline{w.Text("Про сроки по сборнику")},
								Excerpt: "Анна просит две недели на вёрстку после сдачи текста.",
								Date:    "21 Jul",
								Single:  true,
							},
						},
					},
					w.PostForm{
						ID:     "notes-sel",
						Action: "/app/notes/op",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
						Select: "/app/notes",
					},
				},
			},
		},
	}
}

// Notes2 is frame «Заметка · чтение на весь экран» (s-notes-2).
func Notes2() Screen {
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
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   4,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked: w.TickedPart,
							Kind:   w.TickRowAll,
							Mark:   w.Mark{Kind: w.MarkMulti},
							Label:  "Combined notebook",
							Href:   "/app/notes",
							Meta:   "19",
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{
							Mark:    w.Mark{Colour: "#4A6B52"},
							Label:   "Записи",
							Href:    "/app/notes/nextcloud/zapisi",
							Meta:    "16",
							Current: true,
						},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "Общие с семьёй",
							Href:   "/app/notes/nextcloud/obshchie-s-semei",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New notebook"},
						w.Button{Icon: "server", Title: "Connect account"},
						w.Button{Icon: "link", Title: "Subscribe to a feed"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Back: &w.Button{Label: "Записи", Icon: "back", Href: "/app/notes/nextcloud/zapisi"},
						Meta: &w.HeadSub{
							Parts: []w.HeadSubPart{
								w.Mark{Colour: "#4A6B52", Size: w.MarkH12},
								w.Text("nextcloud · Записи · "),
								w.Mono{Text: "10 August 2026, 11:05"},
								w.Text(" · "),
								w.Drop{
									Trigger: w.Button{Label: "3 of 12", Menu: true, Small: true, Title: "Neighbours"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Label: "Заметка со встречи", On: true, Href: "#"},
											w.MenuItem{Label: "Что почитать про CRDT", Href: "#"},
											w.MenuItem{Label: "Ремонт: что осталось", Href: "#"},
											w.MenuItem{Label: "Про сроки по сборнику", Href: "#"},
											w.MenuItem{Label: "Книги на осень", Href: "#"},
											w.MenuItem{Label: "Разбор третьей главы", Href: "#"},
											w.MenuItem{Label: "Вопросы к бухгалтеру", Href: "#"},
											w.MenuItem{Label: "Как устроить резервные копии", Href: "#"},
											w.MenuItem{Label: "Хлеб на закваске", Href: "#"},
											w.MenuItem{Label: "Заметки с конференции", Href: "#"},
											w.MenuItem{Label: "План на квартал", Href: "#"},
											w.MenuItem{Label: "Идеи для обложки", Href: "#"},
											w.MenuItem{Label: "Что взять на дачу", Href: "#"},
											w.MenuItem{Label: "Мысли о переезде", Href: "#"},
											w.MenuItem{Label: "Пароли Wi-Fi у родителей", Href: "#"},
											w.MenuItem{Label: "Список к отпуску", Href: "#"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnder,
									},
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Edit", Icon: "pencil", Kind: w.ButtonPrimary},
								w.Button{Label: ".md", Icon: "export", Title: "Export Markdown"},
								w.Button{Label: "Send", Icon: "mail"},
								w.Button{Label: "Print", Icon: "print", Tertiary: true},
								w.Button{
									Icon:  "code",
									Title: "Source",
									Href:  "/app/notes/nextcloud/zapisi/9e31-40b7-c012?view=source",
									Swap:  "note-main",
								},
								w.Seg{
									Options: []w.SegOption{
										{Label: "Full width", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012?width=full", On: true},
										{Label: "Reading width", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012?width=read"},
									},
									Swap:     "note-main",
									Tertiary: true,
								},
								w.Button{
									Icon:  "panel",
									Title: "Hide the side column",
									Side:  true,
									Href:  "/app/notes/nextcloud/zapisi/9e31-40b7-c012?side=0",
									Swap:  "note-main",
								},
								w.Drop{
									Trigger: w.Button{Icon: "dots", Title: "More"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Icon: "move", Label: "Move", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012/move"},
											w.MenuItem{Icon: "dup", Label: "Copy", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012/copy"},
											w.MenuItem{Icon: "link", Label: "Publish a link", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012/publish"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
							},
						},
						Pad: w.HeadRule,
					},
					w.DocLayout{
						Items: []w.DocLayoutPart{
							w.Doc{
								Items: []w.DocPart{
									w.DocTitle{Text: "Заметка со встречи 10.08"},
									w.Prose{
										Parts: []w.Inline{
											w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт."),
										},
										Variant: w.ProseLead,
									},
									w.DocTasks{
										Title: "Что делаем",
										Items: []w.DocTask{
											{Tick: w.Tick{Variant: w.TickNudge, Sign: true}, Text: "проверить changelog"},
											{Tick: w.Tick{Done: true, Variant: w.TickNudge, Sign: true}, Text: "попросить у Артёма скриншоты"},
										},
									},
									w.Prose{
										Parts: []w.Inline{
											w.Text("Перенос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг."),
										},
										Variant: w.ProseLeadAfter,
									},
								},
							},
							w.Docmeta{
								Sections: []w.DocmetaSec{
									{
										Title: w.Rubric{Text: "Tags", Items: []w.RubricPart{w.Badge{Label: "linked", Tone: w.BadgeLinked}}},
										Items: []w.DocmetaPart{
											w.Line{
												Block: true,
												Gap:   w.LineGapTight,
												Items: []w.LinePart{w.Tag{Label: "встречи"}, w.Tag{Label: "релиз"}},
											},
										},
									},
									{
										Title: w.Rubric{Text: "Related", Items: []w.RubricPart{w.Badge{Label: "2"}}},
										Items: []w.DocmetaPart{
											w.DocRefs{
												Items: []w.DocRef{
													{Name: "Синк-ап по релизу", What: w.Dim{Parts: []w.Inline{w.Text("· event · 10 Aug")}}},
													{Name: "Дописать раздел про кэш", What: w.Dim{Parts: []w.Inline{w.Text("· task")}}},
												},
											},
										},
									},
									{
										Title: w.Rubric{
											Text: "Attachments",
											Items: []w.RubricPart{
												w.Badge{Label: "2"},
												w.Drop{
													Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip", Small: true},
													Menu: w.Menu{
														Items: []w.MenuPart{
															w.MenuItem{
																Icon:  "upload",
																File:  &w.FileField{Form: "post-attach", Name: "file", Label: "From this computer"},
																Label: "From this computer",
															},
															w.MenuItem{Icon: "file", Label: "From Files"},
															w.MenuItem{Label: "Upload", NoScript: true, Form: "post-attach"},
														},
														Width: w.MenuWidth212,
														Pop:   w.MenuUnder,
													},
												},
											},
										},
										Items: []w.DocmetaPart{
											w.PostForm{
												ID:        "post-attach",
												Action:    "/app/notes/nextcloud/zapisi/9e31-40b7-c012/edit?op=attach",
												Fields:    []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
												Multipart: true,
											},
											w.DocAttach{
												Name:  "2026-08-10-sync-board.png",
												Size:  w.Dim{Parts: []w.Inline{w.Text("· 412 KB")}},
												Where: w.Badge{Label: "in the note"},
												Href:  "#",
											},
											w.DocAttach{
												Name:  "запись-встречи.m4a",
												Size:  w.Dim{Parts: []w.Inline{w.Text("· 24 MB")}},
												Where: w.Badge{Label: "sftpgo · vps / Documents / carrel"},
												Href:  "#",
											},
										},
									},
									{
										Title: w.Rubric{
											Text:  "The same note in other notebooks",
											Items: []w.RubricPart{w.Badge{Label: "1", Tone: w.BadgeLinked}},
										},
										Items: []w.DocmetaPart{
											w.DocRefs{
												Items: []w.DocRef{
													{
														Mark: &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11Inline},
														Name: "nextcloud · Дневник",
														Href: "#",
														What: w.Dim{Parts: []w.Inline{w.Text("· Text, tags differ")}},
													},
												},
											},
										},
									},
									{
										Title: w.Rubric{
											Text:  "Kept as the server sent them",
											Items: []w.RubricPart{w.Badge{Label: "4"}, w.Button{Label: "Show", Small: true}},
										},
										Items: []w.DocmetaPart{w.SecHint{Text: "Properties Carrel does not edit are stored byte for byte and go back untouched."}},
									},
									{
										Title: w.Rubric{Text: "Source"},
										Items: []w.DocmetaPart{w.Diag{Text: "UID   9e31-40b7-c012\nRead  2 min ago"}},
									},
								},
								Danger: &w.Danger{Button: w.Button{Label: "Delete note", Kind: w.ButtonDangerSolid}, Space: w.DangerAtEnd},
							},
						},
					},
				},
				ID: "note-main",
			},
		},
	}
}

// Notes27 is frame «Заметка · исходник» (s-notes-27).
func Notes27() Screen {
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
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   4,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked: w.TickedPart,
							Kind:   w.TickRowAll,
							Mark:   w.Mark{Kind: w.MarkMulti},
							Label:  "Combined notebook",
							Href:   "/app/notes",
							Meta:   "19",
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{
							Mark:    w.Mark{Colour: "#4A6B52"},
							Label:   "Записи",
							Href:    "/app/notes/nextcloud/zapisi",
							Meta:    "16",
							Current: true,
						},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "Общие с семьёй",
							Href:   "/app/notes/nextcloud/obshchie-s-semei",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New notebook"},
						w.Button{Icon: "server", Title: "Connect account"},
						w.Button{Icon: "link", Title: "Subscribe to a feed"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Back: &w.Button{Label: "Записи", Icon: "back", Href: "/app/notes/nextcloud/zapisi"},
						Meta: &w.HeadSub{
							Parts: []w.HeadSubPart{
								w.Mark{Colour: "#4A6B52", Size: w.MarkH12},
								w.Text("nextcloud · Записи · "),
								w.Mono{Text: "10 August 2026, 11:05"},
								w.Text(" · "),
								w.Drop{
									Trigger: w.Button{Label: "3 of 12", Menu: true, Small: true, Title: "Neighbours"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Label: "Заметка со встречи", On: true, Href: "#"},
											w.MenuItem{Label: "Что почитать про CRDT", Href: "#"},
											w.MenuItem{Label: "Ремонт: что осталось", Href: "#"},
											w.MenuItem{Label: "Про сроки по сборнику", Href: "#"},
											w.MenuItem{Label: "Книги на осень", Href: "#"},
											w.MenuItem{Label: "Разбор третьей главы", Href: "#"},
											w.MenuItem{Label: "Вопросы к бухгалтеру", Href: "#"},
											w.MenuItem{Label: "Как устроить резервные копии", Href: "#"},
											w.MenuItem{Label: "Хлеб на закваске", Href: "#"},
											w.MenuItem{Label: "Заметки с конференции", Href: "#"},
											w.MenuItem{Label: "План на квартал", Href: "#"},
											w.MenuItem{Label: "Идеи для обложки", Href: "#"},
											w.MenuItem{Label: "Что взять на дачу", Href: "#"},
											w.MenuItem{Label: "Мысли о переезде", Href: "#"},
											w.MenuItem{Label: "Пароли Wi-Fi у родителей", Href: "#"},
											w.MenuItem{Label: "Список к отпуску", Href: "#"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnder,
									},
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Edit", Icon: "pencil", Kind: w.ButtonPrimary},
								w.Button{Label: ".md", Icon: "export", Title: "Export Markdown"},
								w.Button{Label: "Print", Icon: "print"},
								w.Button{Label: "Rendered", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012", Swap: "note-main"},
								w.Seg{
									Options: []w.SegOption{
										{Label: "Full width", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012?width=full", On: true},
										{Label: "Reading width", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012?width=read"},
									},
									Swap:     "note-main",
									Tertiary: true,
								},
								w.Button{
									Icon:  "panel",
									Title: "Hide the side column",
									Side:  true,
									Href:  "/app/notes/nextcloud/zapisi/9e31-40b7-c012?side=0",
									Swap:  "note-main",
								},
								w.Drop{
									Trigger: w.Button{Icon: "dots", Title: "More"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Icon: "move", Label: "Move", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012/move"},
											w.MenuItem{Icon: "dup", Label: "Copy", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012/copy"},
											w.MenuItem{Icon: "link", Label: "Publish a link", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012/publish"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
							},
						},
						Pad: w.HeadRule,
					},
					w.DocLayout{
						Items: []w.DocLayoutPart{
							w.Doc{
								Items: []w.DocPart{
									w.DocTitle{Text: "Заметка со встречи 10.08"},
									w.DocCode{
										Text: "Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.\n\n## Что делаем\n\n- [ ] проверить changelog\n- [x] попросить у Артёма скриншоты\n\nПеренос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.",
										Wrap: true,
									},
								},
								Text: true,
							},
							w.Docmeta{
								Sections: []w.DocmetaSec{
									{
										Title: w.Rubric{Text: "Tags", Items: []w.RubricPart{w.Badge{Label: "linked", Tone: w.BadgeLinked}}},
										Items: []w.DocmetaPart{
											w.Line{
												Block: true,
												Gap:   w.LineGapTight,
												Items: []w.LinePart{w.Tag{Label: "встречи"}, w.Tag{Label: "релиз"}},
											},
										},
									},
									{
										Title: w.Rubric{Text: "Related", Items: []w.RubricPart{w.Badge{Label: "2"}}},
										Items: []w.DocmetaPart{
											w.DocRefs{
												Items: []w.DocRef{
													{Name: "Синк-ап по релизу", What: w.Dim{Parts: []w.Inline{w.Text("· event · 10 Aug")}}},
													{Name: "Дописать раздел про кэш", What: w.Dim{Parts: []w.Inline{w.Text("· task")}}},
												},
											},
										},
									},
									{
										Title: w.Rubric{
											Text: "Attachments",
											Items: []w.RubricPart{
												w.Badge{Label: "2"},
												w.Drop{
													Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip", Small: true},
													Menu: w.Menu{
														Items: []w.MenuPart{
															w.MenuItem{
																Icon:  "upload",
																File:  &w.FileField{Form: "post-attach", Name: "file", Label: "From this computer"},
																Label: "From this computer",
															},
															w.MenuItem{Icon: "file", Label: "From Files"},
															w.MenuItem{Label: "Upload", NoScript: true, Form: "post-attach"},
														},
														Width: w.MenuWidth212,
														Pop:   w.MenuUnder,
													},
												},
											},
										},
										Items: []w.DocmetaPart{
											w.PostForm{
												ID:        "post-attach",
												Action:    "/app/notes/nextcloud/zapisi/9e31-40b7-c012/edit?op=attach",
												Fields:    []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
												Multipart: true,
											},
											w.DocAttach{
												Name:  "2026-08-10-sync-board.png",
												Size:  w.Dim{Parts: []w.Inline{w.Text("· 412 KB")}},
												Where: w.Badge{Label: "in the note"},
												Href:  "#",
											},
											w.DocAttach{
												Name:  "запись-встречи.m4a",
												Size:  w.Dim{Parts: []w.Inline{w.Text("· 24 MB")}},
												Where: w.Badge{Label: "sftpgo · vps / Documents / carrel"},
												Href:  "#",
											},
										},
									},
									{
										Title: w.Rubric{
											Text:  "The same note in other notebooks",
											Items: []w.RubricPart{w.Badge{Label: "1", Tone: w.BadgeLinked}},
										},
										Items: []w.DocmetaPart{
											w.DocRefs{
												Items: []w.DocRef{
													{
														Mark: &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11Inline},
														Name: "nextcloud · Дневник",
														Href: "#",
														What: w.Dim{Parts: []w.Inline{w.Text("· Text, tags differ")}},
													},
												},
											},
										},
									},
									{
										Title: w.Rubric{
											Text:  "Kept as the server sent them",
											Items: []w.RubricPart{w.Badge{Label: "4"}, w.Button{Label: "Show", Small: true}},
										},
										Items: []w.DocmetaPart{w.SecHint{Text: "Properties Carrel does not edit are stored byte for byte and go back untouched."}},
									},
									{
										Title: w.Rubric{Text: "Source"},
										Items: []w.DocmetaPart{w.Diag{Text: "UID   9e31-40b7-c012\nRead  2 min ago"}},
									},
								},
								Danger: &w.Danger{Button: w.Button{Label: "Delete note", Kind: w.ButtonDangerSolid}, Space: w.DangerAtEnd},
							},
						},
					},
				},
				ID: "note-main",
			},
		},
	}
}

// Notes3 is frame «Заметка · чтение, Reading width» (s-notes-3).
func Notes3() Screen {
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
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   4,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked: w.TickedPart,
							Kind:   w.TickRowAll,
							Mark:   w.Mark{Kind: w.MarkMulti},
							Label:  "Combined notebook",
							Href:   "/app/notes",
							Meta:   "19",
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{
							Mark:    w.Mark{Colour: "#4A6B52"},
							Label:   "Записи",
							Href:    "/app/notes/nextcloud/zapisi",
							Meta:    "16",
							Current: true,
						},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "Общие с семьёй",
							Href:   "/app/notes/nextcloud/obshchie-s-semei",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New notebook"},
						w.Button{Icon: "server", Title: "Connect account"},
						w.Button{Icon: "link", Title: "Subscribe to a feed"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Back: &w.Button{Label: "Записи", Icon: "back", Href: "/app/notes/nextcloud/zapisi"},
						Meta: &w.HeadSub{
							Parts: []w.HeadSubPart{
								w.Mark{Colour: "#4A6B52", Size: w.MarkH12},
								w.Text("nextcloud · Записи · "),
								w.Mono{Text: "10 August 2026, 11:05"},
								w.Text(" · "),
								w.Drop{
									Trigger: w.Button{Label: "3 of 12", Menu: true, Small: true, Title: "Neighbours"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Label: "Заметка со встречи", On: true, Href: "#"},
											w.MenuItem{Label: "Что почитать про CRDT", Href: "#"},
											w.MenuItem{Label: "Ремонт: что осталось", Href: "#"},
											w.MenuItem{Label: "Про сроки по сборнику", Href: "#"},
											w.MenuItem{Label: "Книги на осень", Href: "#"},
											w.MenuItem{Label: "Разбор третьей главы", Href: "#"},
											w.MenuItem{Label: "Вопросы к бухгалтеру", Href: "#"},
											w.MenuItem{Label: "Как устроить резервные копии", Href: "#"},
											w.MenuItem{Label: "Хлеб на закваске", Href: "#"},
											w.MenuItem{Label: "Заметки с конференции", Href: "#"},
											w.MenuItem{Label: "План на квартал", Href: "#"},
											w.MenuItem{Label: "Идеи для обложки", Href: "#"},
											w.MenuItem{Label: "Что взять на дачу", Href: "#"},
											w.MenuItem{Label: "Мысли о переезде", Href: "#"},
											w.MenuItem{Label: "Пароли Wi-Fi у родителей", Href: "#"},
											w.MenuItem{Label: "Список к отпуску", Href: "#"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnder,
									},
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Edit", Icon: "pencil", Kind: w.ButtonPrimary},
								w.Button{Label: ".md", Icon: "export", Title: "Export Markdown"},
								w.Button{Label: "Print", Icon: "print"},
								w.Button{
									Icon:  "code",
									Title: "Source",
									Href:  "/app/notes/nextcloud/zapisi/9e31-40b7-c012?view=source",
									Swap:  "note-main",
								},
								w.Seg{
									Options: []w.SegOption{
										{Label: "Full width", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012?width=full"},
										{Label: "Reading width", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012?width=read", On: true},
									},
									Swap:     "note-main",
									Tertiary: true,
								},
								w.Button{
									Icon:  "panel",
									Title: "Hide the side column",
									Side:  true,
									Href:  "/app/notes/nextcloud/zapisi/9e31-40b7-c012?side=0",
									Swap:  "note-main",
								},
								w.Drop{
									Trigger: w.Button{Icon: "dots", Title: "More"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Icon: "move", Label: "Move", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012/move"},
											w.MenuItem{Icon: "dup", Label: "Copy", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012/copy"},
											w.MenuItem{Icon: "link", Label: "Publish a link", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012/publish"},
										},
										Width: w.MenuWidth212,
										Pop:   w.MenuUnderEnd,
									},
								},
							},
						},
						Pad: w.HeadRule,
					},
					w.DocLayout{
						Items: []w.DocLayoutPart{
							w.Doc{
								Items: []w.DocPart{
									w.DocTitle{Text: "Заметка со встречи 10.08"},
									w.Prose{
										Parts: []w.Inline{
											w.Text("Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт."),
										},
										Variant: w.ProseLead,
									},
									w.DocTasks{
										Title: "Что делаем",
										Items: []w.DocTask{
											{Tick: w.Tick{Variant: w.TickNudge, Sign: true}, Text: "проверить changelog"},
											{Tick: w.Tick{Done: true, Variant: w.TickNudge, Sign: true}, Text: "попросить у Артёма скриншоты"},
										},
									},
									w.Prose{
										Parts: []w.Inline{
											w.Text("Перенос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг."),
										},
										Variant: w.ProseLeadAfter,
									},
								},
							},
							w.Docmeta{
								Sections: []w.DocmetaSec{
									{
										Title: w.Rubric{Text: "Tags", Items: []w.RubricPart{w.Badge{Label: "linked", Tone: w.BadgeLinked}}},
										Items: []w.DocmetaPart{
											w.Line{
												Block: true,
												Gap:   w.LineGapTight,
												Items: []w.LinePart{w.Tag{Label: "встречи"}, w.Tag{Label: "релиз"}},
											},
										},
									},
									{
										Title: w.Rubric{Text: "Related", Items: []w.RubricPart{w.Badge{Label: "2"}}},
										Items: []w.DocmetaPart{
											w.DocRefs{
												Items: []w.DocRef{
													{Name: "Синк-ап по релизу", What: w.Dim{Parts: []w.Inline{w.Text("· event · 10 Aug")}}},
													{Name: "Дописать раздел про кэш", What: w.Dim{Parts: []w.Inline{w.Text("· task")}}},
												},
											},
										},
									},
									{
										Title: w.Rubric{
											Text: "Attachments",
											Items: []w.RubricPart{
												w.Badge{Label: "2"},
												w.Drop{
													Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip", Small: true},
													Menu: w.Menu{
														Items: []w.MenuPart{
															w.MenuItem{
																Icon:  "upload",
																File:  &w.FileField{Form: "post-attach", Name: "file", Label: "From this computer"},
																Label: "From this computer",
															},
															w.MenuItem{Icon: "file", Label: "From Files"},
															w.MenuItem{Label: "Upload", NoScript: true, Form: "post-attach"},
														},
														Width: w.MenuWidth212,
														Pop:   w.MenuUnder,
													},
												},
											},
										},
										Items: []w.DocmetaPart{
											w.PostForm{
												ID:        "post-attach",
												Action:    "/app/notes/nextcloud/zapisi/9e31-40b7-c012/edit?op=attach",
												Fields:    []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
												Multipart: true,
											},
											w.DocAttach{
												Name:  "2026-08-10-sync-board.png",
												Size:  w.Dim{Parts: []w.Inline{w.Text("· 412 KB")}},
												Where: w.Badge{Label: "in the note"},
												Href:  "#",
											},
											w.DocAttach{
												Name:  "запись-встречи.m4a",
												Size:  w.Dim{Parts: []w.Inline{w.Text("· 24 MB")}},
												Where: w.Badge{Label: "sftpgo · vps / Documents / carrel"},
												Href:  "#",
											},
										},
									},
									{
										Title: w.Rubric{
											Text:  "The same note in other notebooks",
											Items: []w.RubricPart{w.Badge{Label: "1", Tone: w.BadgeLinked}},
										},
										Items: []w.DocmetaPart{
											w.DocRefs{
												Items: []w.DocRef{
													{
														Mark: &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11Inline},
														Name: "nextcloud · Дневник",
														Href: "#",
														What: w.Dim{Parts: []w.Inline{w.Text("· Text, tags differ")}},
													},
												},
											},
										},
									},
									{
										Title: w.Rubric{
											Text:  "Kept as the server sent them",
											Items: []w.RubricPart{w.Badge{Label: "4"}, w.Button{Label: "Show", Small: true}},
										},
										Items: []w.DocmetaPart{w.SecHint{Text: "Properties Carrel does not edit are stored byte for byte and go back untouched."}},
									},
									{
										Title: w.Rubric{Text: "Source"},
										Items: []w.DocmetaPart{w.Diag{Text: "UID   9e31-40b7-c012\nRead  2 min ago"}},
									},
								},
								Danger: &w.Danger{Button: w.Button{Label: "Delete note", Kind: w.ButtonDangerSolid}, Space: w.DangerAtEnd},
							},
						},
						View: w.DocViewMeasure,
					},
				},
				ID: "note-main",
			},
		},
	}
}

// Notes20 is frame «Заметка · правка» (s-notes-20).
func Notes20() Screen {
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
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   4,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked: w.TickedPart,
							Kind:   w.TickRowAll,
							Mark:   w.Mark{Kind: w.MarkMulti},
							Label:  "Combined notebook",
							Href:   "/app/notes",
							Meta:   "19",
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{
							Mark:    w.Mark{Colour: "#4A6B52"},
							Label:   "Записи",
							Href:    "/app/notes/nextcloud/zapisi",
							Meta:    "16",
							Current: true,
						},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "Общие с семьёй",
							Href:   "/app/notes/nextcloud/obshchie-s-semei",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New notebook"},
						w.Button{Icon: "server", Title: "Connect account"},
						w.Button{Icon: "link", Title: "Subscribe to a feed"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Docbar{
						Items: []w.DocbarPart{
							w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "note-edit"},
							w.Button{Label: "Cancel", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012"},
							w.Field{
								Parts: []w.FieldPart{
									w.Drop{
										Trigger: w.Pick{Value: "nextcloud · Записи", Mark: &w.Mark{Colour: "#4A6B52"}},
										Menu: w.Menu{
											Items: []w.MenuPart{
												w.MenuItem{
													Mark:  &w.Mark{Colour: "#4A6B52"},
													Label: "nextcloud · Записи",
													On:    true,
													Name:  "notebook",
													Value: "nextcloud/zapisi",
													Of:    "note-edit",
												},
												w.MenuItem{
													Mark:  &w.Mark{Colour: "#6B4E7A"},
													Label: "nextcloud · Дневник",
													Name:  "notebook",
													Value: "nextcloud/dnevnik",
													Of:    "note-edit",
												},
												w.MenuItem{
													Mark:   &w.Mark{Colour: "#3F6E8C"},
													Trail:  w.Badge{Label: "ro", Place: w.Pushed},
													Label:  "nextcloud · Общие с семьёй",
													Reason: "Read-only: this account cannot write here",
													Name:   "notebook",
													Value:  "nextcloud/semya",
													Of:     "note-edit",
												},
											},
											Width: w.MenuWidth290,
											Pop:   w.MenuUnder,
										},
									},
								},
								Width: w.FieldMD,
							},
							w.BarSep{},
							w.Button{Label: "B", Bold: true, Marks: w.MarkBold},
							w.Button{Label: "I", Variant: w.ButtonItalic, Marks: w.MarkItalic},
							w.Button{Label: "H2", Tertiary: true, Marks: w.MarkHeading},
							w.Button{Label: "• list", Tertiary: true, Marks: w.MarkList},
							w.Button{Folds: true, Label: "task", Icon: "task", Title: "Task", Tertiary: true, Marks: w.MarkTick},
							w.Button{Icon: "link", Title: "Link", Tertiary: true, Marks: w.MarkLink},
							w.Drop{
								Trigger: w.Button{Folds: true, Label: "Attach", Menu: true, Icon: "clip", Title: "Attach"},
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuItem{
											Icon: "upload",
											File: &w.FileField{Form: "note-edit", Name: "file", Label: "From this computer", List: "note-attachments"},
											Row: w.DocAttach{
												Name:   "{name}",
												Size:   w.Dim{Parts: []w.Inline{w.Text("· {size}")}},
												Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true},
											},
											Label: "From this computer",
										},
										w.MenuItem{Icon: "file", Label: "From Files"},
									},
									Width: w.MenuWidth212,
									Pop:   w.MenuUnder,
								},
							},
						},
						More: &w.Button{Icon: "dots", Title: "More"},
						End: []w.DocbarEnd{
							w.Check{Parts: []w.CheckPart{w.Text("Auto-save")}, Tertiary: true, AutoSave: "notes"},
							w.DraftNote{Text: "Draft in this window ·", Time: w.Mono{Text: "11:42"}, Saved: "Saved", Secondary: true},
							w.Kbd{Keys: "Ctrl+S", Secondary: true},
							w.Seg{Options: []w.SegOption{{Label: "Full width", On: true}, {Label: "Reading width"}}, Secondary: true},
							w.Button{Folds: true, Label: "Focus", Icon: "focus", Title: "Focus", Focuses: true},
						},
						Edit: true,
					},
					w.Runbar{
						Meter:    w.Meter{Percent: 0},
						Progress: "note-edit",
						Parts:    []w.RunbarPart{w.Text("Saving · "), w.Mono{Text: "0 of 0 MB"}},
					},
					w.DocLayout{
						Items: []w.DocLayoutPart{
							w.Doc{
								Items: []w.DocPart{
									w.Area{Text: "Заметка со встречи 10.08", Variant: w.AreaTitle, Name: "summary", Label: "Text"},
									w.DocFields{
										Items: []w.Field{
											w.Field{
												Label: "Date",
												Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "dtstart.date", Value: "2026-08-10", Label: "Date", Mono: true}},
												Width: w.FieldFix150,
											},
											w.Field{
												Label: "Time",
												Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "dtstart.time", Value: "11:05", Label: "Time", Mono: true}},
												Width: w.FieldFix130,
											},
											w.Field{
												Label: "Tags",
												Parts: []w.FieldPart{w.Input{Name: "categories", Value: "встречи, релиз", Label: "Tags"}},
												Width: w.FieldFlex3_320,
											},
											w.Field{
												Label: "Link",
												Parts: []w.FieldPart{w.Input{Name: "url", Placeholder: "optional", Label: "Link"}},
												Width: w.FieldFlex2_280,
											},
											w.Field{
												Label: "Related to",
												Parts: []w.FieldPart{
													w.TagInput{
														Parts: []w.TagInputPart{
															w.Tag{Label: "Синк-ап по релизу", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true},
															w.Tag{Label: "Дописать раздел про кэш", Mark: &w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, Removable: true},
														},
														Add: &w.TagAdd{Name: "related.add", Placeholder: "Title or UID", Label: "Add a link"},
													},
												},
												Width: w.FieldW100,
											},
										},
									},
									w.Area{
										Text:    "Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.\n\n## Что делаем\n\n- [ ] проверить changelog\n- [x] попросить у Артёма скриншоты\n\nПеренос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.",
										Variant: w.AreaBody,
										Focus:   true,
										Name:    "description",
										Label:   "Text",
									},
									w.DocNote{
										Parts: []w.Inline{
											w.Text("Properties Carrel does not know — "),
											w.Mono{Text: "X-JTX-COLOR"},
											w.Text(" and two more — are kept unchanged and not shown here."),
										},
									},
								},
								ID:        "note-edit",
								Action:    "/app/notes/nextcloud/zapisi/9e31-40b7-c012",
								Multipart: true,
							},
							w.Docmeta{
								Sections: []w.DocmetaSec{
									{
										Title: w.Rubric{
											Text: "Attachments",
											Items: []w.RubricPart{
												w.Badge{Label: "0"},
												w.Drop{
													Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip", Small: true},
													Menu: w.Menu{
														Items: []w.MenuPart{
															w.MenuItem{
																Icon: "upload",
																File: &w.FileField{Form: "note-edit", Name: "file", Label: "From this computer", List: "note-attachments"},
																Row: w.DocAttach{
																	Name:   "{name}",
																	Size:   w.Dim{Parts: []w.Inline{w.Text("· {size}")}},
																	Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true},
																},
																Label: "From this computer",
															},
															w.MenuItem{Icon: "file", Label: "From Files"},
														},
														Width: w.MenuWidth212,
														Pop:   w.MenuUnder,
													},
												},
											},
										},
										Items: []w.DocmetaPart{
											w.DocAttach{
												Name:   "2026-08-10-sync-board.png",
												Size:   w.Dim{Parts: []w.Inline{w.Text("· 412 KB")}},
												Where:  w.Badge{Label: "in the note"},
												Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true},
												Href:   "#",
											},
											w.DocAttach{
												Name:  "запись-встречи.m4a",
												Size:  w.Dim{Parts: []w.Inline{w.Text("· 24 MB")}},
												Where: w.Badge{Label: "sftpgo · vps / Documents / carrel"},
												Remove: &w.Button{
													Label: "Unlink",
													Small: true,
													Title: "Remove the link; the file stays in sftpgo · vps / Documents / carrel",
												},
												Href: "#",
											},
										},
										ID: "note-attachments",
									},
									{
										Title: w.Rubric{Text: "Source"},
										Items: []w.DocmetaPart{w.Diag{Text: "UID   9e31-40b7-c012\nRead  2 min ago"}},
									},
								},
								Danger: &w.Danger{Button: w.Button{Label: "Delete note", Kind: w.ButtonDangerSolid}, Space: w.DangerAtEnd},
							},
						},
					},
				},
			},
		},
	}
}

// Notes36 is frame «Заметка · правка с Auto-save» (s-notes-36).
func Notes36() Screen {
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
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   4,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked: w.TickedPart,
							Kind:   w.TickRowAll,
							Mark:   w.Mark{Kind: w.MarkMulti},
							Label:  "Combined notebook",
							Href:   "/app/notes",
							Meta:   "19",
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{
							Mark:    w.Mark{Colour: "#4A6B52"},
							Label:   "Записи",
							Href:    "/app/notes/nextcloud/zapisi",
							Meta:    "16",
							Current: true,
						},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "Общие с семьёй",
							Href:   "/app/notes/nextcloud/obshchie-s-semei",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New notebook"},
						w.Button{Icon: "server", Title: "Connect account"},
						w.Button{Icon: "link", Title: "Subscribe to a feed"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Docbar{
						Items: []w.DocbarPart{
							w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "note-edit"},
							w.Button{Label: "Cancel", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012"},
							w.Field{
								Parts: []w.FieldPart{
									w.Drop{
										Trigger: w.Pick{Value: "nextcloud · Записи", Mark: &w.Mark{Colour: "#4A6B52"}},
										Menu: w.Menu{
											Items: []w.MenuPart{
												w.MenuItem{
													Mark:  &w.Mark{Colour: "#4A6B52"},
													Label: "nextcloud · Записи",
													On:    true,
													Name:  "notebook",
													Value: "nextcloud/zapisi",
													Of:    "note-edit",
												},
												w.MenuItem{
													Mark:  &w.Mark{Colour: "#6B4E7A"},
													Label: "nextcloud · Дневник",
													Name:  "notebook",
													Value: "nextcloud/dnevnik",
													Of:    "note-edit",
												},
												w.MenuItem{
													Mark:   &w.Mark{Colour: "#3F6E8C"},
													Trail:  w.Badge{Label: "ro", Place: w.Pushed},
													Label:  "nextcloud · Общие с семьёй",
													Reason: "Read-only: this account cannot write here",
													Name:   "notebook",
													Value:  "nextcloud/semya",
													Of:     "note-edit",
												},
											},
											Width: w.MenuWidth290,
											Pop:   w.MenuUnder,
										},
									},
								},
								Width: w.FieldMD,
							},
							w.BarSep{},
							w.Button{Label: "B", Bold: true, Marks: w.MarkBold},
							w.Button{Label: "I", Variant: w.ButtonItalic, Marks: w.MarkItalic},
							w.Button{Label: "H2", Tertiary: true, Marks: w.MarkHeading},
							w.Button{Label: "• list", Tertiary: true, Marks: w.MarkList},
							w.Button{Folds: true, Label: "task", Icon: "task", Title: "Task", Tertiary: true, Marks: w.MarkTick},
							w.Button{Icon: "link", Title: "Link", Tertiary: true, Marks: w.MarkLink},
							w.Drop{
								Trigger: w.Button{Folds: true, Label: "Attach", Menu: true, Icon: "clip", Title: "Attach"},
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuItem{
											Icon: "upload",
											File: &w.FileField{Form: "note-edit", Name: "file", Label: "From this computer", List: "note-attachments"},
											Row: w.DocAttach{
												Name:   "{name}",
												Size:   w.Dim{Parts: []w.Inline{w.Text("· {size}")}},
												Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true},
											},
											Label: "From this computer",
										},
										w.MenuItem{Icon: "file", Label: "From Files"},
									},
									Width: w.MenuWidth212,
									Pop:   w.MenuUnder,
								},
							},
						},
						More: &w.Button{Icon: "dots", Title: "More"},
						End: []w.DocbarEnd{
							w.Check{On: true, Parts: []w.CheckPart{w.Text("Auto-save")}, Tertiary: true, AutoSave: "notes"},
							w.DraftNote{Text: "Saved ·", Time: w.Mono{Text: "11:44"}, Saved: "Saved", Secondary: true},
							w.Kbd{Keys: "Ctrl+S", Secondary: true},
							w.Seg{Options: []w.SegOption{{Label: "Full width", On: true}, {Label: "Reading width"}}, Secondary: true},
							w.Button{Folds: true, Label: "Focus", Icon: "focus", Title: "Focus", Focuses: true},
						},
						Edit: true,
					},
					w.Runbar{
						Meter:    w.Meter{Percent: 0},
						Progress: "note-edit",
						Parts:    []w.RunbarPart{w.Text("Saving · "), w.Mono{Text: "0 of 0 MB"}},
					},
					w.DocLayout{
						Items: []w.DocLayoutPart{
							w.Doc{
								Items: []w.DocPart{
									w.Area{Text: "Заметка со встречи 10.08", Variant: w.AreaTitle, Name: "summary", Label: "Text"},
									w.DocFields{
										Items: []w.Field{
											w.Field{
												Label: "Date",
												Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "dtstart.date", Value: "2026-08-10", Label: "Date", Mono: true}},
												Width: w.FieldFix150,
											},
											w.Field{
												Label: "Time",
												Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "dtstart.time", Value: "11:05", Label: "Time", Mono: true}},
												Width: w.FieldFix130,
											},
											w.Field{
												Label: "Tags",
												Parts: []w.FieldPart{w.Input{Name: "categories", Value: "встречи, релиз", Label: "Tags"}},
												Width: w.FieldFlex3_320,
											},
											w.Field{
												Label: "Link",
												Parts: []w.FieldPart{w.Input{Name: "url", Placeholder: "optional", Label: "Link"}},
												Width: w.FieldFlex2_280,
											},
											w.Field{
												Label: "Related to",
												Parts: []w.FieldPart{
													w.TagInput{
														Parts: []w.TagInputPart{
															w.Tag{Label: "Синк-ап по релизу", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true},
															w.Tag{Label: "Дописать раздел про кэш", Mark: &w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, Removable: true},
														},
														Add: &w.TagAdd{Name: "related.add", Placeholder: "Title or UID", Label: "Add a link"},
													},
												},
												Width: w.FieldW100,
											},
										},
									},
									w.Area{
										Text:    "Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.\n\n## Что делаем\n\n- [ ] проверить changelog\n- [x] попросить у Артёма скриншоты\n\nПеренос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.",
										Variant: w.AreaBody,
										Focus:   true,
										Name:    "description",
										Label:   "Text",
									},
									w.DocNote{
										Parts: []w.Inline{
											w.Text("Properties Carrel does not know — "),
											w.Mono{Text: "X-JTX-COLOR"},
											w.Text(" and two more — are kept unchanged and not shown here."),
										},
									},
								},
								ID:        "note-edit",
								Action:    "/app/notes/nextcloud/zapisi/9e31-40b7-c012",
								Multipart: true,
							},
							w.Docmeta{
								Sections: []w.DocmetaSec{
									{
										Title: w.Rubric{
											Text: "Attachments",
											Items: []w.RubricPart{
												w.Badge{Label: "0"},
												w.Drop{
													Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip", Small: true},
													Menu: w.Menu{
														Items: []w.MenuPart{
															w.MenuItem{
																Icon: "upload",
																File: &w.FileField{Form: "note-edit", Name: "file", Label: "From this computer", List: "note-attachments"},
																Row: w.DocAttach{
																	Name:   "{name}",
																	Size:   w.Dim{Parts: []w.Inline{w.Text("· {size}")}},
																	Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true},
																},
																Label: "From this computer",
															},
															w.MenuItem{Icon: "file", Label: "From Files"},
														},
														Width: w.MenuWidth212,
														Pop:   w.MenuUnder,
													},
												},
											},
										},
										Items: []w.DocmetaPart{
											w.DocAttach{
												Name:   "2026-08-10-sync-board.png",
												Size:   w.Dim{Parts: []w.Inline{w.Text("· 412 KB")}},
												Where:  w.Badge{Label: "in the note"},
												Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true},
												Href:   "#",
											},
											w.DocAttach{
												Name:  "запись-встречи.m4a",
												Size:  w.Dim{Parts: []w.Inline{w.Text("· 24 MB")}},
												Where: w.Badge{Label: "sftpgo · vps / Documents / carrel"},
												Remove: &w.Button{
													Label: "Unlink",
													Small: true,
													Title: "Remove the link; the file stays in sftpgo · vps / Documents / carrel",
												},
												Href: "#",
											},
										},
										ID: "note-attachments",
									},
									{
										Title: w.Rubric{Text: "Source"},
										Items: []w.DocmetaPart{w.Diag{Text: "UID   9e31-40b7-c012\nRead  2 min ago"}},
									},
								},
								Danger: &w.Danger{Button: w.Button{Label: "Delete note", Kind: w.ButtonDangerSolid}, Space: w.DangerAtEnd},
							},
						},
					},
				},
			},
		},
	}
}

// Notes30 is frame «Заметка · новая» (s-notes-30).
func Notes30() Screen {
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
					{Icon: "back", Label: "Back to list", Short: "Back", Href: "#"}}, Fold: true},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Записи", Meta: "16", Current: true},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Meta: "3"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#3F6E8C"},
							Label:  "Общие с семьёй",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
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
					w.Docbar{
						Items: []w.DocbarPart{
							w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "note-new"},
							w.Button{Label: "Cancel", Href: "/app/notes/nextcloud/zapisi"},
							w.Field{
								Parts: []w.FieldPart{
									w.Drop{
										Trigger: w.Pick{Value: "nextcloud · Записи", Mark: &w.Mark{Colour: "#4A6B52"}},
										Menu: w.Menu{
											Items: []w.MenuPart{
												w.MenuItem{
													Mark:  &w.Mark{Colour: "#4A6B52"},
													Label: "nextcloud · Записи",
													On:    true,
													Name:  "notebook",
													Value: "nextcloud/zapisi",
													Of:    "note-new",
												},
												w.MenuItem{
													Mark:  &w.Mark{Colour: "#6B4E7A"},
													Label: "nextcloud · Дневник",
													Name:  "notebook",
													Value: "nextcloud/dnevnik",
													Of:    "note-new",
												},
												w.MenuItem{
													Mark:   &w.Mark{Colour: "#3F6E8C"},
													Trail:  w.Badge{Label: "ro", Place: w.Pushed},
													Label:  "nextcloud · Общие с семьёй",
													Reason: "Read-only: this account cannot write here",
													Name:   "notebook",
													Value:  "nextcloud/semya",
													Of:     "note-new",
												},
											},
											Width: w.MenuWidth290,
											Pop:   w.MenuUnder,
										},
									},
								},
								Width: w.FieldMD,
							},
							w.BarSep{},
							w.Button{Label: "B", Bold: true, Marks: w.MarkBold},
							w.Button{Label: "I", Variant: w.ButtonItalic, Marks: w.MarkItalic},
							w.Button{Label: "H2", Tertiary: true, Marks: w.MarkHeading},
							w.Button{Label: "• list", Tertiary: true, Marks: w.MarkList},
							w.Button{Folds: true, Label: "task", Icon: "task", Title: "Task", Tertiary: true, Marks: w.MarkTick},
							w.Button{Icon: "link", Title: "Link", Tertiary: true, Marks: w.MarkLink},
							w.Drop{
								Trigger: w.Button{Folds: true, Label: "Attach", Menu: true, Icon: "clip", Title: "Attach"},
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuItem{
											Icon: "upload",
											File: &w.FileField{Form: "note-new", Name: "file", Label: "From this computer", List: "note-new-attachments"},
											Row: w.DocAttach{
												Name:   "{name}",
												Size:   w.Dim{Parts: []w.Inline{w.Text("· {size}")}},
												Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true},
											},
											Label: "From this computer",
										},
										w.MenuItem{Icon: "file", Label: "From Files"},
									},
									Width: w.MenuWidth212,
									Pop:   w.MenuUnder,
								},
							},
						},
						More: &w.Button{Icon: "dots", Title: "More"},
						End: []w.DocbarEnd{
							w.Check{Parts: []w.CheckPart{w.Text("Auto-save")}, Tertiary: true, AutoSave: "notes"},
							w.Kbd{Keys: "Ctrl+S", Secondary: true},
							w.Seg{Options: []w.SegOption{{Label: "Full width", On: true}, {Label: "Reading width"}}, Secondary: true},
							w.Button{Folds: true, Label: "Focus", Icon: "focus", Title: "Focus", Focuses: true},
						},
						Edit: true,
					},
					w.Runbar{
						Meter:    w.Meter{Percent: 0},
						Progress: "note-new",
						Parts:    []w.RunbarPart{w.Text("Saving · "), w.Mono{Text: "0 of 0 MB"}},
					},
					w.DocLayout{
						Items: []w.DocLayoutPart{
							w.Doc{
								Items: []w.DocPart{
									w.Area{Text: "", Variant: w.AreaTitle, Focus: true, Name: "summary", Label: "Text"},
									w.DocFields{
										Items: []w.Field{
											w.Field{
												Label: "Date",
												Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "dtstart.date", Value: "2026-08-10", Label: "Date", Mono: true}},
												Width: w.FieldFix150,
											},
											w.Field{
												Label: "Time",
												Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "dtstart.time", Value: "11:05", Label: "Time", Mono: true}},
												Width: w.FieldFix130,
											},
											w.Field{
												Label: "Tags",
												Parts: []w.FieldPart{w.Input{Name: "categories", Placeholder: "—", Label: "Tags"}},
												Width: w.FieldFlex3_320,
											},
											w.Field{
												Label: "Link",
												Parts: []w.FieldPart{w.Input{Name: "url", Placeholder: "optional", Label: "Link"}},
												Width: w.FieldFlex2_280,
											},
											w.Field{
												Label: "Related to",
												Parts: []w.FieldPart{
													w.TagInput{
														Parts: []w.TagInputPart{},
														Add:   &w.TagAdd{Name: "related.add", Placeholder: "Title or UID", Label: "Add a link"},
													},
												},
												Width: w.FieldW100,
											},
										},
									},
									w.Area{Text: "", Variant: w.AreaBody, Name: "description", Label: "Text"},
								},
								ID:        "note-new",
								Action:    "/app/notes/nextcloud/zapisi/new",
								Multipart: true,
							},
							w.Docmeta{
								Sections: []w.DocmetaSec{
									{
										Title: w.Rubric{
											Text: "Attachments",
											Items: []w.RubricPart{
												w.Badge{Label: "0"},
												w.Drop{
													Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip", Small: true},
													Menu: w.Menu{
														Items: []w.MenuPart{
															w.MenuItem{
																Icon: "upload",
																File: &w.FileField{Form: "note-new", Name: "file", Label: "From this computer", List: "note-new-attachments"},
																Row: w.DocAttach{
																	Name:   "{name}",
																	Size:   w.Dim{Parts: []w.Inline{w.Text("· {size}")}},
																	Remove: &w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true},
																},
																Label: "From this computer",
															},
															w.MenuItem{Icon: "file", Label: "From Files"},
														},
														Width: w.MenuWidth212,
														Pop:   w.MenuUnder,
													},
												},
											},
										},
										Items: []w.DocmetaPart{},
										ID:    "note-new-attachments",
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

// Notes4 is frame «Заметка · правка на весь экран, режим сосредоточения» (s-notes-4).
func Notes4() Screen {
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
			Main: w.Main{
				Items: []w.MainPart{
					w.Docbar{
						Items: []w.DocbarPart{
							w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "note-edit"},
							w.Button{Label: "Cancel", Href: "/app/notes/nextcloud/zapisi/9e31-40b7-c012"},
							w.Field{
								Parts: []w.FieldPart{
									w.Drop{
										Trigger: w.Pick{Value: "nextcloud · Записи", Mark: &w.Mark{Colour: "#4A6B52"}},
										Menu: w.Menu{
											Items: []w.MenuPart{
												w.MenuItem{
													Mark:  &w.Mark{Colour: "#4A6B52"},
													Label: "nextcloud · Записи",
													On:    true,
													Name:  "notebook",
													Value: "nextcloud/zapisi",
													Of:    "note-edit",
												},
												w.MenuItem{
													Mark:  &w.Mark{Colour: "#6B4E7A"},
													Label: "nextcloud · Дневник",
													Name:  "notebook",
													Value: "nextcloud/dnevnik",
													Of:    "note-edit",
												},
												w.MenuItem{
													Mark:   &w.Mark{Colour: "#3F6E8C"},
													Trail:  w.Badge{Label: "ro", Place: w.Pushed},
													Label:  "nextcloud · Общие с семьёй",
													Reason: "Read-only: this account cannot write here",
													Name:   "notebook",
													Value:  "nextcloud/semya",
													Of:     "note-edit",
												},
											},
											Width: w.MenuWidth290,
											Pop:   w.MenuUnder,
										},
									},
								},
								Width: w.FieldMD,
							},
							w.BarSep{},
							w.Button{Label: "B", Bold: true, Marks: w.MarkBold},
							w.Button{Label: "I", Variant: w.ButtonItalic, Marks: w.MarkItalic},
							w.Button{Label: "H2", Tertiary: true, Marks: w.MarkHeading},
							w.Button{Label: "• list", Tertiary: true, Marks: w.MarkList},
							w.Button{Folds: true, Label: "task", Icon: "task", Title: "Task", Tertiary: true, Marks: w.MarkTick},
							w.Button{Icon: "link", Title: "Link", Tertiary: true, Marks: w.MarkLink},
							w.Drop{
								Trigger: w.Button{Folds: true, Label: "Attach", Menu: true, Icon: "clip", Title: "Attach"},
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuItem{
											Icon:  "upload",
											File:  &w.FileField{Form: "note-edit", Name: "file", Label: "From this computer"},
											Label: "From this computer",
										},
										w.MenuItem{Icon: "file", Label: "From Files"},
									},
									Width: w.MenuWidth212,
									Pop:   w.MenuUnder,
								},
							},
						},
						More: &w.Button{Icon: "dots", Title: "More"},
						End: []w.DocbarEnd{
							w.Check{Parts: []w.CheckPart{w.Text("Auto-save")}, Tertiary: true, AutoSave: "notes"},
							w.DraftNote{Text: "Draft in this window ·", Time: w.Mono{Text: "11:42"}, Saved: "Saved", Secondary: true},
							w.Kbd{Keys: "Ctrl+S", Secondary: true},
							w.Seg{Options: []w.SegOption{{Label: "Full width", On: true}, {Label: "Reading width"}}, Secondary: true},
							w.Button{Folds: true, Label: "Focus", Icon: "focus", Variant: w.ButtonOnCard, Title: "Focus", Focuses: true},
						},
						Edit: true,
					},
					w.DocLayout{
						Items: []w.DocLayoutPart{
							w.Doc{
								Items: []w.DocPart{
									w.Area{Text: "Заметка со встречи 10.08", Variant: w.AreaTitle, Focus: true, Name: "summary", Label: "Text"},
									w.DocFields{
										Items: []w.Field{
											w.Field{
												Label: "Date",
												Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "dtstart.date", Value: "2026-08-10", Label: "Date", Mono: true}},
												Width: w.FieldFix150,
											},
											w.Field{
												Label: "Time",
												Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "dtstart.time", Value: "11:05", Label: "Time", Mono: true}},
												Width: w.FieldFix130,
											},
											w.Field{
												Label: "Tags",
												Parts: []w.FieldPart{w.Input{Name: "categories", Value: "встречи, релиз", Label: "Tags"}},
												Width: w.FieldFlex3_320,
											},
											w.Field{
												Label: "Link",
												Parts: []w.FieldPart{w.Input{Name: "url", Placeholder: "optional", Label: "Link"}},
												Width: w.FieldFlex2_280,
											},
											w.Field{
												Label: "Related to",
												Parts: []w.FieldPart{
													w.Drop{
														Open: true,
														Trigger: w.TagInput{
															Parts: []w.TagInputPart{
																w.Tag{Label: "Синк-ап по релизу", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true},
																w.Tag{Label: "Дописать раздел про кэш", Mark: &w.Mark{Colour: "#3F6E8C", Size: w.MarkH11}, Removable: true},
															},
															Add:   &w.TagAdd{Name: "related.add", Value: "ковал", Placeholder: "Title or UID", Label: "Add a link"},
															Focus: true,
														},
														Menu: w.Menu{
															Items: []w.MenuPart{
																w.MenuItem{
																	Mark:  &w.Mark{Colour: "#4A6B52"},
																	Trail: w.Dim{Parts: []w.Inline{w.Text("event · 10 Aug")}, Size: w.Dim11, Place: w.Pushed},
																	Label: "Звонок с Ковалёвой",
																	On:    true,
																},
																w.MenuItem{
																	Mark:  &w.Mark{Colour: "#3F6E8C"},
																	Trail: w.Dim{Parts: []w.Inline{w.Text("task · 14 Aug")}, Size: w.Dim11, Place: w.Pushed},
																	Label: "Ответить Анне по смете",
																},
																w.MenuItem{
																	Mark:  &w.Mark{Colour: "#4A6B52"},
																	Trail: w.Dim{Parts: []w.Inline{w.Text("contact")}, Size: w.Dim11, Place: w.Pushed},
																	Label: "Анна Ковалёва",
																},
																w.MenuSep{},
																w.MenuItem{Label: "By UID…", Tone: w.MenuToneDusty},
															},
															Width: w.MenuWidthFull,
															Pop:   w.MenuUnder,
														},
													},
												},
												Width: w.FieldW100,
											},
										},
									},
									w.Area{
										Text:    "Договорились заморозить ветку в среду.\n\nПисьмо пользователям пишет Анна, черновик к вечеру вторника. Виктор проверяет миграцию на копии базы — если не успевает, переносим на следующий спринт.\n\n## Что делаем\n\n- [ ] проверить changelog\n- [x] попросить у Артёма скриншоты\n\nПеренос старых вложений в новую папку — Виктор посмотрит, сколько их вообще, и скажет в четверг.",
										Variant: w.AreaBody,
										Name:    "description",
										Label:   "Text",
									},
									w.DocNote{
										Parts: []w.Inline{
											w.Text("Properties Carrel does not know — "),
											w.Mono{Text: "X-JTX-COLOR"},
											w.Text(" and two more — are kept unchanged and not shown here."),
										},
									},
								},
								ID:        "note-edit",
								Action:    "/app/notes/nextcloud/zapisi/9e31-40b7-c012",
								Multipart: true,
							},
						},
						View: w.DocViewFocus,
					},
				},
			},
		},
	}
}

// Notes5 is frame «Быстрая заметка поверх текущего экрана» (s-notes-5).
func Notes5() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary, Focus: true},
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
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						},
						On:   2,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.TickRow{
								Ticked:  w.TickedPart,
								Kind:    w.TickRowAll,
								Mark:    w.Mark{Kind: w.MarkMulti},
								Label:   "Combined calendar",
								Href:    "/app/calendar",
								Meta:    "10",
								Current: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "nextcloud"},
							w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Личный", Href: "/app/calendar/nextcloud/lichnyi", Meta: "5"},
							w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Href: "/app/calendar/nextcloud/rabota", Meta: "2"},
							w.TickRow{
								Ticked: w.TickedOff,
								Mark:   w.Mark{Colour: "#A05A2C"},
								Label:  "Дни рождения",
								Href:   "/app/calendar/nextcloud/dni-rozhdeniya",
								Meta:   "—",
								Hidden: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "radicale · vps"},
							w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Проекты", Href: "/app/calendar/radicale/proekty", Meta: "2"},
							w.TickRow{
								Mark:  w.Mark{Colour: "#8C6239"},
								Label: "Дежурства",
								Href:  "/app/calendar/radicale/dezhurstva",
								Meta:  "1",
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "baikal"},
							w.TickRow{Mark: w.Mark{Colour: "#9A9280"}, Label: "Общий", Href: "/app/calendar/baikal/obshchii", Error: true},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}},
							w.TickRow{
								Kind:  w.TickRowExternal,
								Mark:  w.Mark{Colour: "#8C6239"},
								Label: "Праздники РФ",
								Href:  "/app/calendar/prazdniki-rf/feed",
								Meta:  "3",
								Trail: w.Badge{Label: "ro"},
							},
							w.TickRow{
								Ticked: w.TickedOff,
								Kind:   w.TickRowExternal,
								Mark:   w.Mark{Colour: "#6B4E7A"},
								Label:  "Расписание лиги",
								Href:   "/app/calendar/raspisanie-ligi/feed",
								Meta:   "—",
								Hidden: true,
								Trail:  w.Badge{Label: "ro"},
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Tags"}},
						Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "релиз"}, w.Tag{Label: "работа"}},
					},
					w.RailFoot{
						Items: []w.RailFootPart{w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"}},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined calendar"},
							Subs: []w.HeadSub{
								w.HeadSub{
									Parts: []w.HeadSubPart{
										w.Text("5 of 7 calendars · 3 accounts · 10 – 16 August 2026 · "),
										w.Mono{Text: "Europe/Moscow"},
										w.Text(" · 7 events"),
									},
								},
							},
							Acts: &w.Acts{
								Items: []w.ActsPart{
									w.Split{
										Main: w.Button{Label: "New event", Icon: "plus", Kind: w.ButtonPrimary},
										More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
									},
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Monday · 10 August", Form: w.RubricInline}, Count: &w.Num{Value: 4}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e1"}},
									Mark:   w.Mark{Colour: "#3F6E8C"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Дежурство: первая линия")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "repeats weekly"}},
									Source: "nextcloud · Работа",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e2"}},
									Mark:   w.Mark{Colour: "#8C6239"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Дежурство: первая линия")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "repeats weekly"}},
									Source: "radicale · vps · Дежурства",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e3"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "10:00",
									Title:  []w.Inline{w.Text("Синк-ап по релизу")},
									Detail: "Переговорная 2",
									Badges: []w.Badge{w.Badge{Label: "4 attendees"}, w.Badge{Label: "repeats weekly"}},
									Source: "nextcloud · Личный",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e4"}},
									Mark:   w.Mark{Colour: "#3F6E8C"},
									Time:   "15:00",
									Title:  []w.Inline{w.Text("Созвон с подрядчиком")},
									Detail: "Jitsi",
									Badges: []w.Badge{w.Badge{Label: "tentative", Tone: w.BadgeAlert}},
									Source: "nextcloud · Работа",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Tuesday · 11 August", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e5"}},
									Mark:   w.Mark{Colour: "#6B4E7A"},
									Time:   "09:30",
									Title:  []w.Inline{w.Text("Ревью архитектуры")},
									Detail: "Переговорная 1",
									Badges: []w.Badge{w.Badge{Label: "2 attendees"}},
									Source: "radicale · vps · Проекты",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e6"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "18:00",
									Title:  []w.Inline{w.Text("Забрать документы")},
									Detail: "МФЦ, Мясницкая 13",
									Source: "nextcloud · Личный",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Wednesday · 12 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e7"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Поездка в Казань")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "day 1 of 3"}},
									Source: "nextcloud · Личный",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Thursday · 13 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e8"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Поездка в Казань")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "day 2 of 3"}},
									Source: "nextcloud · Личный",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Friday · 14 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e9"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Поездка в Казань")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "day 3 of 3"}},
									Source: "nextcloud · Личный",
								},
							},
						},
						w.PostForm{
							ID:     "events-sel",
							Action: "/app/calendar/op",
							Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
							Select: "/app/calendar",
						},
					},
				},
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					Action: "/app/notes/nextcloud/zapisi/quick",
					Icon:   "quill",
					Title:  "New note",
					Head: []w.SheetHeadPart{
						w.Drop{
							Trigger: w.Pick{Value: "nextcloud · Записи", Mark: &w.Mark{Colour: "#4A6B52"}, Variant: w.PickT12W200},
							Menu: w.Menu{
								Items: []w.MenuPart{
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#4A6B52"},
										Trail: w.Mono{Text: "last used", Variant: w.Mono10Dusty, Place: w.Pushed},
										Label: "nextcloud · Записи",
										On:    true,
										Name:  "into",
										Value: "nextcloud/zapisi",
									},
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#6B4E7A"},
										Label: "nextcloud · Дневник",
										Name:  "into",
										Value: "nextcloud/dnevnik",
									},
									w.MenuItem{
										Mark:   &w.Mark{Colour: "#3F6E8C"},
										Trail:  w.Badge{Label: "ro", Place: w.Pushed},
										Label:  "nextcloud · Общие с семьёй",
										Reason: "Read-only: nothing can be written here.",
									},
								},
								Width: w.MenuWidth290,
								Pop:   w.MenuUnderEnd,
							},
							Place: w.Pushed,
						},
						w.Close{Label: "Close"},
					},
					Body: []w.SheetPart{
						w.Area{
							Text:    "Позвонить в МФЦ во вторник до 12:00 — уточнить, нужен ли оригинал доверенности.",
							Variant: w.AreaBodySm,
							Focus:   true,
							Name:    "description",
							Label:   "Text",
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Save note", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Ctrl+Enter"},
						w.Button{
							Label:  "Open the card",
							Icon:   "expand",
							To:     "/app/notes/nextcloud/zapisi/quick?op=open",
							Submit: true,
						},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
				},
			},
		},
	}
}

// Notes6 is frame «Быстрая заметка · писать некуда» (s-notes-6).
func Notes6() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary, Focus: true},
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
							{Icon: "con", Label: "Contacts", Href: "#"},
							{Icon: "cal", Label: "Events", Href: "#"},
							{Icon: "task", Label: "Tasks", Href: "#"},
							{Icon: "note", Label: "Notes", Href: "#"},
							{Icon: "file", Label: "Files", Href: "#"},
							{Icon: "grid", Label: "Albums", Href: "#"},
							{Icon: "dup", Label: "Duplicates", Href: "#"},
						},
						On:   2,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.TickRow{
								Ticked: w.TickedOff,
								Kind:   w.TickRowAll,
								Mark:   w.Mark{Kind: w.MarkMulti},
								Label:  "Combined calendar",
								Href:   "/app/calendar",
								Meta:   "—",
							},
						},
					},
					w.Empty{Parts: []w.EmptyPart{w.Text("No account connected.")}},
					w.RailFoot{
						Items: []w.RailFootPart{
							w.Button{Icon: "plus", Title: "New calendar"},
							w.Button{Icon: "server", Title: "Connect account"},
							w.Button{Icon: "link", Title: "Subscribe to a feed"},
							w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
						},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Empty{Parts: []w.EmptyPart{w.Text("Connect an account to see address books, calendars and notebooks.")}},
					},
				},
				Height: w.ShellHeight340,
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					Icon:  "quill",
					Title: "New note",
					Head:  []w.SheetHeadPart{w.Close{Label: "Close", Place: w.Pushed}},
					Body: []w.SheetPart{
						w.Msg{
							Parts: []w.MsgPart{w.Text("There is nowhere to write: connect an account that holds notes first.")},
							Space: w.MsgFlush,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Connect account", Icon: "server", Kind: w.ButtonPrimary},
						w.Kbd{Keys: "Enter"},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
					Width: w.SheetWidth480,
				},
			},
		},
	}
}

// Notes7 is frame «Стрелка у кнопки» (s-notes-7).
func Notes7() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary},
					More: w.SplitDrop{
						Open:  true,
						Arrow: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Focus: true, Title: "More to create"},
						Menu: w.Menu{
							Items: []w.MenuPart{
								w.MenuItem{Icon: "con", Trail: w.Kbd{Keys: "C"}, Label: "Contact"},
								w.MenuItem{Icon: "cal", Trail: w.Kbd{Keys: "E"}, Label: "Event"},
								w.MenuItem{Icon: "task", Trail: w.Kbd{Keys: "T"}, Label: "Task"},
								w.MenuSep{},
								w.MenuItem{Icon: "upload", Label: "Upload file"},
								w.MenuSep{},
								w.MenuItem{Icon: "mail", Label: "Letter"},
							},
						},
					},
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
						{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
						{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
					},
					On:   2,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked:  w.TickedPart,
							Kind:    w.TickRowAll,
							Mark:    w.Mark{Kind: w.MarkMulti},
							Label:   "Combined calendar",
							Href:    "/app/calendar",
							Meta:    "10",
							Current: true,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Личный", Href: "/app/calendar/nextcloud/lichnyi", Meta: "5"},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Href: "/app/calendar/nextcloud/rabota", Meta: "2"},
						w.TickRow{
							Ticked: w.TickedOff,
							Mark:   w.Mark{Colour: "#A05A2C"},
							Label:  "Дни рождения",
							Href:   "/app/calendar/nextcloud/dni-rozhdeniya",
							Meta:   "—",
							Hidden: true,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "radicale · vps"},
						w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Проекты", Href: "/app/calendar/radicale/proekty", Meta: "2"},
						w.TickRow{
							Mark:  w.Mark{Colour: "#8C6239"},
							Label: "Дежурства",
							Href:  "/app/calendar/radicale/dezhurstva",
							Meta:  "1",
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "baikal"},
						w.TickRow{Mark: w.Mark{Colour: "#9A9280"}, Label: "Общий", Href: "/app/calendar/baikal/obshchii", Error: true},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}},
						w.TickRow{
							Kind:  w.TickRowExternal,
							Mark:  w.Mark{Colour: "#8C6239"},
							Label: "Праздники РФ",
							Href:  "/app/calendar/prazdniki-rf/feed",
							Meta:  "3",
							Trail: w.Badge{Label: "ro"},
						},
						w.TickRow{
							Ticked: w.TickedOff,
							Kind:   w.TickRowExternal,
							Mark:   w.Mark{Colour: "#6B4E7A"},
							Label:  "Расписание лиги",
							Href:   "/app/calendar/raspisanie-ligi/feed",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "релиз"}, w.Tag{Label: "работа"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New calendar"},
						w.Button{Icon: "server", Title: "Connect account"},
						w.Button{Icon: "link", Title: "Subscribe to a feed"},
						w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
					},
					About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
				},
			},
			Main: w.Main{
				Items: []w.MainPart{
					w.Head{
						Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined calendar"},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Text("5 of 7 calendars · 3 accounts · 10 – 16 August 2026 · "),
									w.Mono{Text: "Europe/Moscow"},
									w.Text(" · 7 events"),
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Split{
									Main: w.Button{Label: "New event", Icon: "plus", Kind: w.ButtonPrimary},
									More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
								},
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Monday · 10 August", Form: w.RubricInline}, Count: &w.Num{Value: 4}},
					w.List{
						Rows: []w.ListRow{
							w.TimeRow{
								Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e1"}},
								Mark:   w.Mark{Colour: "#3F6E8C"},
								Time:   "all day",
								Title:  []w.Inline{w.Text("Дежурство: первая линия")},
								Detail: "—",
								Badges: []w.Badge{w.Badge{Label: "repeats weekly"}},
								Source: "nextcloud · Работа",
							},
							w.TimeRow{
								Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e2"}},
								Mark:   w.Mark{Colour: "#8C6239"},
								Time:   "all day",
								Title:  []w.Inline{w.Text("Дежурство: первая линия")},
								Detail: "—",
								Badges: []w.Badge{w.Badge{Label: "repeats weekly"}},
								Source: "radicale · vps · Дежурства",
							},
							w.TimeRow{
								Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e3"}},
								Mark:   w.Mark{Colour: "#4A6B52"},
								Time:   "10:00",
								Title:  []w.Inline{w.Text("Синк-ап по релизу")},
								Detail: "Переговорная 2",
								Badges: []w.Badge{w.Badge{Label: "4 attendees"}, w.Badge{Label: "repeats weekly"}},
								Source: "nextcloud · Личный",
							},
							w.TimeRow{
								Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e4"}},
								Mark:   w.Mark{Colour: "#3F6E8C"},
								Time:   "15:00",
								Title:  []w.Inline{w.Text("Созвон с подрядчиком")},
								Detail: "Jitsi",
								Badges: []w.Badge{w.Badge{Label: "tentative", Tone: w.BadgeAlert}},
								Source: "nextcloud · Работа",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Tuesday · 11 August", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
					w.List{
						Rows: []w.ListRow{
							w.TimeRow{
								Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e5"}},
								Mark:   w.Mark{Colour: "#6B4E7A"},
								Time:   "09:30",
								Title:  []w.Inline{w.Text("Ревью архитектуры")},
								Detail: "Переговорная 1",
								Badges: []w.Badge{w.Badge{Label: "2 attendees"}},
								Source: "radicale · vps · Проекты",
							},
							w.TimeRow{
								Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e6"}},
								Mark:   w.Mark{Colour: "#4A6B52"},
								Time:   "18:00",
								Title:  []w.Inline{w.Text("Забрать документы")},
								Detail: "МФЦ, Мясницкая 13",
								Source: "nextcloud · Личный",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Wednesday · 12 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.TimeRow{
								Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e7"}},
								Mark:   w.Mark{Colour: "#4A6B52"},
								Time:   "all day",
								Title:  []w.Inline{w.Text("Поездка в Казань")},
								Detail: "—",
								Badges: []w.Badge{w.Badge{Label: "day 1 of 3"}},
								Source: "nextcloud · Личный",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Thursday · 13 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.TimeRow{
								Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e8"}},
								Mark:   w.Mark{Colour: "#4A6B52"},
								Time:   "all day",
								Title:  []w.Inline{w.Text("Поездка в Казань")},
								Detail: "—",
								Badges: []w.Badge{w.Badge{Label: "day 2 of 3"}},
								Source: "nextcloud · Личный",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Friday · 14 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.TimeRow{
								Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e9"}},
								Mark:   w.Mark{Colour: "#4A6B52"},
								Time:   "all day",
								Title:  []w.Inline{w.Text("Поездка в Казань")},
								Detail: "—",
								Badges: []w.Badge{w.Badge{Label: "day 3 of 3"}},
								Source: "nextcloud · Личный",
							},
						},
					},
					w.PostForm{
						ID:     "events-sel",
						Action: "/app/calendar/op",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
						Select: "/app/calendar",
					},
				},
			},
			Height: w.ShellHeight340,
		},
	}
}

// Notes8 is frame «Пункт «Contact» — лист поверх экрана» (s-notes-8).
func Notes8() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary, Focus: true},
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
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   2,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.TickRow{
								Ticked:  w.TickedPart,
								Kind:    w.TickRowAll,
								Mark:    w.Mark{Kind: w.MarkMulti},
								Label:   "Combined calendar",
								Href:    "/app/calendar",
								Meta:    "10",
								Current: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "nextcloud"},
							w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Личный", Href: "/app/calendar/nextcloud/lichnyi", Meta: "5"},
							w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Href: "/app/calendar/nextcloud/rabota", Meta: "2"},
							w.TickRow{
								Ticked: w.TickedOff,
								Mark:   w.Mark{Colour: "#A05A2C"},
								Label:  "Дни рождения",
								Href:   "/app/calendar/nextcloud/dni-rozhdeniya",
								Meta:   "—",
								Hidden: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "radicale · vps"},
							w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Проекты", Href: "/app/calendar/radicale/proekty", Meta: "2"},
							w.TickRow{
								Mark:  w.Mark{Colour: "#8C6239"},
								Label: "Дежурства",
								Href:  "/app/calendar/radicale/dezhurstva",
								Meta:  "1",
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "baikal"},
							w.TickRow{Mark: w.Mark{Colour: "#9A9280"}, Label: "Общий", Href: "/app/calendar/baikal/obshchii", Error: true},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}},
							w.TickRow{
								Kind:  w.TickRowExternal,
								Mark:  w.Mark{Colour: "#8C6239"},
								Label: "Праздники РФ",
								Href:  "/app/calendar/prazdniki-rf/feed",
								Meta:  "3",
								Trail: w.Badge{Label: "ro"},
							},
							w.TickRow{
								Ticked: w.TickedOff,
								Kind:   w.TickRowExternal,
								Mark:   w.Mark{Colour: "#6B4E7A"},
								Label:  "Расписание лиги",
								Href:   "/app/calendar/raspisanie-ligi/feed",
								Meta:   "—",
								Hidden: true,
								Trail:  w.Badge{Label: "ro"},
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Tags"}},
						Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "релиз"}, w.Tag{Label: "работа"}},
					},
					w.RailFoot{
						Items: []w.RailFootPart{
							w.Button{Icon: "plus", Title: "New calendar"},
							w.Button{Icon: "server", Title: "Connect account"},
							w.Button{Icon: "link", Title: "Subscribe to a feed"},
							w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
						},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined calendar"},
							Subs: []w.HeadSub{
								w.HeadSub{
									Parts: []w.HeadSubPart{
										w.Text("5 of 7 calendars · 3 accounts · 10 – 16 August 2026 · "),
										w.Mono{Text: "Europe/Moscow"},
										w.Text(" · 7 events"),
									},
								},
							},
							Acts: &w.Acts{
								Items: []w.ActsPart{
									w.Split{
										Main: w.Button{Label: "New event", Icon: "plus", Kind: w.ButtonPrimary},
										More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
									},
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Monday · 10 August", Form: w.RubricInline}, Count: &w.Num{Value: 4}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e1"}},
									Mark:   w.Mark{Colour: "#3F6E8C"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Дежурство: первая линия")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "repeats weekly"}},
									Source: "nextcloud · Работа",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e2"}},
									Mark:   w.Mark{Colour: "#8C6239"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Дежурство: первая линия")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "repeats weekly"}},
									Source: "radicale · vps · Дежурства",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e3"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "10:00",
									Title:  []w.Inline{w.Text("Синк-ап по релизу")},
									Detail: "Переговорная 2",
									Badges: []w.Badge{w.Badge{Label: "4 attendees"}, w.Badge{Label: "repeats weekly"}},
									Source: "nextcloud · Личный",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e4"}},
									Mark:   w.Mark{Colour: "#3F6E8C"},
									Time:   "15:00",
									Title:  []w.Inline{w.Text("Созвон с подрядчиком")},
									Detail: "Jitsi",
									Badges: []w.Badge{w.Badge{Label: "tentative", Tone: w.BadgeAlert}},
									Source: "nextcloud · Работа",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Tuesday · 11 August", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e5"}},
									Mark:   w.Mark{Colour: "#6B4E7A"},
									Time:   "09:30",
									Title:  []w.Inline{w.Text("Ревью архитектуры")},
									Detail: "Переговорная 1",
									Badges: []w.Badge{w.Badge{Label: "2 attendees"}},
									Source: "radicale · vps · Проекты",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e6"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "18:00",
									Title:  []w.Inline{w.Text("Забрать документы")},
									Detail: "МФЦ, Мясницкая 13",
									Source: "nextcloud · Личный",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Wednesday · 12 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e7"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Поездка в Казань")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "day 1 of 3"}},
									Source: "nextcloud · Личный",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Thursday · 13 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e8"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Поездка в Казань")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "day 2 of 3"}},
									Source: "nextcloud · Личный",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Friday · 14 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e9"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Поездка в Казань")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "day 3 of 3"}},
									Source: "nextcloud · Личный",
								},
							},
						},
						w.PostForm{
							ID:     "events-sel",
							Action: "/app/calendar/op",
							Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
							Select: "/app/calendar",
						},
					},
				},
				Height: w.ShellHeight340,
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					Action: "/app/contacts/nextcloud/kontakty/quick",
					Icon:   "con",
					Title:  "New contact",
					Head: []w.SheetHeadPart{
						w.Drop{
							Trigger: w.Pick{Value: "nextcloud · Контакты", Mark: &w.Mark{Colour: "#4A6B52"}, Variant: w.PickT12W200},
							Menu: w.Menu{
								Items: []w.MenuPart{
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#4A6B52"},
										Trail: w.Mono{Text: "last used", Variant: w.Mono10Dusty, Place: w.Pushed},
										Label: "nextcloud · Контакты",
										On:    true,
										Name:  "into",
										Value: "nextcloud/kontakty",
									},
									w.MenuItem{Mark: &w.Mark{Colour: "#A05A2C"}, Label: "nextcloud · Архив", Name: "into", Value: "nextcloud/arhiv"},
									w.MenuItem{
										Mark:   &w.Mark{Colour: "#6B4E7A"},
										Trail:  w.Badge{Label: "ro", Place: w.Pushed},
										Label:  "radicale · vps · Команда",
										Reason: "Read-only: nothing can be written here.",
									},
								},
								Width: w.MenuWidth290,
								Pop:   w.MenuUnderEnd,
							},
							Place: w.Pushed,
						},
						w.Close{Label: "Close"},
					},
					Body: []w.SheetPart{
						w.SheetFields{
							Items: []w.Field{
								w.Field{
									Label: "Display name",
									Parts: []w.FieldPart{w.Input{Name: "fn", Placeholder: "Given Family", Label: "Display name", Focus: true}},
									Place: w.Grown,
								},
								w.Field{
									Label: "Phone",
									Parts: []w.FieldPart{w.Input{Name: "tel", Placeholder: "+7 …", Label: "Phone", Mono: true}},
									Width: w.FieldFill200,
								},
								w.Field{
									Label: "Email",
									Parts: []w.FieldPart{w.Input{Name: "email", Placeholder: "name@example.org", Label: "Email"}},
									Width: w.FieldFill200,
								},
							},
						},
						w.Dim{
							Parts:   []w.Inline{w.Text("Everything else is filled in on the card.")},
							Size:    w.Dim11_5,
							Variant: w.DimWrap,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Save contact", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Enter"},
						w.Button{
							Label:  "Open the card",
							Icon:   "expand",
							To:     "/app/contacts/nextcloud/kontakty/quick?op=open",
							Submit: true,
						},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
				},
				Pad: w.ScrimPad26,
			},
		},
	}
}

// Notes9 is frame «Пункт «Event»» (s-notes-9).
func Notes9() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary, Focus: true},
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
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   1,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.TickRow{
								Ticked:  w.TickedPart,
								Kind:    w.TickRowAll,
								Mark:    w.Mark{Kind: w.MarkMulti},
								Label:   "Combined address book",
								Href:    "/app/contacts",
								Meta:    "10",
								Current: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "nextcloud"},
							w.TickRow{
								Mark:  w.Mark{Colour: "#4A6B52"},
								Label: "Контакты",
								Href:  "/app/contacts/nextcloud/kontakty",
								Meta:  "6",
							},
							w.TickRow{Mark: w.Mark{Colour: "#A05A2C"}, Label: "Архив", Href: "/app/contacts/nextcloud/arkhiv", Meta: "2"},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "radicale · vps"},
							w.TickRow{
								Mark:  w.Mark{Colour: "#6B4E7A"},
								Label: "Команда",
								Href:  "/app/contacts/radicale/komanda",
								Meta:  "2",
								Trail: w.Badge{Label: "ro"},
							},
							w.TickRow{
								Ticked: w.TickedOff,
								Mark:   w.Mark{Colour: "#8C6239"},
								Label:  "Рассылки",
								Href:   "/app/contacts/radicale/rassylki",
								Meta:   "—",
								Hidden: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Tags"}},
						Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "работа"}, w.Tag{Label: "издательство"}},
					},
					w.RailFoot{
						Items: []w.RailFootPart{w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"}},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined address book"},
							Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("3 of 4 books · 2 accounts · 7 cards")}}},
							Acts:  &w.Acts{Items: []w.ActsPart{w.Button{Label: "New contact", Icon: "plus", Kind: w.ButtonPrimary}}},
						},
						w.ListGroup{Title: w.Rubric{Text: "А", Form: w.RubricInline}, Count: &w.Num{Value: 3}},
						w.List{
							Rows: []w.ListRow{
								w.FaceRow{
									Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "contacts-sel", Name: "item", Value: "c1"}},
									Mark:     w.Mark{Colour: "#4A6B52"},
									Avatar:   w.Avatar{Initials: "АС"},
									Title:    []w.Inline{w.Text("Алексей Смирнов")},
									Subtitle: "+7 916 200-71-15",
									Detail:   "—",
									Caption:  "—",
									Source:   "nextcloud · Контакты",
								},
								w.FaceRow{
									Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "contacts-sel", Name: "item", Value: "c2"}},
									Mark:       w.Mark{Colour: "#4A6B52"},
									Avatar:     w.Avatar{Initials: "АК"},
									Title:      []w.Inline{w.Text("Анна Ковалёва")},
									Strong:     true,
									TitleBadge: &w.Badge{Label: "linked ×3", Tone: w.BadgeLinked},
									Subtitle:   "+7 912 445-10-88",
									Detail:     "a.kovaleva@example.org",
									Caption:    "Издательство «Слово»",
									Source:     "3 sources",
									SourceHint: "nextcloud · Контакты, nextcloud · Архив, radicale · vps · Команда",
									On:         true,
								},
								w.FaceRow{
									Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "contacts-sel", Name: "item", Value: "c3"}},
									Mark:       w.Mark{Colour: "#6B4E7A"},
									Avatar:     w.Avatar{Photo: true},
									Title:      []w.Inline{w.Text("Артём Белов")},
									TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
									Subtitle:   "+7 903 118-22-04",
									Detail:     "a.belov@example.org",
									Caption:    "Тензор",
									Source:     "2 sources",
									SourceHint: "nextcloud · Контакты, radicale · vps · Команда",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "В", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
						w.List{
							Rows: []w.ListRow{
								w.FaceRow{
									Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "contacts-sel", Name: "item", Value: "c4"}},
									Mark:     w.Mark{Colour: "#A05A2C"},
									Avatar:   w.Avatar{Initials: "ВЛ"},
									Title:    []w.Inline{w.Text("Вера Лебедева")},
									Subtitle: "+7 905 331-09-42",
									Detail:   "vera@example.net",
									Caption:  "—",
									Source:   "nextcloud · Архив",
								},
								w.FaceRow{
									Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "contacts-sel", Name: "item", Value: "c5"}},
									Mark:     w.Mark{Colour: "#4A6B52"},
									Avatar:   w.Avatar{Initials: "ВГ"},
									Title:    []w.Inline{w.Text("Виктор Гончаров")},
									Subtitle: "—",
									Detail:   "v.goncharov@example.org",
									Caption:  "Городская библиотека №4",
									Source:   "nextcloud · Контакты",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Л", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.FaceRow{
									Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "contacts-sel", Name: "item", Value: "c6"}},
									Mark:     w.Mark{Colour: "#4A6B52"},
									Avatar:   w.Avatar{Photo: true},
									Title:    []w.Inline{w.Text("Лебедева Вера")},
									Subtitle: "+7 905 331-09-42",
									Detail:   "v.lebedeva@example.org",
									Caption:  "Библиотека №4",
									Source:   "nextcloud · Контакты",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "М", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.FaceRow{
									Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "contacts-sel", Name: "item", Value: "c7"}},
									Mark:     w.Mark{Colour: "#4A6B52"},
									Avatar:   w.Avatar{Initials: "МЕ"},
									Title:    []w.Inline{w.Text("Михаил Енученко")},
									Subtitle: "—",
									Detail:   "mix@example.org",
									Caption:  "—",
									Source:   "nextcloud · Контакты",
								},
							},
						},
						w.PostForm{
							ID:     "contacts-sel",
							Action: "/app/contacts/op",
							Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
							Select: "/app/contacts",
						},
					},
				},
				Height: w.ShellHeight340,
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					Action: "/app/calendar/nextcloud/lichnyj/quick",
					Icon:   "cal",
					Title:  "New event",
					Head: []w.SheetHeadPart{
						w.Drop{
							Trigger: w.Pick{Value: "nextcloud · Личный", Mark: &w.Mark{Colour: "#4A6B52"}, Variant: w.PickT12W200},
							Menu: w.Menu{
								Items: []w.MenuPart{
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#4A6B52"},
										Trail: w.Mono{Text: "last used", Variant: w.Mono10Dusty, Place: w.Pushed},
										Label: "nextcloud · Личный",
										On:    true,
										Name:  "into",
										Value: "nextcloud/lichnyj",
									},
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#3F6E8C"},
										Label: "nextcloud · Работа",
										Name:  "into",
										Value: "nextcloud/rabota",
									},
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#A05A2C"},
										Label: "nextcloud · Дни рождения",
										Name:  "into",
										Value: "nextcloud/dni-rozhdeniya",
									},
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#6B4E7A"},
										Label: "radicale · vps · Проекты",
										Name:  "into",
										Value: "radicale/proekty",
									},
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#8C6239"},
										Label: "radicale · vps · Дежурства",
										Name:  "into",
										Value: "radicale/dezhurstva",
									},
									w.MenuItem{Mark: &w.Mark{Colour: "#9A9280"}, Label: "baikal · Общий", Name: "into", Value: "baikal/obshchij"},
								},
								Width: w.MenuWidth290,
								Pop:   w.MenuUnderEnd,
							},
							Place: w.Pushed,
						},
						w.Close{Label: "Close"},
					},
					Body: []w.SheetPart{
						w.SheetFields{
							Items: []w.Field{
								w.Field{
									Label: "Title",
									Parts: []w.FieldPart{w.Input{Name: "title", Value: "Забрать документы", Label: "Title", Focus: true}},
									Place: w.Grown,
								},
								w.Field{
									Label: "Date",
									Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "date", Value: "2026-08-11", Label: "Date", Mono: true}},
									Width: w.FieldFix130,
								},
								w.Field{
									Label: "Start",
									Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "start", Value: "18:00", Label: "Start", Mono: true}},
									Width: w.FieldFix96,
								},
								w.Field{
									Label: "End",
									Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "end", Value: "18:40", Label: "End", Mono: true, Follows: "start"}},
									Width: w.FieldFix96,
								},
								w.Field{
									Label: "\u00a0",
									Parts: []w.FieldPart{w.Check{Name: "allday", Value: "1", Disables: "start end", Parts: []w.CheckPart{w.Text("All day")}}},
									Width: w.FieldFill120,
								},
								w.Field{
									Label: "Remind",
									Parts: []w.FieldPart{
										w.Pick{
											Name: "remind",
											Options: []w.PickOption{
												{Value: "at.the.time", Label: "At the time"},
												{Value: "5.minutes.before", Label: "5 minutes before"},
												{Value: "10.minutes.before", Label: "10 minutes before", On: true},
												{Value: "30.minutes.before", Label: "30 minutes before"},
												{Value: "1.hour.before", Label: "1 hour before"},
												{Value: "1.day.before", Label: "1 day before"},
												{Value: "custom", Label: "Custom…", Shows: "remind.count remind.unit"},
												{Value: "none", Label: "No reminder"},
											},
											Label: "Remind",
										},
									},
									Width: w.FieldFill200,
								},
								w.Field{
									Hidden: true,
									Label:  "How long",
									Parts:  []w.FieldPart{w.Input{Name: "remind.count", Value: "1", Label: "How long", Mono: true, Numeric: true}},
									Width:  w.FieldXS,
								},
								w.Field{
									Hidden: true,
									Label:  "Unit",
									Parts: []w.FieldPart{
										w.Pick{
											Name: "remind.unit",
											Options: []w.PickOption{
												{Value: "minutes", Label: "minutes before"},
												{Value: "hours", Label: "hours before"},
												{Value: "days", Label: "days before", On: true},
												{Value: "weeks", Label: "weeks before"},
											},
											Label: "Unit",
										},
									},
									Width: w.FieldSM,
								},
							},
						},
						w.Dim{
							Parts: []w.Inline{
								w.Text("Repeats, guests and more live on the card. A reminder is set here because that is why most events are created."),
							},
							Size:    w.Dim11_5,
							Variant: w.DimWrap,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Save event", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Enter"},
						w.Button{
							Label:  "Open the card",
							Icon:   "expand",
							To:     "/app/calendar/nextcloud/lichnyj/quick?op=open",
							Submit: true,
						},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
				},
				Pad: w.ScrimPad26,
			},
		},
	}
}

// Notes10 is frame «Пункт «Task»» (s-notes-10).
func Notes10() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary, Focus: true},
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
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   4,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.TickRow{
								Ticked:  w.TickedPart,
								Kind:    w.TickRowAll,
								Mark:    w.Mark{Kind: w.MarkMulti},
								Label:   "Combined notebook",
								Href:    "/app/notes",
								Meta:    "19",
								Current: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "nextcloud"},
							w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Записи", Href: "/app/notes/nextcloud/zapisi", Meta: "3"},
							w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
							w.TickRow{
								Ticked: w.TickedOff,
								Mark:   w.Mark{Colour: "#3F6E8C"},
								Label:  "Общие с семьёй",
								Href:   "/app/notes/nextcloud/obshchie-s-semei",
								Meta:   "—",
								Hidden: true,
								Trail:  w.Badge{Label: "ro"},
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Tags"}},
						Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
					},
					w.RailFoot{
						Items: []w.RailFootPart{w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"}},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined notebook"},
							Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("2 of 3 notebooks · 17 notes · VJOURNAL")}}},
							Acts:  &w.Acts{Items: []w.ActsPart{w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary}}},
						},
						w.ListGroup{Title: w.Rubric{Text: "August 2026", Form: w.RubricInline}, Count: &w.Num{Value: 3}},
						w.List{
							Rows: []w.ListRow{
								w.ExcerptRow{
									Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n1"}},
									Mark:       w.Mark{Colour: "#4A6B52"},
									Title:      []w.Inline{w.Text("Заметка со встречи 10.08")},
									Strong:     true,
									TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
									Excerpt:    "Договорились заморозить ветку в среду.",
									Date:       "10 Aug",
									Source:     "nextcloud · Записи",
									On:         true,
								},
								w.ExcerptRow{
									Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n2"}},
									Mark:       w.Mark{Colour: "#4A6B52"},
									Title:      []w.Inline{w.Text("Что почитать про CRDT")},
									TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
									Excerpt:    "Кляйн, глава 5; статья Шапиро 2011; демка automerge — посмотреть, как они решают конфликт двух правок одного поля.",
									Date:       "8 Aug",
									Source:     "2 sources",
									SourceHint: "nextcloud · Записи, nextcloud · Дневник",
								},
								w.ExcerptRow{
									Pick:    &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n3"}},
									Mark:    w.Mark{Colour: "#6B4E7A"},
									Title:   []w.Inline{w.Text("Про дорогу до дачи")},
									Excerpt: "Съезд после заправки, потом грунтовка два километра…",
									Date:    "3 Aug",
									Source:  "nextcloud · Дневник",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "July 2026", Form: w.RubricInline}, Count: &w.Num{Value: 14}},
						w.List{
							Rows: []w.ListRow{
								w.ExcerptRow{
									Pick:    &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n4"}},
									Mark:    w.Mark{Colour: "#4A6B52"},
									Title:   []w.Inline{w.Text("Про сроки по сборнику")},
									Excerpt: "Анна просит две недели на вёрстку после сдачи текста.",
									Date:    "21 Jul",
									Source:  "nextcloud · Записи",
								},
							},
						},
						w.PostForm{
							ID:     "notes-sel",
							Action: "/app/notes/op",
							Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
							Select: "/app/notes",
						},
					},
				},
				Height: w.ShellHeight340,
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					Action: "/app/tasks/nextcloud/dela/quick",
					Icon:   "task",
					Title:  "New task",
					Head: []w.SheetHeadPart{
						w.Drop{
							Trigger: w.Pick{Value: "nextcloud · Дела", Mark: &w.Mark{Colour: "#4A6B52"}, Variant: w.PickT12W200},
							Menu: w.Menu{
								Items: []w.MenuPart{
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#4A6B52"},
										Trail: w.Mono{Text: "last used", Variant: w.Mono10Dusty, Place: w.Pushed},
										Label: "nextcloud · Дела",
										On:    true,
										Name:  "into",
										Value: "nextcloud/dela",
									},
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#3F6E8C"},
										Label: "nextcloud · Работа",
										Name:  "into",
										Value: "nextcloud/rabota",
									},
								},
								Width: w.MenuWidth290,
								Pop:   w.MenuUnderEnd,
							},
							Place: w.Pushed,
						},
						w.Close{Label: "Close"},
					},
					Body: []w.SheetPart{
						w.SheetFields{
							Items: []w.Field{
								w.Field{
									Label: "Summary",
									Parts: []w.FieldPart{w.Input{Name: "summary", Value: "Отправить документы в МФЦ", Label: "Summary", Focus: true}},
									Place: w.Grown,
								},
								w.Field{
									Label: "Due date",
									Parts: []w.FieldPart{
										w.Input{Kind: w.InputDate, Name: "due.date", Placeholder: "YYYY-MM-DD", Label: "Due date", Mono: true},
									},
									Width: w.FieldFix130,
								},
								w.Field{
									Label: "Due time",
									Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "due.time", Placeholder: "--:--", Label: "Due time", Mono: true}},
									Width: w.FieldFix96,
								},
								w.Field{
									Label: "Remind",
									Parts: []w.FieldPart{
										w.Pick{
											Name: "remind",
											Options: []w.PickOption{
												{Value: "at.the.time", Label: "At the time"},
												{Value: "5.minutes.before", Label: "5 minutes before"},
												{Value: "10.minutes.before", Label: "10 minutes before"},
												{Value: "30.minutes.before", Label: "30 minutes before"},
												{Value: "1.hour.before", Label: "1 hour before"},
												{Value: "1.day.before", Label: "1 day before"},
												{Value: "custom", Label: "Custom…", Shows: "remind.count remind.unit remind.at"},
												{Value: "none", Label: "No reminder", On: true},
											},
											Label: "Remind",
										},
									},
									Width: w.FieldFill200,
								},
								w.Field{
									Hidden: true,
									Label:  "How long",
									Parts:  []w.FieldPart{w.Input{Name: "remind.count", Value: "1", Label: "How long", Mono: true, Numeric: true}},
									Width:  w.FieldXS,
								},
								w.Field{
									Hidden: true,
									Label:  "Unit",
									Parts: []w.FieldPart{
										w.Pick{
											Name: "remind.unit",
											Options: []w.PickOption{
												{Value: "minutes", Label: "minutes before"},
												{Value: "hours", Label: "hours before"},
												{Value: "days", Label: "days before", On: true},
												{Value: "weeks", Label: "weeks before"},
											},
											Label: "Unit",
										},
									},
									Width: w.FieldSM,
								},
								w.Field{
									Hidden: true,
									Label:  "At",
									Parts:  []w.FieldPart{w.Input{Kind: w.InputTime, Name: "remind.at", Value: "09:00", Label: "At", Mono: true}},
									Width:  w.FieldXS,
								},
							},
						},
						w.Dim{
							Parts: []w.Inline{
								w.Text("No time means the whole day. A task with no due date is a task all the same — both may stay empty."),
							},
							Size:    w.Dim11_5,
							Variant: w.DimWrap,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Save task", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Enter"},
						w.Button{Label: "Open the card", Icon: "expand", To: "/app/tasks/nextcloud/dela/quick?op=open", Submit: true},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
				},
				Pad: w.ScrimPad26,
			},
		},
	}
}

// Notes35 is frame «Пункт «Task» · своё напоминание» (s-notes-35).
func Notes35() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary, Focus: true},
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
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   4,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.TickRow{
								Ticked:  w.TickedPart,
								Kind:    w.TickRowAll,
								Mark:    w.Mark{Kind: w.MarkMulti},
								Label:   "Combined notebook",
								Href:    "/app/notes",
								Meta:    "19",
								Current: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "nextcloud"},
							w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Записи", Href: "/app/notes/nextcloud/zapisi", Meta: "3"},
							w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Дневник", Href: "/app/notes/nextcloud/dnevnik", Meta: "3"},
							w.TickRow{
								Ticked: w.TickedOff,
								Mark:   w.Mark{Colour: "#3F6E8C"},
								Label:  "Общие с семьёй",
								Href:   "/app/notes/nextcloud/obshchie-s-semei",
								Meta:   "—",
								Hidden: true,
								Trail:  w.Badge{Label: "ro"},
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Tags"}},
						Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "встречи"}, w.Tag{Label: "книги"}, w.Tag{Label: "релиз"}},
					},
					w.RailFoot{
						Items: []w.RailFootPart{w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"}},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined notebook"},
							Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("2 of 3 notebooks · 17 notes · VJOURNAL")}}},
							Acts:  &w.Acts{Items: []w.ActsPart{w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary}}},
						},
						w.ListGroup{Title: w.Rubric{Text: "August 2026", Form: w.RubricInline}, Count: &w.Num{Value: 3}},
						w.List{
							Rows: []w.ListRow{
								w.ExcerptRow{
									Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n1"}},
									Mark:       w.Mark{Colour: "#4A6B52"},
									Title:      []w.Inline{w.Text("Заметка со встречи 10.08")},
									Strong:     true,
									TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
									Excerpt:    "Договорились заморозить ветку в среду.",
									Date:       "10 Aug",
									Source:     "nextcloud · Записи",
									On:         true,
								},
								w.ExcerptRow{
									Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n2"}},
									Mark:       w.Mark{Colour: "#4A6B52"},
									Title:      []w.Inline{w.Text("Что почитать про CRDT")},
									TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
									Excerpt:    "Кляйн, глава 5; статья Шапиро 2011; демка automerge — посмотреть, как они решают конфликт двух правок одного поля.",
									Date:       "8 Aug",
									Source:     "2 sources",
									SourceHint: "nextcloud · Записи, nextcloud · Дневник",
								},
								w.ExcerptRow{
									Pick:    &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n3"}},
									Mark:    w.Mark{Colour: "#6B4E7A"},
									Title:   []w.Inline{w.Text("Про дорогу до дачи")},
									Excerpt: "Съезд после заправки, потом грунтовка два километра…",
									Date:    "3 Aug",
									Source:  "nextcloud · Дневник",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "July 2026", Form: w.RubricInline}, Count: &w.Num{Value: 14}},
						w.List{
							Rows: []w.ListRow{
								w.ExcerptRow{
									Pick:    &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "notes-sel", Name: "item", Value: "n4"}},
									Mark:    w.Mark{Colour: "#4A6B52"},
									Title:   []w.Inline{w.Text("Про сроки по сборнику")},
									Excerpt: "Анна просит две недели на вёрстку после сдачи текста.",
									Date:    "21 Jul",
									Source:  "nextcloud · Записи",
								},
							},
						},
						w.PostForm{
							ID:     "notes-sel",
							Action: "/app/notes/op",
							Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
							Select: "/app/notes",
						},
					},
				},
				Height: w.ShellHeight340,
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					Action: "/app/tasks/nextcloud/dela/quick",
					Icon:   "task",
					Title:  "New task",
					Head: []w.SheetHeadPart{
						w.Drop{
							Trigger: w.Pick{Value: "nextcloud · Дела", Mark: &w.Mark{Colour: "#4A6B52"}, Variant: w.PickT12W200},
							Menu: w.Menu{
								Items: []w.MenuPart{
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#4A6B52"},
										Trail: w.Mono{Text: "last used", Variant: w.Mono10Dusty, Place: w.Pushed},
										Label: "nextcloud · Дела",
										On:    true,
										Name:  "into",
										Value: "nextcloud/dela",
									},
									w.MenuItem{
										Mark:  &w.Mark{Colour: "#3F6E8C"},
										Label: "nextcloud · Работа",
										Name:  "into",
										Value: "nextcloud/rabota",
									},
								},
								Width: w.MenuWidth290,
								Pop:   w.MenuUnderEnd,
							},
							Place: w.Pushed,
						},
						w.Close{Label: "Close"},
					},
					Body: []w.SheetPart{
						w.SheetFields{
							Items: []w.Field{
								w.Field{
									Label: "Summary",
									Parts: []w.FieldPart{w.Input{Name: "summary", Value: "Отправить документы в МФЦ", Label: "Summary"}},
									Place: w.Grown,
								},
								w.Field{
									Label: "Due date",
									Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "due.date", Value: "2026-08-07", Label: "Due date", Mono: true}},
									Width: w.FieldFix130,
								},
								w.Field{
									Label: "Due time",
									Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "due.time", Placeholder: "--:--", Label: "Due time", Mono: true}},
									Width: w.FieldFix96,
								},
								w.Field{
									Label: "Remind",
									Parts: []w.FieldPart{
										w.Pick{
											Name: "remind",
											Options: []w.PickOption{
												{Value: "at.the.time", Label: "At the time"},
												{Value: "5.minutes.before", Label: "5 minutes before"},
												{Value: "10.minutes.before", Label: "10 minutes before"},
												{Value: "30.minutes.before", Label: "30 minutes before"},
												{Value: "1.hour.before", Label: "1 hour before"},
												{Value: "1.day.before", Label: "1 day before"},
												{Value: "custom", Label: "Custom…", On: true, Shows: "remind.count remind.unit remind.at"},
												{Value: "none", Label: "No reminder"},
											},
											Label: "Remind",
										},
									},
									Width: w.FieldFill200,
								},
								w.Field{
									Label: "How long",
									Parts: []w.FieldPart{w.Input{Name: "remind.count", Value: "1", Label: "How long", Mono: true, Numeric: true}},
									Width: w.FieldXS,
								},
								w.Field{
									Label: "Unit",
									Parts: []w.FieldPart{
										w.Pick{
											Name: "remind.unit",
											Options: []w.PickOption{
												{Value: "minutes", Label: "minutes before"},
												{Value: "hours", Label: "hours before"},
												{Value: "days", Label: "days before", On: true},
												{Value: "weeks", Label: "weeks before"},
											},
											Label: "Unit",
										},
									},
									Width: w.FieldSM,
								},
								w.Field{
									Label: "At",
									Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "remind.at", Value: "09:00", Label: "At", Mono: true}},
									Width: w.FieldXS,
								},
							},
						},
						w.Dim{
							Parts: []w.Inline{
								w.Text("No time means the whole day. A task with no due date is a task all the same — both may stay empty."),
							},
							Size:    w.Dim11_5,
							Variant: w.DimWrap,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Save task", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Enter"},
						w.Button{Label: "Open the card", Icon: "expand", To: "/app/tasks/nextcloud/dela/quick?op=open", Submit: true},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
				},
				Pad: w.ScrimPad26,
			},
		},
	}
}

// Notes11 is frame «Пункт «Upload file» — куда именно» (s-notes-11).
func Notes11() Screen {
	return w.Shell{
		Top: &w.Top{
			Brand:  w.Brand{Logo: &w.Logo{Label: "Carrel", ViewBox: "4.79 -31.36 291.08 116.63"}},
			Search: &w.Search{Query: w.Query{Placeholder: "Search everything…", Label: "Search everything…"}},
			Actions: []w.TopAction{
				w.Split{
					Main: w.Button{Label: "New note", Icon: "quill", Kind: w.ButtonPrimary, Focus: true},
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
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   2,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.TickRow{
								Ticked:  w.TickedPart,
								Kind:    w.TickRowAll,
								Mark:    w.Mark{Kind: w.MarkMulti},
								Label:   "Combined calendar",
								Href:    "/app/calendar",
								Meta:    "10",
								Current: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "nextcloud"},
							w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Личный", Href: "/app/calendar/nextcloud/lichnyi", Meta: "5"},
							w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Href: "/app/calendar/nextcloud/rabota", Meta: "2"},
							w.TickRow{
								Ticked: w.TickedOff,
								Mark:   w.Mark{Colour: "#A05A2C"},
								Label:  "Дни рождения",
								Href:   "/app/calendar/nextcloud/dni-rozhdeniya",
								Meta:   "—",
								Hidden: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "radicale · vps"},
							w.TickRow{Mark: w.Mark{Colour: "#6B4E7A"}, Label: "Проекты", Href: "/app/calendar/radicale/proekty", Meta: "2"},
							w.TickRow{
								Mark:  w.Mark{Colour: "#8C6239"},
								Label: "Дежурства",
								Href:  "/app/calendar/radicale/dezhurstva",
								Meta:  "1",
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "baikal"},
							w.TickRow{Mark: w.Mark{Colour: "#9A9280"}, Label: "Общий", Href: "/app/calendar/baikal/obshchii", Error: true},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}},
							w.TickRow{
								Kind:  w.TickRowExternal,
								Mark:  w.Mark{Colour: "#8C6239"},
								Label: "Праздники РФ",
								Href:  "/app/calendar/prazdniki-rf/feed",
								Meta:  "3",
								Trail: w.Badge{Label: "ro"},
							},
							w.TickRow{
								Ticked: w.TickedOff,
								Kind:   w.TickRowExternal,
								Mark:   w.Mark{Colour: "#6B4E7A"},
								Label:  "Расписание лиги",
								Href:   "/app/calendar/raspisanie-ligi/feed",
								Meta:   "—",
								Hidden: true,
								Trail:  w.Badge{Label: "ro"},
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Tags"}},
						Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "релиз"}, w.Tag{Label: "работа"}},
					},
					w.RailFoot{
						Items: []w.RailFootPart{
							w.Button{Icon: "plus", Title: "New calendar"},
							w.Button{Icon: "server", Title: "Connect account"},
							w.Button{Icon: "link", Title: "Subscribe to a feed"},
							w.Emblem{Symbol: "davloom", Title: "davloom · running · 3 devices"},
						},
						About: &w.About{Name: "Carrel", Build: w.Mono{Text: "0.0.1 · 786949a"}, Href: "#rest"},
					},
				},
				Main: w.Main{
					Items: []w.MainPart{
						w.Head{
							Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined calendar"},
							Subs: []w.HeadSub{
								w.HeadSub{
									Parts: []w.HeadSubPart{
										w.Text("5 of 7 calendars · 3 accounts · 10 – 16 August 2026 · "),
										w.Mono{Text: "Europe/Moscow"},
										w.Text(" · 7 events"),
									},
								},
							},
							Acts: &w.Acts{
								Items: []w.ActsPart{
									w.Split{
										Main: w.Button{Label: "New event", Icon: "plus", Kind: w.ButtonPrimary},
										More: w.Button{Icon: "chev", Kind: w.ButtonPrimary, Title: "More to create"},
									},
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Monday · 10 August", Form: w.RubricInline}, Count: &w.Num{Value: 4}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e1"}},
									Mark:   w.Mark{Colour: "#3F6E8C"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Дежурство: первая линия")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "repeats weekly"}},
									Source: "nextcloud · Работа",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e2"}},
									Mark:   w.Mark{Colour: "#8C6239"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Дежурство: первая линия")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "repeats weekly"}},
									Source: "radicale · vps · Дежурства",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e3"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "10:00",
									Title:  []w.Inline{w.Text("Синк-ап по релизу")},
									Detail: "Переговорная 2",
									Badges: []w.Badge{w.Badge{Label: "4 attendees"}, w.Badge{Label: "repeats weekly"}},
									Source: "nextcloud · Личный",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e4"}},
									Mark:   w.Mark{Colour: "#3F6E8C"},
									Time:   "15:00",
									Title:  []w.Inline{w.Text("Созвон с подрядчиком")},
									Detail: "Jitsi",
									Badges: []w.Badge{w.Badge{Label: "tentative", Tone: w.BadgeAlert}},
									Source: "nextcloud · Работа",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Tuesday · 11 August", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e5"}},
									Mark:   w.Mark{Colour: "#6B4E7A"},
									Time:   "09:30",
									Title:  []w.Inline{w.Text("Ревью архитектуры")},
									Detail: "Переговорная 1",
									Badges: []w.Badge{w.Badge{Label: "2 attendees"}},
									Source: "radicale · vps · Проекты",
								},
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e6"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "18:00",
									Title:  []w.Inline{w.Text("Забрать документы")},
									Detail: "МФЦ, Мясницкая 13",
									Source: "nextcloud · Личный",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Wednesday · 12 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e7"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Поездка в Казань")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "day 1 of 3"}},
									Source: "nextcloud · Личный",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Thursday · 13 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e8"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Поездка в Казань")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "day 2 of 3"}},
									Source: "nextcloud · Личный",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Friday · 14 August", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.TimeRow{
									Pick:   &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "events-sel", Name: "item", Value: "e9"}},
									Mark:   w.Mark{Colour: "#4A6B52"},
									Time:   "all day",
									Title:  []w.Inline{w.Text("Поездка в Казань")},
									Detail: "—",
									Badges: []w.Badge{w.Badge{Label: "day 3 of 3"}},
									Source: "nextcloud · Личный",
								},
							},
						},
						w.PostForm{
							ID:     "events-sel",
							Action: "/app/calendar/op",
							Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
							Select: "/app/calendar",
						},
					},
				},
				Height: w.ShellHeight560,
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					ID:     "upload-sheet",
					Action: "/app/files/sftpgo/files/upload/documents/carrel/attachments/2026-08",
					Icon:   "upload",
					Title:  "Upload files",
					Head: []w.SheetHeadPart{
						w.Drop{
							Trigger: w.Pick{Value: "sftpgo · vps", Label: "Server", Variant: w.PickT12W240},
							Menu: w.Menu{
								Items: []w.MenuPart{
									w.MenuItem{Label: "sftpgo · vps", On: true, Href: "/app/files/picker?server=sftpgo", Swap: "upload-sheet"},
									w.MenuItem{Label: "nextcloud", Href: "/app/files/picker?server=nextcloud", Swap: "upload-sheet"},
									w.MenuItem{Label: "webdav · nas", Reason: "webdav · nas did not answer.", Href: "#"},
								},
								Width: w.MenuWidth290,
								Pop:   w.MenuUnderEnd,
							},
							Place: w.Pushed,
						},
						w.Dim{
							Parts:   []w.Inline{w.Text("Documents / carrel / attachments / 2026-08")},
							Size:    w.Dim11_5,
							Variant: w.DimWrap,
						},
					},
					Body: []w.SheetPart{
						w.Empty{
							Parts: []w.EmptyPart{
								w.ScriptPair{
									With:    []w.Inline{w.Text("Drop files here, or")},
									Without: []w.Inline{w.Text("Without scripts there is no drop:")},
								},
								w.Text(" "),
								w.FilePick{
									Label: "choose on the computer",
									File:  w.FileField{Form: "", Name: "file", Label: "Files", List: "upload-files", Size: "size", Many: true},
									Row: &w.Line{
										Items: []w.LinePart{
											w.Faced{
												Face:  w.FaceLarge,
												Items: []w.LinePart{w.Text("{name} "), w.Dim{Parts: []w.Inline{w.Text("{size}")}}},
											},
											w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Place: w.Pushed, Removes: true},
										},
										Gap:   w.LineGapNormal,
										Place: w.Grown,
									},
								},
								w.Aside{Face: w.FaceSmall, Parts: []w.Inline{w.Text("A name already taken is refused, not overwritten")}},
								w.Line{Items: []w.LinePart{}, Gap: w.LineGapNormal, Block: true, ID: "upload-files", Place: w.Grown},
							},
							Variant: w.EmptyDashed,
						},
						w.Card{
							Items: []w.CardPart{
								w.Rubric{
									Text:  "Where to put it",
									Items: []w.RubricPart{w.Button{Label: "New folder", Icon: "plus", Small: true}},
								},
								w.Tree{
									Rows: []w.TreeRow{
										{
											Icon:  "file",
											Label: "Documents",
											Href:  "/app/files/picker?to=sftpgo/files/documents",
											Swap:  "upload-sheet",
										},
										{
											Icon:   "file",
											Label:  "carrel",
											Indent: w.TreeLevel22,
											Href:   "/app/files/picker?to=sftpgo/files/documents/carrel",
											Swap:   "upload-sheet",
										},
										{
											Icon:   "file",
											Label:  "attachments",
											Indent: w.TreeLevel40,
											Href:   "/app/files/picker?to=sftpgo/files/documents/carrel/attachments",
											Swap:   "upload-sheet",
											Trail:  w.Badge{Label: "attachment folder"},
										},
										{
											Icon:   "file",
											Label:  "2026-07",
											Indent: w.TreeLevel58,
											Href:   "/app/files/picker?to=sftpgo/files/documents/carrel/attachments/2026-07",
											Swap:   "upload-sheet",
										},
										{
											Icon:   "file",
											Label:  "2026-08",
											Indent: w.TreeLevel58,
											Href:   "/app/files/picker?to=sftpgo/files/documents/carrel/attachments/2026-08",
											Swap:   "upload-sheet",
										},
										{Icon: "file", Label: "Public", Unavailable: true, Trail: w.Badge{Label: "read-only"}},
									},
									On: 5,
								},
							},
							Variant: w.CardFlush,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Upload", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Enter"},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel"}, w.Kbd{Keys: "Esc"}},
							Gap:   w.LineGapNormal,
							Place: w.Pushed,
						},
					},
				},
				Pad: w.ScrimPad26,
			},
		},
	}
}
