package pkg

import (
	"fmt"
	"strings"
	"unicode"
)

// SExp represents an S-expression
type SExp interface {
	String() string
}

// Atom represents an atomic value (symbol, string, number)
type Atom struct {
	Value string
	Type  AtomType
}

type AtomType int

const (
	Symbol AtomType = iota
	String
	Number
	Keyword
)

func (a Atom) String() string {
	return a.Value
}

// List represents a list of S-expressions
type List struct {
	Elements []SExp
}

func (l List) String() string {
	parts := make([]string, len(l.Elements))
	for i, elem := range l.Elements {
		parts[i] = elem.String()
	}
	return "(" + strings.Join(parts, " ") + ")"
}

// Tokenizer breaks input into tokens
type Tokenizer struct {
	input string
	pos   int
}

type Token struct {
	Type  TokenType
	Value string
}

type TokenType int

const (
	OpenParen TokenType = iota
	CloseParen
	StringLiteral
	SymbolToken
	EOF
)

func NewTokenizer(input string) *Tokenizer {
	return &Tokenizer{input: input}
}

func (t *Tokenizer) NextToken() Token {
	t.skipWhitespaceAndComments()
	
	if t.pos >= len(t.input) {
		return Token{Type: EOF}
	}

	ch := t.input[t.pos]
	switch ch {
	case '(':
		t.pos++
		return Token{Type: OpenParen, Value: "("}
	case ')':
		t.pos++
		return Token{Type: CloseParen, Value: ")"}
	case '"':
		return t.readString()
	default:
		return t.readSymbol()
	}
}

func (t *Tokenizer) skipWhitespaceAndComments() {
	for t.pos < len(t.input) {
		ch := t.input[t.pos]
		if unicode.IsSpace(rune(ch)) {
			t.pos++
			continue
		}
		
		// Skip comments
		if ch == ';' {
			// Skip to end of line
			for t.pos < len(t.input) && t.input[t.pos] != '\n' {
				t.pos++
			}
			continue
		}
		
		break
	}
}

func (t *Tokenizer) readString() Token {
	start := t.pos
	t.pos++ // skip opening quote
	
	for t.pos < len(t.input) && t.input[t.pos] != '"' {
		if t.input[t.pos] == '\\' {
			t.pos += 2 // skip escaped character
		} else {
			t.pos++
		}
	}
	
	if t.pos < len(t.input) {
		t.pos++ // skip closing quote
	}
	
	// Return string without quotes
	return Token{Type: StringLiteral, Value: t.input[start+1 : t.pos-1]}
}

func (t *Tokenizer) readSymbol() Token {
	start := t.pos
	
	for t.pos < len(t.input) {
		ch := t.input[t.pos]
		if unicode.IsSpace(rune(ch)) || ch == '(' || ch == ')' || ch == '"' || ch == ';' {
			break
		}
		t.pos++
	}
	
	value := t.input[start:t.pos]
	return Token{Type: SymbolToken, Value: value}
}

// SExpParser parses tokens into S-expressions
type SExpParser struct {
	tokenizer *Tokenizer
	current   Token
}

func NewSExpParser(input string) *SExpParser {
	tokenizer := NewTokenizer(input)
	p := &SExpParser{tokenizer: tokenizer}
	p.advance()
	return p
}

func (p *SExpParser) advance() {
	p.current = p.tokenizer.NextToken()
}

func (p *SExpParser) Parse() ([]SExp, error) {
	var expressions []SExp
	
	for p.current.Type != EOF {
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		expressions = append(expressions, expr)
	}
	
	return expressions, nil
}

func (p *SExpParser) parseExpression() (SExp, error) {
	switch p.current.Type {
	case OpenParen:
		return p.parseList()
	case StringLiteral:
		atom := Atom{Value: p.current.Value, Type: String}
		p.advance()
		return atom, nil
	case SymbolToken:
		value := p.current.Value
		atomType := Symbol
		if strings.HasPrefix(value, ":") {
			atomType = Keyword
		} else if strings.HasPrefix(value, "#") {
			atomType = String // Color values are treated as strings
		}
		atom := Atom{Value: value, Type: atomType}
		p.advance()
		return atom, nil
	default:
		return nil, fmt.Errorf("unexpected token: %v", p.current)
	}
}

func (p *SExpParser) parseList() (SExp, error) {
	if p.current.Type != OpenParen {
		return nil, fmt.Errorf("expected '(', got %v", p.current)
	}
	
	p.advance() // consume '('
	
	var elements []SExp
	
	for p.current.Type != CloseParen && p.current.Type != EOF {
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		elements = append(elements, expr)
	}
	
	if p.current.Type != CloseParen {
		return nil, fmt.Errorf("expected ')', got %v", p.current)
	}
	
	p.advance() // consume ')'
	
	return List{Elements: elements}, nil
}