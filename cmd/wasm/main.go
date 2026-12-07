//go:build js && wasm

// © Ben Garrett https://github.com/bengarrett/zipcmt

package main

import (
	"syscall/js"

	"github.com/bengarrett/zipcmt/app"
)

func main() {
	js.Global().Set("zipcmtRead", js.FuncOf(readArchive))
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

	return map[string]any{"comment": cmmt, "error": ""}
}
