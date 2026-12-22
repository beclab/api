// Package reserved defines the shared policy for new Olares usernames.
package reserved

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const (
	// MinUsernameLength is the minimum length of a new username.
	MinUsernameLength = 2
	// MaxUsernameLength is the maximum length of a new username.
	MaxUsernameLength = 63

	allowedCharacters = "abcdefghijklmnopqrstuvwxyz0123456789"
)

var (
	// ErrUsernameLength identifies a username outside the allowed length range.
	ErrUsernameLength = fmt.Errorf("username must be between %d and %d characters", MinUsernameLength, MaxUsernameLength)
	// ErrUsernameFormat identifies a username with a disallowed character.
	ErrUsernameFormat = errors.New("username must contain only lowercase ASCII letters and digits")
	// ErrUsernameReserved identifies a username on the reservation list.
	ErrUsernameReserved = errors.New("username is a system reserved keyword")

	usernamePattern = regexp.MustCompile("^[" + allowedCharacters + "]+$")
)

// Word describes a reserved username and the reason for reserving it.
type Word struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

const (
	existingReservationReason  = "Preserves legacy reservations for Kubernetes and Olares names."
	applicationNamespaceReason = "Reserves namespace suffixes used by shared apps, middleware, and system components."
	roleAndIdentityReason      = "Distinguishes usernames from roles and special identities."
	platformAndProductReason   = "Protects platform brands and official accounts from impersonation."
	platformSubdomainReason    = "Reserves subdomain labels for platform use."
	filesEntryReason           = "Reserves names used in Files sharing URLs and paths."
	systemComponentReason      = "Distinguishes usernames from system components in namespaces, service names, and logs."
)

var words = []Word{
	{Name: "bfl", Reason: existingReservationReason},
	{Name: "bytetrade", Reason: existingReservationReason},
	{Name: "default", Reason: existingReservationReason},
	{Name: "kube", Reason: existingReservationReason},
	{Name: "kubekey", Reason: existingReservationReason},
	{Name: "kubernetes", Reason: existingReservationReason},
	{Name: "kubesphere", Reason: existingReservationReason},
	{Name: "os", Reason: existingReservationReason},
	{Name: "pod", Reason: existingReservationReason},
	{Name: "project", Reason: existingReservationReason},
	{Name: "space", Reason: existingReservationReason},
	{Name: "system", Reason: existingReservationReason},
	{Name: "tapr", Reason: existingReservationReason},
	{Name: "user", Reason: existingReservationReason},

	{Name: "framework", Reason: applicationNamespaceReason},
	{Name: "gateway", Reason: applicationNamespaceReason},
	{Name: "gpu", Reason: applicationNamespaceReason},
	{Name: "mesh", Reason: applicationNamespaceReason},
	{Name: "middleware", Reason: applicationNamespaceReason},
	{Name: "network", Reason: applicationNamespaceReason},
	{Name: "platform", Reason: applicationNamespaceReason},
	{Name: "protected", Reason: applicationNamespaceReason},
	{Name: "shared", Reason: applicationNamespaceReason},

	{Name: "admin", Reason: roleAndIdentityReason},
	{Name: "administrator", Reason: roleAndIdentityReason},
	{Name: "anonymous", Reason: roleAndIdentityReason},
	{Name: "everyone", Reason: roleAndIdentityReason},
	{Name: "guest", Reason: roleAndIdentityReason},
	{Name: "nobody", Reason: roleAndIdentityReason},
	{Name: "owner", Reason: roleAndIdentityReason},
	{Name: "public", Reason: roleAndIdentityReason},
	{Name: "root", Reason: roleAndIdentityReason},
	{Name: "service", Reason: roleAndIdentityReason},
	{Name: "visitor", Reason: roleAndIdentityReason},

	{Name: "beclab", Reason: platformAndProductReason},
	{Name: "larepass", Reason: platformAndProductReason},
	{Name: "official", Reason: platformAndProductReason},
	{Name: "olares", Reason: platformAndProductReason},
	{Name: "security", Reason: platformAndProductReason},
	{Name: "support", Reason: platformAndProductReason},
	{Name: "terminus", Reason: platformAndProductReason},
	{Name: "termipass", Reason: platformAndProductReason},

	{Name: "account", Reason: platformSubdomainReason},
	{Name: "api", Reason: platformSubdomainReason},
	{Name: "app", Reason: platformSubdomainReason},
	{Name: "apps", Reason: platformSubdomainReason},
	{Name: "auth", Reason: platformSubdomainReason},
	{Name: "blog", Reason: platformSubdomainReason},
	{Name: "cdn", Reason: platformSubdomainReason},
	{Name: "dev", Reason: platformSubdomainReason},
	{Name: "dns", Reason: platformSubdomainReason},
	{Name: "docs", Reason: platformSubdomainReason},
	{Name: "help", Reason: platformSubdomainReason},
	{Name: "login", Reason: platformSubdomainReason},
	{Name: "mail", Reason: platformSubdomainReason},
	{Name: "ns", Reason: platformSubdomainReason},
	{Name: "smtp", Reason: platformSubdomainReason},
	{Name: "static", Reason: platformSubdomainReason},
	{Name: "status", Reason: platformSubdomainReason},
	{Name: "test", Reason: platformSubdomainReason},
	{Name: "vpn", Reason: platformSubdomainReason},
	{Name: "www", Reason: platformSubdomainReason},

	{Name: "drive", Reason: filesEntryReason},
	{Name: "share", Reason: filesEntryReason},

	{Name: "argo", Reason: systemComponentReason},
	{Name: "authelia", Reason: systemComponentReason},
	{Name: "backup", Reason: systemComponentReason},
	{Name: "citus", Reason: systemComponentReason},
	{Name: "desktop", Reason: systemComponentReason},
	{Name: "files", Reason: systemComponentReason},
	{Name: "headscale", Reason: systemComponentReason},
	{Name: "juicefs", Reason: systemComponentReason},
	{Name: "lldap", Reason: systemComponentReason},
	{Name: "market", Reason: systemComponentReason},
	{Name: "minio", Reason: systemComponentReason},
	{Name: "nats", Reason: systemComponentReason},
	{Name: "postgres", Reason: systemComponentReason},
	{Name: "redis", Reason: systemComponentReason},
	{Name: "router", Reason: systemComponentReason},
	{Name: "samba", Reason: systemComponentReason},
	{Name: "seafile", Reason: systemComponentReason},
	{Name: "search", Reason: systemComponentReason},
	{Name: "settings", Reason: systemComponentReason},
	{Name: "vault", Reason: systemComponentReason},
	{Name: "velero", Reason: systemComponentReason},
}

// Words returns a copy of the reserved username list in its declared group order.
func Words() []Word {
	return slices.Clone(words)
}

// IsReserved reports whether username exactly matches a reserved word using
// ASCII case-insensitive comparison.
func IsReserved(username string) bool {
	if strings.IndexFunc(username, func(r rune) bool { return r > unicode.MaxASCII }) >= 0 {
		return false
	}

	for _, word := range words {
		if strings.EqualFold(word.Name, username) {
			return true
		}
	}
	return false
}

// ValidateUsername checks the length, characters and reservation status of a
// bare username. Callers should use it when creating a new identity.
func ValidateUsername(username string) error {
	if len(username) < MinUsernameLength || len(username) > MaxUsernameLength {
		return ErrUsernameLength
	}
	if !usernamePattern.MatchString(username) {
		return ErrUsernameFormat
	}
	if IsReserved(username) {
		return fmt.Errorf("%w: %q", ErrUsernameReserved, username)
	}
	return nil
}
