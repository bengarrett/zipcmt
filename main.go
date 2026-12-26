// © Ben Garrett https://github.com/bengarrett/zipcmt

// Zipcmt is the super-fast, batch archive comment viewer and extractor.
//
// For the Go library, see package [github.com/bengarrett/zipcmt/app].
package main

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/bengarrett/zipcmt/app"
	"github.com/bengarrett/zipcmt/internal/cmnt"
	"github.com/gookit/color"
)

// Hidden dev flags that are intentionally omitted from help output:
//   --log  create a debug logfile in the user app data directory

var (
	//go:embed embed/logo.txt
	brand string

	version = "0.0.0"
	commit  = "unset"
	date    = "unset"
)

const (
	winOS       = "windows"
	cliErr      = 2
	description = "Zip Comment is the super-fast, batch archive comment viewer and extractor.\n" +
		"Using a modern PC, zipcmt handles many thousands of archives per second."
)

// cli defines the command line flags accepted by zipcmt.
type cli struct {
	// Saving
	Save      string `group:"Saving:" help:"${help_save}"      placeholder:"DIR" short:"s"`
	Overwrite bool   `group:"Saving:" help:"${help_overwrite}" short:"o"`

	// Filter
	Scan        string `group:"Filter:" help:"${help_scan}"        placeholder:"TYPES"`
	NoRecursive bool   `group:"Filter:" help:"${help_norecursive}" name:"norecursive"  short:"r"`
	Regular     bool   `group:"Filter:" help:"${help_regular}"     short:"f"`

	// Comments
	All bool `group:"Comments:" help:"${help_all}" short:"a"`
	Raw bool `group:"Comments:" help:"${help_raw}" short:"e"`

	// Misc
	Quiet   bool `group:"Misc:" help:"${help_quiet}"   short:"q"`
	NoPrint bool `group:"Misc:" help:"${help_noprint}" name:"noprint" short:"p"`
	Export  bool `group:"Misc:" help:"${help_export}"`
	Now     bool `group:"Misc:" help:"${help_now}"`

	// Info
	Version bool `group:"Info:" help:"${help_version}" short:"v"`
	Help    bool `group:"Info:" help:"${help_help}"    short:"h"`

	// Hidden dev flags (see top of file).
	Log bool `hidden:""`

	Dirs []string `arg:"" help:"${help_dirs}" optional:""`
}

var legacyLongFlags = map[string]bool{
	"all": true, "export": true, "help": true,
	"log": true, "noprint": true, "norecursive": true, "now": true,
	"overwrite": true, "quiet": true, "raw": true, "regular": true,
	"save": true, "scan": true, "version": true,
}

func normalizeArgs(args []string) []string {
	out := make([]string, len(args))
	for i, arg := range args {
		if arg == "--" {
			copy(out[i:], args[i:])
			break
		}
		if strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && len(arg) > 2 {
			name, _, _ := strings.Cut(arg[1:], "=")
			if legacyLongFlags[name] {
				out[i] = "-" + arg
				continue
			}
		}
		out[i] = arg
	}
	return out
}

func main() {
	var cfg cli
	parser, err := kong.New(&cfg,
		kong.Name("zipcmt"),
		kong.Description(description),
		kong.Vars{
			"help_save":        "Save comments to directory.",
			"help_overwrite":   "Overwrite existing files.",
			"help_scan":        "Limit scan to archive types (zip, arc, arj, dms, lha, rar, wrp, zoo).",
			"help_norecursive": "No subdirectory traversal.",
			"help_regular":     "Regular files only, no symlinks.",
			"help_all":         "Show all duplicates.",
			"help_raw":         "Use original encoding (cp437, cp1252...).",
			"help_quiet":       "Only print comments and errors.",
			"help_noprint":     "Suppress comment output, faster for large scans.",
			"help_export":      "Save alongside archive files.",
			"help_now":         "Don't preserve dates.",
			"help_version":     "Show version.",
			"help_help":        "Show help.",
			"help_dirs":        "Directories to scan.",
		},
		kong.NoDefaultHelp(),
		kong.UsageOnError(),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(cliErr)
	}

	ctx, err := parser.Parse(normalizeArgs(os.Args[1:]))
	if err != nil {
		parser.FatalIfErrorf(err)
	}

	if cfg.Help {
		_ = ctx.PrintUsage(false)
		return
	}
	if cfg.Version {
		info(os.Stdout, cfg.Quiet)
		return
	}
	if len(cfg.Dirs) == 0 {
		msg := "zipcmt requires at least one directory to scan"
		if runtime.GOOS == winOS {
			msg = "zipcmt requires at least one directory or drive letter to scan"
		}
		fmt.Fprintln(os.Stderr, color.Warn.Sprint(msg)+"\n")
		_ = ctx.PrintUsage(false)
		os.Exit(cliErr)
	}

	var configs app.Config
	configs.SetTimer()
	configs.Regular = cfg.Regular
	configs.NoWalk = cfg.NoRecursive
	configs.Print = !cfg.NoPrint
	configs.Export = cfg.Export
	configs.Dupes = cfg.All
	configs.Now = cfg.Now
	configs.Overwrite = cfg.Overwrite
	configs.Quiet = cfg.Quiet
	configs.Raw = cfg.Raw
	configs.SaveName = cfg.Save
	configs.Log = cfg.Log
	configs.Dirs = cfg.Dirs

	if cfg.Scan != "" {
		a, parseErr := app.ParseArchives(cfg.Scan)
		if parseErr != nil {
			configs.Error(parseErr)
			fmt.Fprintln(os.Stdout, configs.Status())
			os.Exit(cliErr)
		}
		configs.Archives = a
	}

	cleanErr := configs.Clean()
	if cleanErr != nil {
		configs.Error(cleanErr)
		fmt.Fprintln(os.Stdout, configs.Status())
		os.Exit(cliErr)
	}

	configs.WalkDirs()

	fmt.Fprintln(os.Stdout, configs.Status())
	if s := configs.LogName(); s != "" {
		const format = "%s %s\n"
		fmt.Fprintf(os.Stdout, format,
			"The log is found at", color.Primary.Sprint(s))
	}
}

// Info prints out the program information and version.
func info(w io.Writer, quiet bool) {
	const copyright = "\u00A9"
	if !quiet {
		fmt.Fprintln(w, brand)
	}
	fmt.Fprintf(w, "zipcmt v%s\n%s 2021-26 Ben Garrett, logo by sensenstahl\n",
		version, copyright)
	fmt.Fprintf(w, "https://github.com/bengarrett/zipcmt\n\n")
	fmt.Fprintf(w, "build: %s (%s)\n", commit, date)
	exe, err := cmnt.Self()
	if err != nil {
		fmt.Fprintf(w, "path: %s\n", err)

		return
	}
	fmt.Fprintf(w, "path: %s\n", exe)
}
