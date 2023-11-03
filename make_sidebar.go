package main

import (
	"os"
	"flag"
	"fmt"
	"strings"
	"log"
	"slices"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// BUG I'd like User Manual to appear before Design Notes, which it
// currently doesn't.

// TODO wedge pre-commit to run this? Later.

func main() {
	flag.Parse()
	root := flag.Arg(0)
	// Write a _Sidebar.md file based on the contents of the
	// current directory.
	walk(root, 0)
	fmt.Println()
}

func walk(root string, level int) {
	entries, err := os.ReadDir(root)
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range entries {
		process_entry(root, level, e)
	}
}

func process_entry(root string, level int, e os.DirEntry) {
	// list ignorable dirs and ignorable files ending in .md
	ignore_list := [...]string{
		"build-debug",
		"build-release",
		"variants",
		"Home.md",
	}
	path := e.Name()
	// skip if hidden
	if path[0] == '.' {
		return
	}
	// skip if prefixed _
	if path[0] == '_' {
		return
	}
	// skip if on ignore list
	if slices.Contains(ignore_list[:], path) {
		return
	}
	if e.IsDir() {
		str_open := ""
		str_ordered := ""
		ch_ordered := 'u'
		if is_open(path) {
			str_open = " open='open'"
		}
		if is_ordered(path) {
			str_ordered = " type='1'"
			ch_ordered = 'o'
		}
		fmt.Printf("<details%s>\n", str_open)
		name := titlecase_from_dirname(path)
		fmt.Printf("\t<summary>%s</summary>\n", name)
		fmt.Printf("\t<%cl%s>\n", ch_ordered, str_ordered)
		walk(root + "/" + path, level + 1)
		fmt.Printf("\t</%cl>\n", ch_ordered)
		fmt.Println("</details>")
	} else {
		process_file(root, path)
	}
}

func is_open(path string) bool {
	// BUG Design Notes should be closed, User Manual should be open.
	// Lame, but works for now.
	if path == "design_notes" {
		return false
	}
	return true
}

func is_ordered(path string) bool {
	// BUG Design notes should be unordered and User manual should be
	// ordered. How to specify this?
	// Lame, but works for now.
	if path == "design_notes" {
		return false
	}
	return true
}

func process_file(root string, path string) {
	// skip if not ending ".md"
	if ! strings.HasSuffix(path, ".md") {
		return
	}
	name := wikiname_from_filename(path)
	fmt.Printf("\t\t<li>[[%s]]</li>\n", name)
	sanitise_file(root, path)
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

func sanitise_file(root string, path string) {
	// In each md file, replace < with &lt; and > with &gt;.
	// Replace --- with &mdash; and -- with &ndash;.
	// In filenames, replace - with a space.
	//fmt.Println(root + " " + path)
}

