// +kubebuilder:object:generate=true
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	GroupVersion  = schema.GroupVersion{Group: "hermes-operator.io", Version: "v1alpha1"}
	SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}
	AddToSchema   = SchemeBuilder.AddToScheme
)

func init() {
	SchemeBuilder.Register(&HermesProxier{}, &ReverseProxierList{})
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,shortName=wcache
// +kubebuilder:printcolumn:name="Target",type=string,JSONPath=`.spec.targetWebsite`
// +kubebuilder:printcolumn:name="URL",type=string,JSONPath=`.status.cacheServiceURL`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`,priority=1
type HermesProxier struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata"`

	Spec   HermesProxierSpec   `json:"spec,omitempty"`
	Status HermesProxierStatus `json:"status"`
}

// WebsiteCacheSpec defines the desired state of WebsiteCache
type HermesProxierSpec struct {
	// Upstream website URL
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^https?://.+$`
	TargetWebsite string `json:"targetWebsite"`

	// Number of proxy replicas
	// +kubebuilder:default:=1
	// +kubebuilder:validation:Minimum=1
	Replicas int32 `json:"replicas,omitempty"`

	// Cache TTL duration e.g. "10m", "1h"
	// Note: metav1.Duration serializes as a string, so the pattern applies.
	// +kubebuilder:default:="10m"
	// +kubebuilder:validation:Pattern=`^([0-9]+(ns|us|ms|µs|s|m|h))+$`
	CacheDuration metav1.Duration `json:"cacheDuration,omitempty"`
}

// WebsiteCacheStatus defines the observed state of WebsiteCache
type HermesProxierStatus struct {
	CacheServiceURL string `json:"cacheServiceURL,omitempty"`
	ReadyReplicas   int32  `json:"readyReplicas,omitempty"`
	// Standard Kubernetes conditions (type/status/lastTransitionTime/reason/message)
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
type HermesProxierList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []HermesProxier `json:"items"`
}
