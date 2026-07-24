package sql

import "testing"

func TestLexer(t *testing.T) {
	tokens := Tokenize("SELECT name FROM users WHERE age > 25")
	want := []TokenType{TokenKeyword, TokenIdent, TokenKeyword, TokenIdent, TokenKeyword, TokenIdent, TokenOperator, TokenNumber, TokenEOF}

	if len(tokens) != len(want) {
		t.Fatalf("got %d tokens, want %d", len(tokens), len(want))
	}
	for i, tt := range want {
		if tokens[i].Type != tt {
			t.Fatalf("token %d: got type %d, want %d (value=%q)", i, tokens[i].Type, tt, tokens[i].Value)
		}
	}
}
