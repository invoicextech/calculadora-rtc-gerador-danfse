package utils_strings

import (
	"encoding/xml"
	"testing"
)

func TestSanitizarAmpersand_ValidEntitiesPreserved(t *testing.T) {
	for _, tc := range []struct{ input, sanitized, decoded string }{
		{`<x>&amp; &lt; &gt; &quot; &apos; &#65; &#x41;</x>`, `<x>&amp; &lt; &gt; &quot; &apos; &#65; &#x41;</x>`, `& < > " ' A A`},
		{`<x>&#38; &#x26;</x>`, `<x>&#38; &#x26;</x>`, `& &`},
	} {
		result := SanitizarAmpersand([]byte(tc.input))
		if got := string(result); got != tc.sanitized {
			t.Fatalf("sanitized entities: expected %q, got %q", tc.sanitized, got)
		}
		var decoded struct {
			Text string `xml:",chardata"`
		}
		if err := xml.Unmarshal(result, &decoded); err != nil {
			t.Fatalf("decoder: %v", err)
		}
		if decoded.Text != tc.decoded {
			t.Fatalf("decoded entities: expected %q, got %q", tc.decoded, decoded.Text)
		}
	}
}

func TestSanitizarAmpersand_LooseAmpersandEscaped(t *testing.T) {
	for _, tc := range []struct {
		name, input, sanitized, decoded string
		malformed                       bool
	}{
		{"legacy", `<x>A & B</x>`, `<x>A &amp; B</x>`, `A & B`, false},
		{"CDATA amp", `<x><![CDATA[A & B]]></x>`, `<x><![CDATA[A & B]]></x>`, `A & B`, false},
		{"CDATA entity literal", `<x><![CDATA[A &amp; B]]></x>`, `<x><![CDATA[A &amp; B]]></x>`, `A &amp; B`, false},
		{"mixed multiple CDATA", `<x><![CDATA[A & B]]> & legacy <![CDATA[C & D]]></x>`, `<x><![CDATA[A & B]]> &amp; legacy <![CDATA[C & D]]></x>`, `A & B & legacy C & D`, false},
		{"attribute repair", `<x a="A & B">A & B</x>`, `<x a="A &amp; B">A &amp; B</x>`, `A & B`, false},
		{"comment and PI", `<x><!-- A & B --><!----><?p a&b?>text & stuff</x>`, `<x><!-- A & B --><!----><?p a&b?>text &amp; stuff</x>`, `text & stuff`, false},
		{"unicode", `<x>ação & café</x>`, `<x>ação &amp; café</x>`, `ação & café`, false},
		{"unterminated CDATA", `<x><![CDATA[A & B</x>`, `<x><![CDATA[A & B</x>`, ``, true},
		{"unterminated comment", `<x><!-- A & B</x>`, `<x><!-- A & B</x>`, ``, true},
		{"unterminated PI", `<x><?p A & B</x>`, `<x><?p A & B</x>`, ``, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := SanitizarAmpersand([]byte(tc.input))
			if got := string(result); got != tc.sanitized {
				t.Fatalf("sanitized: expected %q, got %q", tc.sanitized, got)
			}
			var decoded struct {
				Text string `xml:",chardata"`
				Attr string `xml:"a,attr"`
			}
			err := xml.Unmarshal(result, &decoded)
			if tc.malformed {
				if err == nil {
					t.Fatal("unterminated XML region should remain malformed")
				}
				return
			}
			if err != nil {
				t.Fatalf("decoder: %v", err)
			}
			if decoded.Text != tc.decoded {
				t.Fatalf("decoded: expected %q, got %q", tc.decoded, decoded.Text)
			}
			if tc.name == "attribute repair" && decoded.Attr != "A & B" {
				t.Fatalf("decoded attribute: %q", decoded.Attr)
			}
		})
	}
}

func TestSanitizarAmpersand_NoAmpersand(t *testing.T) {
	input := []byte(`no ampersand here`)
	result := SanitizarAmpersand(input)
	got := string(result)
	if got != `no ampersand here` {
		t.Fatalf("input without ampersand should be unchanged, got %q", got)
	}
}

func TestSanitizarAmpersand_Mixed(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`safe &amp; unsafe & evil`, `safe &amp; unsafe &amp; evil`},
		{`<![CDATA[X & Y]]> & loose <![CDATA[Z &amp; W]]>`, `<![CDATA[X & Y]]> &amp; loose <![CDATA[Z &amp; W]]>`},
	} {
		result := SanitizarAmpersand([]byte(tc.input))
		if got := string(result); got != tc.want {
			t.Fatalf("mixed input: expected %q, got %q", tc.want, got)
		}
	}
}
