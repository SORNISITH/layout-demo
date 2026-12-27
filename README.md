# layout-demo: A Go app that runs in your browser

Move the blocks of a real page, or draw a new page and download it as a Go module. The app is a static website: no server, no account. Your work is saved only in your browser.

**[Open the demo](https://sornisith.github.io/layout-demo/)**, or go straight to the [layout editor](https://sornisith.github.io/layout-editor/).

![layout-demo](screenshot.png)

## Configuration

```bash
./build.sh public /start   # static website in public/, /start is the first page
go run .                   # the same app with a server: http://localhost:8090/layout-demo/
```

### Config

| Argument of `build.sh` | Default |
| --- | --- |
| folder | `public` |
| first page | `/start`; `/layout-dev`, `/studio`, `/settings-dev`, `/shop/` |

## Custom

Your own modules in the demo, in `newApp` of `app.go`:

```go
err := myui.New(myui.Config{Router: a.Group(base + "/my")}).Init()
```

- No database and no other servers: a module gets its data from Go functions, like the shop in `shop.go`.

## How it works

| File | Does |
| --- | --- |
| `app.go` `shop.go` | the app with [layout-ui](https://github.com/SORNISITH/layout-ui), [layout-module-app](https://github.com/SORNISITH/layout-module-app), [ui-studio](https://github.com/SORNISITH/ui-studio) [storefront-ui](https://github.com/SORNISITH/storefront-ui), [settings-api](https://github.com/SORNISITH/settings-api) and [dev-ui](https://github.com/SORNISITH/dev-ui) |
| `demo.go` | starts the app again after a change on `/settings-dev` |
| `web/monitor.html` | the page of [monitor-api](https://github.com/SORNISITH/monitor-api) with example data |
| `main_js.go` | gives the app to JavaScript, built as WebAssembly |
| `site/sw.js` | a service worker: sends every request of the pages to the app |
| `site/files.js` | the files of the app, saved in IndexedDB |

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| `GET` | `/start` | first page with your files |
| `GET` | `/shop/` | example shop |
| `GET` | `/layout-dev` `/layout-dev/cards` | layout editor |
| `GET` | `/studio` | UI studio |
| `GET` | `/view/:name` | a page from the UI studio |
| `GET` `POST` `DELETE` | `/data/:file` | `layout.config`, `my-page.json` |
| `POST` | `/reset` | deletes all files |

## Limits

- Clearing the data of the browser deletes your work: download it first.
- Private windows of some browsers do not allow service workers.
- The first visit downloads about 7 MB.
- `layout.config` has the addresses of this demo, like `/layout-demo/shop/`. In your app use your own; `"*"` works everywhere.
- One folder deep, like `example.com/layout-demo/`: not on the top address of a domain.
