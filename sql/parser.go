package sql

import "fmt"

type Parser struct {
	tokens []Token
	pos    int
}

func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens}
}

func (p *Parser) cur() Token {
	return p.tokens[p.pos]
}

func (p *Parser) advance() Token {
	t := p.tokens[p.pos]
	p.pos++
	return t
}

func (p *Parser) expect(tt TokenType) (Token, error) {
	if p.cur().Type != tt {
		return Token{}, fmt.Errorf("unexpected token %q at pos %d", p.cur().Value, p.pos)
	}
	return p.advance(), nil
}

func (p *Parser) Parse() (interface{}, error) {
	if p.cur().Type != TokenKeyword {
		return nil, fmt.Errorf("expected statement keyword")
	}
	switch p.cur().Value {
	case "SELECT":
		return p.parseSelect()
	case "INSERT":
		return p.parseInsert()
	case "DELETE":
		return p.parseDelete()
	default:
		return nil, fmt.Errorf("unsupported statement: %s", p.cur().Value)
	}
}

func (p *Parser) parseSelect() (*SelectStmt, error) {
	p.advance() // SELECT
	var cols []string
	for {
		tok, err := p.expect(TokenIdent)
		if err != nil {
			// allow "*" not tokenized as ident — treat operator "*" too if needed later
			return nil, err
		}
		cols = append(cols, tok.Value)
		if p.cur().Type == TokenComma {
			p.advance()
			continue
		}
		break
	}
	if _, err := p.expectKeyword("FROM"); err != nil {
		return nil, err
	}
	table, err := p.expect(TokenIdent)
	if err != nil {
		return nil, err
	}
	stmt := &SelectStmt{Table: table.Value, Columns: cols}
	if p.cur().Type == TokenKeyword && p.cur().Value == "WHERE" {
		p.advance()
		cond, err := p.parseCondition()
		if err != nil {
			return nil, err
		}
		stmt.Where = cond
	}
	return stmt, nil
}

func (p *Parser) parseInsert() (*InsertStmt, error) {
	p.advance() // INSERT
	if _, err := p.expectKeyword("INTO"); err != nil {
		return nil, err
	}
	table, err := p.expect(TokenIdent)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(TokenLParen); err != nil {
		return nil, err
	}
	var cols []string
	for {
		tok, err := p.expect(TokenIdent)
		if err != nil {
			return nil, err
		}
		cols = append(cols, tok.Value)
		if p.cur().Type == TokenComma {
			p.advance()
			continue
		}
		break
	}
	if _, err := p.expect(TokenRParen); err != nil {
		return nil, err
	}
	if _, err := p.expectKeyword("VALUES"); err != nil {
		return nil, err
	}
	if _, err := p.expect(TokenLParen); err != nil {
		return nil, err
	}
	var vals []string
	for {
		tok := p.advance()
		if tok.Type != TokenString && tok.Type != TokenNumber {
			return nil, fmt.Errorf("expected value, got %q", tok.Value)
		}
		vals = append(vals, tok.Value)
		if p.cur().Type == TokenComma {
			p.advance()
			continue
		}
		break
	}
	if _, err := p.expect(TokenRParen); err != nil {
		return nil, err
	}
	return &InsertStmt{Table: table.Value, Columns: cols, Values: vals}, nil
}

func (p *Parser) parseDelete() (*DeleteStmt, error) {
	p.advance() // DELETE
	if _, err := p.expectKeyword("FROM"); err != nil {
		return nil, err
	}
	table, err := p.expect(TokenIdent)
	if err != nil {
		return nil, err
	}
	stmt := &DeleteStmt{Table: table.Value}
	if p.cur().Type == TokenKeyword && p.cur().Value == "WHERE" {
		p.advance()
		cond, err := p.parseCondition()
		if err != nil {
			return nil, err
		}
		stmt.Where = cond
	}
	return stmt, nil
}

func (p *Parser) parseCondition() (*Condition, error) {
	col, err := p.expect(TokenIdent)
	if err != nil {
		return nil, err
	}
	op, err := p.expect(TokenOperator)
	if err != nil {
		return nil, err
	}
	valTok := p.advance()
	cond := &Condition{Column: col.Value, Operator: op.Value, Value: valTok.Value}

	if p.cur().Type == TokenKeyword && p.cur().Value == "AND" {
		p.advance()
		next, err := p.parseCondition()
		if err != nil {
			return nil, err
		}
		cond.And = next
	}
	return cond, nil
}

func (p *Parser) expectKeyword(kw string) (Token, error) {
	if p.cur().Type != TokenKeyword || p.cur().Value != kw {
		return Token{}, fmt.Errorf("expected keyword %s, got %q", kw, p.cur().Value)
	}
	return p.advance(), nil
}
