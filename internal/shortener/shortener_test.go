package shortener

import "testing"

func TestGenerateCode_LengthAndAlphabet(t *testing.T) {
	n := 12
	code := GenerateCode(n)

	if len(code) != n {
		t.Fatalf("expected code length %d, got %d", n, len(code))
	}

	for i := 0; i < len(code); i++ {
		if !containsAlphabetByte(code[i]) {
			t.Fatalf("generated code contains invalid char %q", code[i])
		}
	}
}

func containsAlphabetByte(b byte) bool {
	for i := 0; i < len(alphabet); i++ {
		if alphabet[i] == b {
			return true
		}
	}
	return false
}
