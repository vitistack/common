package v1alpha1

import (
	"fmt"

	"sigs.k8s.io/controller-runtime/pkg/conversion"

	"github.com/vitistack/common/internal/nnconversion"
	v1alpha3 "github.com/vitistack/common/pkg/v1alpha3"
)

// Machine conversion follows KubernetesCluster: spec.machineClass maps to
// spec.className, the rest of each spec is stashed on the other side, and the
// whole v1alpha1 status lives in the hub's status.legacy.

// machineHubData is the hub's spec and status, stashed on the spoke.
// +kubebuilder:object:generate=false
type machineHubData struct {
	Spec   v1alpha3.MachineSpec   `json:"spec,omitzero"`
	Status v1alpha3.MachineStatus `json:"status,omitzero"`
}

var _ conversion.Convertible = &Machine{}

// ConvertTo converts this Machine to the hub version (v1alpha3).
func (src *Machine) ConvertTo(dstRaw conversion.Hub) error {
	dst, ok := dstRaw.(*v1alpha3.Machine)
	if !ok {
		return fmt.Errorf("unsupported hub type %T", dstRaw)
	}
	dst.ObjectMeta = *src.ObjectMeta.DeepCopy()
	var hub machineHubData
	if err := nnconversion.Take(&dst.ObjectMeta, nnconversion.HubDataAnnotation, &hub); err != nil {
		return err
	}

	dst.Spec = hub.Spec
	dst.Spec.ClassName = src.Spec.MachineClass
	dst.Status = hub.Status
	legacy, err := toLegacy(src.Status)
	if err != nil {
		return err
	}
	dst.Status.Legacy = legacy
	return nnconversion.Put(&dst.ObjectMeta, nnconversion.V1alpha1DataAnnotation, src.Spec)
}

// ConvertFrom converts the hub version (v1alpha3) to this Machine.
func (dst *Machine) ConvertFrom(srcRaw conversion.Hub) error {
	src, ok := srcRaw.(*v1alpha3.Machine)
	if !ok {
		return fmt.Errorf("unsupported hub type %T", srcRaw)
	}
	dst.ObjectMeta = *src.ObjectMeta.DeepCopy()
	var spoke MachineSpec
	if err := nnconversion.Take(&dst.ObjectMeta, nnconversion.V1alpha1DataAnnotation, &spoke); err != nil {
		return err
	}

	dst.Spec = spoke
	dst.Spec.MachineClass = src.Spec.ClassName
	dst.Status = MachineStatus{}
	if err := fromLegacy(src.Status.Legacy, &dst.Status); err != nil {
		return err
	}
	hub := machineHubData{Spec: src.Spec, Status: src.Status}
	hub.Status.Legacy = nil
	return nnconversion.Put(&dst.ObjectMeta, nnconversion.HubDataAnnotation, hub)
}
