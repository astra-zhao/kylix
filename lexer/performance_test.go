package lexer

import (
	"kylix/token"
	"os"
	"testing"
)

func BenchmarkBootstrapLexer(b *testing.B) {
	data, err := os.ReadFile("../src/parser.klx")
	if err != nil {
		b.Fatal(err)
	}
	src := string(data)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		l := New(src)
		for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
			if tok.Type == token.ILLEGAL {
				b.Fatalf("unexpected token %v", tok)
			}
		}
	}
}
