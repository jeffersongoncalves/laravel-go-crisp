![Laravel Go Crisp](banners/laravel-go-crisp.png)

# Laravel Go Crisp

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-crisp?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-crisp/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-crisp/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-crisp/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-crisp?style=flat-square)](LICENSE.md)

[Crisp live chat](https://crisp.chat) for [Laravel for Go](https://go.laravel.com), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-crisp](https://github.com/jeffersongoncalves/laravel-crisp). The settings live in the same `settings` rows (group `crisp`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-crisp
```

Install the settings package (it creates the `settings` table):

```go
import settings "github.com/jeffersongoncalves/laravel-go-settings"

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
import crisp "github.com/jeffersongoncalves/laravel-go-crisp"

id := "0f0e0d0c-1234-5678-9abc-def012345678"
err := settings.Save(ctx, crisp.Settings{WebsiteID: &id, IdentifyUsers: true})

// in your layout's handler, with the signed-in user (or nil)
chat, err := crisp.Render(r, &crisp.Visitor{Name: user.Name, Email: user.Email})
if err != nil {
	return web.Fail(err)
}
return web.View("home", map[string]any{"Crisp": chat}) // template.HTML, put it before </body>
```

`Render` adds the request's CSP nonce (`vite.CSPNonce`). `crisp.Script(s, visitor, nonce)` renders from given settings.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `website_id` | `nil` | Crisp website ID (a UUID). Anything else renders nothing. |
| `identify_users` | `false` | Send the visitor you pass to `Render` (name, email) to the chat. |
| `only_when_open` | `false` | Used by the PHP app with laravel-open-hours. Not ported: the Go module always renders. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

`Render` returns an `error` when the settings can't be read (the PHP package would fail the page the same way).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
