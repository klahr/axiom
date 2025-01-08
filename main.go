package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"

	"git.sr.ht/~klahr/axiom/ax"
)

func main() {
	var args ax.Args
	flag.StringVar(&args.Output, "o", "a.out", "Output filename")
	flag.BoolVar(&args.Run, "run", false, "Run the compiled program")
	flag.BoolVar(&args.SaveTemps, "save-temps", false, "Save temporary files")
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
	/*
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
			d
			os.exit 1
		}
		`
	*/

	var tokens []ax.Token
	/*input, err := os.ReadFile(args.Sources[0])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	*/
	input := []byte(`use std
use vec
fn main() {
const HELLO=23
const YAY=43.3
	push HELLO
	push YAY
	add
	print
}
	`)

	lexer := ax.NewLexer(string(input))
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
		//fmt.Println(ci.Source)
		os.WriteFile(".ax_generated.c", []byte(ci.Source), 0644)
		if !args.SaveTemps {
			defer os.Remove(".ax_generated.c")
		}

		output := args.Output
		if args.Run {
			output = ".ax_run.out"
		}

		cmd := exec.Command("gcc", "-O3", "-fdiagnostics-format=json", ".ax_generated.c", "-o", output)

		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			fmt.Printf("gcc error: %s\n", stderr.String())
			return
		}

		// Print gcc's output
		fmt.Println("gcc output:", stdout.String())

		if args.Run {
			if !args.SaveTemps {
				defer os.Remove(output)
			}
			cmd = exec.Command("./" + output)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				fmt.Println("error running the compiled program:", err)
			}
		}
	}
}
