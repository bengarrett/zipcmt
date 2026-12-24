//go:build js && wasm

// © Ben Garrett https://github.com/bengarrett/zipcmt

package main

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"
	"syscall/js"

	"github.com/bengarrett/ansimate"
	"github.com/bengarrett/zipcmt/app"
)

var (
	version = "0.0.0"
	commit  = "unset"
	date    = "unset"
)

func main() {
	js.Global().Set("zipcmtRead", js.FuncOf(readArchive))
	js.Global().Set("zipcmtReadAll", js.FuncOf(readArchiveAll))
	js.Global().Set("zipcmtRender", js.FuncOf(renderArchive))
	js.Global().Set("zipcmtPalettes", map[string]any{
		"amiga": paletteHex(ansimate.PaletteAmiga),
		"vga":   paletteHex(ansimate.PaletteVGA),
	})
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

func readArchiveAll(_ js.Value, args []js.Value) any {
	const minArgs = 3
	if len(args) < minArgs {
		return map[string]any{"comments": []any{}, "error": "expected (name, bytes, raw)"}
	}

	name := args[0].String()
	jsBytes := args[1]
	raw := args[2].Bool()

	buf := make([]byte, jsBytes.Get("byteLength").Int())
	js.CopyBytesToGo(buf, jsBytes)

	cmmts, err := app.ReadAllBytes(name, buf, raw)
	if err != nil {
		return map[string]any{"comments": []any{}, "error": err.Error()}
	}

	out := make([]any, len(cmmts))
	for i, c := range cmmts {
		out[i] = c
	}

	if raw {
		rawOut := make([]any, len(cmmts))
		for i, c := range cmmts {
			b := js.Global().Get("Uint8Array").New(len(c))
			js.CopyBytesToJS(b, []byte(c))
			rawOut[i] = b
		}
		return map[string]any{"comments": out, "rawBytes": rawOut, "error": ""}
	}

	return map[string]any{"comments": out, "error": ""}
}

func renderArchive(_ js.Value, args []js.Value) any {
	const minArgs = 3
	if len(args) < minArgs {
		return map[string]any{"error": "expected (name, bytes, bannerIndex)"}
	}

	name := args[0].String()
	jsBytes := args[1]
	bannerIdx := args[2].Int()

	buf := make([]byte, jsBytes.Get("byteLength").Int())
	js.CopyBytesToGo(buf, jsBytes)

	cmmts, err := app.ReadAllBytes(name, buf, true)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	if bannerIdx < 0 || bannerIdx >= len(cmmts) {
		return map[string]any{"error": "banner index out of range"}
	}

	ext := filepath.Ext(strings.ToLower(name))
	isAmiga := ext == ".dms" || ext == ".wrp"
	cfg := &ansimate.Config{Amiga: isAmiga}

	var out bytes.Buffer
	mime := "image/webp"
	if isAmiga {
		img, frameErr := ansimate.Frame(bytes.NewReader([]byte(cmmts[bannerIdx])), cfg)
		if frameErr != nil {
			return map[string]any{"error": frameErr.Error()}
		}
		if err = png.Encode(&out, img); err != nil {
			return map[string]any{"error": err.Error()}
		}
		mime = "image/png"
	} else if err = ansimate.Animate(&out, bytes.NewReader([]byte(cmmts[bannerIdx])), cfg); err != nil {
		return map[string]any{"error": err.Error()}
	}

	imgOut := js.Global().Get("Uint8Array").New(out.Len())
	js.CopyBytesToJS(imgOut, out.Bytes())
	return map[string]any{"image": imgOut, "mime": mime, "error": ""}
}

func paletteHex(pal [16]color.NRGBA) []any {
	out := make([]any, len(pal))
	for i, c := range pal {
		out[i] = fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return out
}
