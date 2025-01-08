package main

import (
	"flag"
	"fmt"
	"os"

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
	input := `use os
use vec

fn do_stuff() {
	set_a
	print
}

fn main() {
	push 2 3
	print
	div
	print
	pop
	push 9
	sqrt
	print
	pop

	push 3 4 0
	vec.normalize
	print
	vec.pop

	// Coolers.
	push_a 1 0 0 0
	push_b 0 1 0 0
	push_c 0 0 1 0
	push_d 0 0 0 1
	do_stuff
	os.exit 1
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
		os.WriteFile("out.c", []byte(ci.Source), 0644)
	}
}
