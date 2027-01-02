package v1alpha1

import (
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// ApplicationSpec defines the desired state of Application
type ApplicationSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// the entrance of the application
	Index string `json:"index,omitempty"`

	// description from app's description or frontend
	Description string `json:"description,omitempty"`

	// The url of the icon
	Icon string `json:"icon,omitempty"`

	// the name of the application
	Name string `json:"name"`

	// RawAppName the name of application for cloned app, if RawAppName is not empty means this app is cloned
	RawAppName string `json:"rawAppName,omitempty"`

	// the unique id of the application
	// for sys application appid equal name otherwise appid equal md5(name)[:8]
	Appid string `json:"appid"`

	IsSysApp bool `json:"isSysApp"`

	// the namespace of the application
	Namespace string `json:"namespace,omitempty"`

	// the deployment of the application
	DeploymentName string `json:"deployment,omitempty"`

	// the owner of the application
	Owner string `json:"owner,omitempty"`

	// Entrances []Entrance `json:"entrances,omitempty"`
	Entrances []Entrance `json:"entrances,omitempty"`

	// SharedEntrances contains entrances shared with other applications
	SharedEntrances []Entrance `json:"sharedEntrances,omitempty"`

	Ports         []ServicePort `json:"ports,omitempty"`
	TailScale     TailScale     `json:"tailscale,omitempty"`
	TailScaleACLs []ACL         `json:"tailscaleAcls,omitempty"`

	// the extend settings of the application
	Settings map[string]string `json:"settings,omitempty"`

	UserSettings map[string]map[string]string `json:"userSettings,omitempty"`

	// Attachments contains app-level folder and physical-device selections.
	// Runtime status and display metadata are deliberately not persisted here.
	Attachments []Attachment `json:"attachments,omitempty"`

	// Credentials records what the installed manifest asks to read. Only
	// app-service writes it.
	Credentials *CredentialAccess `json:"credentials,omitempty"`
}

// CredentialAccess identifies the workload allowed to ask for credentials and
// what it may ask for. It does not grant access; each user consents separately.
type CredentialAccess struct {
	ServiceAccount string `json:"serviceAccount"`
	// Owner is the installing user from the install record. Unlike spec.owner
	// it does not come from labels the app can edit.
	Owner string `json:"owner"`
	// Installation is the UID of the app's namespace. It survives upgrades and
	// restarts but not a reinstall, so a consent given earlier can be told apart.
	Installation string `json:"installation"`
	// Shared means one instance serves every user, so each read names a user.
	Shared   bool                `json:"shared,omitempty"`
	Requests []CredentialRequest `json:"requests"`
}

type CredentialRequest struct {
	Name  string   `json:"name"`
	Kind  string   `json:"kind"`
	Sites []string `json:"sites,omitempty"`
	// Reason is keyed by locale.
	Reason map[string]string `json:"reason,omitempty"`
}

// Attachment binds one workload to a user-selected folder or physical device.
// Name is required only for folder attachments and becomes the final segment
// of /olares/attachments/<name>. Node is required only for physical devices
// and node-local external folders.
type Attachment struct {
	Workload    string   `json:"workload"`
	Type        string   `json:"type"`
	Ref         string   `json:"ref"`
	Node        string   `json:"node,omitempty"`
	Name        string   `json:"name,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

const (
	AttachmentPermissionAudioCapture  = "audio.capture"
	AttachmentPermissionAudioPlayback = "audio.playback"
)

type ACL struct {
	Action string   `json:"action,omitempty" yaml:"action,omitempty"`
	Src    []string `json:"src,omitempty" yaml:"src,omitempty"`
	Proto  string   `json:"proto" yaml:"proto"`
	Dst    []string `json:"dst" yaml:"dst"`
}

type TailScalePolicy struct {
	ACL           []ACL         `json:"acl,omitempty" yaml:"acl,omitempty"`
	AutoApprovers AutoApprovers `json:"autoApprovers,omitempty" yaml:"autoApprovers,omitempty"`
}

type AutoApprovers struct {
	Routes   map[string][]string `json:"routes,omitempty" yaml:"routes,omitempty"`
	ExitNode []string            `yaml:"exitNode,omitempty" yaml:"exitNode,omitempty"`
}

type TailScale struct {
	ACLs              []ACL    `json:"acls,omitempty" yaml:"acls"`
	SubRoutes         []string `json:"subRoutes,omitempty" yaml:"subRoutes"`
	AdvertiseExitNode string   `json:"advertiseExitNode,omitempty" yaml:"advertiseExitNode,omitempty"`
}

type EntranceState string

const (
	EntranceRunning  EntranceState = "running"
	EntranceNotReady EntranceState = "notReady"
	EntranceStopped  EntranceState = "stopped"
)

func (e EntranceState) String() string {
	return string(e)
}

// Entrance contains details for application entrance
type Entrance struct {
	Name string `yaml:"name" json:"name"`
	Host string `yaml:"host" json:"host"`
	Port int32  `yaml:"port" json:"port"`
	// Optional. if invisible=true.
	Icon string `yaml:"icon,omitempty" json:"icon,omitempty"`
	// Optional. if invisible=true.
	Title     string `yaml:"title" json:"title,omitempty"`
	AuthLevel string `yaml:"authLevel,omitempty" json:"authLevel,omitempty"`
	Invisible bool   `yaml:"invisible,omitempty" json:"invisible,omitempty"`
	URL       string `yaml:"url,omitempty" json:"url,omitempty"`

	// openMethod has three choices default, iframe, window
	// Optional. if invisible=true.
	OpenMethod string `yaml:"openMethod,omitempty" json:"openMethod,omitempty"`

	WindowPushState bool `yaml:"windowPushState,omitempty" json:"windowPushState,omitempty"`
	Skip            bool `yaml:"skip,omitempty" json:"skip,omitempty"`

	// Type is the entrance type from the Application CR. A "dev" entrance's
	// Host is the backing pod IP (written by proxylistener), and it is routed
	// straight to that IP as a STATIC cluster instead of a Kubernetes service
	// DNS name (see translator.buildAppVirtualHosts). It also gets a
	// `<appid>-<port>.<zone>` alias.
	Type string `yaml:"type,omitempty" json:"type,omitempty"`

	// Timeouts are optional idle/total overrides for this entrance.
	// When omitted, consumers use the platform catalog defaults.
	// Do not reuse options.apiTimeout.
	// +optional
	Timeouts *EntranceTimeouts `yaml:"timeouts,omitempty" json:"timeouts,omitempty"`

	// MaxBodySize is an optional upload size limit (Kubernetes quantity, e.g. "100Mi").
	// Consumers enforce the platform ceiling.
	// +optional
	MaxBodySize string `yaml:"maxBodySize,omitempty" json:"maxBodySize,omitempty"`
}

// EntranceTimeouts holds optional per-entrance timeout overrides.
// Bounds are enforced by app-service / timeoutprofile, not by this API package.
type EntranceTimeouts struct {
	// Idle is the no-byte idle limit (e.g. "900s"). Suggested bounds: [30s, 3600s].
	// +optional
	Idle *metav1.Duration `yaml:"idle,omitempty" json:"idle,omitempty"`
	// Total is the end-to-end response / stream deadline (e.g. "3600s").
	// Suggested bounds: [30s, 24h].
	// +optional
	Total *metav1.Duration `yaml:"total,omitempty" json:"total,omitempty"`
}

type ServicePort struct {
	Name string `json:"name" yaml:"name"`
	Host string `yaml:"host" json:"host"`
	Port int32  `yaml:"port" json:"port"`

	ExposePort int32 `yaml:"exposePort" json:"exposePort,omitempty"`

	// The protocol for this entrance. Supports "tcp" and "udp","".
	// Default is tcp/udp, "" mean tcp and udp.
	// +default="tcp/udp"
	// +optional
	Protocol          string `yaml:"protocol" json:"protocol,omitempty"`
	AddToTailscaleAcl bool   `yaml:"addToTailscaleAcl" json:"addToTailscaleAcl,omitempty"`
}

// ApplicationStatus defines the observed state of Application
type ApplicationStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// the state of the application: draft, submitted, passed, rejected, suspended, active
	State string `json:"state,omitempty"`
	// for downloading phase
	Progress   string       `json:"progress,omitempty"`
	UpdateTime *metav1.Time `json:"updateTime"`
	StatusTime *metav1.Time `json:"statusTime"`
	// StartedTime is the time that app first to running state
	StartedTime        *metav1.Time     `json:"startedTime,omitempty"`
	LastTransitionTime *metav1.Time     `json:"lastTransitionTime,omitempty"`
	EntranceStatuses   []EntranceStatus `json:"entranceStatuses,omitempty"`
}

type EntranceStatus struct {
	Name               string        `json:"name"`
	State              EntranceState `json:"state"`
	StatusTime         *metav1.Time  `json:"statusTime"`
	Reason             string        `json:"reason"`
	Message            string        `json:"message,omitempty"`
	LastTransitionTime *metav1.Time  `json:"lastTransitionTime,omitempty"`
}

//+genclient
//+genclient:nonNamespaced
//+kubebuilder:object:root=true
//+kubebuilder:subresource:status
//+kubebuilder:resource:scope=Cluster, shortName={app}, categories={all}
//+kubebuilder:printcolumn:JSONPath=.spec.name, name=application name, type=string
//+kubebuilder:printcolumn:JSONPath=.spec.namespace, name=namespace, type=string
//+kubebuilder:printcolumn:JSONPath=.status.state, name=state, type=string
//+kubebuilder:printcolumn:JSONPath=.metadata.creationTimestamp, name=age, type=date
//+k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// Application is the Schema for the applications API
type Application struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ApplicationSpec   `json:"spec,omitempty"`
	Status ApplicationStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// ApplicationList contains a list of Application
type ApplicationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Application `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Application{}, &ApplicationList{})
}

// AppResourceName return application name
func AppResourceName(name, namespace string) string {
	return fmt.Sprintf("%s-%s", namespace, name)
}
