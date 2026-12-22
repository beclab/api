package reserved

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite username-policy.json")

func TestUsernamePolicyJSONIsCurrent(t *testing.T) {
	const filename = "username-policy.json"
	want, err := marshalJSONDocument()
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile(filename, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("username-policy.json is stale; run go generate ./users/reserved")
	}
}

func TestValidateUsername(t *testing.T) {
	cases := []struct {
		name     string
		username string
		wantErr  error
	}{
		{name: "empty", username: "", wantErr: ErrUsernameLength},
		{name: "below minimum", username: "a", wantErr: ErrUsernameLength},
		{name: "minimum", username: "a0"},
		{name: "maximum", username: strings.Repeat("a", 62) + "0"},
		{name: "above maximum", username: strings.Repeat("a", 63) + "0", wantErr: ErrUsernameLength},
		{name: "digits only", username: "42"},
		{name: "uppercase", username: "Alice", wantErr: ErrUsernameFormat},
		{name: "uppercase reserved word", username: "SHARED", wantErr: ErrUsernameFormat},
		{name: "hyphen", username: "alice-bob", wantErr: ErrUsernameFormat},
		{name: "underscore", username: "a_b", wantErr: ErrUsernameFormat},
		{name: "dot", username: "a.b", wantErr: ErrUsernameFormat},
		{name: "leading space", username: " ab", wantErr: ErrUsernameFormat},
		{name: "trailing space", username: "ab ", wantErr: ErrUsernameFormat},
		{name: "trailing newline", username: "ab\n", wantErr: ErrUsernameFormat},
		{name: "Unicode", username: "aé", wantErr: ErrUsernameFormat},
		{name: "Unicode case fold", username: "Kube", wantErr: ErrUsernameFormat},
		{name: "full Olares ID", username: "ab@olares.com", wantErr: ErrUsernameFormat},
		{name: "existing reserved word", username: "user", wantErr: ErrUsernameReserved},
		{name: "shared namespace suffix", username: "shared", wantErr: ErrUsernameReserved},
		{name: "middleware namespace suffix", username: "middleware", wantErr: ErrUsernameReserved},
		{name: "protected namespace suffix", username: "protected", wantErr: ErrUsernameReserved},
		{name: "GPU namespace suffix", username: "gpu", wantErr: ErrUsernameReserved},
		{name: "longer than reserved word", username: "shared2"},
		{name: "platform role", username: "owner", wantErr: ErrUsernameReserved},
		{name: "product name", username: "olares", wantErr: ErrUsernameReserved},
		{name: "platform subdomain", username: "www", wantErr: ErrUsernameReserved},
		{name: "Files share subdomain", username: "share", wantErr: ErrUsernameReserved},
		{name: "Files drive route", username: "drive", wantErr: ErrUsernameReserved},
		{name: "system component", username: "lldap", wantErr: ErrUsernameReserved},
		{name: "longer than platform role", username: "owner2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateUsername(tc.username); !errors.Is(err, tc.wantErr) {
				t.Errorf("ValidateUsername(%q) = %v, want %v", tc.username, err, tc.wantErr)
			}
		})
	}
}

func TestReservedWords(t *testing.T) {
	entries := Words()
	seen := make(map[string]struct{}, len(entries))
	for _, word := range entries {
		if _, exists := seen[word.Name]; exists {
			t.Errorf("duplicate reserved word %q", word.Name)
		}
		seen[word.Name] = struct{}{}

		if strings.TrimSpace(word.Reason) == "" {
			t.Errorf("%q has no reservation reason", word.Name)
		}
		if err := ValidateUsername(word.Name); !errors.Is(err, ErrUsernameReserved) {
			t.Errorf("ValidateUsername(%q) = %v, want %v", word.Name, err, ErrUsernameReserved)
		}
		if !IsReserved(strings.ToUpper(word.Name)) {
			t.Errorf("IsReserved(%q) = false, want true", strings.ToUpper(word.Name))
		}
	}

	for _, username := range []string{"shared2", " shared", "ſhared", "Kube"} {
		if IsReserved(username) {
			t.Errorf("IsReserved(%q) = true, want false", username)
		}
	}
}

func TestWordsReturnsCopy(t *testing.T) {
	entries := Words()
	if !slices.Equal(entries, words) {
		t.Fatal("Words() must preserve the declared order")
	}
	first := entries[0]
	entries[0] = Word{}

	if got := Words()[0]; got != first {
		t.Errorf("list entry = %+v after editing returned copy, want %+v", got, first)
	}
}
