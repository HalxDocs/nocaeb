package verify

import "testing"

func TestHashesMatch(t *testing.T) {
	if !HashesMatch("abc", "abc") {
		t.Fatal("identical hashes should match")
	}
	if HashesMatch("abc", "def") {
		t.Fatal("different hashes must not match")
	}
}
