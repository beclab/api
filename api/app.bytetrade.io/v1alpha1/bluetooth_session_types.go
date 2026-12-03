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

// BluetoothSessionSpec identifies the workload, pod and adapter authorized to
// manage one Bluetooth peripheral through the platform brokers.
type BluetoothSessionSpec struct {
	Owner      string    `json:"owner"`
	AppName    string    `json:"appName"`
	Workload   string    `json:"workload"`
	PodUID     types.UID `json:"podUID"`
	AdapterRef string    `json:"adapterRef"`
	Adapter    string    `json:"adapter"`
	Address    string    `json:"address"`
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

// BluetoothSession records one peripheral session owned by an application pod.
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
