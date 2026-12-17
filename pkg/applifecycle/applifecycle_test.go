package applifecycle

import (
	"bytes"
	"flag"
	"os"
	"testing"

	appsv1 "github.com/beclab/api/api/app.bytetrade.io/v1alpha1"
)

var update = flag.Bool("update", false, "rewrite lifecycle.json")

// lifecycle.json is generated from the Go table; a change to one without the
// other fails here. Regenerate with go generate ./pkg/applifecycle.
func TestLifecycleJSONIsCurrent(t *testing.T) {
	want, err := MarshalJSONDocument()
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile("lifecycle.json", want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile("lifecycle.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("lifecycle.json is stale; run go generate ./pkg/applifecycle")
	}
}

// Every operation a state allows is a known operation, and every state that
// allows cancel has a canceling state to land in.
func TestTableIsSelfConsistent(t *testing.T) {
	known := map[Op]bool{}
	for _, op := range Ops() {
		known[op] = true
	}
	for _, s := range States() {
		for _, op := range AllowedOps(s) {
			if !known[op] {
				t.Errorf("%s allows unknown op %s", s, op)
			}
			if _, ok := Landing(s, op); !ok {
				t.Errorf("%s allows %s but has no landing state", s, op)
			}
		}
		for _, op := range Ops() {
			if landing, ok := Landing(s, op); ok && !Known(landing) {
				t.Errorf("%s %s lands in unknown state %s", s, op, landing)
			}
			if _, ok := Landing(s, op); ok && !Allows(s, op) {
				t.Errorf("%s has a landing for %s, which it does not allow", s, op)
			}
		}
	}
	for _, r := range Retired() {
		if _, ok := table[r.State]; ok {
			t.Errorf("retired %s is also current", r.State)
		}
		if r.ReplacedBy != "" {
			if _, ok := table[r.ReplacedBy]; !ok {
				t.Errorf("retired %s is replaced by %s, which is not current", r.State, r.ReplacedBy)
			}
		}
	}
}

// The classes are app-service's: operating is exactly cancelable, canceling,
// stopping and uninstalling, and the reinstallable states are exactly the ones
// that accept an install.
func TestClassesFollowTheirDefinitions(t *testing.T) {
	for _, s := range States() {
		c := ClassOf(s)
		wantOperating := c.Has(Cancelable) || c.Has(Canceling) || s == appsv1.Stopping || s == appsv1.Uninstalling
		if c.Has(Operating) != wantOperating {
			t.Errorf("%s: operating=%t, want %t", s, c.Has(Operating), wantOperating)
		}
		if c.Has(Cancelable) != (c.Has(Operating) && Allows(s, appsv1.CancelOp)) {
			t.Errorf("%s: cancelable must be an operating state that allows cancel", s)
		}
		if c.Has(Reinstallable) != Allows(s, appsv1.InstallOp) {
			t.Errorf("%s: reinstallable must equal accepting an install", s)
		}
		if c.Has(CancelFailed) && !Allows(s, appsv1.CancelOp) {
			t.Errorf("%s: a failed cancel must allow cancelling again", s)
		}
	}
}

func TestUnknownAndEmptyStates(t *testing.T) {
	if Known("e2eUnknownState") || Allows("e2eUnknownState", appsv1.UninstallOp) || ClassOf("e2eUnknownState") != 0 {
		t.Fatal("an unknown state must allow nothing and have no class")
	}
	if !Allows("", appsv1.InstallOp) || Allows("", appsv1.CancelOp) {
		t.Fatal("the empty sentinel accepts only an install")
	}
	if !Known("installCancelFailed") || !Allows("installCancelFailed", appsv1.UninstallOp) {
		t.Fatal("a retired state keeps the operations its release accepted")
	}
}
