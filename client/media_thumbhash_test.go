package client

import (
	"encoding/base64"
	"testing"
)

func TestThumbhashNormalizeEncodings(t *testing.T) {
	const std = "oAcODZpwd3dweHiHh3eHh/D8D/d3"
	decoded, err := base64.StdEncoding.DecodeString(std)
	if err != nil {
		t.Fatal(err)
	}

	inputs := []string{
		std,
		base64.RawStdEncoding.EncodeToString(decoded),
		base64.URLEncoding.EncodeToString(decoded),
		base64.RawURLEncoding.EncodeToString(decoded),
		"  " + std + "\n",
	}
	for _, input := range inputs {
		normalized, err := thumbhashNormalize(input)
		if err != nil {
			t.Fatalf("normalize %q: %v", input, err)
		}
		if normalized != std {
			t.Fatalf("normalize %q = %q, want %q", input, normalized, std)
		}
	}

	invalid := []string{
		"",
		"not-a-valid-thumbhash!!!",
		base64.StdEncoding.EncodeToString(make([]byte, 4)),
		base64.StdEncoding.EncodeToString(make([]byte, 26)),
	}
	for _, input := range invalid {
		if _, err := thumbhashNormalize(input); err == nil {
			t.Fatalf("expected error for %q", input)
		}
	}
}
