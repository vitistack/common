package v1alpha1_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/randfill"

	"github.com/vitistack/common/internal/nnconversion"
	v1alpha1 "github.com/vitistack/common/pkg/v1alpha1"
	v1alpha3 "github.com/vitistack/common/pkg/v1alpha3"
)

func TestKubernetesClusterHubRoundTrip(t *testing.T) {
	f := clusterFiller(1)
	for i := range 2000 {
		hub := &v1alpha3.KubernetesCluster{}
		f.Fill(hub)
		hub.Status.Legacy = randomLegacy(t, f, &v1alpha1.KubernetesClusterStatus{})

		sp := &v1alpha1.KubernetesCluster{}
		if err := sp.ConvertFrom(hub.DeepCopy()); err != nil {
			t.Fatalf("iteration %d: ConvertFrom: %v", i, err)
		}
		got := &v1alpha3.KubernetesCluster{}
		if err := sp.ConvertTo(got); err != nil {
			t.Fatalf("iteration %d: ConvertTo: %v", i, err)
		}
		dropAnnotation(&got.ObjectMeta, nnconversion.V1alpha1DataAnnotation)
		if !equality.Semantic.DeepEqual(hub, got) {
			t.Fatalf("iteration %d: round trip changed the hub (-want +got):\n%s", i, cmp.Diff(hub, got))
		}
	}
}

func TestKubernetesClusterSpokeRoundTrip(t *testing.T) {
	f := clusterFiller(2)
	for i := range 2000 {
		sp := &v1alpha1.KubernetesCluster{}
		f.Fill(sp)
		uniquePoolNames(sp.Spec.Topology.Workers.NodePools)
		canonical(t, &sp.Status)

		hub := &v1alpha3.KubernetesCluster{}
		if err := sp.DeepCopy().ConvertTo(hub); err != nil {
			t.Fatalf("iteration %d: ConvertTo: %v", i, err)
		}
		got := &v1alpha1.KubernetesCluster{}
		if err := got.ConvertFrom(hub); err != nil {
			t.Fatalf("iteration %d: ConvertFrom: %v", i, err)
		}
		dropAnnotation(&got.ObjectMeta, nnconversion.HubDataAnnotation)
		if !equality.Semantic.DeepEqual(sp, got) {
			t.Fatalf("iteration %d: round trip changed the spoke (-want +got):\n%s", i, cmp.Diff(sp, got))
		}
	}
}

func TestKubernetesClusterToHub(t *testing.T) {
	sp := &v1alpha1.KubernetesCluster{
		ObjectMeta: metav1.ObjectMeta{Name: "c1"},
		Spec: v1alpha1.KubernetesClusterSpec{
			Cluster: v1alpha1.KubernetesClusterSpecData{ClusterId: "d-c1", NetworkNamespaceName: "nn"},
			Topology: v1alpha1.KubernetesClusterSpecTopology{
				Version:      "1.34.1",
				ControlPlane: v1alpha1.KubernetesClusterSpecControlPlane{Replicas: 3, Version: "1.34.1", MachineClass: "large"},
				Workers: v1alpha1.KubernetesClusterWorkers{NodePools: []v1alpha1.KubernetesClusterNodePool{
					{
						Name: "fixed", Replicas: 2, MachineClass: "medium", Version: "1.34.1",
						Metadata: v1alpha1.KubernetesClusterSpecMetadataDetails{Labels: map[string]string{"a": "b"}},
						Taint:    []v1alpha1.KubernetesClusterTaint{{Key: "k", Value: "v", Effect: "NoSchedule"}},
					},
					{
						Name: "auto", Replicas: 4, MachineClass: "small", Version: "1.33.5",
						Autoscaling: v1alpha1.KubernetesClusterAutoscalingSpec{
							KubernetesClusterAutoscalingConfig: v1alpha1.KubernetesClusterAutoscalingConfig{Enabled: true, MinReplicas: 1, MaxReplicas: 5},
						},
					},
				}},
			},
		},
		Status: v1alpha1.KubernetesClusterStatus{Phase: "Ready", Workers: 6},
	}

	hub := &v1alpha3.KubernetesCluster{}
	if err := sp.ConvertTo(hub); err != nil {
		t.Fatal(err)
	}

	want := v1alpha3.KubernetesClusterSpec{
		Version:      "1.34.1",
		ControlPlane: &v1alpha3.ControlPlaneSpec{Replicas: new(int32(3)), MachineClass: "large"},
		Network:      &v1alpha3.ClusterNetwork{NetworkNamespace: "nn"},
		NodePools: []v1alpha3.NodePool{
			{
				Name: "fixed", Replicas: new(int32(2)), MachineClass: "medium",
				Labels: map[string]string{"a": "b"},
				Taints: []corev1.Taint{{Key: "k", Value: "v", Effect: corev1.TaintEffectNoSchedule}},
			},
			{
				Name: "auto", MachineClass: "small", Version: "1.33.5",
				Autoscaling: &v1alpha3.Autoscaling{MinReplicas: 1, MaxReplicas: 5},
			},
		},
	}
	if diff := cmp.Diff(want, hub.Spec); diff != "" {
		t.Errorf("spec (-want +got):\n%s", diff)
	}
	var legacy v1alpha1.KubernetesClusterStatus
	if err := json.Unmarshal(hub.Status.Legacy.Raw, &legacy); err != nil {
		t.Fatalf("status.legacy: %v", err)
	}
	if legacy.Phase != "Ready" || legacy.Workers != 6 {
		t.Errorf("status.legacy = %+v, want the v1alpha1 status", legacy)
	}
}

// A v1alpha3 writer edits a cluster first written through v1alpha1: the
// v1alpha1 view shows the edits and keeps its own fields.
func TestKubernetesClusterHubEdit(t *testing.T) {
	sp := &v1alpha1.KubernetesCluster{
		Spec: v1alpha1.KubernetesClusterSpec{
			Cluster: v1alpha1.KubernetesClusterSpecData{ClusterId: "d-c1"},
			Topology: v1alpha1.KubernetesClusterSpecTopology{
				Version:      "1.34.1",
				ControlPlane: v1alpha1.KubernetesClusterSpecControlPlane{Replicas: 3, Version: "1.34.1"},
				Workers: v1alpha1.KubernetesClusterWorkers{NodePools: []v1alpha1.KubernetesClusterNodePool{
					{Name: "follows", Replicas: 2, Version: "1.34.1", Architecture: "amd64"},
					{Name: "pinned", Replicas: 1, Version: "1.33.5"},
					{Name: "removed", Replicas: 1, Version: "1.34.1"},
				}},
			},
		},
	}
	hub := &v1alpha3.KubernetesCluster{}
	if err := sp.ConvertTo(hub); err != nil {
		t.Fatal(err)
	}

	hub.Spec.Version = "1.35.0"
	hub.Spec.NodePools = hub.Spec.NodePools[:2]
	hub.Spec.NodePools = append(hub.Spec.NodePools, v1alpha3.NodePool{Name: "new", Replicas: new(int32(1))})

	got := &v1alpha1.KubernetesCluster{}
	if err := got.ConvertFrom(hub); err != nil {
		t.Fatal(err)
	}
	if got.Spec.Cluster.ClusterId != "d-c1" {
		t.Errorf("clusterId = %q, want the stashed d-c1", got.Spec.Cluster.ClusterId)
	}
	if v := got.Spec.Topology.ControlPlane.Version; v != "1.35.0" {
		t.Errorf("control plane version = %q, want it to follow the cluster to 1.35.0", v)
	}
	versions := map[string]string{}
	for _, p := range got.Spec.Topology.Workers.NodePools {
		versions[p.Name] = p.Version
	}
	wantVersions := map[string]string{"follows": "1.35.0", "pinned": "1.33.5", "new": "1.35.0"}
	if diff := cmp.Diff(wantVersions, versions); diff != "" {
		t.Errorf("pool versions (-want +got):\n%s", diff)
	}
	if a := got.Spec.Topology.Workers.NodePools[0].Architecture; a != "amd64" {
		t.Errorf("architecture = %q, want the stashed amd64", a)
	}
}

// A v1alpha1 status write must land in status.legacy: the API server keeps
// the old metadata on /status writes, so an annotation stash would be lost.
func TestKubernetesClusterStatusWriteSurvivesWithoutAnnotations(t *testing.T) {
	sp := &v1alpha1.KubernetesCluster{Status: v1alpha1.KubernetesClusterStatus{Phase: "Ready", Message: "ok"}}
	hub := &v1alpha3.KubernetesCluster{}
	if err := sp.ConvertTo(hub); err != nil {
		t.Fatal(err)
	}
	hub.Annotations = nil

	got := &v1alpha1.KubernetesCluster{}
	if err := got.ConvertFrom(hub); err != nil {
		t.Fatal(err)
	}
	if got.Status.Phase != "Ready" || got.Status.Message != "ok" {
		t.Errorf("status = %+v, want phase Ready, message ok", got.Status)
	}
}

// The v1alpha1 status already is the object's status; storing status.legacy
// in the hub annotation too would only double its size.
func TestKubernetesClusterHubAnnotationOmitsLegacy(t *testing.T) {
	sp := &v1alpha1.KubernetesCluster{Status: v1alpha1.KubernetesClusterStatus{Phase: "Ready"}}
	hub := &v1alpha3.KubernetesCluster{}
	if err := sp.ConvertTo(hub); err != nil {
		t.Fatal(err)
	}
	got := &v1alpha1.KubernetesCluster{}
	if err := got.ConvertFrom(hub); err != nil {
		t.Fatal(err)
	}
	if a := got.Annotations[nnconversion.HubDataAnnotation]; strings.Contains(a, "legacy") {
		t.Errorf("hub annotation = %s, want no legacy", a)
	}
}

func clusterFiller(seed int64) *randfill.Filler {
	return randfill.NewWithSeed(seed).NilChance(0.3).NumElements(0, 3).Funcs(
		func(*metav1.TypeMeta, randfill.Continue) {},
		func(m *metav1.ObjectMeta, c randfill.Continue) {
			m.Name = c.String(10)
			c.Fill(&m.Annotations)
		},
		func(tm *metav1.Time, c randfill.Continue) {
			*tm = metav1.NewTime(time.Unix(c.Int63n(1<<31), 0))
		},
		func(q *resource.Quantity, c randfill.Continue) {
			*q = *resource.NewQuantity(c.Int63n(1000), resource.DecimalSI)
		},
		func(i *int, c randfill.Continue) { *i = c.Intn(10) },
		func(i *int32, c randfill.Continue) { *i = int32(c.Intn(10)) },
		func(r *runtime.RawExtension, c randfill.Continue) {},
		func(pools *[]v1alpha3.NodePool, c randfill.Continue) {
			*pools = nil
			for i := range c.Intn(4) {
				var p v1alpha3.NodePool
				c.FillNoCustom(&p)
				p.Name = fmt.Sprintf("pool-%d", i)
				if p.Replicas != nil && p.Autoscaling != nil {
					p.Replicas = nil
				}
				*pools = append(*pools, p)
			}
		},
	)
}

// randomLegacy returns nil or a non-zero v1alpha1 status in the form the
// conversion writes, since status.legacy only ever holds that.
func randomLegacy[T any](t *testing.T, f *randfill.Filler, status *T) *runtime.RawExtension {
	t.Helper()
	var zero T
	f.Fill(status)
	if equality.Semantic.DeepEqual(*status, zero) {
		return nil
	}
	canonical(t, status)
	raw, err := json.Marshal(status)
	if err != nil {
		t.Fatal(err)
	}
	return &runtime.RawExtension{Raw: raw}
}

// canonical puts v through JSON once, the form it has after any API round trip.
func canonical[T any](t *testing.T, v *T) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	*v = out
}

func uniquePoolNames(pools []v1alpha1.KubernetesClusterNodePool) {
	for i := range pools {
		pools[i].Name = fmt.Sprintf("pool-%d", i)
	}
}

func dropAnnotation(m *metav1.ObjectMeta, key string) {
	delete(m.Annotations, key)
	if len(m.Annotations) == 0 {
		m.Annotations = nil
	}
}
