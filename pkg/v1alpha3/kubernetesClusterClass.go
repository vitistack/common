package v1alpha3

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// KubernetesClusterClass selects a cluster's providers and holds the defaults
// for new clusters. Platform admins write it.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:ac:generate=true
// +kubebuilder:resource:path=kubernetesclusterclasses,scope=Cluster,shortName=kcc
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Provider",type=string,JSONPath=`.spec.clusterProvider.controllerName`
// +kubebuilder:printcolumn:name="Accepted",type=string,JSONPath=`.status.conditions[?(@.type=="Accepted")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
type KubernetesClusterClass struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KubernetesClusterClassSpec   `json:"spec,omitempty"`
	Status KubernetesClusterClassStatus `json:"status,omitempty"`
}

// KubernetesClusterClassList contains a list of KubernetesClusterClass.
// +kubebuilder:object:root=true
type KubernetesClusterClassList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KubernetesClusterClass `json:"items"`
}

// KubernetesClusterClassSpec is the class's providers and defaults.
type KubernetesClusterClassSpec struct {
	ClusterProvider ClusterProvider `json:"clusterProvider"`
	// Bootstrap is absent for managed services, which have no Machines.
	// +optional
	Bootstrap *ClassBootstrap `json:"bootstrap,omitempty"`
	// AllowedNamespaces limits which namespaces may use the class. Empty
	// allows all.
	// +optional
	AllowedNamespaces *metav1.LabelSelector `json:"allowedNamespaces,omitempty"`
	// +optional
	Defaults ClusterDefaults `json:"defaults,omitzero"`
}

// ClusterProvider is the controller responsible for the class's clusters.
type ClusterProvider struct {
	// ControllerName is e.g. talos.vitistack.io/cluster.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="controllerName is immutable"
	ControllerName string `json:"controllerName"`
	// ProviderRef is the KubernetesProvider registration.
	// +optional
	ProviderRef *ProviderReference `json:"providerRef,omitempty"`
	// ParametersRef is the provider's own settings for the class.
	// +optional
	ParametersRef *ObjectReference `json:"parametersRef,omitempty"`
}

// ProviderReference names a cluster-scoped provider registration.
type ProviderReference struct {
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
}

// ClassBootstrap holds the bootstrap templates per role.
type ClassBootstrap struct {
	// +optional
	ControlPlane *BootstrapTemplate `json:"controlPlane,omitempty"`
	// +optional
	Workers *BootstrapTemplate `json:"workers,omitempty"`
}

// BootstrapTemplate points at a bootstrap provider's template.
type BootstrapTemplate struct {
	TemplateRef ObjectReference `json:"templateRef"`
}

// ClusterDefaults are copied into a new cluster's empty fields.
type ClusterDefaults struct {
	// +optional
	Version string `json:"version,omitempty"`
	// +optional
	OSVersion string `json:"osVersion,omitempty"`
	// +optional
	ControlPlane *ControlPlaneSpec `json:"controlPlane,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=name
	NodePools []NodePool `json:"nodePools,omitempty"`
	// +optional
	Network *ClusterNetwork `json:"network,omitempty"`
}

// KubernetesClusterClassStatus is the observed class.
type KubernetesClusterClassStatus struct {
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// Conditions: Accepted by the cluster provider, InPlaceUpdates by the
	// bootstrap provider.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}
