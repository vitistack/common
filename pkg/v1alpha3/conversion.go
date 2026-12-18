package v1alpha3

// Hub marks v1alpha3 as the conversion hub for KubernetesCluster. Every other
// served version converts to and from this one.
func (*KubernetesCluster) Hub() {}

// Hub marks v1alpha3 as the conversion hub for Machine.
func (*Machine) Hub() {}
