package main

import (
	_ "embed"
	"encoding/base64"
	"html"
	"strings"
)

//go:embed ui/public/favicon.svg
var mark []byte

// notePage is what the window shows before the page of the studio is ready, or when it cannot be: the same dark room.
func notePage(title, text, detail string, busy bool) string {
	more := ""
	if text != "" {
		more += "<p>" + html.EscapeString(text) + "</p>"
	}
	if detail != "" {
		more += "<small>" + html.EscapeString(detail) + "</small>"
	}
	if busy {
		more += "<i></i>"
	}
	return strings.NewReplacer("{mark}", base64.StdEncoding.EncodeToString(mark), "{title}", html.EscapeString(title), "{more}", more).Replace(`<!doctype html><html lang="es"><meta charset="utf-8"><style>
body{margin:0;height:100vh;display:grid;place-items:center;background:#0b0c0f;color:#f3f4f6;font:16px/1.5 "Segoe UI Variable Text","Segoe UI",sans-serif;text-align:center}
main{max-width:34rem;padding:2rem}h1{font-size:1.35rem;margin:1.2rem 0 .4rem}p{margin:0 0 1rem;color:#c9ced6}small{color:#a9b0bb;overflow-wrap:anywhere}
i{display:block;width:9rem;height:3px;margin:1.4rem auto 0;border-radius:2px;background:linear-gradient(90deg,#2b2f37 40%,#b8ff3d 50%,#2b2f37 60%) 0/300% 100%;animation:a 1.4s linear infinite}@keyframes a{from{background-position:100%}to{background-position:0}}
</style><main><img alt="" width="64" height="64" src="data:image/svg+xml;base64,{mark}"><h1>{title}</h1>{more}</main></html>`)
}
