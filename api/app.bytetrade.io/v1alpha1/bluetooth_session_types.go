package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

// BluetoothSessionPhase describes the lifecycle of one application-owned
// Bluetooth peripheral session.
type BluetoothSessionPhase string

const (
	BluetoothSessionPhaseRequested    BluetoothSessionPhase = "Requested"
	BluetoothSessionPhasePairing      BluetoothSessionPhase = "Pairing"
	BluetoothSessionPhasePaired       BluetoothSessionPhase = "Paired"
	BluetoothSessionPhaseConnecting   BluetoothSessionPhase = "Connecting"
	BluetoothSessionPhaseConnected    BluetoothSessionPhase = "Connected"
	BluetoothSessionPhaseDisconnected BluetoothSessionPhase = "Disconnected"
	BluetoothSessionPhaseFailed       BluetoothSessionPhase = "Failed"
	BluetoothSessionPhaseRevoked      BluetoothSessionPhase = "Revoked"
)

// BluetoothCapabilityState describes whether a capability discovered for a
// Bluetooth peripheral can currently be consumed by the granted workload.
type BluetoothCapabilityState string

const (
	BluetoothCapabilityStateReady       BluetoothCapabilityState = "Ready"
	BluetoothCapabilityStateOffline     BluetoothCapabilityState = "Offline"
	BluetoothCapabilityStateUnavailable BluetoothCapabilityState = "Unavailable"
	BluetoothCapabilityStateRevoked     BluetoothCapabilityState = "Revoked"
)

// BluetoothSessionSpec identifies the durable application/workload session
// for one Bluetooth peripheral. Runtime Pod ownership lives in status.holder
// so the session survives workload rollouts without a physical reconnect.
type BluetoothSessionSpec struct {
	Owner      string `json:"owner"`
	AppName    string `json:"appName"`
	Workload   string `json:"workload"`
	AdapterRef string `json:"adapterRef"`
	Adapter    string `json:"adapter"`
	Address    string `json:"address"`
}

// BluetoothSessionHolderStatus identifies the ephemeral workload Pod that may
// consume this session. Epoch increases whenever ownership moves to another
// Pod and is embedded in derived grants and short-lived broker tickets.
type BluetoothSessionHolderStatus struct {
	PodName    string       `json:"podName"`
	PodUID     types.UID    `json:"podUID"`
	Node       string       `json:"node"`
	GrantRef   string       `json:"grantRef"`
	AcquiredAt *metav1.Time `json:"acquiredAt,omitempty"`
}

// BluetoothCapabilityStatus is one capability exported by the connected
// peripheral. Ref points to the concrete inventory resource when one exists.
type BluetoothCapabilityStatus struct {
	Type      string                   `json:"type"`
	Direction string                   `json:"direction,omitempty"`
	Ref       string                   `json:"ref,omitempty"`
	State     BluetoothCapabilityState `json:"state"`
}

// BluetoothSessionStatus is written by the node Bluetooth session controller.
type BluetoothSessionStatus struct {
	Holder *BluetoothSessionHolderStatus `json:"holder,omitempty"`
	// HolderEpoch is monotonic across holder release/reacquisition and binds
	// grants and tickets to one ownership generation.
	HolderEpoch        int64                       `json:"holderEpoch,omitempty"`
	PeripheralRef      string                      `json:"peripheralRef,omitempty"`
	Phase              BluetoothSessionPhase       `json:"phase,omitempty"`
	Paired             bool                        `json:"paired,omitempty"`
	Connected          bool                        `json:"connected,omitempty"`
	ServicesResolved   bool                        `json:"servicesResolved,omitempty"`
	Capabilities       []BluetoothCapabilityStatus `json:"capabilities,omitempty"`
	ObservedGeneration int64                       `json:"observedGeneration,omitempty"`
	LastTransitionTime *metav1.Time                `json:"lastTransitionTime,omitempty"`
	Message            string                      `json:"message,omitempty"`
}

//+genclient
//+kubebuilder:object:root=true
//+kubebuilder:subresource:status
//+kubebuilder:resource:scope=Namespaced,shortName={btsession},categories={all}
//+kubebuilder:printcolumn:JSONPath=.spec.appName,name=application,type=string
//+kubebuilder:printcolumn:JSONPath=.spec.workload,name=workload,type=string
//+kubebuilder:printcolumn:JSONPath=.status.phase,name=phase,type=string
//+kubebuilder:printcolumn:JSONPath=.metadata.creationTimestamp,name=age,type=date
//+k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// BluetoothSession records one durable peripheral session owned by an
// application workload. Its current Pod holder is reported in status.
type BluetoothSession struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BluetoothSessionSpec   `json:"spec,omitempty"`
	Status BluetoothSessionStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true
//+k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// BluetoothSessionList contains a list of BluetoothSession resources.
type BluetoothSessionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BluetoothSession `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BluetoothSession{}, &BluetoothSessionList{})
}
