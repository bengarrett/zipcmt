//go:build js && wasm

// © Ben Garrett https://github.com/bengarrett/zipcmt

package main

import (
	"syscall/js"

	"github.com/bengarrett/zipcmt/app"
)

var (
	version = "0.0.0"
	commit  = "unset"
	date    = "unset"
)

func main() {
	js.Global().Set("zipcmtRead", js.FuncOf(readArchive))
	js.Global().Set("zipcmtVersion", map[string]any{
		"version": version,
		"commit":  commit,
		"date":    date,
	})
	select {}
}

func readArchive(_ js.Value, args []js.Value) any {
	const minArgs = 3
	if len(args) < minArgs {
		return map[string]any{"comment": "", "error": "expected (name, bytes, raw)"}
	}

	name := args[0].String()
	jsBytes := args[1]
	raw := args[2].Bool()

	buf := make([]byte, jsBytes.Get("byteLength").Int())
	js.CopyBytesToGo(buf, jsBytes)

	cmmt, err := app.ReadBytes(name, buf, raw)
	if err != nil {
		return map[string]any{"comment": "", "error": err.Error()}
	}

	if raw {
		rawOut := js.Global().Get("Uint8Array").New(len(cmmt))
		js.CopyBytesToJS(rawOut, []byte(cmmt))
		return map[string]any{"comment": cmmt, "rawBytes": rawOut, "error": ""}
	}

	return map[string]any{"comment": cmmt, "error": ""}
}
