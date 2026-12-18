/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package v1alpha3 contains API Schema definitions for the vitistack.io v1alpha3 API group.
// +kubebuilder:object:generate=true
// +groupName=vitistack.io
// +kubebuilder:ac:generate=true
package v1alpha3

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var (
	// GroupVersion is group version used to register these objects.
	GroupVersion = schema.GroupVersion{Group: "vitistack.io", Version: "v1alpha3"}

	// SchemeGroupVersion is the group version used by generated apply configurations.
	SchemeGroupVersion = GroupVersion

	// SchemeBuilder is used to add go types to the GroupVersionKind scheme.
	SchemeBuilder = runtime.NewSchemeBuilder(addKnownTypes)

	// AddToScheme adds the types in this group-version to the given scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)

func addKnownTypes(s *runtime.Scheme) error {
	s.AddKnownTypes(GroupVersion,
		&NetworkNamespace{},
		&NetworkNamespaceList{},
		&KubernetesCluster{},
		&KubernetesClusterList{},
		&KubernetesClusterClass{},
		&KubernetesClusterClassList{},
		&MachineSet{},
		&MachineSetList{},
		&Machine{},
		&MachineList{},
	)
	// Register the metav1 meta types (ListOptions, GetOptions, DeleteOptions,
	// WatchEvent, ...) for this group-version. Without this, client-go cannot
	// build List/Watch requests and fails with:
	//   no kind "ListOptions" is registered for version "vitistack.io/v1alpha3"
	metav1.AddToGroupVersion(s, GroupVersion)
	return nil
}
