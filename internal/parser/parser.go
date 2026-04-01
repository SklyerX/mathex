package parser

import (
	"fmt"

	"github.com/sklyerx/mathex/internal/ast"
	"github.com/sklyerx/mathex/internal/lexer"
)

type Parser struct {
	Lexer        *lexer.Lexer
	CurrentToken lexer.Token
	PeekToken    lexer.Token
}

func New(lexer *lexer.Lexer) *Parser {
	currToken := lexer.NextToken()
	peekToken := lexer.NextToken()

	return &Parser{
		Lexer:        lexer,
		CurrentToken: currToken,
		PeekToken:    peekToken,
	}
}

func (p *Parser) advance() {
	p.CurrentToken = p.PeekToken
	p.PeekToken = p.Lexer.NextToken()
}

func (p *Parser) expect(t lexer.TokenType) error {
	if p.CurrentToken.Type != t {
		return fmt.Errorf("expected %s but got %s at line %d", t, p.CurrentToken.Type, p.CurrentToken.Line)
	}
	p.advance()
	return nil
}

func (p *Parser) parseExpression() (ast.Node, error) {
	if p.CurrentToken.Type == lexer.TOKEN_IDENT {
		switch p.CurrentToken.Literal {
		case "Frac":
			return p.parseFrac()
		case "Sqrt":
			return p.parseSqrt()
		case "Power":
			return p.parsePower()
		case "Abs":
			return p.parseAbs()
		case "Integral":
			return p.parseIntegral()
		case "Sum":
			return p.parseSum()
		case "Prod":
			return p.parseProd()
		case "Lim":
			return p.parseLimit()
		case "Leibniz":
			return p.parseLeibniz()
		case "Matrix":
			return p.parseMatrix()
		case "Vector":
			return p.parseVector()
		case "Text":
			return p.parseText()
		case "TeXLabel":
			return p.parseTexLabel()
		case "Plot":
			return p.parsePlot()
		case "ScatterPlot":
			return p.parseScatterPlot()
		default:
			node := &ast.IdentNode{Name: p.CurrentToken.Literal}
			p.advance()
			return node, nil
		}
	}

	if p.CurrentToken.Type == lexer.TOKEN_NUMBER {
		node := &ast.NumberNode{Value: p.CurrentToken.Literal}
		p.advance()
		return node, nil
	}

	if p.CurrentToken.Type == lexer.TOKEN_MINUS {
		p.advance()
		value, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		return &ast.NegNode{Value: value}, nil
	}

	return nil, fmt.Errorf("unexpected token %s at line %d", p.CurrentToken.Literal, p.CurrentToken.Line)
}

func (p *Parser) parseFrac() (ast.Node, error) {
	p.advance() // eat "Frac"

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	numerator, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	denominator, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.FracNode{Numerator: numerator, Denominator: denominator}, nil
}

func (p *Parser) parseSqrt() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	body, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.CurrentToken.Type == lexer.TOKEN_RPAREN {
		p.advance() // consume ")"
		return &ast.SqrtNode{Arg: body, Index: &ast.NumberNode{Value: "2"}}, nil
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	index, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.SqrtNode{Arg: body, Index: index}, nil
}

func (p *Parser) parsePower() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	base, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	exponent, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.PowerNode{Base: base, Exponent: exponent}, nil
}

func (p *Parser) parseAbs() (ast.Node, error) {
	p.advance() // eat "Abs"

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	body, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.AbsNode{Value: body}, nil

}

func (p *Parser) parseIntegral() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	body, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	from, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	to, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.IntegralNode{Body: body, LowerBound: from, UpperBound: to}, nil
}

func (p *Parser) parseSum() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	body, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	variable, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	start, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	end, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.SumNode{Body: body, Variable: variable, Start: start, End: end}, nil
}

func (p *Parser) parseProd() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	body, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	variable, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	start, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	end, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.ProdNode{Body: body, Variable: variable, Start: start, End: end}, nil
}

func (p *Parser) parseLimit() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	body, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	variable, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	approaches, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.LimitNode{Body: body, Variable: variable, Approaches: approaches}, nil
}

func (p *Parser) parseLeibniz() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	body, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.CurrentToken.Type == lexer.TOKEN_RPAREN {
		p.advance() // consume ")"
		return &ast.DerivativeNode{Body: body, Variable: &ast.NumberNode{Value: "x"}}, nil
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	variable, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.DerivativeNode{Body: body, Variable: variable}, nil
}

func (p *Parser) parseVector() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	elements := []ast.Node{}

	for p.CurrentToken.Type != lexer.TOKEN_RPAREN {
		node, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		elements = append(elements, node)

		if p.CurrentToken.Type == lexer.TOKEN_COMMA {
			p.advance()
		}
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.VectorNode{Body: elements}, nil
}

func (p *Parser) parseText() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	if p.CurrentToken.Type != lexer.TOKEN_STRING {
		return nil, fmt.Errorf("expected string at line %d", p.CurrentToken.Line)
	}

	content := p.CurrentToken.Literal
	p.advance()

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.TextNode{Content: content}, nil
}

func (p *Parser) parseTexLabel() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	parts := []string{}

	for p.CurrentToken.Type != lexer.TOKEN_RPAREN {
		parts = append(parts, p.CurrentToken.Literal)
		p.advance()

		if p.CurrentToken.Type == lexer.TOKEN_COMMA {
			p.advance()
		}
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.TeXLabelNode{Parts: parts}, nil
}

func (p *Parser) parsePlot() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	body, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.CurrentToken.Type == lexer.TOKEN_RPAREN {
		p.advance()
		return &ast.PlotNode{Body: body, Lower: nil, Upper: nil}, nil
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	lower, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_COMMA); err != nil {
		return nil, err
	}

	upper, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.PlotNode{Body: body, Lower: lower, Upper: upper}, nil
}

func (p *Parser) parseScatterPlot() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	points := []ast.Node{}

	for p.CurrentToken.Type != lexer.TOKEN_RPAREN {
		node, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		points = append(points, node)

		if p.CurrentToken.Type == lexer.TOKEN_COMMA {
			p.advance()
		}
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.ScatterNode{Points: points}, nil
}

func (p *Parser) parseMatrix() (ast.Node, error) {
	p.advance()

	if err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}

	matrices := [][]ast.Node{}

	for p.CurrentToken.Type != lexer.TOKEN_RPAREN {
		if err := p.expect(lexer.TOKEN_LBRACKET); err != nil {
			return nil, err
		}

		row := []ast.Node{}

		for p.CurrentToken.Type != lexer.TOKEN_RBRACKET {
			node, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			row = append(row, node)

			if p.CurrentToken.Type == lexer.TOKEN_COMMA {
				p.advance()
			}
		}

		p.advance() // eat "]"
		matrices = append(matrices, row)

		if p.CurrentToken.Type == lexer.TOKEN_COMMA {
			p.advance()
		}
	}

	if err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}

	return &ast.MatrixNode{Matrices: matrices}, nil
}

func (p *Parser) Parse() ([]ast.Node, error) {
	var nodes []ast.Node

	for p.CurrentToken.Type != lexer.TOKEN_EOF {
		if p.CurrentToken.Type == lexer.TOKEN_NEWLINE {
			p.advance()
			continue
		}

		node, err := p.parseExpression()

		if err != nil {
			return nil, fmt.Errorf("Parsing expression failed with error: %s", err.Error())
		}

		nodes = append(nodes, node)
	}

	return nodes, nil
}
