// Package pwdenc provides a reversible obfuscation layer for user-submitted
// passwords on the login / sign-up / change-password endpoints.
//
// Patterned after Forgejo's `modules/auth/pwdenc`. The goal is **not**
// cryptographic confidentiality: the symmetric key and IV are compiled into
// both the front-end and back-end, so any attacker who can read the served
// JS bundle can also recover clear-text passwords. What this layer *does*
// buy you is:
//
//   - passwords no longer appear verbatim in browser DevTools network
//     captures, browser extensions that scrape form payloads, or
//     shoulder-surf-friendly network captures taken on a hostile LAN; and
//   - reverse proxies / load balancers that log request bodies in clear
//     text (a recurring ops mistake) will no longer leak clear-text
//     credentials.
//
// If you actually want confidentiality on the wire, terminate TLS in
// front of PMail. This package is *not* a replacement for HTTPS.
//
// Wire compatibility with the front-end (`fe/src/utils/pwdenc.js`):
// the front-end uses CryptoJS — same key/IV/cipher/padding as `Encrypt`.
// `DecryptIfEncrypted` exists so that curl / older SDKs / no-JS API
// clients can keep posting clear-text passwords without modification;
// this is a public-API contract preserved since d33b0f7, **not** an
// internal "value-missing" fallback. See AGENTS.md §"PMail 特有补充"
// for the rationale and the boundary against the prohibited 兜底 shapes.
package pwdenc

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
)

// Key and IV are 16 bytes each (AES-128). They are baked into the binary
// so the front-end can use the same constants without a key-exchange round
// trip. Treat them as "shared obfuscation material" rather than secrets.
//
// Override via build flags (`-ldflags '-X github.com/Jinnrry/pmail/utils/pwdenc.Key=...'`)
// or by editing these constants if you need to rotate them; remember to
// keep the front-end in sync.
//
// "pmail.pwdenc.K01" / "pmail.pwdenc.V02" are exactly 16 ASCII bytes
// each, matching the AES-128 key size and AES-CBC block size. The
// trailing 2 chars (K01/V02) make the constants 16-byte aligned without
// padding bytes.
var (
	Key = []byte("pmail.pwdenc.K01") // 16 bytes (AES-128)
	IV  = []byte("pmail.pwdenc.V02") // 16 bytes (AES-CBC IV)
)

// init fails loudly at process start if anyone breaks the key/IV length
// invariants. A silent length regression would disable encryption without
// breaking the build, so we panic instead.
func init() {
	switch {
	case len(Key) != 16 && len(Key) != 24 && len(Key) != 32:
		panic(fmt.Errorf("pwdenc: AES key must be 16, 24, or 32 bytes, got %d", len(Key)))
	case len(IV) != 16:
		panic(fmt.Errorf("pwdenc: AES-CBC IV must be 16 bytes, got %d", len(IV)))
	}
}

// Encrypt encrypts `plain` with AES-128-CBC + PKCS#7 and returns a
// standard Base64 string.
//
// The IV is intentionally fixed (see the package doc); identical plaintext
// therefore produces identical ciphertext, which is acceptable for the
// password-obfuscation use case but should not be relied on for secrecy.
func Encrypt(plain string) string {
	block, err := aes.NewCipher(Key)
	if err != nil {
		// aes.NewCipher only fails for an invalid key length; that's a
		// programmer error, already caught by init().
		panic(fmt.Errorf("pwdenc: invalid key length: %w", err))
	}
	padded := pkcs7Pad([]byte(plain), block.BlockSize())
	cipherText := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, IV).CryptBlocks(cipherText, padded)
	return base64.StdEncoding.EncodeToString(cipherText)
}

// Decrypt is the inverse of Encrypt. It returns an error if the input is
// not valid Base64, the decoded length is not a multiple of the AES block
// size, or the PKCS#7 padding is malformed.
func Decrypt(cipherText string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", fmt.Errorf("pwdenc: invalid base64: %w", err)
	}
	block, err := aes.NewCipher(Key)
	if err != nil {
		panic(fmt.Errorf("pwdenc: invalid key length: %w", err))
	}
	if len(raw) == 0 || len(raw)%block.BlockSize() != 0 {
		return "", errors.New("pwdenc: ciphertext length is not a multiple of the AES block size")
	}
	plain := make([]byte, len(raw))
	cipher.NewCBCDecrypter(block, IV).CryptBlocks(plain, raw)
	unpadded, err := pkcs7Unpad(plain, block.BlockSize())
	if err != nil {
		return "", fmt.Errorf("pwdenc: %w", err)
	}
	return string(unpadded), nil
}

// DecryptIfEncrypted tries to decrypt `s` and returns the plaintext on
// success. If the input is not a valid ciphertext (empty string, bad
// Base64, wrong padding, …) it is returned verbatim, which lets API
// clients and the no-JS fallback path keep sending clear-text passwords
// without modification.
func DecryptIfEncrypted(s string) string {
	if s == "" {
		return s
	}
	if plain, err := Decrypt(s); err == nil {
		return plain
	}
	return s
}

// pkcs7Pad appends PKCS#7 padding so the result is a multiple of
// `blockSize`. At least one byte is always appended (per RFC 5652 §6.3),
// even when the input length is already a multiple.
func pkcs7Pad(b []byte, blockSize int) []byte {
	padLen := blockSize - (len(b) % blockSize)
	pad := make([]byte, padLen)
	for i := range pad {
		pad[i] = byte(padLen)
	}
	return append(b, pad...)
}

// pkcs7Unpad validates and removes PKCS#7 padding. Returns an error if the
// padding bytes are not all equal, are out of range, or are zero.
func pkcs7Unpad(b []byte, blockSize int) ([]byte, error) {
	if len(b) == 0 {
		return nil, errors.New("empty input")
	}
	padLen := int(b[len(b)-1])
	if padLen == 0 || padLen > blockSize || padLen > len(b) {
		return nil, errors.New("invalid padding length")
	}
	for i := len(b) - padLen; i < len(b); i++ {
		if b[i] != byte(padLen) {
			return nil, errors.New("invalid padding bytes")
		}
	}
	return b[:len(b)-padLen], nil
}
