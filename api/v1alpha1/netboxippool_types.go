/*
Copyright 2026 colonel-byte.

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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Prefix",type=string,JSONPath=`.status.cidr`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Free",type=integer,JSONPath=`.status.capacity.available`

// NetBoxIPPool is a namespaced pool backed by a NetBox Prefix.
type NetBoxIPPool struct {
	metav1.TypeMeta `json:",inline"`

	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of NetBoxIPPool
	// +required
	Spec NetBoxPoolSpec `json:"spec"`

	// status defines the observed state of NetBoxIPPool
	// +optional
	Status NetBoxPoolStatus `json:"status,omitzero"`
}

// GetConditions satisfies the conditions accessor used by the controllers.
func (p *NetBoxIPPool) GetConditions() []metav1.Condition { return p.Status.Conditions }

// SetConditions satisfies the conditions accessor used by the controllers.
func (p *NetBoxIPPool) SetConditions(c []metav1.Condition) { p.Status.Conditions = c }

// PoolSpec returns the shared pool spec.
func (p *NetBoxIPPool) PoolSpec() *NetBoxPoolSpec { return &p.Spec }

// PoolStatus returns the shared pool status.
func (p *NetBoxIPPool) PoolStatus() *NetBoxPoolStatus { return &p.Status }

// +kubebuilder:object:root=true

// NetBoxIPPoolList contains a list of NetBoxIPPool
type NetBoxIPPoolList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []NetBoxIPPool `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &NetBoxIPPool{}, &NetBoxIPPoolList{})
		return nil
	})
}
