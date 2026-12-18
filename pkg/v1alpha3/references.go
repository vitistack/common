package v1alpha3

// ObjectReference names an object of any group and kind, e.g. a provider's
// parameters or bootstrap template. Namespaced objects are looked up in the
// referrer's namespace.
type ObjectReference struct {
	// Group is the API group of the referenced object, e.g. talos.vitistack.io.
	// +kubebuilder:validation:MinLength=1
	Group string `json:"group"`
	// Kind is the kind of the referenced object.
	// +kubebuilder:validation:MinLength=1
	Kind string `json:"kind"`
	// Name is the name of the referenced object.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
}

// Autoscaling bounds a pool whose size the cluster autoscaler owns.
// +kubebuilder:validation:XValidation:rule="self.minReplicas <= self.maxReplicas",message="minReplicas must not exceed maxReplicas"
type Autoscaling struct {
	// +kubebuilder:validation:Minimum=0
	MinReplicas int32 `json:"minReplicas"`
	// +kubebuilder:validation:Minimum=1
	MaxReplicas int32 `json:"maxReplicas"`
}
