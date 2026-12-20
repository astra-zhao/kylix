package stdlib

import (
	"fmt"
	"slices"
	"testing"
)

func BenchmarkFixedPatterns(b *testing.B) {
	b.Run("Email", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if !IsEmail("person+tag@example.org") {
				b.Fatal("valid email rejected")
			}
		}
	})
	b.Run("Validator", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			v := NewValidator().Email("email", "person+tag@example.org").
				URL("site", "https://example.org").
				Alpha("name", "Kylix").
				AlphaNumeric("id", "K19").
				UUID("uuid", "12345678-1234-1234-1234-123456789abc")
			if v.HasErrors() {
				b.Fatal(v.Errors())
			}
		}
	})
}

func TestFixedPatterns(t *testing.T) {
	for i := range 8 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			if !IsEmail("a-b+tag@my-host.org") || IsEmail("a@b") ||
				!IsURL("https://example.org") || IsURL("ftp://example.org") ||
				!IsNumeric("007") || IsNumeric("１２") ||
				!IsAlpha("abc") || IsAlpha("a1") ||
				!IsAlphaNumeric("a1") || IsAlphaNumeric("a_1") ||
				!IsIP("127.0.0.1") || IsIP("127.0.0") {
				t.Fatal("unexpected fixed pattern match")
			}
			if got := ExtractNumbers("a01b23"); !slices.Equal(got, []string{"01", "23"}) || ExtractNumbers("abc") != nil {
				t.Fatalf("unexpected number matches %q", got)
			}
			v := NewValidator().Email("e", "").Alpha("a", "").AlphaNumeric("id", "").URL("u", "").UUID("uuid", "")
			if v.HasErrors() {
				t.Fatal("empty optional fields must be skipped")
			}
			v.Email("e", "bad").Alpha("a", "1").AlphaNumeric("id", "-").URL("u", "x").UUID("uuid", "abc")
			want := []ValidationError{
				{"e", "must be a valid email address"},
				{"a", "must contain only letters"},
				{"id", "must contain only letters and numbers"},
				{"u", "must be a valid URL"},
				{"uuid", "must be a valid UUID"},
			}
			if !slices.Equal(v.Errors(), want) {
				t.Fatalf("got %v, want %v", v.Errors(), want)
			}
		})
	}
}
