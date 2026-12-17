package applifecycle

import "encoding/json"

//go:generate go test -run TestLifecycleJSONIsCurrent -update .

// Document is the table in a form non-Go consumers read: lifecycle.json in this
// directory is Document marshalled by JSON, kept current by a test.
type Document struct {
	States  []StateEntry `json:"states"`
	Retired []StateEntry `json:"retired"`
	Ops     []Op         `json:"ops"`
}

// StateEntry is one state in Document.
type StateEntry struct {
	State      State    `json:"state"`
	Ops        []Op     `json:"ops"`
	Classes    []string `json:"classes"`
	ReplacedBy State    `json:"replacedBy,omitempty"`
}

var classNames = []struct {
	class Class
	name  string
}{
	{Operating, "operating"},
	{Canceling, "canceling"},
	{Cancelable, "cancelable"},
	{Reinstallable, "reinstallable"},
	{CancelFailed, "cancelFailed"},
	{Canceled, "canceled"},
	{Failed, "failed"},
}

// ClassNames returns the names of the classes in c, in a fixed order.
func ClassNames(c Class) []string {
	out := []string{}
	for _, n := range classNames {
		if c.Has(n.class) {
			out = append(out, n.name)
		}
	}
	return out
}

func entry(state State) StateEntry {
	opsOf := AllowedOps(state)
	if opsOf == nil {
		opsOf = []Op{}
	}
	return StateEntry{State: state, Ops: opsOf, Classes: ClassNames(ClassOf(state))}
}

// Export returns the whole table as a Document.
func Export() Document {
	doc := Document{Ops: Ops()}
	for _, s := range States() {
		doc.States = append(doc.States, entry(s))
	}
	for _, r := range Retired() {
		e := entry(r.State)
		e.ReplacedBy = r.ReplacedBy
		doc.Retired = append(doc.Retired, e)
	}
	return doc
}

// MarshalJSONDocument returns lifecycle.json's content.
func MarshalJSONDocument() ([]byte, error) {
	out, err := json.MarshalIndent(Export(), "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
