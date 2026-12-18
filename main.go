package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	lang := "en"
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			rest = append(rest, args[i])
		}
	}
	if lang != "en" && lang != "pt" && lang != "es" {
		fmt.Fprintln(os.Stderr, "--lang en|pt|es")
		os.Exit(2)
	}
	cmd := "demo"
	if len(rest) > 0 {
		cmd = rest[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1696 1.0.0")
	case "demo":
		out, _ := json.MarshalIndent(Demo(), "", "  ")
		fmt.Println(string(out))
	case "review":
		file := "exemplo/entries.json"
		if len(rest) > 1 {
			file = rest[1]
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(raw)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(s, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		if len(rest) > 1 {
			if err := os.WriteFile(rest[1], []byte(Chart()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(Chart())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1696 [demo|review <file>|grafico [path]|serve|--version] [--lang en|pt|es]")
		os.Exit(2)
	}
}
