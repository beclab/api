package manifest

import "testing"

func TestNatsPatternContainment(t *testing.T) {
	for _, tt := range []struct {
		grant, request string
		ok             bool
	}{
		{"knowledge.*", "knowledge.event", true}, {"knowledge.*", "knowledge.>", false}, {"knowledge.>", "knowledge.*", true}, {"knowledge.>", "knowledge", false}, {"knowledge.*", "other.event", false}, {"*", "foo.bar", false}, {"knowledge.*", "knowledge.*", true}, {"knowledge.>", "os.>", false},
	} {
		if got := NatsSubjectContains(tt.grant, tt.request); got != tt.ok {
			t.Errorf("%s contains %s = %v", tt.grant, tt.request, got)
		}
	}
}
func TestNatsDirectAuthorization(t *testing.T) {
	id := NatsIdentity{App: "example", AppNamespace: "example-alice", RequestNamespace: "user-system-alice", RequestName: "example-nats", User: "example-example-alice"}
	c := &NatsConfig{SubjectNamespace: "os", Subjects: []Subject{{Name: "knowledge.*", Permission: PermissionNats{Sub: "allow"}}}}
	g := NatsGrant{Identity: id, SubjectNamespace: "os", Subjects: []Subject{{Name: "knowledge.*", Permission: PermissionNats{Sub: "allow"}}}}
	if err := ValidateNatsRequest(c, id, []NatsGrant{g}); err != nil {
		t.Fatal(err)
	}
	if err := ValidateNatsRequest(c, id, nil); err == nil {
		t.Fatal("self-authorized namespace")
	}
	other := id
	other.AppNamespace = "example-bob"
	if err := ValidateNatsRequest(c, other, []NatsGrant{g}); err == nil {
		t.Fatal("cross-tenant grant")
	}
	c.Subjects[0].Permission.Pub = "allow"
	if err := ValidateNatsRequest(c, id, []NatsGrant{g}); err == nil {
		t.Fatal("expanded direction")
	}
	c.Subjects[0].Permission.Pub = "deny"
	for _, name := range []string{"", ">.bad", "a..b", "$SYS.x", "knowledge.>.*", "a b", "a\nother"} {
		c.Subjects[0].Name = name
		if err := ValidateNatsRequest(c, id, []NatsGrant{g}); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	c.SubjectNamespace = ""
	c.Subjects[0].Name = "own.event"
	if err := ValidateNatsRequest(c, id, nil); err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []string{"os.*", "os.>", "$SYS", "os other"} {
		if _, err := NatsSubjectPrefix(prefix, id.AppNamespace); err == nil {
			t.Errorf("accepted prefix %q", prefix)
		}
	}
}
