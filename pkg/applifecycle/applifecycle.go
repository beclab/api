// Package applifecycle is the one copy of the ApplicationManager state rules
// that app-service owns: which states exist, which operations each state
// accepts, which class each state belongs to, and where an accepted operation
// lands first.
//
// app-service builds its state machine on this table and tests that the two
// agree; Market and olares-cli import it instead of keeping copies of their
// own. A rule changes here first, then in app-service.
//
// The package is data and read-only functions. It depends only on the CRD
// types in api/app.bytetrade.io/v1alpha1, has no init side effects and reads no
// environment.
package applifecycle

import (
	"sort"

	appsv1 "github.com/beclab/api/api/app.bytetrade.io/v1alpha1"
)

// State is the ApplicationManager state enum.
type State = appsv1.ApplicationManagerState

// Op is the ApplicationManager operation enum.
type Op = appsv1.OpType

// Class is a set of state classes.
type Class uint16

const (
	// Operating states are actively driving external work: the cancelable
	// states, the canceling states, stopping and uninstalling.
	Operating Class = 1 << iota
	// Canceling states are mid-cancellation.
	Canceling
	// Cancelable states are operating states with an outgoing cancel.
	Cancelable
	// Reinstallable states are clean terminal states from which a fresh
	// install is accepted. app-service also treats them as safely deletable.
	Reinstallable
	// CancelFailed states record a cancellation that did not finish; a cancel
	// is retried from them.
	CancelFailed
	// Canceled states record an install canceled before the app became
	// active, so no instance exists.
	Canceled
	// Failed states record an operation that failed.
	Failed
)

// Has reports whether c includes every class in want.
func (c Class) Has(want Class) bool { return want != 0 && c&want == want }

type spec struct {
	ops   []Op
	class Class
}

// table is every current state. Its operations are app-service's
// opAllowedLegacy table and its classes are app-service's setStateSpecs, as of
// beclab/Olares framework/app-service 85367f45d.
var table = map[State]spec{
	appsv1.Pending:            {ops: ops(appsv1.CancelOp), class: Operating | Cancelable},
	appsv1.Downloading:        {ops: ops(appsv1.CancelOp), class: Operating | Cancelable},
	appsv1.UpgradePending:     {ops: ops(appsv1.CancelOp), class: Operating | Cancelable},
	appsv1.UpgradeDownloading: {ops: ops(appsv1.CancelOp), class: Operating | Cancelable},
	appsv1.Installing:         {ops: ops(appsv1.CancelOp), class: Operating | Cancelable},
	appsv1.Initializing:       {ops: ops(appsv1.CancelOp), class: Operating | Cancelable},
	appsv1.Running:            {ops: ops(appsv1.UninstallOp, appsv1.UpgradeOp, appsv1.ApplyEnvOp, appsv1.StopOp)},
	appsv1.Resuming:           {ops: ops(appsv1.CancelOp, appsv1.StopOp), class: Operating | Cancelable},
	appsv1.Upgrading:          {ops: ops(appsv1.CancelOp), class: Operating | Cancelable},
	appsv1.ApplyingEnv:        {ops: ops(appsv1.CancelOp, appsv1.StopOp), class: Operating | Cancelable},
	appsv1.Stopping:           {class: Operating},
	appsv1.Uninstalling:       {class: Operating},

	appsv1.PendingCanceling:            {class: Operating | Canceling},
	appsv1.DownloadingCanceling:        {class: Operating | Canceling},
	appsv1.UpgradePendingCanceling:     {class: Operating | Canceling},
	appsv1.UpgradeDownloadingCanceling: {class: Operating | Canceling},
	appsv1.InstallingCanceling:         {class: Operating | Canceling},
	appsv1.InitializingCanceling:       {class: Operating | Canceling},
	appsv1.ResumingCanceling:           {class: Operating | Canceling},
	appsv1.UpgradingCanceling:          {class: Operating | Canceling},
	appsv1.ApplyingEnvCanceling:        {class: Operating | Canceling},

	appsv1.PendingCancelFailed:            {ops: ops(appsv1.CancelOp), class: CancelFailed},
	appsv1.DownloadingCancelFailed:        {ops: ops(appsv1.CancelOp), class: CancelFailed},
	appsv1.UpgradePendingCancelFailed:     {ops: ops(appsv1.CancelOp, appsv1.UninstallOp), class: CancelFailed},
	appsv1.UpgradeDownloadingCancelFailed: {ops: ops(appsv1.CancelOp, appsv1.UninstallOp), class: CancelFailed},
	appsv1.InstallingCancelFailed:         {ops: ops(appsv1.CancelOp, appsv1.UninstallOp), class: CancelFailed},
	appsv1.InitializingCancelFailed:       {ops: ops(appsv1.CancelOp, appsv1.UninstallOp), class: CancelFailed},
	appsv1.UpgradingCancelFailed:          {ops: ops(appsv1.CancelOp, appsv1.UninstallOp), class: CancelFailed},
	appsv1.ApplyingEnvCancelFailed:        {ops: ops(appsv1.CancelOp, appsv1.UninstallOp), class: CancelFailed},
	appsv1.ResumingCancelFailed:           {ops: ops(appsv1.CancelOp, appsv1.UninstallOp), class: CancelFailed},

	appsv1.PendingCanceled:     {ops: ops(appsv1.InstallOp), class: Reinstallable | Canceled},
	appsv1.DownloadingCanceled: {ops: ops(appsv1.InstallOp), class: Reinstallable | Canceled},
	appsv1.InstallingCanceled:  {ops: ops(appsv1.InstallOp), class: Reinstallable | Canceled},

	appsv1.Stopped:     {ops: ops(appsv1.UninstallOp, appsv1.UpgradeOp, appsv1.ResumeOp, appsv1.ApplyEnvOp)},
	appsv1.Uninstalled: {ops: ops(appsv1.InstallOp), class: Reinstallable},

	appsv1.DownloadFailed:  {ops: ops(appsv1.InstallOp), class: Reinstallable | Failed},
	appsv1.InstallFailed:   {ops: ops(appsv1.UninstallOp), class: Failed},
	appsv1.StopFailed:      {ops: ops(appsv1.StopOp, appsv1.UninstallOp), class: Failed},
	appsv1.UpgradeFailed:   {ops: ops(appsv1.UninstallOp, appsv1.UpgradeOp), class: Failed},
	appsv1.ApplyEnvFailed:  {ops: ops(appsv1.UninstallOp, appsv1.ApplyEnvOp, appsv1.StopOp), class: Failed},
	appsv1.ResumeFailed:    {ops: ops(appsv1.ResumeOp, appsv1.ApplyEnvOp, appsv1.UninstallOp), class: Failed},
	appsv1.UninstallFailed: {ops: ops(appsv1.UninstallOp), class: Failed},
}

// RetiredState is a state an older app-service release still reports and the
// current one no longer does.
type RetiredState struct {
	State State
	// ReplacedBy is the current state with the same meaning, or "" when
	// there is no single one.
	ReplacedBy State
}

// retired lists the older spellings, with the operations those releases
// accepted in them.
var retired = map[State]struct {
	replacedBy State
	spec
}{
	"installCancelFailed":  {appsv1.InstallingCancelFailed, spec{ops: ops(appsv1.CancelOp, appsv1.UninstallOp), class: CancelFailed}},
	"downloadCancelFailed": {appsv1.DownloadingCancelFailed, spec{ops: ops(appsv1.CancelOp, appsv1.UninstallOp), class: CancelFailed}},
	"installed":            {appsv1.Running, spec{}},
	"canceled":             {"", spec{class: Canceled}},
}

func ops(list ...Op) []Op { return list }

// allOps is every operation, in app-service's order.
var allOps = []Op{
	appsv1.InstallOp, appsv1.UninstallOp, appsv1.UpgradeOp, appsv1.StopOp,
	appsv1.ResumeOp, appsv1.CancelOp, appsv1.ApplyEnvOp,
}

func lookup(state State) (spec, bool) {
	if s, ok := table[state]; ok {
		return s, true
	}
	if r, ok := retired[state]; ok {
		return r.spec, true
	}
	return spec{}, false
}

// States returns every current state, sorted. The empty sentinel app-service
// uses for a freshly created ApplicationManager is not a state and is not
// included.
func States() []State {
	out := make([]State, 0, len(table))
	for s := range table {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Ops returns every operation.
func Ops() []Op { return append([]Op(nil), allOps...) }

// Retired returns the older state spellings, sorted.
func Retired() []RetiredState {
	out := make([]RetiredState, 0, len(retired))
	for s, r := range retired {
		out = append(out, RetiredState{State: s, ReplacedBy: r.replacedBy})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].State < out[j].State })
	return out
}

// Known reports whether state is a current or retired state.
func Known(state State) bool {
	_, ok := lookup(state)
	return ok
}

// IsRetired reports whether state is a retired spelling.
func IsRetired(state State) bool {
	_, ok := retired[state]
	return ok
}

// Allows reports whether app-service accepts op on an ApplicationManager in
// state. An unknown state accepts nothing. The empty state accepts only an
// install: it is the ApplicationManager app-service has just created.
func Allows(state State, op Op) bool {
	if state == "" {
		return op == appsv1.InstallOp
	}
	s, ok := lookup(state)
	if !ok {
		return false
	}
	for _, o := range s.ops {
		if o == op {
			return true
		}
	}
	return false
}

// AllowedOps returns the operations state accepts, in app-service's order.
func AllowedOps(state State) []Op {
	var out []Op
	for _, op := range allOps {
		if Allows(state, op) {
			out = append(out, op)
		}
	}
	return out
}

// ClassOf returns the classes of state; an unknown state has none.
func ClassOf(state State) Class {
	s, _ := lookup(state)
	return s.class
}

// StatesIn returns, sorted, the current states that have every class in c.
func StatesIn(c Class) []State {
	var out []State
	for _, s := range States() {
		if table[s].class.Has(c) {
			out = append(out, s)
		}
	}
	return out
}

// Landing returns the state an ApplicationManager in state moves to first when
// app-service accepts op, and false when op is not accepted there.
func Landing(state State, op Op) (State, bool) {
	if !Allows(state, op) || IsRetired(state) {
		return "", false
	}
	switch op {
	case appsv1.InstallOp:
		return appsv1.Pending, true
	case appsv1.UninstallOp:
		return appsv1.Uninstalling, true
	case appsv1.UpgradeOp:
		return appsv1.UpgradePending, true
	case appsv1.ApplyEnvOp:
		return appsv1.ApplyingEnv, true
	case appsv1.ResumeOp:
		return appsv1.Resuming, true
	case appsv1.StopOp:
		return appsv1.Stopping, true
	case appsv1.CancelOp:
		landing, ok := cancelLanding[state]
		return landing, ok
	}
	return "", false
}

// cancelLanding is app-service's cancelLandingState: an operating state, and
// the failed cancel recorded from it, both lead to that state's canceling
// state.
var cancelLanding = map[State]State{
	appsv1.Pending:                        appsv1.PendingCanceling,
	appsv1.PendingCancelFailed:            appsv1.PendingCanceling,
	appsv1.Downloading:                    appsv1.DownloadingCanceling,
	appsv1.DownloadingCancelFailed:        appsv1.DownloadingCanceling,
	appsv1.UpgradePending:                 appsv1.UpgradePendingCanceling,
	appsv1.UpgradePendingCancelFailed:     appsv1.UpgradePendingCanceling,
	appsv1.UpgradeDownloading:             appsv1.UpgradeDownloadingCanceling,
	appsv1.UpgradeDownloadingCancelFailed: appsv1.UpgradeDownloadingCanceling,
	appsv1.Installing:                     appsv1.InstallingCanceling,
	appsv1.InstallingCancelFailed:         appsv1.InstallingCanceling,
	appsv1.Initializing:                   appsv1.InitializingCanceling,
	appsv1.InitializingCancelFailed:       appsv1.InitializingCanceling,
	appsv1.Upgrading:                      appsv1.UpgradingCanceling,
	appsv1.UpgradingCancelFailed:          appsv1.UpgradingCanceling,
	appsv1.ApplyingEnv:                    appsv1.ApplyingEnvCanceling,
	appsv1.ApplyingEnvCancelFailed:        appsv1.ApplyingEnvCanceling,
	appsv1.Resuming:                       appsv1.ResumingCanceling,
	appsv1.ResumingCancelFailed:           appsv1.ResumingCanceling,
}
