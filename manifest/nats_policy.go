package manifest

import (
	"fmt"
	"strings"
	"unicode"
)

// NatsIdentity must come from the install record, never from chart labels.
type NatsIdentity struct {
	App              string `json:"app"`
	AppNamespace     string `json:"appNamespace"`
	RequestNamespace string `json:"requestNamespace"`
	RequestName      string `json:"requestName"`
	User             string `json:"user"`
}

// NatsGrant is operator-managed authorization for direct subject requests.
// Every identity field must match; no application-name-only grants exist.
type NatsGrant struct {
	Identity         NatsIdentity `json:"identity"`
	SubjectNamespace string       `json:"subjectNamespace"`
	Subjects         []Subject    `json:"subjects"`
}

func NatsSubjectPrefix(explicit, fallback string) (string, error) {
	prefix := explicit
	if prefix == "" {
		prefix = fallback
	}
	if err := validateNatsName(prefix, false); err != nil {
		return "", fmt.Errorf("invalid NATS subject namespace: %w", err)
	}
	return prefix, nil
}

func validateNatsName(name string, wildcard bool) error {
	if name == "" || len(name) > 1024 {
		return fmt.Errorf("empty or oversized name")
	}
	tokens := strings.Split(name, ".")
	for i, t := range tokens {
		if t == "" || strings.HasPrefix(t, "$") {
			return fmt.Errorf("empty or reserved token")
		}
		if wildcard && (t == "*" || (t == ">" && i == len(tokens)-1)) {
			continue
		}
		for _, r := range t {
			if unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune("*>/\\", r) {
				return fmt.Errorf("invalid token")
			}
		}
	}
	return nil
}

// NatsSubjectContains compares token patterns, including wildcards in the
// requested pattern. A terminal > covers one or more tokens, never zero.
func NatsSubjectContains(grant, requested string) bool {
	if validateNatsName(grant, true) != nil || validateNatsName(requested, true) != nil {
		return false
	}
	g, r := strings.Split(grant, "."), strings.Split(requested, ".")
	for i, t := range g {
		if i >= len(r) {
			return false
		}
		if t == ">" {
			return true
		}
		if r[i] == ">" {
			return false
		}
		if t != "*" && t != r[i] {
			return false
		}
	}
	return len(g) == len(r)
}

// ValidateNatsRequest preserves the legacy namespace default. Explicit
// namespaces require an operator grant bound to the complete install identity.
func ValidateNatsRequest(config *NatsConfig, identity NatsIdentity, grants []NatsGrant) error {
	if config == nil {
		return nil
	}
	prefix, err := NatsSubjectPrefix(config.SubjectNamespace, identity.AppNamespace)
	if err != nil {
		return err
	}
	if len(config.Subjects) > 128 {
		return fmt.Errorf("too many NATS subjects")
	}
	if config.SubjectNamespace != "" && len(config.Refs) > 0 {
		return fmt.Errorf("new NATS namespace requests must use direct subjects, not refs")
	}
	seen := map[string]bool{}
	for _, s := range config.Subjects {
		if err := validateNatsName(s.Name, true); err != nil {
			return fmt.Errorf("invalid NATS subject: %w", err)
		}
		if seen[s.Name] {
			return fmt.Errorf("duplicate NATS subject")
		}
		seen[s.Name] = true
		for _, p := range []string{s.Permission.Pub, s.Permission.Sub} {
			if p != "" && p != "allow" && p != "deny" {
				return fmt.Errorf("invalid NATS permission")
			}
		}
		if config.SubjectNamespace == "" {
			continue
		}
		authorized := false
		for _, g := range grants {
			if identity.App == "" || identity.AppNamespace == "" || identity.RequestNamespace == "" || identity.RequestName == "" || identity.User == "" || g.Identity != identity || g.SubjectNamespace != prefix {
				continue
			}
			for _, allowed := range g.Subjects {
				if NatsSubjectContains(allowed.Name, s.Name) && (s.Permission.Pub != "allow" || allowed.Permission.Pub == "allow") && (s.Permission.Sub != "allow" || allowed.Permission.Sub == "allow") {
					authorized = true
				}
			}
		}
		if !authorized {
			return fmt.Errorf("NATS direct subject request is not authorized")
		}
	}
	if config.SubjectNamespace != "" && len(config.Subjects) == 0 {
		return fmt.Errorf("explicit NATS namespace requires subjects")
	}
	return nil
}
