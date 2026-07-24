package sql

import (
	"strings"
	"unicode"
)

type TokenType int

const (
	TokenKeyword TokenType = iota
	TokenIdent
	TokenNumber
	TokenString
	TokenOperator
	TokenComma
	TokenLParen
	TokenRParen
	TokenEOF
)

type Token struct {
	Type  TokenType
	Value string
}

var keywords = map[string]bool{
	"SELECT": true, "INSERT": true, "INTO": true, "VALUES": true,
	"FROM": true, "WHERE": true, "AND": true, "DELETE": true,
	"CREATE": true, "TABLE": true,
}

func Tokenize(input string) []Token {
	var tokens []Token
	runes := []rune(input)
	i := 0
	for i < len(runes) {
		c := runes[i]

		if unicode.IsSpace(c) {
			i++
			continue
		}
		if c == ',' {
			tokens = append(tokens, Token{TokenComma, ","})
			i++
			continue
		}
		if c == '(' {
			tokens = append(tokens, Token{TokenLParen, "("})
			i++
			continue
		}
		if c == ')' {
			tokens = append(tokens, Token{TokenRParen, ")"})
			i++
			continue
		}
		if c == '*' {
			tokens = append(tokens, Token{TokenIdent, "*"})
			i++
			continue
		}
		if c == '\'' {
			j := i + 1
			for j < len(runes) && runes[j] != '\'' {
				j++
			}
			tokens = append(tokens, Token{TokenString, string(runes[i+1 : j])})
			i = j + 1
			continue
		}
		if c == '=' || c == '>' || c == '<' {
			op := string(c)
			i++
			if i < len(runes) && runes[i] == '=' && c != '=' {
				op += "="
				i++
			}
			tokens = append(tokens, Token{TokenOperator, op})
			continue
		}
		if unicode.IsDigit(c) {
			j := i
			for j < len(runes) && (unicode.IsDigit(runes[j]) || runes[j] == '.') {
				j++
			}
			tokens = append(tokens, Token{TokenNumber, string(runes[i:j])})
			i = j
			continue
		}
		if unicode.IsLetter(c) || c == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
				j++
			}
			word := string(runes[i:j])
			upper := strings.ToUpper(word)
			if keywords[upper] {
				tokens = append(tokens, Token{TokenKeyword, upper})
			} else {
				tokens = append(tokens, Token{TokenIdent, word})
			}
			i = j
			continue
		}
		i++ // skip unknown char
	}
	tokens = append(tokens, Token{TokenEOF, ""})
	return tokens
}
