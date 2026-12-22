// Раздел макета: 7.25 Альбомы — кандидат.

package screens

import w "gitea.mixdep.ru/mix/typecase/widget"

// Album14 is frame «Альбом на бумаге» (s-album-14).
func Album14() Screen {
	return w.Page{
		Items: []w.PagePart{
			w.PrintTitle{Text: "Друзья · 15 materials"},
			w.PrintSources{
				Text: "nextcloud · Личный, Контакты, Дела, Записи · radicale · vps · Команда · home · Inbox · sftpgo · vps · Files",
			},
			w.PrintRubric{Text: "September 2026"},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "24 Sep", Variant: w.MonoFace},
					w.PrintCell{
						Name:   "Вёрстка сборника: правки и встреча в четверг",
						Detail: "from Анна Ковалёва · letter · home · Inbox",
					},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "24 Sep", Variant: w.MonoFace},
					w.PrintCell{Name: "Смета по второму этапу", Detail: "from Пётр Смирнов · letter · home · Inbox"},
				},
			},
			w.PrintRubric{Text: "August 2026"},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "30 Aug", Variant: w.MonoFace},
					w.PrintCell{Name: "Продлить страховку", Detail: "not done · task · nextcloud · Дела", Tick: w.PrintTickOpen},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "25 Aug", Variant: w.MonoFace},
					w.PrintCell{
						Name:   "Алексей Смирнов",
						Detail: "+7 916 555-31-08 · ИП Смирнов · contact · radicale · vps · Команда",
					},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "20 Aug", Variant: w.MonoFace},
					w.PrintCell{
						Name:   "Анна Ковалёва",
						Detail: "+7 912 445-10-88 · Издательство «Слово» · contact · nextcloud · Контакты",
					},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "18 Aug", Variant: w.MonoFace},
					w.PrintCell{Name: "Артём Белов", Detail: "+7 903 114-22-05 · Команда · contact · radicale · vps · Команда"},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "15 Aug", Variant: w.MonoFace},
					w.PrintCell{Name: "Ретро спринта", Detail: "11:30 · Переговорная 2 · 6 attendees · event · nextcloud · Личный"},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "12 Aug", Variant: w.MonoFace},
					w.PrintCell{
						Name:   "Синк-ап по релизу",
						Detail: "10:00 · Переговорная 2 · 4 attendees · event · nextcloud · Личный",
					},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "12 Aug", Variant: w.MonoFace},
					w.PrintCell{Name: "Собрать чемодан", Detail: "not done · task · nextcloud · Дела", Tick: w.PrintTickOpen},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "10 Aug", Variant: w.MonoFace},
					w.PrintCell{
						Name:   "Заметка со встречи 10.08",
						Detail: "Договорились заморозить ветку в среду. · note · nextcloud · Записи",
					},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "5 Aug", Variant: w.MonoFace},
					w.PrintCell{Name: "плакат.png", Detail: "1.8 MB · Сканы · file · sftpgo · vps · Files"},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "2 Aug", Variant: w.MonoFace},
					w.PrintCell{
						Name:   "Что почитать про CRDT",
						Detail: "Ссылки на статьи про совместное редактирование. · note · nextcloud · Дневник",
					},
				},
			},
			w.PrintRubric{Text: "July 2026"},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "28 Jul", Variant: w.MonoFace},
					w.PrintCell{Name: "объект-1.jpg", Detail: "2.1 MB · Сканы · file · sftpgo · vps · Files"},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "20 Jul", Variant: w.MonoFace},
					w.PrintCell{Name: "отчёт-июль.pdf", Detail: "240 KB · Сканы · file · sftpgo · vps · Files"},
				},
			},
			w.PrintRow{
				Items: []w.PrintRowPart{
					w.Mono{Text: "12 Jul", Variant: w.MonoFace},
					w.PrintCell{Name: "Сканы", Detail: "folder · 12 items · file · sftpgo · vps · Files"},
				},
			},
			w.PrintFoot{Text: "Carrel · album · Друзья · captured 2026-08-16 20:41 · 15 of 15 shown"},
		},
		Variant: w.PagePrint,
	}
}
