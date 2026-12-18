package crypto

import (
	"strings"
	"testing"
)

func TestSealOpenRoundTrip(t *testing.T) {
	s, err := NewSealer([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := s.Seal("ya29.secret-token")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sealed, "secret") {
		t.Fatalf("sealed value leaks plaintext: %s", sealed)
	}
	again, _ := s.Seal("ya29.secret-token")
	if again == sealed {
		t.Fatal("same plaintext must produce different ciphertext (random nonce)")
	}
	plain, err := s.Open(sealed)
	if err != nil || plain != "ya29.secret-token" {
		t.Fatalf("open = %q, %v", plain, err)
	}
	if v, _ := s.Seal(""); v != "" {
		t.Fatal("empty stays empty")
	}
}

func TestOpenRejectsTamper(t *testing.T) {
	s, _ := NewSealer([]byte(strings.Repeat("k", 32)))
	sealed, _ := s.Seal("abc")
	b := []byte(sealed)
	b[len(b)-3] ^= 1
	if _, err := s.Open(string(b)); err == nil {
		t.Fatal("tampered value must fail")
	}
	other, _ := NewSealer([]byte(strings.Repeat("x", 32)))
	if _, err := other.Open(sealed); err == nil {
		t.Fatal("wrong key must fail")
	}
}

func TestNewSealerKeyLength(t *testing.T) {
	if _, err := NewSealer([]byte("short")); err == nil {
		t.Fatal("short key must fail")
	}
}

func TestIngestKey(t *testing.T) {
	key, hash, hint, err := NewIngestKey()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(key, "sk_") || len(hash) != 64 || !strings.HasSuffix(key, hint) || len(hint) != 4 {
		t.Fatalf("key=%s hash=%s hint=%s", key, hash, hint)
	}
	if HashKey(key) != hash {
		t.Fatal("hash must be deterministic")
	}
}
