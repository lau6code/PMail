package pwdenc

import "testing"

// TestCrossLanguageCipher ensures SubtleCrypto (browser-side) ciphertext
// round-trips through our Go-side Decrypt. The expected string here was
// produced by running the front-end's `encryptPassword("hunter2-test-password")`
// in Node 22 (which uses the same Web Crypto AES-CBC primitive the
// browser does). If the constants ever drift apart this test will fail
// loudly.
func TestCrossLanguageCipher(t *testing.T) {
	const jsCipher = "WIkgTKZ6iGnigL3YGO95Hmg9Sg9avTgw83Xvo6FIDyE="
	const want = "hunter2-test-password"
	got, err := Decrypt(jsCipher)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if got != want {
		t.Fatalf("ciphertext mismatch: got %q, want %q", got, want)
	}
}
