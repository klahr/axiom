package main

import (
	"flag"
	"fmt"
	"strings"

	"git.sr.ht/~klahr/axiom/ax"
)

func main() {
	var args ax.Args
	flag.StringVar(&args.Output, "o", "a.out", "Output filename")
	flag.Parse()
	args.Sources = flag.Args()

	/*for _, source := range args.Sources {
		l := ax.NewLexer(source)
		tokens := l.Tokenize()
		for _, t := range tokens {
			println(t.Type, t.Literal)
		}
	}*/

	/*
			input := `use std
		use math

		fn main() {
			std.push 9.0
			math.sqrt
			std.print_st
		}`
	*/
	input := `use std

fn main() {
	// Coolers.
	std.push 9.0
	std.exit 1
}
`

	var tokens []ax.Token
	lexer := ax.NewLexer(input)
	for t := lexer.NextToken(); t.Type != ax.EOF; t = lexer.NextToken() {
		fmt.Printf("%+v\n", t)
		tokens = append(tokens, t)
	}

	parser := ax.NewParser(tokens)
	if p, errs := parser.Parse(); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println(err)
		}
	} else {
		fmt.Printf("%+v\n", p)
		ci := ax.GenerateCCode(&p)
		fmt.Println(ci.Source)
		fmt.Printf("gcc %s -o %s\n", strings.Join(ci.CFlags, " "), args.Output)
	}
}
