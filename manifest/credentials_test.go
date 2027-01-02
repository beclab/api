package manifest

import (
	"reflect"
	"testing"

	"sigs.k8s.io/yaml"
)

func TestPermissionCredentialsRoundTrip(t *testing.T) {
	src := `
serviceAccount: myapp
credentials:
- name: video-cookie
  kind: cookie
  sites: [youtube.com]
  access: [read]
  reason: Download videos that require sign-in
`
	var p Permission
	if err := yaml.UnmarshalStrict([]byte(src), &p); err != nil {
		t.Fatal(err)
	}
	want := []CredentialPermission{{
		Name: "video-cookie", Kind: CredentialKindCookie, Sites: []string{"youtube.com"},
		Access: []string{"read"}, Reason: "Download videos that require sign-in",
	}}
	if !reflect.DeepEqual(p.Credentials, want) {
		t.Fatalf("credentials = %+v", p.Credentials)
	}
	out, err := yaml.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var back Permission
	if err := yaml.UnmarshalStrict(out, &back); err != nil || !reflect.DeepEqual(back, p) {
		t.Fatalf("round trip = %+v, %v", back, err)
	}
}
