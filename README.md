# Learn Go

An interactive resource that goes from no Go at all to building a simple app, and then to understanding [laravel/go-framework](https://github.com/laravel/go-framework). It's written for someone who knows PHP.

Everything runs in the browser, including the real Go compiler.

## Open it

Use it at https://jackbayliss.com/learn-go/.

To run it on your own computer, install Go and run this, or double-click `start.cmd` on Windows:

```
go run .
```

The first run takes a minute or two, because it compiles the Go compiler for the browser. After that it starts straight away at http://127.0.0.1:8127.

## What's where

| Path | What it holds |
| --- | --- |
| `course/` | The lessons. `outline.json` sets their order. |
| `web/` | The page. `worker.js` compiles and runs your code. |
| `framework/` | The version of go-framework that lessons can import. It runs in the browser too. |
| `show/` | Joins a lesson's tests, so that passing ones show what your code gave back. `show.go` adds it. |
| `expected.go` | Runs each lesson's answer, to make its "What the tests pass in" table. |
| `build.go` | Builds the site into `dist/`. |

Your code and progress are saved in your browser. Use **Backup** on the page to copy them somewhere else.
