# Поведение виджетов

Таблица «виджет × поведение × проверка» — пятый пункт ревью библиотеки
(решение человека 2026-10-01, сделано 2026-10-14). Поведение — пункт
«Поведение» описания виджета (L-3.2); проверка — браузерные тесты
(`internal/browser`), в которых виджет печатается, либо почему теста не
нужно. Собрана сценарием из описаний и тестов; при новом виджете или
поведении — дописать строку.

**Итог.** 101 виджет с описанием; 61 печатается в браузерных тестах. У 14
поведение описано, а своего теста нет: все они работают без сценария
(ссылка, форма, `details`). Трём, что держались общим правилом, проверенным
на другом виджете, — `Danger`, `Overlay`, `UserMenu` — свои тесты с
20.11.2026; тест `Overlay` нашёл, что на странице, нарисованной с открытым
листом, Tab уходил под затемнение: теперь там `inert`.
`Filter` сужает по мере набора с 07.11 (владелец: фильтр сужает
показанное); галка группы `TickRow` — кнопка формы рейла, галки под ней
ставит ответ сервера (владелец 07.11).

| Виджет | Блок | Поведение | Проверка |
|---|---|---|---|
| `Acts` | `tc-acts` | нет: поведение у кнопок. | тест: `TestZonePanel` |
| `Area` | `tc-in` | Ввод — браузера. | тест: `TestAddRowAndDrop`, `TestNoScriptSheetAndChecks`, `TestOpensInPlace`, `TestPasteAndQueue` |
| `Auth` | `tc-auth` | нет. | — |
| `Avatar` | `tc-avatar` | нет. | — |
| `Badge` | `tc-badge` | нет. | тест: `TestNotebookPick` |
| `Bar` | `tc-bar` | «⋯» открывает меню с тем, что не поместилось. Полоса пустого выделения (NoScript) стоит только без сценария: со сценарием она приходит с первой отметкой — её рисует сервер в ответе на адрес выделения. Счёт выделения — той же высоты, что подписи кнопок полосы. | тест: `TestSelectionForm`, `TestSelectionComesWithTheFirstTick` |
| `BarForm` | `tc-barform` | Смена поля или выбор пункта меню отправляет форму (сценарий); без сценария — Show в конце. | тест: `TestBarFormSubmits` |
| `Brand` | `tc-brand` | нет. | — |
| `BriefRow` | `tc-row` | Нажатие выбирает строку. | без сценария (ссылка, форма, `details`) |
| `Button` | `tc-btn` | Нажатие — действие потребителя; кнопка со стрелкой (Menu) открывает свой список через узел меню, а не сама; клавиша (Key) нажимает кнопку, тревожная клавиши не несёт; кнопка отправки спрашивает зону, которую назвала сама (Target), затем ту, что назвала её форма, а с Plain идёт обычной отправкой; с Pick отмечает все флажки формы, которую называет (Form), или снимает отметки и спрашивает адрес выделения заново; Enter — когда фокус ни на чём нажимаемом (на строке Enter открывает строку, в поле — его); кнопка с Busy на время отправки формы говорит эти слова и выключена до ответа; ответ живого слоя в зону, при котором форма осталась, возвращает ей слова. | тест: `TestOwnTargetBeatsAncestor`, `TestSelectionComesWithTheFirstTick`, `TestAddRowAndDrop`, `TestButtonBusy`, `TestButtonBusyBack`, `TestCheckFormInMenu`, `TestCheckFormSubmits`, `TestClosedMenuWithoutScripts`, `TestColumnsMenu`, `TestConflictForm`, `TestCopy`, `TestEditFile`, `TestEnterKey`, `TestFilePick`, `TestFileSizes`, `TestFormsWithoutScripts`, `TestNoScriptSheetAndChecks`, `TestOpensInPlace`, `TestPasteAndQueue`, `TestRemoveRow`, `TestSaveAs`, `TestScriptOnly`, `TestSelectionForm`, `TestShortcuts`, `TestSignInOutsideItsForm`, `TestSwap`, `TestTallyCount`, `TestTemplateShows`, `TestTilePick`, `TestTreeNodeSwap`, `TestTreeSend`, `TestZoneFormOnce`, `TestZoneSheet`, `TestZoneTitle`, `TestZones` |
| `Card` | `tc-card` | нет: поведение у того, что в ней. | — |
| `Check` | `tc-check` | Нажатие переключает; пробел — тоже. Флажок формы с Reason выключен, причина — его подсказка. Флажок с Send — кнопка чужой формы: нажатие отправляет её с тем, во что он переключается, без сценария тоже. | тест: `TestCheckSends`, `TestCheckFormInMenu`, `TestCheckFormSubmits`, `TestConflictForm`, `TestEndFollowsStart`, `TestFieldChanged`, `TestFormsWithoutScripts`, `TestNoScriptSheetAndChecks`, `TestSwap`, `TestTallyCount` |
| `CheckForm` | `tc-checkform` | Смена отметки отправляет форму (сценарий); без сценария — Apply рядом. | тест: `TestCheckFormInMenu`, `TestCheckFormSubmits` |
| `Close` | `tc-close` | Закрывает свой слой; Esc делает то же, фокус возвращается на вызвавший контрол. | тест: `TestShortcuts`, `TestZonePanel` |
| `ColumnRow` | `tc-row` | Нажатие выбирает строку; строка со ссылкой ведёт на запись; галка дела отмечает его сделанным; с Page, где ширина не рисует панель, нажатие ведёт на страницу записи (задача Carrel 305). С Pick строка отмечается для операций над выбранным; галка дела в такой строке стоит у названия и несёт галочку внутри. | тест: `TestColumnRowPage`, `TestRowOpensItsPage` |
| `Crumbs` | `tc-crumbs` | Нажатие на шаг открывает ту папку. | без сценария (ссылка, форма, `details`) |
| `Danger` | `tc-danger` | Нажатие спрашивает подтверждения листом. | тест: `TestDangerAsks` |
| `Diag` | `tc-diag` | нет. | тест: `TestCopy`, `TestSaveAs`, `TestZonePanel` |
| `Dialog` | `tc-dialog` | Esc закрывает диалог, если он открыт поверх страницы, и возвращает фокус. | тест: `TestSignInOutsideItsForm` |
| `Diff` | `tc-diff` | Нажатие выбирает вариант свойства. | тест: `TestConflictForm` |
| `Dim` | `tc-dim` | нет. | тест: `TestEditFile`, `TestFileSizes`, `TestZonePick` |
| `Doc` | `tc-doc` | Галка дела в тексте — знак (Tick.Sign): дело отмечают в правке; над таблицей в узком контейнере переключатель «Wrap / One line» держит строки таблицы в одну линию. | тест: `TestDocTableLine` |
| `Docbar` | `tc-docbar` | Ctrl+S сохраняет; «⋯» открывает то, что не поместилось; кнопки разметки ставят Markdown, набранное держится черновиком в окне, Auto-save отправляет правку после паузы, Focus убирает рейл и колонку, Esc возвращает (задача Carrel 286). | тест: `TestSwap`, `TestEditBarMarks`, `TestEditBarDraftAndAutoSave`, `TestEditBarFocus` |
| `Docmeta` | `tc-docmeta` | нет: поведение у ссылок и кнопок. | — |
| `Drop` | `tc-drop` | Нажатие открывает меню под кнопкой; Esc закрывает и возвращает фокус; у выбора с меню из радио (пояс) выбранный пункт становится значением выбора. Закрытие играет выход меню и убирает его после выхода (задача Carrel 340). | тест: `TestLayerExit`, `TestAttendeesSuggest`, `TestCheckFormInMenu`, `TestClosedMenuWithoutScripts`, `TestEditFile`, `TestNotebookPick`, `TestShortcuts`, `TestZonePick` |
| `DueRow` | `tc-row` | Галка отмечает дело сделанным; нажатие на строку открывает его; в списке только для чтения галка — знак (Tick.Sign): дело не отметить. С Pick отметка выбора стоит с краю строки, галка дела — у названия, с галочкой внутри; пробел на строке нажимает галку дела. | тест: `TestRowPick`; без сценария (ссылка, форма, `details`) |
| `Emblem` | `tc-emblem` | нет. | — |
| `Empty` | `tc-empty` | Бросок файла на зону загружает его. | тест: `TestFileSizes` |
| `ExcerptRow` | `tc-row` | Нажатие открывает текст; стрелки ходят по строкам списка. С Pick строка отмечается для операций над выбранным. | тест: `TestRowPick`, `TestNoScriptSheetAndChecks`, `TestShortcuts` |
| `FaceRow` | `tc-row` | Нажатие открывает карточку; стрелки ходят по строкам списка. С Pick строка отмечается для операций над выбранным. | тест: `TestRowPick`, `TestZonePanel` |
| `Field` | `tc-field` | Поле с Changed появляется, пока названные поля формы отличаются от пришедших со страницей, и прячется, когда правку вернули; остальное — у контролов. | тест: `TestAddRowAndDrop`, `TestEditFile`, `TestEndFollowsStart`, `TestFormsWithoutScripts`, `TestNoScriptSheetAndChecks`, `TestPickShows`, `TestRemoveRow`, `TestShortcuts`, `TestSignInOutsideItsForm`, `TestTemplateShows`, `TestZoneFormOnce`, `TestZoneSheet`, `TestZones`, `TestFieldChanged` |
| `FieldSet` | `tc-fset` | Группа с адресом (Action) — своя форма: её кнопка шлёт её поля, а не поля соседних групп. | тест: `TestAddRowAndDrop`, `TestEndFollowsStart`, `TestPickShows`, `TestRemoveRow`, `TestTemplateShows` |
| `Fields` | `tc-fields` | нет. | — |
| `Filter` | `tc-in` | Сужает то, что страница показывает. Форма GET отправляет набранное по Enter; со `Swap` живой слой спрашивает адрес на каждой паузе в наборе и ставит главную на место — строка остаётся с набранным, кареткой и фокусом, адрес страницы — с фильтром; крестик (Clear) — ссылка на адрес без фильтра. | тест: `TestFilterNarrows` |
| `FindRow` | `tc-row` | Нажатие открывает запись. | без сценария (ссылка, форма, `details`) |
| `Form` | `tc-form` | Enter в поле формы отправляет форму. | тест: `TestAddRowAndDrop`, `TestEndFollowsStart`, `TestFormsWithoutScripts`, `TestNoScriptSheetAndChecks`, `TestPickShows`, `TestRemoveRow`, `TestSignInOutsideItsForm`, `TestTemplateShows`, `TestZoneFormOnce`, `TestZones` |
| `FormFoot` | `tc-formfoot` | нет: поведение у кнопок. | — |
| `Grid` | `tc-grid` | Стрелки ходят по плиткам. | тест: `TestSelectionForm`, `TestTilePick` |
| `Grow` | `tc-grow` | нет. | тест: `TestRemoveRow` |
| `Head` | `tc-head` | Со сценарием кнопки шапки складываются по месту, как бары: где не встают в строку — значками, первичная остаётся словом; на телефоне без сценария — значками. | тест: `TestZonePanel`, `TestHeadFolds` |
| `Input` | `tc-in` | Ввод — браузера; нативный выбор даты и времени не заменяется. Конец, идущий за началом (Follows), сдвигается вместе с ним; поле, выводимое из другого (From), показывает образцом Slug набранного там. Под пальцем шрифт поля 16 px, моноширинного тоже: телефон не увеличивает страницу; фокус с клавиатуры — рамка акцента. | тест: `TestTouchFields`, `TestFocusRing`, `TestAddRowAndDrop`, `TestEndFollowsStart`, `TestNoScriptSheetAndChecks`, `TestPickShows`, `TestRemoveRow`, `TestShortcuts`, `TestSignInOutsideItsForm`, `TestTemplateShows`, `TestZoneFormOnce`, `TestZonePick`, `TestZoneSheet`, `TestZones`, `TestSlugAgrees` |
| `Kbd` | `tc-kbd` | Под пальцем и на телефоне не показывается: клавиатуры нет. | тест: `TestTouchFields` |
| `Line` | `tc-line` | нет. | тест: `TestEditFile`, `TestFilePick`, `TestFileSizes` |
| `LinkedRow` | `tc-row` | Нажатие открывает запись. | без сценария (ссылка, форма, `details`) |
| `List` | `tc-list` | Одна остановка Tab: Tab приходит на одну строку (последнюю с фокусом, открытую или первую) и уходит за список; галки строк — не остановки. Стрелки ходят по строкам; Enter открывает строку; пробел нажимает её галку. | тест: `TestListOneStop`, `TestNoScriptSheetAndChecks`, `TestShortcuts`, `TestZonePanel` |
| `MailRow` | `tc-row` | Галка выбирает письмо для действий полосы выбора; флажок отмечает важное сразу; нажатие на отправителя открывает письмо. | без сценария (ссылка, форма, `details`) |
| `Main` | `tc-main` | Смена экрана: новое содержимое зоны проявляется классом `tc-fade-in` — его ставит живой слой на вставленное вместо прежнего (контракт, задача Carrel 340); ответы формы — данные, они встают на место сразу. | тест: `TestScreenFades`, `TestZonePanel` |
| `Mark` | `tc-mark` | Цвет — из атрибута, где браузер читает его типом: метка цветная с первого кадра, без сценария; иначе цвет ставит сценарий. | тест: `TestMarkColourWithoutScript`, `TestAttendeesSuggest`, `TestNoScriptSheetAndChecks`, `TestNotebookPick` |
| `Menu` | `tc-menu` | Стрелки ходят по пунктам, Enter выбирает, Esc закрывает меню и возвращает фокус кнопке, которая его открыла; строка поиска оставляет пункты, где есть набранное (без сценария её нет). Пункт-ссылка или пункт-отправка спрашивает зону, которую назвал сам (Target), а не ту, что назвало меню или список вокруг; Plain — обычный переход. Закрытие играет выход меню и убирает его после выхода (задача Carrel 340). | тест: `TestLayerExit`, `TestOwnTargetBeatsAncestor`, `TestAttendeesSuggest`, `TestCheckFormInMenu`, `TestClosedMenuWithoutScripts`, `TestColumnsMenu`, `TestEditFile`, `TestFileInForm`, `TestFilePick`, `TestFileSizes`, `TestNotebookPick`, `TestSearchSuggest`, `TestShortcuts`, `TestZonePick` |
| `Meter` | `tc-meter` | нет. | тест: `TestEditFile`, `TestPasteAndQueue`, `TestRunFollows` |
| `Mono` | `tc-mono` | нет. | тест: `TestEditFile`, `TestPasteAndQueue` |
| `Msg` | `tc-msg` | нет. | тест: `TestAppWorker`, `TestPageUnderStrictPolicy`, `TestScriptOnly`, `TestZonePanel` |
| `Notices` | `tc-notices` | Пустой ответ живого слоя убирает сообщения и скрывает полосу; ответ с сообщениями её показывает. Полоса с потоком (`Stream`) слушает его, пока вкладка видна, и пустая тоже: событие `Changed` кладёт фрагмент, как ответ; вкладка скрыта — поток закрыт, снова видна — открыт заново. | тест: `TestNoticesWatch`, `TestZoneAnswerForms` |
| `Nav` | `tc-nav` | Нажатие открывает раздел; на узкой ширине повторное нажатие на текущий раздел открывает рейл панелью (источники, у настроек — все разделы), его же нажатие, Esc и нажатие мимо закрывают; на телефоне у настроек внизу «← App», текущий раздел и «Sections»; лист из панели её закрывает; значки панели — на оси рейла из значков. | тест: `TestZones`, `TestRailOpensAsPanel`, `TestSheetOverOpenRail`, `TestRailIconsKeepAxis` |
| `Num` | `tc-num` | нет. | — |
| `Overlay` | `tc-overlay` | Пока лист открыт, фокус не уходит под затемнение и нажатие туда не доходит: то, что под ним, — inert, и без сценария. | тест: `TestOverlayKeepsFocus` |
| `Pad` | `tc-pad` | нет. | — |
| `Page` | `tc-root` | нет. | тест: `TestAppWorker`, `TestPageUnderStrictPolicy` |
| `PhoneRow` | `tc-row` | Нажатие открывает запись; галка выбирает её. | без сценария (ссылка, форма, `details`) |
| `Pick` | `tc-in` | Нажатие открывает список под полем; выбор закрывает его, фокус возвращается на поле. | тест: `TestFormsWithoutScripts`, `TestNotebookPick`, `TestPickShows`, `TestTemplateShows`, `TestZonePick` |
| `Plain` | `tc-plain` | нет. | — |
| `PostForm` | `tc-post` | Отправку делает браузер — сценарий не нужен. С Select смена отметки формы спрашивает адрес выделения с отмеченными полями (GET), и ответ встаёт в зону формы. | тест: `TestAddRowAndDrop`, `TestPasteAndQueue`, `TestSelectionForm`, `TestSelectionComesWithTheFirstTick`, `TestSideDrop` |
| `Prose` | `tc-prose` | нет. | — |
| `Push` | `tc-push` | нет. | — |
| `Query` | `tc-q` | Ввод — браузера; Esc очищает, если поле не пусто; клавиша (Key) ставит в строку фокус. | тест: `TestSearchSuggest`, `TestShortcuts` |
| `Queue` | `tc-queue` | «Hide» сворачивает очередь в строку, «Show» разворачивает. | тест: `TestPasteAndQueue` |
| `RailFoot` | `tc-railfoot` | нет: поведение у кнопок. | — |
| `RailSec` | `tc-railsec` | нет: поведение у строк и тегов. | — |
| `RailStatus` | `tc-railstatus` | нет. | — |
| `Range` | `tc-range` | Show применяет диапазон; Enter в поле — то же. С адресом (Action) диапазон — форма GET: From и To уходят полями, Show её отправляет, без сценария. | без сценария (ссылка, форма, `details`) |
| `Rubric` | `tc-rubric` | нет. | тест: `TestAddRowAndDrop`, `TestConflictForm`, `TestEndFollowsStart`, `TestPickShows`, `TestRemoveRow`, `TestSearchSuggest`, `TestTemplateShows`, `TestZonePick` |
| `Runbar` | `tc-runbar` | «Stop» прерывает опрос; строка-область с адресом потока или опроса следит за ходом сама; скрытая строка (пустая, ждущая хода или опустевшая по концу) не следит. | тест: `TestEditFile`, `TestRunFollows`, `TestRunHiddenRests` |
| `Say` | `tc-say` | нет: длину выбирает CSS по ширине. | — |
| `Scrim` | `tc-scrim` | Нажатие на затемнение закрывает лист, как Esc; кнопка с Opens открывает закрытое затемнение на месте; показанный лист закрывает рейл, открытый панелью, и лежит выше него. Закрытие играет выход — подложка и лист уходят вдвое короче входа, слой убирается после выхода (задача Carrel 340). | тест: `TestLayerExit`, `TestSheetOverOpenRail`, `TestAddRowAndDrop`, `TestNoScriptSheetAndChecks`, `TestOpensInPlace`, `TestPasteAndQueue`, `TestShortcuts`, `TestSideDrop`, `TestZoneSheet` |
| `Search` | `tc-search` | Ввод ищет; Esc очищает запрос и закрывает подсказки. | тест: `TestSearchSuggest`, `TestShortcuts` |
| `Sec` | `tc-sec` | нет. | — |
| `Seg` | `tc-seg` | Нажатие выбирает вариант; стрелки ходят по вариантам внутри переключателя. | тест: `TestFormsWithoutScripts`, `TestNoScriptSheetAndChecks`, `TestSwap`, `TestThemeShowsKept`, `TestThemeFromServer` |
| `SegFold` | `tc-segfold` | На узкой полосе нажатие на текущий вариант открывает меню остальных (details, без сценария); выбор — переход по ссылке. Короткий переключатель (`Phone`) складывается только на полосе телефона, 640&nbsp;px и уже: Day / Week / Month / Range агенды. | без сценария (ссылка, форма, `details`) |
| `Sheet` | `tc-sheet` | Esc закрывает лист и возвращает фокус тому, что его открыло; Enter делает главное. Закрытие играет выход листа — вдвое короче входа — и убирает его после выхода (задача Carrel 340). | тест: `TestLayerExit`, `TestAddRowAndDrop`, `TestFileSizes`, `TestNoScriptSheetAndChecks`, `TestOpensInPlace`, `TestPasteAndQueue`, `TestShortcuts`, `TestTallyCount`, `TestTreeNodeSwap`, `TestTreeSend`, `TestZoneSheet` |
| `Shell` | `tc-shell` | На узком экране рейл становится ящиком, панель — листом поверх страницы. | тест: `TestZonePanel` |
| `Side` | `tc-side` | Esc закрывает панель и возвращает фокус строке, которая её открыла. Панель с Drop: файл над ней отмечает её (drop) вместо листа броска страницы, брошенный — уходит в названную форму. | тест: `TestSideDrop`, `TestZonePanel` |
| `SizeRow` | `tc-row` | Галка выбирает вещь для действий шапки; нажатие на имя открывает её. | без сценария (ссылка, форма, `details`) |
| `Skel` | `tc-skel` | нет. | — |
| `SkelRow` | `tc-row` | нет. | — |
| `SlimRow` | `tc-row` | Галка выбирает строку; с Reason галка выключена, причина — её подсказка, род справа — тревогой. | без сценария (ссылка, форма, `details`) |
| `Split` | `tc-split` | Главная половина делает главное; стрелка открывает меню остального (SplitDrop), и без сценария; Esc закрывает его и возвращает фокус стрелке. | тест: `TestSplitArrowOpensTheRest` |
| `Stack` | `tc-stack` | нет. | — |
| `Stat` | `tc-stat` | нет. | — |
| `Stats` | `tc-stats` | нет. | — |
| `Steps` | `tc-steps` | нет: шаги не нажимаются, переход — кнопками мастера. | — |
| `Table` | `tc-table` | Галка выбирает строку для действий бара; галка в шапке отмечает все строки или снимает отметки, и живой слой спрашивает адрес выделения заново; кнопки строки с `is-2nd` на узкой ширине уходят под «⋯» строки (`TableCell.More`), и «⋯» открывает её меню; имя со ссылкой (`TableFile.Href`) открывает строку; таблица с главной колонкой (`TableCol.Main`), которой тесно в своей коробке, — карточки: имя и «⋯», под ними главное с подписью колонки (Р-66: на телефоне — CSS, на любой ширине — замер сценария). | тест: `TestSelectionForm`, `TestSelectionComesWithTheFirstTick` |
| `Tag` | `tc-tag` | Выбранный фильтр (On) снимается нажатием; тег с крестиком убирается крестиком. Ссылка тега спрашивает зону, которую назвала сама (Target), а не ту, что назвал её контейнер; Plain оставляет ссылку браузеру. | тест: `TestAttendeesSuggest`, `TestOwnTargetBeatsAncestor` |
| `TagInput` | `tc-in` | С Name каждый тег отправляет своё значение, снятый крестиком — нет, и без сценария тоже. С живым слоем (tc-live.js) набор открывает подсказки под полем (Add.Suggest: сервер отвечает пунктами меню); выбор добавляет тег; крестик и Backspace в пустой строке снимают тег; Enter не отправляет форму; Esc закрывает подсказки. | тест: `TestAttendeesSuggest`, `TestTagList` |
| `Thumb` | `tc-thumb` | Картинку, которая не пришла, сценарий убирает: остаётся значок. | тест: `TestSelectionForm`, `TestThumbPictureGone`, `TestTilePick` |
| `Tick` | `tc-tick` | Нажатие переключает отметку; знак (Glyph) не нажимается: нажимается кнопка, в которой он стоит; галка дела в тексте (Sign) — тоже: заметка правится в правке (задача Carrel 99). В строке с отметкой выбора (Pick) галка встаёт у названия и несёт галочку внутри: квадратная отметка выбора рядом с ней иначе неотличима (задача Carrel 342). | без сценария (ссылка, форма, `details`) |
| `TickRow` | `tc-tickrow` | Галка — кнопка формы рейла: отправляет выбор; галка группы отправляет «все» или «ни одного», галки под ней ставит ответ. С живым слоем и зоной ответ ставит на место рейл и список без загрузки страницы. | тест: `TestRailTickZones` |
| `Tile` | `tc-tile` | Нажатие выбирает плитку: с `Send` она — флажок формы во всю плитку, без своего вида, выбранную рисует рамка; нажатие на имя со ссылкой открывает файл. | тест: `TestSelectionForm`, `TestTilePick` |
| `TimeRow` | `tc-row` | Нажатие открывает запись; стрелки ходят по строкам списка. С Pick строка отмечается для операций над выбранным. | без сценария (ссылка, форма, `details`) |
| `Top` | `tc-top` | Со сценарием полоса складывается по месту, как бары (Р-4): кнопки действий — значками, затем поиск — значком, пока в нём нет запроса, затем второй ранг — под «⋯» (без сценария — на телефоне); что не встало и после этого — переносится. Остальное поведение — у поиска, кнопок и меню учётной записи. | тест: `TestSearchSuggest` |
| `Tree` | `tc-tree` | Нажатие на строку выбирает её; недоступную строку выбрать нельзя; строка с `Send` — радиокнопка формы, в которой стоит дерево, и выбирает без сценария; дерево со `Scrolls` прокручивается само, а сценарий ставит выбранную строку в его середину. | тест: `TestNeighboursReachTheFooter`, `TestNeighboursShowTheOpenNote`, `TestTreeNodeSwap`, `TestTreeSend` |
| `UserMenu` | `tc-usermenu` | Нажатие открывает меню учётной записи; Esc закрывает его и возвращает фокус кнопке. | тест: `TestUserMenuOpens` |
| `Zone` | `tc-zone` | нет. | — |

## Против настольных библиотек

Что у виджета Qt, GTK или Cocoa есть, а у нашего — нет, и стоит ли
подтягивать, с учётом веба: страница печатается на сервере, работает без
сценария, состояние — в DOM и в отправленной форме.

- **Вид и дети** — полно: кадр, эталон, типы частей; ничего не нужно.
- **Смысл и доступность** — хорошо (ворота `a11y`, роли и подписи из
  разметки).
- **Родитель** — виджет о нём не знает; место задают вариант и CSS. Правило
  «где виджету стоять» уже держат пары (`container-pairs`) в обе стороны;
  обратного контракта сверх них не нужно.
- **Поведение** — эта таблица: слова в описании, код — общий `tc.js` по
  селекторам. Расхождение слов и кода нашлось дважды; таблица — способ его
  видеть.
- **Соседи** — подпись и поле, группа радио, порядок фокуса — отдаём
  браузеру: `label`, общее `name`, порядок в DOM. Своей раскладки и
  фокус-цепочек, как в настольных библиотеках, не нужно: браузер делает это
  сам и одинаково без сценария.
- **Сигналы и события, своё состояние** — сознательно нет: состояние —
  поля формы, событие — её отправка; сигналы настольных библиотек заменяет
  сервер.
