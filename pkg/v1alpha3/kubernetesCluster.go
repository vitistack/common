package v1alpha3

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// KubernetesCluster is the only resource consumers write. Every field except
// a pool's name has a default from the cluster's KubernetesClusterClass, set
// by the admission webhook of the class's provider.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:ac:generate=true
// +kubebuilder:resource:path=kubernetesclusters,scope=Namespaced,shortName=kc
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Class",type=string,JSONPath=`.spec.className`
// +kubebuilder:printcolumn:name="Version",type=string,JSONPath=`.status.version`
// +kubebuilder:printcolumn:name="OS",type=string,JSONPath=`.status.osVersion`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Reason",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].reason`,priority=1
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type KubernetesCluster struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KubernetesClusterSpec   `json:"spec,omitempty"`
	Status KubernetesClusterStatus `json:"status,omitempty"`
}

// KubernetesClusterList contains a list of KubernetesCluster.
// +kubebuilder:object:root=true
type KubernetesClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KubernetesCluster `json:"items"`
}

// KubernetesClusterSpec is the desired cluster. It holds no provider settings.
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.className) || (has(self.className) && self.className == oldSelf.className)",message="className is immutable"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.network) || (has(self.network) && self.network == oldSelf.network)",message="network is immutable"
type KubernetesClusterSpec struct {
	// ClassName is the KubernetesClusterClass. Its CRD default is set at
	// install time.
	// +optional
	ClassName string `json:"className,omitempty"`
	// Version is the Kubernetes version. Raise it to upgrade.
	// +optional
	Version string `json:"version,omitempty"`
	// OSVersion is the node OS version, opaque to everyone but the cluster
	// provider, e.g. "v1.14.2" for Talos.
	// +optional
	OSVersion string `json:"osVersion,omitempty"`
	// Paused stops every controller from acting on the cluster.
	// +optional
	Paused bool `json:"paused,omitempty"`
	// +optional
	ControlPlane *ControlPlaneSpec `json:"controlPlane,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=name
	NodePools []NodePool `json:"nodePools,omitempty"`
	// +optional
	Network *ClusterNetwork `json:"network,omitempty"`
}

// ControlPlaneSpec is the size and machine class of the control plane.
type ControlPlaneSpec struct {
	// +optional
	// +kubebuilder:validation:Enum=1;3;5
	Replicas *int32 `json:"replicas,omitempty"`
	// +optional
	MachineClass string `json:"machineClass,omitempty"`
}

// NodePool is a group of identical workers. Either replicas or autoscaling
// sets its size.
// +kubebuilder:validation:XValidation:rule="!(has(self.replicas) && has(self.autoscaling))",message="set replicas or autoscaling, not both"
type NodePool struct {
	// Name identifies the pool and is immutable.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	Name string `json:"name"`
	// +optional
	// +kubebuilder:validation:Minimum=0
	Replicas *int32 `json:"replicas,omitempty"`
	// Autoscaling hands the pool's size to the cluster autoscaler.
	// +optional
	Autoscaling *Autoscaling `json:"autoscaling,omitempty"`
	// +optional
	MachineClass string `json:"machineClass,omitempty"`
	// Labels are set on the pool's Kubernetes Nodes.
	// +optional
	Labels map[string]string `json:"labels,omitempty"`
	// Taints are set on the pool's Kubernetes Nodes.
	// +optional
	Taints []corev1.Taint `json:"taints,omitempty"`
	// Version pins the pool's Kubernetes version, e.g. for a canary.
	// +optional
	Version string `json:"version,omitempty"`
	// OSVersion pins the pool's OS version, e.g. for a canary.
	// +optional
	OSVersion string `json:"osVersion,omitempty"`
}

// ClusterNetwork is the cluster's network. It is immutable.
type ClusterNetwork struct {
	// NetworkNamespace is the NetworkNamespace in the cluster's namespace.
	// +optional
	NetworkNamespace string `json:"networkNamespace,omitempty"`
	// Pods are the pod CIDRs.
	// +optional
	Pods []string `json:"pods,omitempty"`
	// Services are the service CIDRs.
	// +optional
	Services []string `json:"services,omitempty"`
}

// KubernetesClusterStatus is the observed cluster. Controllers act on
// conditions; the other fields are for display.
type KubernetesClusterStatus struct {
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// Version is the lowest Kubernetes version on the control plane.
	// +optional
	Version string `json:"version,omitempty"`
	// OSVersion is the lowest OS version on the control plane.
	// +optional
	OSVersion string `json:"osVersion,omitempty"`
	// +optional
	Endpoint *APIEndpoint `json:"endpoint,omitempty"`
	// KubeconfigSecretName is the Secret holding the admin kubeconfig.
	// +optional
	KubeconfigSecretName string `json:"kubeconfigSecretName,omitempty"`
	// +optional
	ControlPlane *ReplicaStatus `json:"controlPlane,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=name
	NodePools []NodePoolStatus `json:"nodePools,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// Legacy holds the v1alpha1 status of a cluster not yet adopted by a
	// v1alpha3 controller, so v1alpha1 status writes survive conversion. Only
	// the conversion webhook reads it; it is removed together with v1alpha1.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Schemaless
	// +kubebuilder:validation:Type=object
	Legacy *runtime.RawExtension `json:"legacy,omitempty"`
}

// APIEndpoint is where the Kubernetes API server is reached.
type APIEndpoint struct {
	Host string `json:"host"`
	Port int32  `json:"port"`
}

// ReplicaStatus counts a group of Machines.
type ReplicaStatus struct {
	Replicas      int32 `json:"replicas"`
	ReadyReplicas int32 `json:"readyReplicas"`
}

// NodePoolStatus is the observed size of a pool and its MachineSet.
type NodePoolStatus struct {
	Name          string `json:"name"`
	MachineSet    string `json:"machineSet,omitempty"`
	Replicas      int32  `json:"replicas"`
	ReadyReplicas int32  `json:"readyReplicas"`
}
