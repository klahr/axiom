package main

import (
	"flag"
	"fmt"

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

	input := `use std
use math

fn main() {
	std.push 9.0
	math.sqrt
	std.print_st
}`

	lexer := ax.NewLexer(input)
	for tok := lexer.NextToken(); tok.Type != ax.EOF; tok = lexer.NextToken() {
		fmt.Printf("%+v\n", tok)
	}
}
