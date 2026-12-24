// © Ben Garrett https://github.com/bengarrett/zipcmt

// Zipcmt is the super-fast, batch archive comment viewer and extractor.
//
// For the Go library, see package [github.com/bengarrett/zipcmt/app].
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/bengarrett/zipcmt/app"
	"github.com/bengarrett/zipcmt/internal/cmnt"
	"github.com/gookit/color"
)

// Hidden dev flags that are intentionally omitted from help output:
//   -log                    create a debug logfile in the user app data directory
//   -help-os=windows|linux  print platform specific help output

var (
	//go:embed embed/logo.txt
	brand string

	version = "0.0.0"
	commit  = "unset"
	date    = "unset"
)

const (
	winOS    = "windows"
	ellipsis = "\u2026"
)

func main() {
	var configs app.Config
	var noprint bool
	var scan string

	configs.SetTimer()

	flag.BoolVar(&configs.Regular, "regular", false,
		"only scan regular files, ignoring symlinks")
	flag.BoolVar(&noprint, "noprint", false,
		"do not print comments to the terminal to improve the performance of the scan")
	flag.BoolVar(&configs.NoWalk, "norecursive", false,
		"do not recursively walk through any subdirectories while scanning for zip archives")
	flag.BoolVar(&configs.Export, "export", false,
		fmt.Sprintf("save comments to the directories that contain the zip files (%s)",
			color.Danger.Sprint("not advised")))
	flag.BoolVar(&configs.Dupes, "all", false,
		"show every comment, including all the duplicates")
	flag.BoolVar(&configs.Now, "now", false,
		"do not use the last modification date sourced from the zip files")
	flag.BoolVar(&configs.Overwrite, "overwrite", false,
		"overwrite any previously exported comment text files")
	flag.BoolVar(&configs.Quiet, "quiet", false,
		"suppress zipcmt feedback except for errors")
	flag.BoolVar(&configs.Raw, "raw", false,
		"use the original comment text encoding (CP437, ISO-8859"+ellipsis+") instead of Unicode")
	flag.StringVar(&configs.SaveName, "save", "",
		"save the comments to this directory as unique named text files")
	flag.StringVar(&scan, "scan", "",
		"limit scan to specific archive types (zip, arc, arj, dms, lha, rar, wrp, zoo)")
	ver := flag.Bool("version", false,
		"version and information for this program")

	// Hidden dev flags (see top of file).
	flag.BoolVar(&configs.Log, "log", false,
		"create a logfile for debugging")
	helpOS := flag.String("help-os", "",
		"hidden dev flag: print help for windows or linux")

	aliasA := flag.Bool("a", false, "alias for all")
	aliasF := flag.Bool("f", false, "alias for regular file")
	aliasO := flag.Bool("o", false, "alias for overwrite")
	aliasQ := flag.Bool("q", false, "alias for quiet")
	aliasR := flag.Bool("r", false, "alias for norecursive")
	aliasS := flag.String("s", "", "alias for save")
	aliasU := flag.Bool("p", false, "alias for noprint")
	aliasV := flag.Bool("v", false, "alias for version")

	flag.Usage = func() {
		help(os.Stderr, true)
	}
	flag.Parse()
	quiet := configs.Quiet || *aliasQ
	flags(*ver || *aliasV, quiet, *helpOS)

	// parse aliases
	if *aliasF {
		configs.Regular = true
	}
	if *aliasR {
		configs.NoWalk = true
	}
	if *aliasU || noprint {
		configs.Print = false
	} else {
		configs.Print = true
	}
	if *aliasS != "" {
		configs.SaveName = *aliasS
	}
	if *aliasO {
		configs.Overwrite = true
	}
	if *aliasQ {
		configs.Quiet = true
	}
	if *aliasA {
		configs.Dupes = true
	}
	if scan != "" {
		a, err := app.ParseArchives(scan)
		if err != nil {
			configs.Error(err)
			fmt.Fprintln(os.Stdout, configs.Status())
			const cliErr = 2
			os.Exit(cliErr)
		}
		configs.Archives = a
	}

	// directories to scan
	configs.Dirs = flag.Args()

	// file and directory scan
	configs.WalkDirs()

	// summaries
	fmt.Fprintln(os.Stdout, configs.Status())
	if s := configs.LogName(); s != "" {
		const format = "%s %s\n"
		fmt.Fprintf(os.Stdout, format,
			"The log is found at", color.Primary.Sprint(s))
	}
}

func flags(showVer, quiet bool, helpOS string) {
	if helpOS != "" {
		helpForOS(os.Stderr, !quiet, strings.ToLower(helpOS))
		os.Exit(0)
	}

	// convenience for when a help or version flag is passed as an argument
	for _, arg := range flag.Args() {
		showLogo := !quiet
		switch strings.ToLower(arg) {
		case "-h", "-help", "--help":
			help(os.Stderr, showLogo)
			os.Exit(0)
		case "-v", "-version", "--version":
			info(os.Stdout, quiet)
			os.Exit(0)
		}
	}

	// print version information
	if showVer {
		info(os.Stdout, quiet)
		os.Exit(0)
	}

	// print help if no arguments are given
	w := os.Stderr
	if len(flag.Args()) == 0 {
		s := "zipcmt requires at least one directory to scan"
		if runtime.GOOS == winOS {
			s = "zipcmt requires at least one directory or drive letter to scan"
		}
		fmt.Fprintln(w, color.Warn.Sprint(s)+"\n")
		help(w, false)
		const cliErr = 2
		os.Exit(cliErr)
	}
}

func helpPosix(w io.Writer) {
	fmt.Fprintln(w, "    zipcmt [options] <directories>")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Examples:")
	fmt.Fprint(w, color.Info.Sprint("    zipcmt .\t\t\t\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# scan the current directory"))
	fmt.Fprint(w, color.Info.Sprintf("    zipcmt -save=/zip-finds .\t\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# save found comments to directory zip-finds"))
	fmt.Fprint(w, color.Info.Sprint("    zipcmt -quiet -raw /archives .\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# run a fast scan and print the original texts"))
	fmt.Fprint(w, color.Info.Sprint("    zipcmt -a -norecursive ./project\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# scan project but no subdirs, and show dupe finds"))
	fmt.Fprint(w, color.Info.Sprint("    zipcmt -scan=lha,zoo ./archives\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# scan only LHA/LZH and ZOO archives"))
}

func helpWin(w io.Writer) {
	fmt.Fprintln(w, "    zipcmt [options] <directories or drive letters>")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Examples:")
	fmt.Fprint(w, color.Info.Sprint("    zipcmt .\t\t\t\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# scan the current directory"))
	fmt.Fprint(w, color.Info.Sprintf("    zipcmt -save=C:\\zipfinds .\t\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# save found comments to directory zipfinds"))
	fmt.Fprint(w, color.Info.Sprint("    zipcmt -save=C:\\zipfinds D:\t\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# scan the 'D' drive and save found comments to zipfinds"))
	fmt.Fprint(w, color.Info.Sprint("    zipcmt -raw -save=C:\\zipfinds D:\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# scan the 'D' drive and save the original found comments"))
	fmt.Fprint(w, color.Info.Sprint("    zipcmt -quiet C: D: | more\t\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# scan drives 'C', 'D', view finds in a page reader"))
	fmt.Fprint(w, color.Info.Sprint("    zipcmt -scan=lha,zoo D:\t\t"))
	fmt.Fprintln(w,
		color.Note.Sprint("# scan only LHA/LZH and ZOO archives on the 'D' drive"))
}

// Help, usage and examples.
func help(w io.Writer, logo bool) {
	helpForOS(w, logo, runtime.GOOS)
}

func helpForOS(w io.Writer, logo bool, goos string) {
	if logo {
		fmt.Fprintln(w, brand)
		fmt.Fprint(w, " Zip Comment is the super-fast, batch archive comment viewer and extractor.\n"+
			" Using a modern PC, zipcmt handles many thousands of archives per second.\n\n")
	}

	fmt.Fprintln(w, "Usage:")
	if goos == winOS {
		helpWin(w)
	} else {
		helpPosix(w)
	}

	fmt.Fprintln(w, "\nTips:")
	fmt.Fprintf(w, "    • %s; use %s to keep original encodings.\n",
		color.OpBold.Sprint("Comments are converted to UTF-8 by default"), color.Info.Sprint("-raw"))
	fmt.Fprintf(w, "    • Use %s with %s for faster scans on large collections.\n",
		color.Info.Sprint("-noprint"), color.Info.Sprint("-save"))
	fmt.Fprintf(w, "    • Use %s for faster scans on flat directories.\n",
		color.Info.Sprint("-norecursive"))
	fmt.Fprintf(w, "    • Avoid %s if you do not want text files written alongside your zip archives.\n",
		color.Info.Sprint("-export"))
	optimal(w, goos)
	fmt.Fprintln(w, "")

	const padding = 4
	tw := tabwriter.NewWriter(w, 0, 0, padding, ' ', 0)
	// -log and -help-os are intentionally omitted from help as hidden dev flags.
	groups := []struct {
		title string
		names []string
	}{
		{"Output:", []string{"quiet", "noprint", "all", "raw"}},
		{"Scanning:", []string{"scan", "norecursive", "regular"}},
		{"Saving:", []string{"save", "overwrite", "now", "export"}},
		{"Other:", []string{"version"}},
	}

	for i, g := range groups {
		if i > 0 {
			fmt.Fprintln(tw, "")
		}
		fmt.Fprintln(tw, g.title)
		for name := range slices.Values(g.names) {
			if flag.Lookup(name) == nil {
				fmt.Fprintf(os.Stderr, "flag lookup failure %q: %s\n", name, flag.ErrHelp)

				continue
			}
			helper(tw, name)
		}
	}

	tw.Flush()
}

func helper(tw *tabwriter.Writer, name string) {
	if tw == nil {
		return
	}

	switch name {
	case "save":
		fmt.Fprintf(tw, "    -%v, -%v=DIR\t%v\n", "s", "save", "save comments to directory")
	case "overwrite":
		fmt.Fprintf(tw, "    -%v, -%v\t%v\n", "o", "overwrite", "overwrite existing files")
	case "noprint":
		fmt.Fprintf(tw, "    -p, -%v\t%v\n", "noprint", "suppress comment output, faster for large scans")
	case "scan":
		fmt.Fprintf(tw, "    -%v=TYPES\t%v\n", "scan", "limit scan to archive types (zip, arc, arj, dms, lha, rar, wrp, zoo)")
	case "norecursive":
		fmt.Fprintf(tw, "    -%v, -%v\t%v\n", "r", "norecursive", "no subdirectory traversal")
	case "regular":
		fmt.Fprintf(tw, "    -%v, -%v\t%v\n", "f", "regular", "regular files only, no symlinks")
	case "all":
		fmt.Fprintf(tw, "    -%v, -%v\t%v\n", "a", "all", "show all duplicates")
	case "now":
		fmt.Fprintf(tw, "    -%v\t%v\n", "now", "don't preserve dates")
	case "raw":
		fmt.Fprintf(tw, "    -%v\t%v\n", "raw", "use original encoding (cp437, cp1252...)")
	case "export":
		fmt.Fprintf(tw, "    -%v\t%v\n", "export", "save alongside files")
	case "quiet":
		fmt.Fprintf(tw, "    -%v, -%v\t%v\n", "q", "quiet", "use to only print the comments and errors")
	case "version":
		fmt.Fprintf(tw, "    -%v, -%v\t%v\n", "v", "version", "show version")
		fmt.Fprintln(tw, "    -h, -help\tshow help")
	}
}

func optimal(w io.Writer, goos string) {
	if goos != winOS || w == nil {
		return
	}

	fmt.Fprintf(w, "    • On Windows, the default 'Real-time Protection' dramatically reduces performance.\n")
	fmt.Fprintln(w, "      You may wish to disable it while doing large scans.")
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
