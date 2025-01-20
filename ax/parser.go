package ax

import (
	"fmt"
	"strings"
)

type Parser struct {
	tokens  []Token
	current int
}

type Node interface{}

type Program struct {
	Body []Node
}

type IncludeDirective struct {
	Path string
}

type Return struct {
}

type Parameter struct {
	Type string
	Name string
}

type FunctionDeclaration struct {
	ReturnType string
	Name       string
	Parameters []Parameter
}

type InlineC struct {
	Code string
}

type Const struct {
	Name  string
	Value string
}

type FunctionCall struct {
	Name string
	Args []string
}

type Label struct {
	Name string
}

type Jump struct {
	Label string
}

type Je Jump
type Jg Jump
type Jge Jump
type Jgez Jump
type Jl Jump
type Jle Jump
type Jlez Jump
type Jne Jump
type Jnz Jump
type Jz Jump

type ScopeBegin struct {
}

type ScopeEnd struct {
}

type ParseError struct {
	Position int
	Line     int
	Code     int
	Message  string
	Filename string
}

func (e ParseError) Error() string {
	return e.Message
}

func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens, current: 0}
}

func (p *Parser) Parse() (Program, []error) {
	var pgm Program
	var errs []error
	for p.current < len(p.tokens) {
		t := p.tokens[p.current]
		switch t.Type {
		case USE:
			if n, err := p.parseUse(); err != nil {
				errs = append(errs, err)
			} else {
				pgm.Body = append(pgm.Body, n)
			}
		case FN:
			if n, err := p.parseFn(); err != nil {
				p.current++
				errs = append(errs, err)
			} else {
				pgm.Body = append(pgm.Body, n)
				t = p.tokens[p.current]
				if t.Type != LBRACE {
					errs = append(errs, ParseError{
						Code:    1,
						Message: "expected ‘{’ at end of input",
					})
				} else {
					pgm.Body = append(pgm.Body, ScopeBegin{})
					p.current++
					if ns, err := p.parseScope(); err != nil {
						errs = append(errs, err)
					} else {
						pgm.Body = append(pgm.Body, ns...)
					}
				}
			}
		case INLINE_C:
			if n, err := p.parseInlineC(); err != nil {
				errs = append(errs, err)
			} else {
				pgm.Body = append(pgm.Body, n)
			}
			p.current++
		case INLINE_C_START:
			p.current++
		case INLINE_C_END:
			p.current++
		case NEW_LINE:
			p.current++
		case CONST:
			if n, err := p.parseConst(); err != nil {
				errs = append(errs, err)
			} else {
				pgm.Body = append(pgm.Body, n)
			}
			p.current++
		default:
			errs = append(errs, ParseError{
				Code:    1,
				Message: fmt.Sprintf("unexpected ‘%s’", t.Literal),
			})
			p.current++
		}
	}
	return pgm, errs
}

func (p *Parser) parseConst() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	var c Const
	c.Name = t.Literal
	p.current++
	if p.tokens[p.current].Type != EQUALS {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected EQUALS, got %s", p.tokens[p.current].Type),
		}
	}
	p.current++
	if p.tokens[p.current].Type != FLOAT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected FLOAT, got %s", p.tokens[p.current].Type),
		}
	}
	c.Value = p.tokens[p.current].Literal
	return c, nil
}

func (p *Parser) parseJmp() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Jump{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseJe() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Je{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseJg() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Jg{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseJge() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Jge{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseJl() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Jl{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseJle() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Jle{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseJne() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Jne{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseJnz() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Jnz{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseJz() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Jz{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseJlez() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Jlez{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseJgez() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	return Jgez{
		Label: t.Literal,
	}, nil
}

func (p *Parser) parseUse() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	p.current++
	return IncludeDirective{
		Path: t.Literal,
	}, nil
}

func (p *Parser) parseFn() (Node, error) {
	var fd FunctionDeclaration
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected IDENT, got %s", t.Type),
		}
	}
	fd.Name = t.Literal
	if fd.Name == "main" {
		fd.ReturnType = "int"
	} else {
		fd.ReturnType = "void"
	}
	p.current++
	t = p.tokens[p.current]
	if t.Type != LPAREN {
		return nil, ParseError{
			Code:    1,
			Message: fmt.Sprintf("expected ‘(‘ but got ‘%s‘", t.Type),
		}
	}
	for p.current < len(p.tokens) {
		p.current++
		t = p.tokens[p.current]
		if t.Type == RPAREN {
			p.current++
			break
		} else if t.Type == IDENT {
			fd.Parameters = append(fd.Parameters, Parameter{
				Type: "double",
				Name: t.Literal,
			})
		} else if t.Type == COMMA && t.Type != RPAREN {
		} else {
			return nil, ParseError{
				Code:    1,
				Message: "expected declaration specifiers at end of input",
			}
		}
	}
	return fd, nil
}

func (p *Parser) parseInlineC() (Node, error) {
	t := p.tokens[p.current]
	return InlineC{
		Code: t.Literal,
	}, nil
}

func (p *Parser) parseScope() ([]Node, error) {
	var nodes []Node
	var fnCall FunctionCall

	for p.current < len(p.tokens) {
		t := p.tokens[p.current]
		switch t.Type {
		case RBRACE:
			if fnCall.Name != "" {
				nodes = append(nodes, fnCall)
			}
			p.current++
			nodes = append(nodes, ScopeEnd{})
			return nodes, nil
		case IDENT:
			if p.tokens[p.current+1].Type == COLON {
				nodes = append(nodes, Label{Name: t.Literal})
				p.current++
			} else {
				if fnCall.Name != "" {
					fnCall.Args = append(fnCall.Args, "ax_"+strings.Replace(t.Literal, ".", "_", 1))
				} else {
					fnCall.Name = t.Literal
					fnCall.Args = []string{}
				}
			}
			p.current++
		case FLOAT:
			fnCall.Args = append(fnCall.Args, t.Literal)
			p.current++
		case STRING:
			fnCall.Args = append(fnCall.Args, t.Literal)
			p.current++
		case INLINE_C:
			if n, err := p.parseInlineC(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case INLINE_C_START:
			p.current++
		case INLINE_C_END:
			p.current++
		case NEW_LINE:
			if fnCall.Name != "" {
				nodes = append(nodes, fnCall)
				fnCall = FunctionCall{}
			}
			p.current++
		case CONST:
			if n, err := p.parseConst(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case JMP:
			if n, err := p.parseJmp(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case JE:
			if n, err := p.parseJe(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case JG:
			if n, err := p.parseJg(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case JGE:
			if n, err := p.parseJge(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case JL:
			if n, err := p.parseJl(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case JLE:
			if n, err := p.parseJle(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case JNE:
			if n, err := p.parseJne(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case JNZ:
			if n, err := p.parseJnz(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case JZ:
			if n, err := p.parseJz(); err != nil {
				return nil, err
			} else {
				nodes = append(nodes, n)
			}
			p.current++
		case RETURN:
			nodes = append(nodes, Return{})
			p.current++
		default:
			nodes = append(nodes, fnCall)
			fnCall = FunctionCall{}
			p.current++
		}
	}

	return nodes, nil
}
