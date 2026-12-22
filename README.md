<p align="center"><img src="docs/visual/typecase-lockup.svg" width="560" alt="Typecase"></p>

<p align="center">Server-rendered widget library with typed inputs, bundled styles, and behavior scripts.</p>

Typecase builds interface frames from widgets. The look comes from one
mockup with nothing between the two: `css/typecase.css` is a verbatim cut of
the mockup's style block, every widget prints the fragment of its own frame
and is checked against it, containers take only the children the mockup
draws, and a screen is a frame assembled from widgets. One stylesheet and
one tree give one picture — a widget is held by static comparison, and the
browser is needed only where the view depends on behavior (`tc.js`,
measurements, focus) and on the width. The library depends on no application
and is not part of one.

## Install

```bash
go get gitea.mixdep.ru/mix/typecase
```

## Public API

- `CSS()` — concatenated stylesheet
- `JS()` — library behavior script (`tc.js`)
- `ThemeJS()` — theme boot script (load in `<head>` before first paint)
- `Fonts()` — embedded font files
- `Icons()` / `Sprite()` — neutral icon sprite

## Catalog

```bash
go run ./cmd/catalog   # http://localhost:8080/
```

## Demo screens

```bash
go run ./cmd/screens   # http://localhost:8085/
```

Every frame of the mockup that is a route (160) is a screen at `/f/<data-frame>`,
built from widgets with the frame's data; `go test ./internal/screens` holds
each one to its frame. Frames that no widget builds yet are listed in
[docs/visual/gaps.md](docs/visual/gaps.md).

The screens are generated from the mockup (`go generate ./internal/screens`).
To start a screen of your own from a frame:

```bash
go run ./cmd/frame2go s-find-2   # prints the frame as a screen function
```

How to build a screen — [docs/guide/screen.md](docs/guide/screen.md).

## Specification

What the library promises — [docs/spec/typecase.md](docs/spec/typecase.md)
([L-8](docs/spec/typecase.md#l-8-ворота) — the gates the library keeps). The
mockup's rules and checks — [docs/visual/mockup.md](docs/visual/mockup.md),
including how the library reads a frame.

## The mark

<p><img src="docs/visual/typecase-mark.svg" width="96" alt="Знак Typecase"></p>

The wordmark and the icon are the library's own marks: they mark the
library, never an application built on it. How they are built and where
they stand — the construction references
[typecase-logotype.html](docs/visual/typecase-logotype.html) and
[typecase-icon.html](docs/visual/typecase-icon.html); the lock-up at the top
of this page is [typecase-lockup.svg](docs/visual/typecase-lockup.svg),
composed by the rule of its §12.

## Development

How the library is built and changed — [docs/development.md](docs/development.md);
what is open and next — [docs/roadmap.md](docs/roadmap.md).

## License

MIT
