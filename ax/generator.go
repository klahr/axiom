package ax

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed data/base.c
var base string

type CompilerInstructions struct {
	CFlags []string
	Source string
}

func GenerateCCode(program *Program) CompilerInstructions {
	var ci CompilerInstructions
	sb := strings.Builder{}
	sb.WriteString(base)

	for _, node := range program.Body {
		switch n := node.(type) {
		case FunctionDeclaration:
			params := "int n"
			if len(n.Parameters) > 0 {
				for p := range n.Parameters {
					sp := fmt.Sprintf("%s %s", n.Parameters[p].Type, n.Parameters[p].Name)
					if len(params) > 0 {
						params += ", " + sp
					} else {
						params += sp
					}
				}
			}
			prefix := "ax_"
			if n.Name == "main" {
				prefix = ""
				params = "void"
			}
			s := fmt.Sprintf("%s %s%s(%s)\n", n.ReturnType, prefix, strings.Replace(n.Name, ".", "_", 1), params)
			sb.WriteString(s)
		case FunctionCall:
			args := strconv.Itoa(len(n.Args))
			if n.Name == "write" {
				var formattedArgs []string
				for _, arg := range n.Args {
					if _, err := strconv.ParseFloat(arg, 64); err == nil {
						formattedArgs = append(formattedArgs, arg)
					} else {
						formattedArgs = append(formattedArgs, fmt.Sprintf("\"%s\"", arg))
					}
				}
				args += ", " + strings.Join(formattedArgs, ", ")
			} else if n.Name == "eval" {
				args += ", \"" + n.Args[0] + "\""
			} else {
				if len(n.Args) > 0 {
					args += ", (double)" + strings.Join(n.Args, ", (double)")
				}
			}
			s := fmt.Sprintf("\t%s(%s);\n", "ax_"+strings.Replace(n.Name, ".", "_", 1), args)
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
		case Const:
			s := fmt.Sprintf("\tconst double ax_%s = %s;\n", strings.Replace(n.Name, ".", "_", 1), n.Value)
			sb.WriteString(s)
		case Label:
			s := fmt.Sprintf("%s:;\n", n.Name)
			sb.WriteString(s)
		case Jump:
			s := fmt.Sprintf("\tgoto %s;\n", n.Label)
			sb.WriteString(s)
		case Je:
			s := fmt.Sprintf("\tif (ax_stack[*ax_stack_ptr - 1] == ax_stack[*ax_stack_ptr - 2]) goto %s;\n", n.Label)
			sb.WriteString(s)
		case Jg:
			s := fmt.Sprintf("\tif (ax_stack[*ax_stack_ptr - 1] > ax_stack[*ax_stack_ptr - 2]) goto %s;\n", n.Label)
			sb.WriteString(s)
		case Jge:
			s := fmt.Sprintf("\tif (ax_stack[*ax_stack_ptr - 1] >= ax_stack[*ax_stack_ptr - 2]) goto %s;\n", n.Label)
			sb.WriteString(s)
		case Jgez:
			s := fmt.Sprintf("\tif (ax_stack[*ax_stack_ptr - 1] >= 0.0) goto %s;\n", n.Label)
			sb.WriteString(s)
		case Jl:
			s := fmt.Sprintf("\tif (ax_stack[*ax_stack_ptr - 1] < ax_stack[*ax_stack_ptr - 2]) goto %s;\n", n.Label)
			sb.WriteString(s)
		case Jle:
			s := fmt.Sprintf("\tif (ax_stack[*ax_stack_ptr - 1] <= ax_stack[*ax_stack_ptr - 2]) goto %s;\n", n.Label)
			sb.WriteString(s)
		case Jlez:
			s := fmt.Sprintf("\tif (ax_stack[*ax_stack_ptr - 1] <= 0.0) goto %s;\n", n.Label)
			sb.WriteString(s)
		case Jz:
			s := fmt.Sprintf("\tif (ax_stack[*ax_stack_ptr - 1] == 0.0) goto %s;\n", n.Label)
			sb.WriteString(s)
		case Jnz:
			s := fmt.Sprintf("\tif (ax_stack[*ax_stack_ptr - 1] != 0.0) goto %s;\n", n.Label)
			sb.WriteString(s)
		case Return:
			s := fmt.Sprintf("\treturn 0;\n")
			sb.WriteString(s)
		}
	}

	ci.Source = sb.String()
	return ci
}
