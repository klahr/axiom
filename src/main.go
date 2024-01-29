package main

import (
	"flag"
	"fmt"
	"os"
)

type StringSliceVar []string

func (s *StringSliceVar) String() string {
	return fmt.Sprintf("%v", *s)
}

func (s *StringSliceVar) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func main() {
	output := flag.String("output", "main", "Output filename")
	stackDepth := flag.Int64("stack-depth", 16384, "Stack depth")
	var modules StringSliceVar
	flag.Var(&modules, "l", "Modules")
	flag.Parse()
	fmt.Printf("output     : %s\n", *output)
	fmt.Printf("stack-depth: %d\n", *stackDepth)
	fmt.Printf("modules    : %v\n", modules)

	files := flag.Args()
	if len(files) == 0 {
		fmt.Printf("axiom: \x1b[1;31merror:\x1b[0;1m no input files\x1b[0;0m\n")
		os.Exit(1)
	}

	for _, f := range files {
		fmt.Printf("file: %s\n", f)
	}
}
