package ax

import "strings"

type Args struct {
	Output      string
	Sources     []string
	Run         bool
	SaveTemps   bool
	LinkerFlags StringVarArray
}

type StringVarArray []string

func (s *StringVarArray) String() string {
	return strings.Join(*s, ", ")
}

func (s *StringVarArray) Set(value string) error {
	*s = append(*s, value)
	return nil
}
