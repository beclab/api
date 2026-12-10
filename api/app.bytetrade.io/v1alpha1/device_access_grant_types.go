package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

// DeviceAccessPermission is one workload permission granted for a device.
// +kubebuilder:validation:Enum=audio.capture;audio.playback
type DeviceAccessPermission string

const (
	DeviceAccessPermissionAudioCapture  DeviceAccessPermission = "audio.capture"
	DeviceAccessPermissionAudioPlayback DeviceAccessPermission = "audio.playback"
)

// DeviceAccessCapabilityType identifies the concrete device capability.
// +kubebuilder:validation:Enum=device.audio
type DeviceAccessCapabilityType string

const (
	DeviceAccessCapabilityTypeAudio DeviceAccessCapabilityType = "device.audio"
)

// DeviceAccessDirection identifies the direction of an audio capability.
// +kubebuilder:validation:Enum=capture;playback
type DeviceAccessDirection string

const (
	DeviceAccessDirectionCapture  DeviceAccessDirection = "capture"
	DeviceAccessDirectionPlayback DeviceAccessDirection = "playback"
)

// DeviceAccessCapabilityState describes whether a capability is consumable.
// +kubebuilder:validation:Enum=Ready;Offline;Unavailable;Revoked
type DeviceAccessCapabilityState string

const (
	DeviceAccessCapabilityStateReady       DeviceAccessCapabilityState = "Ready"
	DeviceAccessCapabilityStateOffline     DeviceAccessCapabilityState = "Offline"
	DeviceAccessCapabilityStateUnavailable DeviceAccessCapabilityState = "Unavailable"
	DeviceAccessCapabilityStateRevoked     DeviceAccessCapabilityState = "Revoked"
)

// DeviceAccessAdapterGrant authorizes one Pod to use one Bluetooth adapter.
type DeviceAccessAdapterGrant struct {
	// Ref is the adapter resource name from node inventory.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=512
	Ref string `json:"ref"`

	// Adapter is the BlueZ adapter name, for example hci0.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	Adapter string `json:"adapter"`

	// Permissions is the set of operations granted through this adapter.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=8
	Permissions []DeviceAccessPermission `json:"permissions"`
}

// DeviceAccessCapability is a concrete resource exposed by a connected
// peripheral and authorized for one direction.
type DeviceAccessCapability struct {
	// SessionRef is the durable BluetoothSession authorizing this capability.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	SessionRef string `json:"sessionRef"`

	// HolderEpoch binds the capability to the current session holder.
	// +kubebuilder:validation:Minimum=1
	HolderEpoch int64 `json:"holderEpoch"`

	Type DeviceAccessCapabilityType `json:"type"`

	// Ref is the concrete inventory resource name.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=512
	Ref string `json:"ref"`

	// AdapterRef is the parent Bluetooth adapter resource name.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=512
	AdapterRef string `json:"adapterRef"`

	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=128
	Adapter string `json:"adapter"`

	// Address is the canonical Bluetooth peripheral address.
	// +kubebuilder:validation:Pattern=`^([0-9A-F]{2}:){5}[0-9A-F]{2}$`
	Address string `json:"address"`

	Direction DeviceAccessDirection `json:"direction"`

	// +kubebuilder:validation:MaxLength=64
	Backend string `json:"backend,omitempty"`

	// +kubebuilder:validation:MaxLength=64
	SessionManager string `json:"sessionManager,omitempty"`

	// +kubebuilder:validation:MaxItems=32
	Profiles []string `json:"profiles,omitempty"`

	State DeviceAccessCapabilityState `json:"state"`
}

// DeviceAccessGrantSpec binds adapter and capability grants to one immutable
// Pod UID on one node.
type DeviceAccessGrantSpec struct {
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	Owner string `json:"owner"`

	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	AppName string `json:"appName"`

	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	Workload string `json:"workload"`

	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	PodName string `json:"podName"`

	PodUID types.UID `json:"podUID"`

	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	Node string `json:"node"`

	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=16
	Adapters []DeviceAccessAdapterGrant `json:"adapters"`

	// Capabilities is empty until a peripheral exposes an authorized resource.
	// +kubebuilder:validation:MaxItems=128
	Capabilities []DeviceAccessCapability `json:"capabilities,omitempty"`
}

// DeviceAccessGrantStatus reports whether the derived grant has been
// reconciled. The spec remains the authorization source consumed by node
// agents.
type DeviceAccessGrantStatus struct {
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// +kubebuilder:validation:MaxItems=8
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

//+genclient
//+kubebuilder:object:root=true
//+kubebuilder:subresource:status
//+kubebuilder:resource:scope=Namespaced,shortName={dag},categories={all}
//+kubebuilder:printcolumn:JSONPath=.spec.appName,name=application,type=string
//+kubebuilder:printcolumn:JSONPath=.spec.workload,name=workload,type=string
//+kubebuilder:printcolumn:JSONPath=.spec.node,name=node,type=string
//+kubebuilder:printcolumn:JSONPath=.spec.podName,name=pod,type=string
//+kubebuilder:printcolumn:JSONPath=.metadata.creationTimestamp,name=age,type=date
//+k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// DeviceAccessGrant is derived authorization state for one application Pod.
// It is written by app-service and consumed by the node-local access agent.
type DeviceAccessGrant struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   DeviceAccessGrantSpec   `json:"spec,omitempty"`
	Status DeviceAccessGrantStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true
//+k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// DeviceAccessGrantList contains a list of DeviceAccessGrant resources.
type DeviceAccessGrantList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []DeviceAccessGrant `json:"items"`
}

func init() {
	SchemeBuilder.Register(&DeviceAccessGrant{}, &DeviceAccessGrantList{})
}
