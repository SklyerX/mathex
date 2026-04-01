package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/sklyerx/mathex/internal/lexer"
	"github.com/sklyerx/mathex/internal/parser"
	"github.com/sklyerx/mathex/internal/renderer"
)

func main() {
	source := flag.String("source", "", "path to source file (.mathex file)")
	expression := flag.String("expr", "", "inline expression")

	flag.Parse()

	if *source == "" && *expression == "" {
		panic("You must either give a source file or an inline expression")
	}

	if *source != "" && *expression != "" {
		panic("You can only perform one operation at a time, either pick source or expr")
	}

	input := ""

	if *source != "" {
		content, err := os.ReadFile(*source)
		if err != nil {
			log.Fatal(err)
		}

		input = string(content)
	}

	if *expression != "" {
		input = *expression
	}

	l := lexer.New(input)
	p := parser.New(l)
	nodes, err := p.Parse()
	if err != nil {
		log.Fatal(err)
	}

	r := renderer.New()
	svg := r.Render(nodes)

	err = os.WriteFile("output.svg", []byte(svg), 0644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Saved file.")
}
