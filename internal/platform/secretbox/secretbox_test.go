package secretbox

import "testing"

func TestRoundTrip(t *testing.T) {
	b, err := New("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	sealed := b.Seal("refresh-token")
	if sealed == "refresh-token" {
		t.Fatal("not encrypted")
	}
	got, err := b.Open(sealed)
	if err != nil || got != "refresh-token" {
		t.Fatalf("Open = %q, %v", got, err)
	}
	other, _ := New("another-key-another-key-another-key")
	if _, err := other.Open(sealed); err == nil {
		t.Fatal("opened with the wrong key")
	}
	if _, err := New("short"); err == nil {
		t.Fatal("short secret accepted")
	}
}
