package main

// Write a _Sidebar.md file based on the contents of the directory.

import (
	"os"
	"fmt"
	"strings"
	"log"
	"slices"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"github.com/docopt/docopt-go"
)

// Global vars for modification by build system
var build_mode string
var app_name = "dummy"
var app_exename = "dummy.exe"
var app_version = "dummy_ver"

const do_format_usage = `.

Usage:
  %s <root>
  %s -h | --help
  %s --version

Options:
  -h --help       Show this screen.
  -v --version    Show version.
`

func main() {
	loglevel := INFO
	if build_mode == "Debug" {
		loglevel = DEBUG
	}
	var _log = Log{loglevel, true, true}
	do_usage := app_name + strings.ReplaceAll(
		do_format_usage,
		"%s",
		app_exename)
	do_version := fmt.Sprintf(`%s %s`, app_name, app_version)
	// nil = get argv by default
	args, _ := docopt.ParseArgs(do_usage, nil, do_version)
	root, _ := args.String("<root>")
	_log.log(DEBUG, "Walking root '" + root + "'.")
	walk(root, 0, &_log, 0)
	walk(root, 0, &_log, 1)
	fmt.Println() // End of line at end of file
	_log.log(DEBUG, "Walk complete.")
}

func walk(root string, level int, _log *Log, pass int) {
	entries, err := os.ReadDir(root)
	if err != nil {
		log.Fatal(err)
	}
	_log.log(DEBUG, "ReadDir complete.")
	for _, e := range entries {
		process_entry(root, level, e, _log, pass)
	}
}

func process_entry(root string,
                   level int,
                   e os.DirEntry,
                   _log *Log,
                   pass int) {
	// list ignorable dirs and ignorable files ending in .md
	path := e.Name()
	_log.log(DEBUG, "Processing entry " + path + ".")
	ignore_list := [...]string{
		"build-debug",
		"build-release",
		"variants",
		"Home.md",
	}
	// skip if hidden
	if path[0] == '.' {
		_log.log(DEBUG, "That entry is hidden, skipping.")
		return
	}
	// skip if prefixed _
	if path[0] == '_' {
		_log.log(DEBUG, "That entry is special, skipping.")
		return
	}
	// skip if on ignore list
	if slices.Contains(ignore_list[:], path) {
		_log.log(DEBUG, "That entry is ignored, skipping.")
		return
	}
	if e.IsDir() {
		process_dir(e, root, path, _log, level, pass)
	} else {
		process_file(root, path, _log)
	}
}

func process_dir(e os.DirEntry,
                 root string, path string,
                 _log *Log, level int, pass int) {
	// skip if not marked for this pass
	if ! is_marked(e, pass) {
		_log.log(DEBUG, "Not this pass, skipping.")
		return
	}

	str_open := ""
	str_ordered := ""
	ch_ordered := 'u'

	fi, _ := e.Info()
	_log.log(DEBUG, fi.Mode().String())

	if is_open(e) {
		str_open = " open='open'"
	}
	if is_ordered(e) {
		str_ordered = " type='1'"
		ch_ordered = 'o'
	}
	_log.log(DEBUG, "Recursing into directory.")
	fmt.Printf("<details%s>\n", str_open)
	name := titlecase_from_dirname(path)
	fmt.Printf("\t<summary>%s</summary>\n", name)
	fmt.Printf("\t<%cl%s>\n", ch_ordered, str_ordered)
	walk(root + "/" + path, level + 1, _log, pass)
	fmt.Printf("\t</%cl>\n", ch_ordered)
	fmt.Println("</details>")
}

func process_file(root string, path string, _log *Log) {
	_log.log(DEBUG, "That entry is a file.")
	// skip if not ending ".md"
	if ! strings.HasSuffix(path, ".md") {
		_log.log(DEBUG, "Skipping, it's not a MarkDown file.")
		return
	}
	name := wikiname_from_filename(path)
	fmt.Printf("\t\t<li>[[%s]]</li>\n", name)
	sanitise_file(root, path, _log)
}

// This relates to directories, not MD files.
func is_open(e os.DirEntry) bool {
	// Use 'world' file permissions. I don't think there's much
	// security risk in setting directories o-x. (o-x -> closed)
	fi, _ := e.Info()
	fims := fi.Mode().String()
	return fims[9] == 'x'
}

// This relates to directories, not MD files.
func is_ordered(e os.DirEntry) bool {
	// Use 'world' file permissions. I don't think there's much
	// security risk in setting directories g-x. (g-x -> ul)
	fi, _ := e.Info()
	fims := fi.Mode().String()
	return fims[6] == 'x'
}

// This allows "pinning" a directory to the top by setting o+w.
func is_marked(e os.DirEntry, pass int) bool {
	// Marked for pass 0 if o+w.
	// Marked for pass 1 if not.
	fi, _ := e.Info()
	fims := fi.Mode().String()
	is_pass_0 := (fims[8] == 'w') && (pass == 0)
	is_pass_1 := (fims[8] != 'w') && (pass == 1)
	return is_pass_0 || is_pass_1
}

func titlecase_from_dirname(path string) string {
	words := strings.Split(path, "_")
	caser := cases.Title(language.English)
	return caser.String(strings.Join(words, " "))
}

func wikiname_from_filename(path string) string {
	// Replace hyphens with spaces
	path = strings.ReplaceAll(path, "-", " ")
	// Return sans extension
	return path[:len(path) - len(".md")]
}

func sanitise_file(root string, path string, _log *Log) {
	_log.log(DEBUG, "Sanitising file for web.")
	// In each md file, replace < with &lt; and > with &gt;.
	// Replace --- with &mdash; and -- with &ndash;.
}

