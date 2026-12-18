package v1alpha1_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"k8s.io/apimachinery/pkg/api/equality"

	"github.com/vitistack/common/internal/nnconversion"
	v1alpha1 "github.com/vitistack/common/pkg/v1alpha1"
	v1alpha3 "github.com/vitistack/common/pkg/v1alpha3"
)

func TestMachineHubRoundTrip(t *testing.T) {
	f := clusterFiller(3)
	for i := range 2000 {
		hub := &v1alpha3.Machine{}
		f.Fill(hub)
		hub.Status.Legacy = randomLegacy(t, f, &v1alpha1.MachineStatus{})

		sp := &v1alpha1.Machine{}
		if err := sp.ConvertFrom(hub.DeepCopy()); err != nil {
			t.Fatalf("iteration %d: ConvertFrom: %v", i, err)
		}
		got := &v1alpha3.Machine{}
		if err := sp.ConvertTo(got); err != nil {
			t.Fatalf("iteration %d: ConvertTo: %v", i, err)
		}
		dropAnnotation(&got.ObjectMeta, nnconversion.V1alpha1DataAnnotation)
		if !equality.Semantic.DeepEqual(hub, got) {
			t.Fatalf("iteration %d: round trip changed the hub (-want +got):\n%s", i, cmp.Diff(hub, got))
		}
	}
}

func TestMachineSpokeRoundTrip(t *testing.T) {
	f := clusterFiller(4)
	for i := range 2000 {
		sp := &v1alpha1.Machine{}
		f.Fill(sp)
		canonical(t, &sp.Status)

		hub := &v1alpha3.Machine{}
		if err := sp.DeepCopy().ConvertTo(hub); err != nil {
			t.Fatalf("iteration %d: ConvertTo: %v", i, err)
		}
		got := &v1alpha1.Machine{}
		if err := got.ConvertFrom(hub); err != nil {
			t.Fatalf("iteration %d: ConvertFrom: %v", i, err)
		}
		dropAnnotation(&got.ObjectMeta, nnconversion.HubDataAnnotation)
		if !equality.Semantic.DeepEqual(sp, got) {
			t.Fatalf("iteration %d: round trip changed the spoke (-want +got):\n%s", i, cmp.Diff(sp, got))
		}
	}
}

func TestMachineClassMapping(t *testing.T) {
	sp := &v1alpha1.Machine{Spec: v1alpha1.MachineSpec{MachineClass: "medium"}}
	hub := &v1alpha3.Machine{}
	if err := sp.ConvertTo(hub); err != nil {
		t.Fatal(err)
	}
	if hub.Spec.ClassName != "medium" {
		t.Errorf("className = %q, want medium", hub.Spec.ClassName)
	}

	hub.Spec.ClassName = "large"
	got := &v1alpha1.Machine{}
	if err := got.ConvertFrom(hub); err != nil {
		t.Fatal(err)
	}
	if got.Spec.MachineClass != "large" {
		t.Errorf("machineClass = %q, want large", got.Spec.MachineClass)
	}
}

func TestMachineStatusWriteSurvivesWithoutAnnotations(t *testing.T) {
	sp := &v1alpha1.Machine{Status: v1alpha1.MachineStatus{Phase: "Running", Provider: "kubevirt"}}
	hub := &v1alpha3.Machine{}
	if err := sp.ConvertTo(hub); err != nil {
		t.Fatal(err)
	}
	hub.Annotations = nil

	got := &v1alpha1.Machine{}
	if err := got.ConvertFrom(hub); err != nil {
		t.Fatal(err)
	}
	if got.Status.Phase != "Running" || got.Status.Provider != "kubevirt" {
		t.Errorf("status = %+v, want phase Running, provider kubevirt", got.Status)
	}
}

func TestMachineHubAnnotationOmitsLegacy(t *testing.T) {
	sp := &v1alpha1.Machine{Status: v1alpha1.MachineStatus{Phase: "Running"}}
	hub := &v1alpha3.Machine{}
	if err := sp.ConvertTo(hub); err != nil {
		t.Fatal(err)
	}
	got := &v1alpha1.Machine{}
	if err := got.ConvertFrom(hub); err != nil {
		t.Fatal(err)
	}
	if a := got.Annotations[nnconversion.HubDataAnnotation]; strings.Contains(a, "legacy") {
		t.Errorf("hub annotation = %s, want no legacy", a)
	}
}
