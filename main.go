package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"git.sr.ht/~klahr/axiom/ax"
	"git.sr.ht/~klahr/axiom/log"
)

type GccError struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

func main() {
	var args ax.Args
	flag.StringVar(&args.Output, "o", "a.out", "Output filename")
	flag.BoolVar(&args.Run, "run", false, "Run the compiled program")
	flag.BoolVar(&args.SaveTemps, "save-temps", false, "Save temporary files")
	flag.Var(&args.LinkerFlags, "l", "Linker flag")
	flag.Parse()

	args.Sources = flag.Args()

	if len(args.Sources) == 0 {
		log.FatalError("no input files")
		os.Exit(1)
	}

	var tokens []ax.Token
	input, err := os.ReadFile(args.Sources[0])
	if err != nil {
		log.FatalError(err.Error())
		os.Exit(1)
	}

	lexer := ax.NewLexer(string(input))
	for t := lexer.NextToken(); t.Type != ax.EOF; t = lexer.NextToken() {
		//		fmt.Printf("%+v\n", t)
		tokens = append(tokens, t)
	}

	parser := ax.NewParser(tokens)
	if p, errs := parser.Parse(); len(errs) > 0 {
		for _, err := range errs {
			log.Error(err.(ax.ParseError).Message)
		}
	} else {
		//		fmt.Printf("%+v\n", p)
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

		linkerFlags := []string{"-lm"}
		for _, flag := range args.LinkerFlags {
			linkerFlags = append(linkerFlags, "-l"+flag)
		}

		cmdArgs := append(linkerFlags, "-O3", "-fdiagnostics-format=json", ".ax_generated.c", "-o", output)
		fmt.Println("gcc", cmdArgs)
		cmd := exec.Command("gcc", cmdArgs...)

		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			content := stderr.Bytes()
			decoder := json.NewDecoder(bytes.NewReader(content))
			var gccErrs []GccError

			//fmt.Println("gcc output:", stdout.String())

			if err := decoder.Decode(&gccErrs); err != nil {
				log.FatalError(err.Error())
			}

			for _, gccErr := range gccErrs {
				log.Error(strings.ReplaceAll(gccErr.Message, "ax_", ""))
			}

			bufferedReader := decoder.Buffered()
			if remaining, err := io.ReadAll(bufferedReader); err == nil || err == io.EOF {
				fmt.Println(string(remaining))
			}
			return
		}

		if args.Run {
			if !args.SaveTemps {
				defer os.Remove(output)
			}
			cmd = exec.Command("./" + output)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Run(); err != nil {
				log.FatalError(err.Error())
			}
		}
	}
}
