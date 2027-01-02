// Раздел макета: 7.3 Задачи.

package screens

import w "github.com/mixeme/typecase/widget"

// Tasks1 is frame «Задачи · фильтры, просрочка» (s-tasks-1).
func Tasks1() Screen {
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
					On:   3,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked:  w.TickedPart,
							Kind:    w.TickRowAll,
							Mark:    w.Mark{Kind: w.MarkMulti},
							Label:   "Combined list",
							Href:    "/app/tasks",
							Meta:    "8",
							Current: true,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Дела", Href: "/app/tasks/nextcloud/dela", Meta: "4"},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Href: "/app/tasks/nextcloud/rabota", Meta: "4"},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}},
						w.TickRow{
							Ticked: w.TickedOff,
							Kind:   w.TickRowExternal,
							Mark:   w.Mark{Colour: "#8C6239"},
							Label:  "Праздники РФ",
							Href:   "/app/tasks/prazdniki-rf/feed",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "дом"}, w.Tag{Label: "релиз"}, w.Tag{Label: "read"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New list"},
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
						Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined list"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("2 of 3 lists · nextcloud · 7 tasks")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Split{
									Main: w.Button{Label: "New task", Icon: "plus", Kind: w.ButtonPrimary},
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
							w.Seg{Options: []w.SegOption{{Label: "Open 5", On: true}, {Label: "Done 2"}, {Label: "All 7"}}},
							w.Seg{
								Options:   []w.SegOption{{Label: "By due", On: true}, {Label: "By priority"}, {Label: "Recently changed"}},
								Secondary: true,
							},
							w.Button{Label: "Columns", Icon: "cols"},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Overdue", Form: w.RubricInline}, Count: &w.Num{Value: 2, Alert: true}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t1"}},
								Tick:     w.Tick{Label: "Done"},
								Mark:     w.Mark{Colour: "#4A6B52"},
								Title:    []w.Inline{w.Text("Отправить документы в МФЦ")},
								Due:      "7 Aug",
								Progress: "—",
								Source:   "nextcloud · Дела",
								Overdue:  true,
								Href:     "#",
							},
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t2"}},
								Tick:     w.Tick{Label: "Done"},
								Mark:     w.Mark{Colour: "#3F6E8C"},
								Title:    []w.Inline{w.Text("Ответить подрядчику по смете")},
								Due:      "8 Aug",
								Progress: "40%",
								Source:   "nextcloud · Работа",
								Overdue:  true,
								Href:     "#",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "This week", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t3"}},
								Tick:       w.Tick{Label: "Done"},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Собрать чемодан")},
								Strong:     true,
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
								Due:        "12 Aug 18:00",
								Progress:   "—",
								Source:     "2 sources",
								SourceHint: "nextcloud · Дела, nextcloud · Работа",
								On:         true,
								Href:       "#",
							},
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t4"}},
								Tick:     w.Tick{Label: "Done"},
								Mark:     w.Mark{Colour: "#3F6E8C"},
								Title:    []w.Inline{w.Text("Дописать раздел про кэш")},
								Due:      "14 Aug",
								Progress: "70%",
								Source:   "nextcloud · Работа",
								Href:     "#",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "No due date", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t5"}},
								Tick:     w.Tick{Done: true, Label: "Done"},
								Mark:     w.Mark{Colour: "#4A6B52"},
								Title:    []w.Inline{w.Text("Продлить страховку")},
								Due:      "—",
								Progress: "100%",
								Source:   "nextcloud · Дела",
								Href:     "#",
							},
						},
					},
					w.PostForm{
						ID:     "tasks-sel",
						Action: "/app/tasks/op",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
						Select: "/app/tasks",
					},
				},
			},
			Side: &w.Side{
				Items: []w.SidePart{
					w.Head{
						Title: &w.HeadTitle{Text: "Собрать чемодан", Size: w.HeadTitle19},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("in 2 lists")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Edit", Icon: "pencil", Small: true, Href: "/app/tasks/linked/c41a/copies"},
								w.Button{Icon: "dots", Small: true, Title: "More"},
								w.Close{Label: "Close the panel"},
							},
						},
					},
					w.Fields{
						Items: []w.FieldsItem{
							{Term: "Status", Value: []w.ValuePart{w.Text("Needs action")}},
							{
								Term: "Due",
								Value: []w.ValuePart{
									w.Text("12 August 2026, 18:00 "),
									w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Дела")}},
								},
								Face: w.ValueMono,
							},
							{Term: "Complete", Value: []w.ValuePart{w.Text("0%")}, Face: w.ValueMono},
							{
								Term: "Priority",
								Value: []w.ValuePart{
									w.Text("3 "),
									w.Dim{Mark: &w.Mark{Colour: "#3F6E8C", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Работа")}},
								},
								Face: w.ValueMono,
							},
							{Term: "Reminders", Value: []w.ValuePart{w.Text("1 day before")}},
							{Term: "Tags", Value: []w.ValuePart{w.Tag{Label: "дом"}}},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Description"},
							w.Prose{Parts: []w.Inline{w.Text("Зарядки, переходник, распечатать посадочный.")}, Variant: w.Prose13},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Attachments"},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Link{Text: "посадочный-казань.pdf", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("application/pdf · 128 KB")}},
										w.Text(" "),
										w.Badge{Label: "in the task"},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Дела")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Related", Items: []w.RubricPart{w.Badge{Label: "0"}}},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Span{Face: w.FaceAccent, Text: "Поездка в Казань"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· event · 12 Aug")}},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Дела")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Where this task is kept", Items: []w.RubricPart{w.Badge{Label: "2", Tone: w.BadgeLinked}}},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline},
										w.Text(" "),
										w.Link{Text: "nextcloud · Дела", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· Priority differs")}},
									},
									[]w.SecItemPart{
										w.Mark{Colour: "#3F6E8C", Size: w.MarkH11Inline},
										w.Text(" "),
										w.Link{Text: "nextcloud · Работа", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· Due differs")}},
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

// Tasks22 is frame «Задачи · выделено несколько» (s-tasks-22).
func Tasks22() Screen {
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
					On:   3,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked:  w.TickedPart,
							Kind:    w.TickRowAll,
							Mark:    w.Mark{Kind: w.MarkMulti},
							Label:   "Combined list",
							Href:    "/app/tasks",
							Meta:    "8",
							Current: true,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Дела", Href: "/app/tasks/nextcloud/dela", Meta: "4"},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Href: "/app/tasks/nextcloud/rabota", Meta: "4"},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}},
						w.TickRow{
							Ticked: w.TickedOff,
							Kind:   w.TickRowExternal,
							Mark:   w.Mark{Colour: "#8C6239"},
							Label:  "Праздники РФ",
							Href:   "/app/tasks/prazdniki-rf/feed",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "дом"}, w.Tag{Label: "релиз"}, w.Tag{Label: "read"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New list"},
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
						Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined list"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("2 of 3 lists · nextcloud · 7 tasks")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Split{
									Main: w.Button{Label: "New task", Icon: "plus", Kind: w.ButtonPrimary},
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
							w.Drop{
								Trigger: w.Button{Folds: true, Label: "Done", Menu: true, Icon: "task", Title: "Mark as done or not done"},
								Menu: w.Menu{
									Items: []w.MenuPart{
										w.MenuItem{Icon: "task", Label: "Mark as done", Form: "tasks-sel", Name: "op", Value: "done"},
										w.MenuItem{Icon: "taskopen", Label: "Mark as not done", Form: "tasks-sel", Name: "op", Value: "undone"},
									},
									Pop:    w.MenuUnderEnd,
									Inline: true,
								},
							},
							w.Button{
								Folds: true,
								Label: "Move",
								Icon:  "move",
								Title: "Move",
								Form:  "tasks-sel",
								Name:  "op",
								Value: "move",
							},
							w.Button{Folds: true, Label: "Copy", Icon: "dup", Title: "Copy", Form: "tasks-sel", Name: "op", Value: "copy"},
							w.Button{
								Folds: true,
								Label: "Add to album",
								Icon:  "grid",
								Title: "Add to album",
								Form:  "tasks-sel",
								Name:  "op",
								Value: "album",
							},
							w.Button{
								Folds: true,
								Label: "Export",
								Icon:  "export",
								Title: "Export",
								Form:  "tasks-sel",
								Name:  "op",
								Value: "export",
								Aside: &w.Mono{Text: ".ics", Variant: w.Mono11},
							},
							w.Button{
								Folds: true,
								Label: "Publish a link",
								Icon:  "link",
								Title: "Publish a link",
								Form:  "tasks-sel",
								Name:  "op",
								Value: "publish",
							},
							w.Button{
								Folds: true,
								Label: "Delete",
								Icon:  "trash",
								Kind:  w.ButtonDangerSolid,
								Title: "Delete",
								Form:  "tasks-sel",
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
									Form:       "tasks-sel",
									Pick:       "all",
									ScriptOnly: true,
								},
								w.Button{
									Folds:    true,
									Label:    "Select all",
									Icon:     "selectall",
									Small:    true,
									Href:     "/app/tasks?select=t1&select=t2&select=t3&select=t4&select=t5",
									NoScript: true,
								},
								w.Button{
									Folds:      true,
									Label:      "Clear selection",
									Icon:       "close",
									Small:      true,
									Title:      "Clear selection",
									Form:       "tasks-sel",
									Pick:       "none",
									ScriptOnly: true,
								},
								w.Button{
									Folds:    true,
									Label:    "Clear selection",
									Icon:     "close",
									Small:    true,
									Href:     "/app/tasks",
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
							w.Seg{Options: []w.SegOption{{Label: "Open 5", On: true}, {Label: "Done 2"}, {Label: "All 7"}}},
							w.Seg{
								Options:   []w.SegOption{{Label: "By due", On: true}, {Label: "By priority"}, {Label: "Recently changed"}},
								Secondary: true,
							},
							w.Button{Label: "Columns", Icon: "cols"},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Overdue", Form: w.RubricInline}, Count: &w.Num{Value: 2, Alert: true}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOn, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t1"}},
								Tick:     w.Tick{Label: "Done"},
								Mark:     w.Mark{Colour: "#4A6B52"},
								Title:    []w.Inline{w.Text("Отправить документы в МФЦ")},
								Due:      "7 Aug",
								Progress: "—",
								Source:   "nextcloud · Дела",
								Overdue:  true,
								Href:     "#",
							},
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t2"}},
								Tick:     w.Tick{Label: "Done"},
								Mark:     w.Mark{Colour: "#3F6E8C"},
								Title:    []w.Inline{w.Text("Ответить подрядчику по смете")},
								Due:      "8 Aug",
								Progress: "40%",
								Source:   "nextcloud · Работа",
								Overdue:  true,
								Href:     "#",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "This week", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t3"}},
								Tick:       w.Tick{Label: "Done"},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Собрать чемодан")},
								Strong:     true,
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
								Due:        "12 Aug 18:00",
								Progress:   "—",
								Source:     "2 sources",
								SourceHint: "nextcloud · Дела, nextcloud · Работа",
								On:         true,
								Href:       "#",
							},
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOn, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t4"}},
								Tick:     w.Tick{Label: "Done"},
								Mark:     w.Mark{Colour: "#3F6E8C"},
								Title:    []w.Inline{w.Text("Дописать раздел про кэш")},
								Due:      "14 Aug",
								Progress: "70%",
								Source:   "nextcloud · Работа",
								Href:     "#",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "No due date", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOn, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t5"}},
								Tick:     w.Tick{Done: true, Label: "Done"},
								Mark:     w.Mark{Colour: "#4A6B52"},
								Title:    []w.Inline{w.Text("Продлить страховку")},
								Due:      "—",
								Progress: "100%",
								Source:   "nextcloud · Дела",
								Href:     "#",
							},
						},
					},
					w.PostForm{
						ID:     "tasks-sel",
						Action: "/app/tasks/op",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
						Select: "/app/tasks",
					},
				},
			},
			Side: &w.Side{
				Items: []w.SidePart{
					w.Head{
						Title: &w.HeadTitle{Text: "Собрать чемодан", Size: w.HeadTitle19},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("in 2 lists")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Edit", Icon: "pencil", Small: true, Href: "/app/tasks/linked/c41a/copies"},
								w.Button{Icon: "dots", Small: true, Title: "More"},
								w.Close{Label: "Close the panel"},
							},
						},
					},
					w.Fields{
						Items: []w.FieldsItem{
							{Term: "Status", Value: []w.ValuePart{w.Text("Needs action")}},
							{
								Term: "Due",
								Value: []w.ValuePart{
									w.Text("12 August 2026, 18:00 "),
									w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Дела")}},
								},
								Face: w.ValueMono,
							},
							{Term: "Complete", Value: []w.ValuePart{w.Text("0%")}, Face: w.ValueMono},
							{
								Term: "Priority",
								Value: []w.ValuePart{
									w.Text("3 "),
									w.Dim{Mark: &w.Mark{Colour: "#3F6E8C", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Работа")}},
								},
								Face: w.ValueMono,
							},
							{Term: "Reminders", Value: []w.ValuePart{w.Text("1 day before")}},
							{Term: "Tags", Value: []w.ValuePart{w.Tag{Label: "дом"}}},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Description"},
							w.Prose{Parts: []w.Inline{w.Text("Зарядки, переходник, распечатать посадочный.")}, Variant: w.Prose13},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Attachments"},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Link{Text: "посадочный-казань.pdf", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("application/pdf · 128 KB")}},
										w.Text(" "),
										w.Badge{Label: "in the task"},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Дела")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Related", Items: []w.RubricPart{w.Badge{Label: "0"}}},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Span{Face: w.FaceAccent, Text: "Поездка в Казань"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· event · 12 Aug")}},
										w.Text(" "),
										w.Dim{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline}, Parts: []w.Inline{w.Text("Дела")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Where this task is kept", Items: []w.RubricPart{w.Badge{Label: "2", Tone: w.BadgeLinked}}},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Mark{Colour: "#4A6B52", Size: w.MarkH11Inline},
										w.Text(" "),
										w.Link{Text: "nextcloud · Дела", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· Priority differs")}},
									},
									[]w.SecItemPart{
										w.Mark{Colour: "#3F6E8C", Size: w.MarkH11Inline},
										w.Text(" "),
										w.Link{Text: "nextcloud · Работа", Href: "#"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· Due differs")}},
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

// Tasks20 is frame «Задачи · панель задачи одного списка» (s-tasks-20).
func Tasks20() Screen {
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
					On:   3,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked:  w.TickedPart,
							Kind:    w.TickRowAll,
							Mark:    w.Mark{Kind: w.MarkMulti},
							Label:   "Combined list",
							Href:    "/app/tasks",
							Meta:    "8",
							Current: true,
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Дела", Href: "/app/tasks/nextcloud/dela", Meta: "4"},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Href: "/app/tasks/nextcloud/rabota", Meta: "4"},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}},
						w.TickRow{
							Ticked: w.TickedOff,
							Kind:   w.TickRowExternal,
							Mark:   w.Mark{Colour: "#8C6239"},
							Label:  "Праздники РФ",
							Href:   "/app/tasks/prazdniki-rf/feed",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "дом"}, w.Tag{Label: "релиз"}, w.Tag{Label: "read"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New list"},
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
						Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined list"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("2 of 3 lists · nextcloud · 7 tasks")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Split{
									Main: w.Button{Label: "New task", Icon: "plus", Kind: w.ButtonPrimary},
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
							w.Seg{Options: []w.SegOption{{Label: "Open 5", On: true}, {Label: "Done 2"}, {Label: "All 7"}}},
							w.Seg{
								Options:   []w.SegOption{{Label: "By due", On: true}, {Label: "By priority"}, {Label: "Recently changed"}},
								Secondary: true,
							},
							w.Button{Label: "Columns", Icon: "cols"},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Overdue", Form: w.RubricInline}, Count: &w.Num{Value: 2, Alert: true}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t1"}},
								Tick:     w.Tick{Label: "Done"},
								Mark:     w.Mark{Colour: "#4A6B52"},
								Title:    []w.Inline{w.Text("Отправить документы в МФЦ")},
								Strong:   true,
								Due:      "7 Aug",
								Progress: "—",
								Source:   "nextcloud · Дела",
								On:       true,
								Overdue:  true,
								Href:     "#",
							},
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t2"}},
								Tick:     w.Tick{Label: "Done"},
								Mark:     w.Mark{Colour: "#3F6E8C"},
								Title:    []w.Inline{w.Text("Ответить подрядчику по смете")},
								Due:      "8 Aug",
								Progress: "40%",
								Source:   "nextcloud · Работа",
								Overdue:  true,
								Href:     "#",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "This week", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t3"}},
								Tick:       w.Tick{Label: "Done"},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Собрать чемодан")},
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
								Due:        "12 Aug 18:00",
								Progress:   "—",
								Source:     "2 sources",
								SourceHint: "nextcloud · Дела, nextcloud · Работа",
								Href:       "#",
							},
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t4"}},
								Tick:     w.Tick{Label: "Done"},
								Mark:     w.Mark{Colour: "#3F6E8C"},
								Title:    []w.Inline{w.Text("Дописать раздел про кэш")},
								Due:      "14 Aug",
								Progress: "70%",
								Source:   "nextcloud · Работа",
								Href:     "#",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "No due date", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t5"}},
								Tick:     w.Tick{Done: true, Label: "Done"},
								Mark:     w.Mark{Colour: "#4A6B52"},
								Title:    []w.Inline{w.Text("Продлить страховку")},
								Due:      "—",
								Progress: "100%",
								Source:   "nextcloud · Дела",
								Href:     "#",
							},
						},
					},
					w.PostForm{
						ID:     "tasks-sel",
						Action: "/app/tasks/op",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
						Select: "/app/tasks",
					},
				},
			},
			Side: &w.Side{
				Items: []w.SidePart{
					w.Head{
						Title: &w.HeadTitle{Text: "Отправить документы в МФЦ", Size: w.HeadTitle19},
						Subs: []w.HeadSub{
							w.HeadSub{
								Parts: []w.HeadSubPart{
									w.Mark{Colour: "#4A6B52", Size: w.MarkH11},
									w.Text("nextcloud · Дела · "),
									w.Badge{Label: "overdue by 3 days", Tone: w.BadgeAlert},
								},
							},
						},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "Edit", Icon: "pencil", Small: true},
								w.Button{Icon: "dots", Small: true, Title: "More"},
								w.Close{Label: "Close the panel"},
							},
						},
					},
					w.Fields{
						Items: []w.FieldsItem{
							{Term: "Status", Value: []w.ValuePart{w.Text("Needs action")}},
							{Term: "Due", Value: []w.ValuePart{w.Text("7 August 2026")}, Face: w.ValueMono},
							{Term: "Priority", Value: []w.ValuePart{w.Text("High · 1")}},
							{Term: "Reminders", Value: []w.ValuePart{w.Text("1 day before")}},
							{Term: "Tags", Value: []w.ValuePart{w.Tag{Label: "дом"}}},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Description"},
							w.Prose{
								Parts:   []w.Inline{w.Text("Опись, копия паспорта и заявление. Приём до 18:00, окно 4.")},
								Variant: w.Prose13,
							},
						},
					},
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
								Action:    "/app/tasks/nextcloud/dela/aa10/edit?op=attach",
								Fields:    []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
								Multipart: true,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Related"},
							w.SecList{
								Items: [][]w.SecItemPart{
									[]w.SecItemPart{
										w.Span{Face: w.FaceAccent, Text: "Забрать документы"},
										w.Text(" "),
										w.Dim{Parts: []w.Inline{w.Text("· event · 11 Aug")}},
									},
								},
								Gap: w.StackGapTight,
							},
						},
					},
					w.Sec{
						Items: []w.SecPart{
							w.Rubric{Text: "Source"},
							w.Diag{
								Text: "Path  /remote.php/dav/calendars/mix/dela/aa10-77bc-0e31.ics\nRead  2 min ago · not changed on server",
							},
						},
					},
					w.Danger{Button: w.Button{Label: "Delete task", Kind: w.ButtonDangerSolid}},
				},
			},
		},
	}
}

// Tasks15 is frame «Задачи · один список» (s-tasks-15).
func Tasks15() Screen {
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
					On:   3,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked: w.TickedPart,
							Kind:   w.TickRowAll,
							Mark:   w.Mark{Kind: w.MarkMulti},
							Label:  "Combined list",
							Href:   "/app/tasks",
							Meta:   "8",
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{
							Mark:    w.Mark{Colour: "#4A6B52"},
							Label:   "Дела",
							Href:    "/app/tasks/nextcloud/dela",
							Meta:    "4",
							Current: true,
						},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Href: "/app/tasks/nextcloud/rabota", Meta: "4"},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}},
						w.TickRow{
							Ticked: w.TickedOff,
							Kind:   w.TickRowExternal,
							Mark:   w.Mark{Colour: "#8C6239"},
							Label:  "Праздники РФ",
							Href:   "/app/tasks/prazdniki-rf/feed",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "дом"}, w.Tag{Label: "релиз"}, w.Tag{Label: "read"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New list"},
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
						Title: &w.HeadTitle{Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH20}, Text: "Дела"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("nextcloud · 4 tasks")}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Button{Label: "New task", Icon: "plus", Kind: w.ButtonPrimary},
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
							w.Seg{Options: []w.SegOption{{Label: "Open 3", On: true}, {Label: "Done 1"}, {Label: "All 4"}}},
							w.Seg{
								Options:   []w.SegOption{{Label: "By due", On: true}, {Label: "By priority"}, {Label: "Recently changed"}},
								Secondary: true,
							},
							w.Button{Label: "Columns", Icon: "cols"},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "Overdue", Form: w.RubricInline}, Count: &w.Num{Value: 1, Alert: true}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t1"}},
								Tick:     w.Tick{Label: "Done"},
								Mark:     w.Mark{Colour: "#4A6B52"},
								Title:    []w.Inline{w.Text("Отправить документы в МФЦ")},
								Due:      "7 Aug",
								Progress: "—",
								Single:   true,
								Overdue:  true,
								Href:     "#",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "This week", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t3"}},
								Tick:       w.Tick{Label: "Done"},
								Mark:       w.Mark{Colour: "#4A6B52"},
								Title:      []w.Inline{w.Text("Собрать чемодан")},
								TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked, Title: "nextcloud · Дела, nextcloud · Работа"},
								Due:        "12 Aug 18:00",
								Progress:   "—",
								Single:     true,
								Href:       "#",
							},
						},
					},
					w.ListGroup{Title: w.Rubric{Text: "No due date", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
					w.List{
						Rows: []w.ListRow{
							w.DueRow{
								Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t5"}},
								Tick:     w.Tick{Done: true, Label: "Done"},
								Mark:     w.Mark{Colour: "#4A6B52"},
								Title:    []w.Inline{w.Text("Продлить страховку")},
								Due:      "—",
								Progress: "100%",
								Single:   true,
								Href:     "#",
							},
						},
					},
					w.PostForm{
						ID:     "tasks-sel",
						Action: "/app/tasks/op",
						Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
						Select: "/app/tasks",
					},
				},
			},
		},
	}
}

// Tasks2 is frame «Задача · чтение» (s-tasks-2).
func Tasks2() Screen {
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
					On:   3,
					Fold: true,
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.TickRow{
							Ticked: w.TickedPart,
							Kind:   w.TickRowAll,
							Mark:   w.Mark{Kind: w.MarkMulti},
							Label:  "Combined list",
							Href:   "/app/tasks",
							Meta:   "8",
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{
							Mark:    w.Mark{Colour: "#4A6B52"},
							Label:   "Дела",
							Href:    "/app/tasks/nextcloud/dela",
							Meta:    "4",
							Current: true,
						},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Href: "/app/tasks/nextcloud/rabota", Meta: "4"},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}},
						w.TickRow{
							Ticked: w.TickedOff,
							Kind:   w.TickRowExternal,
							Mark:   w.Mark{Colour: "#8C6239"},
							Label:  "Праздники РФ",
							Href:   "/app/tasks/prazdniki-rf/feed",
							Meta:   "—",
							Hidden: true,
							Trail:  w.Badge{Label: "ro"},
						},
					},
				},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "Tags"}},
					Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "дом"}, w.Tag{Label: "релиз"}, w.Tag{Label: "read"}},
				},
				w.RailFoot{
					Items: []w.RailFootPart{
						w.Button{Icon: "plus", Title: "New list"},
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
						Back: &w.Button{Label: "Дела", Icon: "back", Href: "/app/tasks/nextcloud/dela"},
						Meta: &w.HeadSub{
							Parts: []w.HeadSubPart{
								w.Mark{Colour: "#4A6B52", Size: w.MarkH11},
								w.Text("nextcloud · Дела · "),
								w.Drop{
									Trigger: w.Button{Label: "3 of 4", Menu: true, Small: true, Title: "Neighbours"},
									Menu: w.Menu{
										Items: []w.MenuPart{
											w.MenuItem{Label: "Отправить документы в МФЦ", Href: "#"},
											w.MenuItem{Label: "Ответить подрядчику по смете", Href: "#"},
											w.MenuItem{Label: "Собрать чемодан", On: true, Href: "#"},
											w.MenuItem{Label: "Продлить страховку", Href: "#"},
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
								w.Button{Label: "Mark done", Tick: &w.Tick{Glyph: true}},
								w.Button{Label: "Send", Icon: "mail"},
								w.Button{Label: "Print", Icon: "print", Tertiary: true},
								w.Button{Icon: "dots", Title: "More"},
							},
						},
						Pad: w.HeadRule,
					},
					w.DocLayout{
						Items: []w.DocLayoutPart{
							w.Doc{
								Items: []w.DocPart{
									w.DocTitle{Text: "Собрать чемодан"},
									w.Fields{
										Items: []w.FieldsItem{
											{Term: "Status", Value: []w.ValuePart{w.Text("Needs action")}},
											{
												Term:  "Due",
												Value: []w.ValuePart{w.Text("12 August 2026, 18:00 "), w.Badge{Label: "linked", Tone: w.BadgeLinked}},
												Face:  w.ValueMono,
											},
											{Term: "Complete", Value: []w.ValuePart{w.Text("0%")}, Face: w.ValueMono},
											{
												Term:  "Priority",
												Value: []w.ValuePart{w.Text("5 "), w.Badge{Label: "linked", Tone: w.BadgeLinked}},
												Face:  w.ValueMono,
											},
											{Term: "Reminders", Value: []w.ValuePart{w.Text("1 day before")}},
											{Term: "Tags", Value: []w.ValuePart{w.Tag{Label: "дом"}}},
										},
										Variant: w.FieldsLetter,
									},
									w.DocHeading{Text: "Description"},
									w.Prose{Parts: []w.Inline{w.Text("Зарядки, переходник, распечатать посадочный.")}},
								},
							},
							w.Docmeta{
								Sections: []w.DocmetaSec{
									{
										Title: w.Rubric{
											Text: "Attachments",
											Items: []w.RubricPart{
												w.Badge{Label: "1"},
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
												Action:    "/app/tasks/nextcloud/dela/7e40/edit?op=attach",
												Fields:    []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
												Multipart: true,
											},
											w.DocAttach{
												Name:  "посадочный-казань.pdf",
												Size:  w.Dim{Parts: []w.Inline{w.Text("· application/pdf · 128 KB")}},
												Where: w.Badge{Label: "in the task"},
												Href:  "#",
											},
										},
									},
									{
										Title: w.Rubric{Text: "Related", Items: []w.RubricPart{w.Badge{Label: "1"}}},
										Items: []w.DocmetaPart{
											w.DocRefs{
												Items: []w.DocRef{{Name: "Поездка в Казань", What: w.Dim{Parts: []w.Inline{w.Text("· event · 12 Aug")}}}},
											},
										},
									},
									{
										Title: w.Rubric{
											Text:  "The same task in other lists",
											Items: []w.RubricPart{w.Badge{Label: "1", Tone: w.BadgeLinked}},
										},
										Items: []w.DocmetaPart{
											w.DocRefs{
												Items: []w.DocRef{
													{
														Mark: &w.Mark{Colour: "#6B4E7A", Size: w.MarkH11Inline},
														Name: "nextcloud · Работа",
														Href: "#",
														What: w.Dim{Parts: []w.Inline{w.Text("· Due, priority differ")}},
													},
												},
											},
										},
									},
									{
										Title: w.Rubric{Text: "Source"},
										Items: []w.DocmetaPart{
											w.Diag{
												Text: "Path  /remote.php/dav/calendars/\n      mix/dela/c41a.ics\nRead  2 min ago · not changed on server",
											},
										},
									},
								},
								Danger: &w.Danger{Button: w.Button{Label: "Delete task", Kind: w.ButtonDangerSolid}, Space: w.DangerAtEnd},
							},
						},
					},
				},
			},
		},
	}
}

// Tasks3 is frame «Задача · правка, срок, выполнение» (s-tasks-3).
func Tasks3() Screen {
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
					{Icon: "back", Label: "Back to the card", Href: "#"}}},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Дела", Meta: "4", Current: true},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Meta: "4"},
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
						Title: &w.HeadTitle{Text: "Отправить документы в МФЦ"},
						Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Badge{Label: "overdue by 3 days", Tone: w.BadgeAlert}}}},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Field{
									Parts: []w.FieldPart{
										w.Drop{
											Trigger: w.Pick{Value: "nextcloud · Дела", Mark: &w.Mark{Colour: "#4A6B52"}},
											Menu: w.Menu{
												Items: []w.MenuPart{
													w.MenuItem{
														Mark:  &w.Mark{Colour: "#4A6B52"},
														Label: "nextcloud · Дела",
														On:    true,
														Name:  "list",
														Value: "nextcloud/dela",
														Of:    "task-edit",
													},
													w.MenuItem{
														Mark:  &w.Mark{Colour: "#3F6E8C"},
														Label: "nextcloud · Работа",
														Name:  "list",
														Value: "nextcloud/rabota",
														Of:    "task-edit",
													},
												},
												Width: w.MenuWidth290,
												Pop:   w.MenuUnder,
											},
										},
									},
									Width: w.FieldMD,
								},
								w.Button{Label: "Cancel"},
								w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "task-edit"},
							},
						},
					},
					w.Runbar{
						Meter:    w.Meter{Percent: 0},
						Progress: "task-edit",
						Parts:    []w.RunbarPart{w.Text("Saving · "), w.Mono{Text: "0 of 0 MB"}},
					},
					w.Form{
						Items: []w.FormPart{
							w.Field{
								Label: "Summary",
								Parts: []w.FieldPart{w.Input{Name: "summary", Value: "Отправить документы в МФЦ", Label: "Summary", Focus: true}},
								Width: w.FieldXL,
							},
							w.Field{
								Label: "Description",
								Parts: []w.FieldPart{
									w.Area{
										Text:  "Опись, копия паспорта и заявление. Приём до 18:00, окно 4.",
										Name:  "description",
										Label: "Text",
									},
								},
								Width: w.FieldFull,
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "When"},
								Items: []w.FieldSetPart{
									w.Field{
										Parts: []w.FieldPart{w.Check{On: true, Name: "all.day", Value: "1", Parts: []w.CheckPart{w.Text("All day")}}},
									},
									w.Field{
										Label: "Start date",
										Parts: []w.FieldPart{
											w.Input{Kind: w.InputDate, Name: "start.date", Placeholder: "YYYY-MM-DD", Label: "Start date", Mono: true},
										},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Start time",
										Parts: []w.FieldPart{
											w.Input{
												Kind:        w.InputTime,
												Name:        "start.time",
												Placeholder: "--:--",
												Label:       "Start time",
												Mono:        true,
												Disabled:    true,
											},
										},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Due date",
										Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "due.date", Value: "2026-08-07", Label: "Due date", Mono: true}},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Due time",
										Parts: []w.FieldPart{
											w.Input{
												Kind:        w.InputTime,
												Name:        "due.time",
												Placeholder: "--:--",
												Label:       "Due time",
												Mono:        true,
												Disabled:    true,
											},
										},
										Width: w.FieldXS,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Progress"},
								Items: []w.FieldSetPart{
									w.Field{
										Label: "Status",
										Parts: []w.FieldPart{
											w.Pick{
												Name:    "status",
												Options: []w.PickOption{{Value: "needs.action", Label: "Needs action", On: true}},
												Label:   "Status",
											},
										},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Priority",
										Parts: []w.FieldPart{
											w.Pick{
												Name:    "priority",
												Options: []w.PickOption{{Value: "high.1", Label: "High · 1", On: true}},
												Label:   "Priority",
											},
										},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Percent complete",
										Parts: []w.FieldPart{w.Input{Name: "percent.complete", Value: "0", Label: "Percent complete", Mono: true}},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "\u00a0",
										Parts: []w.FieldPart{w.Check{Name: "done", Value: "1", Parts: []w.CheckPart{w.Text("Done")}}},
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Reminders"},
								Items: []w.FieldSetPart{
									w.Field{
										Label: "First",
										Parts: []w.FieldPart{
											w.Pick{
												Name:    "first",
												Options: []w.PickOption{{Value: "1.day.before", Label: "1 day before", On: true}},
												Label:   "First",
											},
										},
										Width: w.FieldMD,
									},
									w.Field{Label: "\u00a0", Parts: []w.FieldPart{w.Button{Label: "Add reminder"}}},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Attendees"},
								Items: []w.FieldSetPart{
									w.Field{
										Parts: []w.FieldPart{
											w.Drop{
												Trigger: w.TagInput{
													Parts:   []w.TagInputPart{},
													Columns: true,
													Add: &w.TagAdd{
														Name:        "attendee.add",
														Placeholder: "Name or address",
														Label:       "Add attendee",
														Suggest:     "/app/contacts/suggest",
													},
												},
												Menu: w.Menu{Items: []w.MenuPart{}, Width: w.MenuWidth420, Pop: w.MenuUnder},
											},
											w.FieldHint{
												Parts: []w.Inline{w.Text("A name or an address. On save, the server sends the invitations, not Carrel.")},
											},
										},
										Width: w.FieldFull,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Other"},
								Items: []w.FieldSetPart{
									w.Field{
										Label: "Location",
										Parts: []w.FieldPart{w.Input{Name: "location", Placeholder: "optional", Label: "Location"}},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Tags",
										Parts: []w.FieldPart{w.Input{Name: "tags", Value: "дом", Label: "Tags"}},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Link",
										Parts: []w.FieldPart{w.Input{Name: "link", Placeholder: "optional", Label: "Link"}},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Related to",
										Parts: []w.FieldPart{
											w.TagInput{
												Parts: []w.TagInputPart{
													w.Tag{Label: "Забрать документы", Mark: &w.Mark{Colour: "#4A6B52", Size: w.MarkH11}, Removable: true},
												},
												Add: &w.TagAdd{Name: "related.add", Placeholder: "Title or UID", Label: "Add a link"},
											},
										},
										Width: w.FieldLG,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Attachments"},
								Items: []w.FieldSetPart{
									w.Line{
										Items: []w.LinePart{
											w.Drop{
												Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip"},
												Menu: w.Menu{
													Items: []w.MenuPart{
														w.MenuItem{
															Icon: "upload",
															File: &w.FileField{Form: "", Name: "file", Label: "From this computer", List: "task-attachments"},
															Row: w.Line{
																Items: []w.LinePart{
																	w.Faced{
																		Face:  w.FaceLarge,
																		Items: []w.LinePart{w.Text("{name} "), w.Dim{Parts: []w.Inline{w.Text("{size}")}}},
																	},
																	w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true},
																},
																Gap: w.LineGapNormal,
															},
															Label: "From this computer",
														},
														w.MenuItem{Icon: "file", Label: "From Files"},
													},
													Width: w.MenuWidth212,
													Pop:   w.MenuUnder,
												},
											},
											w.Dim{Parts: []w.Inline{w.Text("Nothing attached")}, Size: w.Dim11_5, Variant: w.DimWrap, Empty: true},
										},
										Gap:   w.LineGapNormal,
										Block: true,
										ID:    "task-attachments",
										Place: w.Grown,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Repeats"},
								Items: []w.FieldSetPart{
									w.Field{
										Label: "Frequency",
										Parts: []w.FieldPart{
											w.Pick{
												Name:    "frequency",
												Options: []w.PickOption{{Value: "does.not.repeat", Label: "Does not repeat", On: true}},
												Label:   "Frequency",
											},
										},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Every",
										Parts: []w.FieldPart{w.Input{Name: "every", Value: "1", Label: "Every", Mono: true}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "On",
										Parts: []w.FieldPart{
											w.Seg{
												Options: []w.SegOption{
													{Label: "MO", Value: "MO"},
													{Label: "TU", Value: "TU"},
													{Label: "WE", Value: "WE"},
													{Label: "TH", Value: "TH"},
													{Label: "FR", Value: "FR"},
													{Label: "SA", Value: "SA"},
													{Label: "SU", Value: "SU"},
												},
												Name:     "byday",
												Multiple: true,
											},
										},
									},
									w.Field{
										Label: "Until",
										Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "until", Label: "Until", Mono: true}},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Count",
										Parts: []w.FieldPart{w.Input{Name: "count", Placeholder: "—", Label: "Count"}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Advanced RRULE",
										Parts: []w.FieldPart{
											w.Input{Name: "advanced.rrule", Placeholder: "—", Label: "Advanced RRULE", Mono: true},
											w.FieldHint{
												Parts: []w.Inline{
													w.Text("The advanced value takes precedence when set. A task repeats from its start date, or from the due date if it has none."),
												},
											},
										},
										Width: w.FieldXL,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Kept as the server sent them"},
								Items:  []w.FieldSetPart{w.Diag{Text: "X-APPLE-SORT-ORDER  712\nX-OC-HIDESUBTASKS  0\nSEQUENCE  1", Place: w.Grown}},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Source"},
								Items: []w.FieldSetPart{
									w.Fields{
										Items: []w.FieldsItem{
											{
												Term:  "Path",
												Value: []w.ValuePart{w.Text("/remote.php/dav/calendars/mix/dela/aa10.ics")},
												Face:  w.ValueMono,
											},
											{Term: "Read", Value: []w.ValuePart{w.Text("2 min ago · not changed on server")}},
										},
										Place: w.Grown,
									},
								},
							},
						},
						ID:     "task-edit",
						Action: "/app/tasks/nextcloud/dela/aa10/edit",
					},
					w.Danger{Button: w.Button{Label: "Delete task", Icon: "trash", Kind: w.ButtonDangerSolid}},
				},
			},
		},
	}
}

// Tasks14 is frame «Задача · новая» (s-tasks-14).
func Tasks14() Screen {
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
					{Icon: "back", Label: "Back to list", Short: "Back", Href: "#"}}},
				w.RailSec{
					Items: []w.RailSecPart{
						w.Rubric{Text: "nextcloud"},
						w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Дела", Meta: "4", Current: true},
						w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Meta: "4"},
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
						Title: &w.HeadTitle{Text: "New task"},
						Acts: &w.Acts{
							Items: []w.ActsPart{
								w.Field{
									Parts: []w.FieldPart{
										w.Drop{
											Trigger: w.Pick{Value: "nextcloud · Дела", Mark: &w.Mark{Colour: "#4A6B52"}},
											Menu: w.Menu{
												Items: []w.MenuPart{
													w.MenuItem{
														Mark:  &w.Mark{Colour: "#4A6B52"},
														Label: "nextcloud · Дела",
														On:    true,
														Name:  "list",
														Value: "nextcloud/dela",
														Of:    "task-new",
													},
													w.MenuItem{
														Mark:  &w.Mark{Colour: "#3F6E8C"},
														Label: "nextcloud · Работа",
														Name:  "list",
														Value: "nextcloud/rabota",
														Of:    "task-new",
													},
												},
												Width: w.MenuWidth290,
												Pop:   w.MenuUnder,
											},
										},
									},
									Width: w.FieldMD,
								},
								w.Button{Label: "Cancel"},
								w.Button{Label: "Save", Kind: w.ButtonPrimary, Form: "task-new"},
							},
						},
					},
					w.Runbar{
						Meter:    w.Meter{Percent: 0},
						Progress: "task-new",
						Parts:    []w.RunbarPart{w.Text("Saving · "), w.Mono{Text: "0 of 0 MB"}},
					},
					w.Form{
						Items: []w.FormPart{
							w.Field{
								Label: "Summary",
								Parts: []w.FieldPart{w.Input{Name: "summary", Placeholder: "—", Label: "Summary", Focus: true}},
								Width: w.FieldXL,
							},
							w.Field{
								Label: "Description",
								Parts: []w.FieldPart{w.Area{Text: "", Name: "description", Label: "Text"}},
								Width: w.FieldFull,
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "When"},
								Items: []w.FieldSetPart{
									w.Field{Parts: []w.FieldPart{w.Check{Name: "all.day", Value: "1", Parts: []w.CheckPart{w.Text("All day")}}}},
									w.Field{
										Label: "Start date",
										Parts: []w.FieldPart{
											w.Input{Kind: w.InputDate, Name: "start.date", Placeholder: "YYYY-MM-DD", Label: "Start date", Mono: true},
										},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Start time",
										Parts: []w.FieldPart{
											w.Input{Kind: w.InputTime, Name: "start.time", Placeholder: "--:--", Label: "Start time", Mono: true},
										},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Due date",
										Parts: []w.FieldPart{
											w.Input{Kind: w.InputDate, Name: "due.date", Placeholder: "YYYY-MM-DD", Label: "Due date", Mono: true},
										},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Due time",
										Parts: []w.FieldPart{w.Input{Kind: w.InputTime, Name: "due.time", Placeholder: "--:--", Label: "Due time", Mono: true}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Time zone",
										Parts: []w.FieldPart{
											w.Drop{
												Trigger: w.Pick{Value: "Europe/Moscow"},
												Menu: w.Menu{
													Items: []w.MenuPart{
														w.Input{Kind: w.InputSearch, Name: "time.zone", Placeholder: "Find a zone", Label: "Find a zone"},
														w.MenuItem{Label: "Europe/Moscow", On: true, Name: "tz", Value: "Europe/Moscow"},
														w.MenuSep{},
														w.MenuItem{Label: "Asia/Yekaterinburg", Name: "tz", Value: "Asia/Yekaterinburg"},
														w.MenuItem{Label: "UTC", Name: "tz", Value: "UTC"},
														w.MenuSep{},
														w.MenuItem{Label: "Floating — the same clock time anywhere", Name: "tz", Value: "floating"},
													},
													Width: w.MenuWidth290,
													Pop:   w.MenuUnder,
												},
											},
										},
										Width: w.FieldMD,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Progress"},
								Items: []w.FieldSetPart{
									w.Field{
										Label: "Status",
										Parts: []w.FieldPart{
											w.Pick{
												Name:    "status",
												Options: []w.PickOption{{Value: "needs.action", Label: "Needs action", On: true}},
												Label:   "Status",
											},
										},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Priority",
										Parts: []w.FieldPart{
											w.Pick{
												Name:    "priority",
												Options: []w.PickOption{{Value: "no.priority", Label: "No priority", On: true}},
												Label:   "Priority",
											},
										},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Percent complete",
										Parts: []w.FieldPart{w.Input{Name: "percent.complete", Value: "0", Label: "Percent complete", Mono: true}},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "\u00a0",
										Parts: []w.FieldPart{w.Check{Name: "done", Value: "1", Parts: []w.CheckPart{w.Text("Done")}}},
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Reminders"},
								Items:  []w.FieldSetPart{w.Field{Parts: []w.FieldPart{w.Button{Label: "Add reminder"}}}},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Attendees"},
								Items: []w.FieldSetPart{
									w.Field{
										Parts: []w.FieldPart{
											w.Drop{
												Trigger: w.TagInput{
													Parts:   []w.TagInputPart{},
													Columns: true,
													Add: &w.TagAdd{
														Name:        "attendee.add",
														Placeholder: "Name or address",
														Label:       "Add attendee",
														Suggest:     "/app/contacts/suggest",
													},
												},
												Menu: w.Menu{Items: []w.MenuPart{}, Width: w.MenuWidth420, Pop: w.MenuUnder},
											},
											w.FieldHint{
												Parts: []w.Inline{w.Text("A name or an address. On save, the server sends the invitations, not Carrel.")},
											},
										},
										Width: w.FieldFull,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Other"},
								Items: []w.FieldSetPart{
									w.Field{
										Label: "Location",
										Parts: []w.FieldPart{w.Input{Name: "location", Placeholder: "optional", Label: "Location"}},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Tags",
										Parts: []w.FieldPart{w.Input{Name: "tags", Placeholder: "—", Label: "Tags"}},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Link",
										Parts: []w.FieldPart{w.Input{Name: "link", Placeholder: "optional", Label: "Link"}},
										Width: w.FieldMD,
									},
									w.Field{
										Label: "Related to",
										Parts: []w.FieldPart{
											w.TagInput{
												Parts: []w.TagInputPart{},
												Add:   &w.TagAdd{Name: "related.add", Placeholder: "Title or UID", Label: "Add a link"},
											},
										},
										Width: w.FieldLG,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Attachments"},
								Items: []w.FieldSetPart{
									w.Line{
										Items: []w.LinePart{
											w.Drop{
												Trigger: w.Button{Label: "Attach", Menu: true, Icon: "clip"},
												Menu: w.Menu{
													Items: []w.MenuPart{
														w.MenuItem{
															Icon: "upload",
															File: &w.FileField{Form: "", Name: "file", Label: "From this computer", List: "task-new-attachments"},
															Row: w.Line{
																Items: []w.LinePart{
																	w.Faced{
																		Face:  w.FaceLarge,
																		Items: []w.LinePart{w.Text("{name} "), w.Dim{Parts: []w.Inline{w.Text("{size}")}}},
																	},
																	w.Button{Label: "Remove", Kind: w.ButtonDanger, Small: true, Removes: true},
																},
																Gap: w.LineGapNormal,
															},
															Label: "From this computer",
														},
														w.MenuItem{Icon: "file", Label: "From Files"},
													},
													Width: w.MenuWidth212,
													Pop:   w.MenuUnder,
												},
											},
											w.Dim{Parts: []w.Inline{w.Text("Nothing attached")}, Size: w.Dim11_5, Variant: w.DimWrap, Empty: true},
										},
										Gap:   w.LineGapNormal,
										Block: true,
										ID:    "task-new-attachments",
										Place: w.Grown,
									},
								},
							},
							w.FieldSet{
								Rubric: w.Rubric{Text: "Repeats"},
								Items: []w.FieldSetPart{
									w.Field{
										Label: "Frequency",
										Parts: []w.FieldPart{
											w.Pick{
												Name:    "frequency",
												Options: []w.PickOption{{Value: "does.not.repeat", Label: "Does not repeat", On: true}},
												Label:   "Frequency",
											},
										},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Every",
										Parts: []w.FieldPart{w.Input{Name: "every", Value: "1", Label: "Every", Mono: true}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "On",
										Parts: []w.FieldPart{
											w.Seg{
												Options: []w.SegOption{
													{Label: "MO", Value: "MO"},
													{Label: "TU", Value: "TU"},
													{Label: "WE", Value: "WE"},
													{Label: "TH", Value: "TH"},
													{Label: "FR", Value: "FR"},
													{Label: "SA", Value: "SA"},
													{Label: "SU", Value: "SU"},
												},
												Name:     "byday",
												Multiple: true,
											},
										},
									},
									w.Field{
										Label: "Until",
										Parts: []w.FieldPart{w.Input{Kind: w.InputDate, Name: "until", Label: "Until", Mono: true}},
										Width: w.FieldSM,
									},
									w.Field{
										Label: "Count",
										Parts: []w.FieldPart{w.Input{Name: "count", Placeholder: "—", Label: "Count"}},
										Width: w.FieldXS,
									},
									w.Field{
										Label: "Advanced RRULE",
										Parts: []w.FieldPart{
											w.Input{Name: "advanced.rrule", Placeholder: "—", Label: "Advanced RRULE", Mono: true},
											w.FieldHint{
												Parts: []w.Inline{
													w.Text("The advanced value takes precedence when set. A task repeats from its start date, or from the due date if it has none."),
												},
											},
										},
										Width: w.FieldXL,
									},
								},
							},
						},
						ID:     "task-new",
						Action: "/app/tasks/nextcloud/dela/new",
					},
				},
			},
		},
	}
}

// Tasks19 is frame «Связанная задача · какую копию отметить, лист поверх списка» (s-tasks-19).
func Tasks19() Screen {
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
							{Icon: "grid", Label: "Albums", Count: &w.Num{Value: 12}, Href: "#"},
							{Icon: "dup", Label: "Duplicates", Count: &w.Num{Value: 2}, Href: "#"},
						},
						On:   3,
						Fold: true,
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.TickRow{
								Ticked:  w.TickedPart,
								Kind:    w.TickRowAll,
								Mark:    w.Mark{Kind: w.MarkMulti},
								Label:   "Combined list",
								Href:    "/app/tasks",
								Meta:    "8",
								Current: true,
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "nextcloud"},
							w.TickRow{Mark: w.Mark{Colour: "#4A6B52"}, Label: "Дела", Href: "/app/tasks/nextcloud/dela", Meta: "4"},
							w.TickRow{Mark: w.Mark{Colour: "#3F6E8C"}, Label: "Работа", Href: "/app/tasks/nextcloud/rabota", Meta: "4"},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Subscriptions", Items: []w.RubricPart{w.Badge{Label: "external"}}},
							w.TickRow{
								Ticked: w.TickedOff,
								Kind:   w.TickRowExternal,
								Mark:   w.Mark{Colour: "#8C6239"},
								Label:  "Праздники РФ",
								Href:   "/app/tasks/prazdniki-rf/feed",
								Meta:   "—",
								Hidden: true,
								Trail:  w.Badge{Label: "ro"},
							},
						},
					},
					w.RailSec{
						Items: []w.RailSecPart{
							w.Rubric{Text: "Tags"}},
						Tags: []w.Tag{w.Tag{Label: "all", On: true}, w.Tag{Label: "дом"}, w.Tag{Label: "релиз"}, w.Tag{Label: "read"}},
					},
					w.RailFoot{
						Items: []w.RailFootPart{
							w.Button{Icon: "plus", Title: "New list"},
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
							Title: &w.HeadTitle{Mark: &w.Mark{Kind: w.MarkMulti, Size: w.MarkH20}, Text: "Combined list"},
							Subs:  []w.HeadSub{w.HeadSub{Parts: []w.HeadSubPart{w.Text("2 of 3 lists · nextcloud · 7 tasks")}}},
							Acts: &w.Acts{
								Items: []w.ActsPart{
									w.Split{
										Main: w.Button{Label: "New task", Icon: "plus", Kind: w.ButtonPrimary},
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
								w.Seg{Options: []w.SegOption{{Label: "Open 5", On: true}, {Label: "Done 2"}, {Label: "All 7"}}},
								w.Seg{
									Options:   []w.SegOption{{Label: "By due", On: true}, {Label: "By priority"}, {Label: "Recently changed"}},
									Secondary: true,
								},
								w.Button{Label: "Columns", Icon: "cols"},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "Overdue", Form: w.RubricInline}, Count: &w.Num{Value: 2, Alert: true}},
						w.List{
							Rows: []w.ListRow{
								w.DueRow{
									Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t1"}},
									Tick:     w.Tick{Label: "Done"},
									Mark:     w.Mark{Colour: "#4A6B52"},
									Title:    []w.Inline{w.Text("Отправить документы в МФЦ")},
									Due:      "7 Aug",
									Progress: "—",
									Source:   "nextcloud · Дела",
									Overdue:  true,
									Href:     "#",
								},
								w.DueRow{
									Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t2"}},
									Tick:     w.Tick{Label: "Done"},
									Mark:     w.Mark{Colour: "#3F6E8C"},
									Title:    []w.Inline{w.Text("Ответить подрядчику по смете")},
									Due:      "8 Aug",
									Progress: "40%",
									Source:   "nextcloud · Работа",
									Overdue:  true,
									Href:     "#",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "This week", Form: w.RubricInline}, Count: &w.Num{Value: 2}},
						w.List{
							Rows: []w.ListRow{
								w.DueRow{
									Pick:       &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t3"}},
									Tick:       w.Tick{Label: "Done"},
									Mark:       w.Mark{Colour: "#4A6B52"},
									Title:      []w.Inline{w.Text("Собрать чемодан")},
									Strong:     true,
									TitleBadge: &w.Badge{Label: "linked ×2", Tone: w.BadgeLinked},
									Due:        "12 Aug 18:00",
									Progress:   "—",
									Source:     "2 sources",
									SourceHint: "nextcloud · Дела, nextcloud · Работа",
									On:         true,
									Href:       "#",
								},
								w.DueRow{
									Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t4"}},
									Tick:     w.Tick{Label: "Done"},
									Mark:     w.Mark{Colour: "#3F6E8C"},
									Title:    []w.Inline{w.Text("Дописать раздел про кэш")},
									Due:      "14 Aug",
									Progress: "70%",
									Source:   "nextcloud · Работа",
									Href:     "#",
								},
							},
						},
						w.ListGroup{Title: w.Rubric{Text: "No due date", Form: w.RubricInline}, Count: &w.Num{Value: 1}},
						w.List{
							Rows: []w.ListRow{
								w.DueRow{
									Pick:     &w.TickBox{Ticked: w.TickedOff, Send: w.Send{Of: "tasks-sel", Name: "item", Value: "t5"}},
									Tick:     w.Tick{Done: true, Label: "Done"},
									Mark:     w.Mark{Colour: "#4A6B52"},
									Title:    []w.Inline{w.Text("Продлить страховку")},
									Due:      "—",
									Progress: "100%",
									Source:   "nextcloud · Дела",
									Href:     "#",
								},
							},
						},
						w.PostForm{
							ID:     "tasks-sel",
							Action: "/app/tasks/op",
							Fields: []w.Hidden{{Name: "csrf", Value: "7f3a91de"}},
							Select: "/app/tasks",
						},
					},
				},
			},
			Scrim: w.Scrim{
				Content: w.Sheet{
					Action: "/app/tasks/done",
					Icon:   "task",
					Title:  "Which copy to mark done?",
					Head: []w.SheetHeadPart{
						w.Dim{
							Parts:   []w.Inline{w.Text("Собрать чемодан · 2 copies")},
							Size:    w.Dim11_5,
							Variant: w.DimWrap,
							Place:   w.Pushed,
						},
					},
					Body: []w.SheetPart{
						w.SheetNote{Text: "A copy that is not ticked stays as it is."},
						w.Line{
							Items: []w.LinePart{
								w.Mark{Colour: "#4A6B52", Size: w.MarkH11},
								w.Check{On: true, Name: "copy", Value: "nextcloud/dela", Parts: []w.CheckPart{w.Text("nextcloud · Дела")}},
								w.Dim{Parts: []w.Inline{w.Text("due 12 Aug 18:00")}, Size: w.Dim11_5},
							},
							Gap:   w.LineGapNormal,
							Block: true,
						},
						w.Line{
							Items: []w.LinePart{
								w.Mark{Colour: "#3F6E8C", Size: w.MarkH11},
								w.Check{Name: "copy", Value: "nextcloud/rabota", Parts: []w.CheckPart{w.Text("nextcloud · Работа")}},
								w.Dim{Parts: []w.Inline{w.Text("Due, priority differ · due 12 Aug")}, Size: w.Dim11_5},
							},
							Gap:   w.LineGapNormal,
							Block: true,
						},
					},
					Foot: []w.SheetFootPart{
						w.Button{Label: "Mark done", Kind: w.ButtonPrimary, Submit: true},
						w.Kbd{Keys: "Enter"},
						w.Line{
							Items: []w.LinePart{w.Button{Label: "Cancel", Href: "/app/tasks"}, w.Kbd{Keys: "Esc"}},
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
