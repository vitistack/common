package v1alpha3

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

// MachineSet is one node pool. The MachineSet controller creates it from
// KubernetesCluster.spec.nodePools, owned by the cluster, and creates, scales
// and rolls its Machines. Consumers don't write it.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:subresource:scale:specpath=.spec.replicas,statuspath=.status.replicas,selectorpath=.status.selector
// +kubebuilder:ac:generate=true
// +kubebuilder:resource:path=machinesets,scope=Namespaced,shortName=ms
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Cluster",type=string,JSONPath=`.spec.clusterName`
// +kubebuilder:printcolumn:name="Replicas",type=integer,JSONPath=`.status.replicas`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="Updated",type=integer,JSONPath=`.status.updatedReplicas`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type MachineSet struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MachineSetSpec   `json:"spec,omitempty"`
	Status MachineSetStatus `json:"status,omitempty"`
}

// MachineSetList contains a list of MachineSet.
// +kubebuilder:object:root=true
type MachineSetList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []MachineSet `json:"items"`
}

// MachineSetSpec is the desired pool.
type MachineSetSpec struct {
	// ClusterName is the KubernetesCluster the pool belongs to.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="clusterName is immutable"
	ClusterName string `json:"clusterName"`
	// Replicas is copied from the cluster for a fixed pool. For an
	// autoscaled pool the autoscaler owns it through /scale.
	// +optional
	// +kubebuilder:validation:Minimum=0
	Replicas *int32 `json:"replicas,omitempty"`
	// +optional
	Autoscaling *Autoscaling `json:"autoscaling,omitempty"`
	// Selector matches the pool's Machines.
	Selector metav1.LabelSelector `json:"selector"`
	// Template is what Machines are created from. Its hash labels each
	// Machine; a changed template rolls the pool.
	Template MachineTemplate `json:"template"`
	// +optional
	// +kubebuilder:default={maxSurge: 1, maxUnavailable: 0}
	Strategy RolloutStrategy `json:"strategy,omitzero"`
}

// MachineTemplate is what each Machine of a pool is built from.
type MachineTemplate struct {
	// +kubebuilder:validation:MinLength=1
	MachineClass string `json:"machineClass"`
	// Version is the Kubernetes version.
	// +optional
	Version string `json:"version,omitempty"`
	// OSVersion is the node OS version.
	// +optional
	OSVersion string `json:"osVersion,omitempty"`
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
	// +optional
	Taints []corev1.Taint `json:"taints,omitempty"`
	// BootstrapTemplateRef is the bootstrap provider's template the
	// Machine's bootstrap config is created from.
	BootstrapTemplateRef ObjectReference `json:"bootstrapTemplateRef"`
}

// RolloutStrategy bounds how many Machines a rollout adds or takes away.
type RolloutStrategy struct {
	// MaxSurge is how many Machines may exist above the desired count.
	// +optional
	// +kubebuilder:default=1
	// +kubebuilder:validation:XIntOrString
	MaxSurge *intstr.IntOrString `json:"maxSurge,omitempty"`
	// MaxUnavailable is how many Machines may be unavailable below the
	// desired count.
	// +optional
	// +kubebuilder:default=0
	// +kubebuilder:validation:XIntOrString
	MaxUnavailable *intstr.IntOrString `json:"maxUnavailable,omitempty"`
}

// MachineSetStatus is the observed pool.
type MachineSetStatus struct {
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	Replicas int32 `json:"replicas,omitempty"`
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`
	// UpdatedReplicas counts Machines built from the current template.
	// +optional
	UpdatedReplicas int32 `json:"updatedReplicas,omitempty"`
	// Selector is spec.selector in string form, for /scale.
	// +optional
	Selector string `json:"selector,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}
