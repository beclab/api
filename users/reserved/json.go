package reserved

import "encoding/json"

//go:generate go test -run ^TestUsernamePolicyJSONIsCurrent$ -update .

// username-policy.json is generated from this package's policy for non-Go
// consumers. Every character in a username must occur in allowedCharacters.
func marshalJSONDocument() ([]byte, error) {
	document := struct {
		SchemaVersion     int    `json:"schemaVersion"`
		MinLength         int    `json:"minLength"`
		MaxLength         int    `json:"maxLength"`
		AllowedCharacters string `json:"allowedCharacters"`
		ReservedWords     []Word `json:"reservedWords"`
	}{
		SchemaVersion:     1,
		MinLength:         MinUsernameLength,
		MaxLength:         MaxUsernameLength,
		AllowedCharacters: allowedCharacters,
		ReservedWords:     Words(),
	}

	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
