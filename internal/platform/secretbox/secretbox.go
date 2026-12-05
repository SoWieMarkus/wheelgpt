// Package secretbox encrypts small secrets (OAuth refresh tokens) at rest
// with AES-256-GCM.
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

// Box seals and opens secrets with one key.
type Box struct {
	aead cipher.AEAD
}

// New derives an AES-256 key from secret (SHA-256), so any long random
// string works as configuration value.
func New(secret string) (*Box, error) {
	if len(secret) < 32 {
		return nil, errors.New("secretbox: the secret must be at least 32 characters")
	}
	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// Seal encrypts plain and returns base64url(nonce || ciphertext).
func (b *Box) Seal(plain string) string {
	nonce := make([]byte, b.aead.NonceSize())
	_, _ = rand.Read(nonce)
	out := b.aead.Seal(nonce, nonce, []byte(plain), nil)
	return base64.RawURLEncoding.EncodeToString(out)
}

// Open decrypts a value produced by Seal.
func (b *Box) Open(sealed string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(sealed)
	if err != nil {
		return "", errors.New("secretbox: malformed value")
	}
	n := b.aead.NonceSize()
	if len(raw) < n {
		return "", errors.New("secretbox: malformed value")
	}
	plain, err := b.aead.Open(nil, raw[:n], raw[n:], nil)
	if err != nil {
		return "", errors.New("secretbox: cannot decrypt, was the key changed?")
	}
	return string(plain), nil
}
