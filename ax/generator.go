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

	sb.WriteString("#define AX_STACK_COUNT 4\n")
	sb.WriteString("#define AX_STACK_SIZE 128\n\n")
	sb.WriteString("long double st[AX_STACK_COUNT][AX_STACK_SIZE] = {0}; // stack\n")
	sb.WriteString("int sids[AX_STACK_COUNT] = {0}; // stack index\n")
	sb.WriteString("int tops[AX_STACK_COUNT] = {0}; // top element\n")
	sb.WriteString("int* sid = sids; // stack index pointer\n")
	sb.WriteString("int* top = tops; // top element pointer\n\n")
	for _, node := range program.Body {
		switch n := node.(type) {
		case FunctionDeclaration:
			var params string
			if len(n.Parameters) > 0 {
				for p := range n.Parameters {
					sp := fmt.Sprintf("%s %s", n.Parameters[p].Type, n.Parameters[p].Name)
					if len(params) > 0 {
						params += ", " + sp
					} else {
						params += sp
					}
				}
			} else {
				params = "void"
			}
			s := fmt.Sprintf("%s %s(%s)\n", n.ReturnType, strings.Replace(n.Name, ".", "_", 1), params)
			sb.WriteString(s)
		case FunctionCall:
			var args string
			if len(n.Args) > 0 {
				args = strings.Join(n.Args, ", ")
			} else {
				args = "void"
			}
			s := fmt.Sprintf("\t%s(%s);\n", strings.Replace(n.Name, ".", "_", 1), args)
			sb.WriteString(s)
		case ScopeBegin:
			s := fmt.Sprintf("{\n")
			sb.WriteString(s)
		case ScopeEnd:
			s := fmt.Sprintf("}\n\n")
			sb.WriteString(s)
		case InlineC:
			s := fmt.Sprintf("\t%s\n", n.Code)
			sb.WriteString(s)
		}
	}

	ci.Source = sb.String()
	return ci
}
