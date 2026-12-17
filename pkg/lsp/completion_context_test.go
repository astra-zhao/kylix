package lsp

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestContextCompletion(t *testing.T) {
	for _, tc := range []struct{ src, want, exclude string }{
		{"program P;\nuses cry|", "crypto", "WriteLn"},
		{"program P;\nuses sysutil;\nbegin\n  sysutil.|\nend.", "FileExists", "WriteLn"},
		{"program P;\nuses sysutil;\nbegin\n  fileex|\nend.", "FileExists", "DeleteFile"},
		{"program P;\nbegin\n  WriteLn('汉😀'); WriTEln|\nend.", "WriteLn", "Write"},
		{"program P;\ntype TUser = class public Name: String; Age: Integer; end;\nvar u:TUser;\nbegin\n  u.Na|\nend.", "Name", "Age"},
		{"program P;\ntype TUser = class public Name: String; Age: Integer; end;\nbegin\n var u := TUser.Create;\n u.|\nend.", "Age", "WriteLn"},
		{"program P;\nbegin\n unknown.|\nend.", "", "WriteLn"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			before, _, _ := strings.Cut(tc.src, "|")
			lines := strings.Split(before, "\n")
			s := New(nil, nil)
			const uri = "file:///completion.klx"
			s.docs.Update(uri, strings.Replace(tc.src, "|", "", 1), 1)
			params, _ := json.Marshal(CompletionParams{TextDocument: TextDocumentIdentifier{URI: uri}, Position: Position{Line: len(lines) - 1, Character: len(utf16.Encode([]rune(lines[len(lines)-1])))}})
			got := s.handleCompletion(&Message{Params: params}).Result.([]CompletionItem)
			counts := map[string]int{}
			for _, it := range got {
				counts[it.Label]++
			}
			if tc.want != "" && counts[tc.want] != 1 || counts[tc.exclude] > 0 || tc.want == "" && len(got) != 0 {
				t.Fatalf("%s: %v", tc.src, counts)
			}
		})
	}
}
