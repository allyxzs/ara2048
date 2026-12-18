// CLI: demo | evaluate <file.json> | grafico [path] | serve [--port N] | --version
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func printJSON(obj any) {
	data, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		fail(err)
	}
	fmt.Println(string(data))
}

func main() {
	args := []string{}
	for i := 0; i < len(os.Args[1:]); i++ {
		a := os.Args[1:][i]
		if a == "--lang" {
			i++
			continue
		}
		args = append(args, a)
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Printf("%s %s\n", Agent, Version)
	case "--help", "help":
		fmt.Println("Usage: ara2048 demo | evaluate <file.json> | grafico [path] | serve [--port N] | --version [--lang en|pt|es]")
	case "demo":
		printJSON(DemoResult())
	case "evaluate":
		if len(args) < 2 {
			fail(fmt.Errorf("usage: ara2048 evaluate <file.json>"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		items, err := ParseItems(data)
		if err != nil {
			fail(err)
		}
		result, err := Analyze(items)
		if err != nil {
			fail(err)
		}
		printJSON(result)
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fail(err)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		port := Port
		for i, a := range args {
			if a == "--port" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					fail(err)
				}
				port = p
			}
		}
		if err := Serve(port); err != nil {
			fail(err)
		}
	default:
		fail(fmt.Errorf("unknown command: %s", cmd))
	}
}
