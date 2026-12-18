package v1alpha3

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// Machine is one VM or host. Its spec is immutable: a changed Machine is
// replaced. Each status field and condition has one writer: the machine
// provider, the bootstrap provider or the cluster provider.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:ac:generate=true
// +kubebuilder:resource:path=machines,scope=Namespaced,shortName=m
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Class",type=string,JSONPath=`.spec.className`
// +kubebuilder:printcolumn:name="Node",type=string,JSONPath=`.status.nodeRef.name`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].reason`,priority=1
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type Machine struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MachineSpec   `json:"spec,omitempty"`
	Status MachineStatus `json:"status,omitempty"`
}

// MachineList contains a list of Machine.
// +kubebuilder:object:root=true
type MachineList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Machine `json:"items"`
}

// MachineSpec is the desired Machine.
// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec is immutable"
type MachineSpec struct {
	// ClassName is the MachineClass.
	// +optional
	ClassName string `json:"className,omitempty"`
	// +optional
	Bootstrap *Bootstrap `json:"bootstrap,omitempty"`
}

// Bootstrap points at the bootstrap provider's config for the Machine.
type Bootstrap struct {
	ConfigRef ObjectReference `json:"configRef"`
}

// MachineStatus is the observed Machine.
type MachineStatus struct {
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// ProviderID is the machine provider's ID for the VM or host.
	// +optional
	ProviderID string `json:"providerID,omitempty"`
	// +optional
	Addresses []MachineAddress `json:"addresses,omitempty"`
	// +optional
	Hardware *Hardware `json:"hardware,omitempty"`
	// NodeRef is the Kubernetes Node, set by the cluster provider.
	// +optional
	NodeRef *NodeReference `json:"nodeRef,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// Legacy holds the v1alpha1 status of a Machine of a cluster not yet adopted by a
	// v1alpha3 controller, so v1alpha1 status writes survive conversion. Only
	// the conversion webhook reads it; it is removed together with v1alpha1.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Schemaless
	// +kubebuilder:validation:Type=object
	Legacy *runtime.RawExtension `json:"legacy,omitempty"`
}

// MachineAddressType is the kind of a Machine address.
// +kubebuilder:validation:Enum=InternalIP;ExternalIP;Hostname
type MachineAddressType string

// Machine address types.
const (
	MachineAddressInternalIP MachineAddressType = "InternalIP"
	MachineAddressExternalIP MachineAddressType = "ExternalIP"
	MachineAddressHostname   MachineAddressType = "Hostname"
)

// MachineAddress is one address of a Machine.
type MachineAddress struct {
	Type    MachineAddressType `json:"type"`
	Address string             `json:"address"`
}

// Hardware is what the machine provider reports about the VM or host.
type Hardware struct {
	// Interfaces are identified by MAC; their names depend on the OS image.
	// The first is the primary interface.
	// +optional
	Interfaces []HardwareInterface `json:"interfaces,omitempty"`
	// +optional
	Disks []HardwareDisk `json:"disks,omitempty"`
}

// HardwareInterface is one network interface.
type HardwareInterface struct {
	MAC string `json:"mac"`
}

// HardwareDisk is one disk.
type HardwareDisk struct {
	Path string `json:"path"`
	// +optional
	SizeBytes int64 `json:"sizeBytes,omitempty"`
}

// NodeReference names a Kubernetes Node in the workload cluster.
type NodeReference struct {
	Name string `json:"name"`
}
