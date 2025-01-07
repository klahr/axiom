package ax

import (
	"fmt"
	"strings"
)

type CompilerInstructions struct {
	CFlags []string
	Source string
}

func GenerateCCode(program *Program) CompilerInstructions {
	var ci CompilerInstructions
	sb := strings.Builder{}
	for _, node := range program.Body {
		switch n := node.(type) {
		case IncludeDirective:
			s := fmt.Sprintf("-l ax_%s", n.Path)
			ci.CFlags = append(ci.CFlags, s)
		case FunctionDeclaration:
			var params string
			if len(n.Parameters) > 0 {
				// TODO: Support parameters.
			} else {
				params = "void"
			}
			s := fmt.Sprintf("%s %s(%s)\n", n.ReturnType, n.Name, params)
			sb.WriteString(s)
		case ScopeBegin:
			s := fmt.Sprintf("{\n")
			sb.WriteString(s)
		case ScopeEnd:
			s := fmt.Sprintf("}\n")
			sb.WriteString(s)
		}
	}

	ci.Source = sb.String()
	return ci
}
