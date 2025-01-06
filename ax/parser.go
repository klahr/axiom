package ax

import "fmt"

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

type Parameter struct {
	Type string
	Name string
}

type FunctionDeclaration struct {
	ReturnType string
	Name       string
	Parameters []Parameter
}

type FunctionEnd struct {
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
				errs = append(errs, err)
			} else {
				pgm.Body = append(pgm.Body, n)
			}
		default:
			errs = append(errs, fmt.Errorf("unexpected token %s", t.Type))
			p.current++
		}
	}
	return pgm, errs
}

func (p *Parser) parseUse() (Node, error) {
	p.current++
	t := p.tokens[p.current]
	if t.Type != IDENT {
		return nil, fmt.Errorf("expected IDENT, got %s", t.Type)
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
		return nil, fmt.Errorf("expected IDENT, got %s", t.Type)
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
		return nil, fmt.Errorf("expected LPAREN, got %s", t.Type)
	}
	p.current++
	t = p.tokens[p.current]
	if t.Type == RPAREN {
		p.current++
		t = p.tokens[p.current]
		if t.Type != LBRACE {
			return nil, fmt.Errorf("expected LBRACE, got %s", t.Type)
		}
		p.current++
		t = p.tokens[p.current]
		if t.Type != RBRACE {
			// TODO: Parse function body.
		}
		p.current++
		return fd, nil
	} else {
		// TODO: Support params
	}

	p.current++
	return nil, nil
}
