package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func printJSON(v any) {
	data, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(data))
}

func main() {
	cmd := "demo"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1816 1.0.0")
	case "demo":
		printJSON(demoResult())
	case "convert":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: ara1816 convert <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in ConvertInput
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := convertZones(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printJSON(res)
	case "grafico":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: ara1816 grafico <file.svg>")
			os.Exit(2)
		}
		if err := os.WriteFile(os.Args[2], []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "serve":
		fmt.Println("ARA 1816 Time Zone Meeting Travel at http://127.0.0.1:18160")
		if err := http.ListenAndServe("127.0.0.1:18160", handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | convert <file.json> | grafico <file.svg> | serve | --version")
		os.Exit(2)
	}
}
