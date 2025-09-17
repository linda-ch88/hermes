# Hermes reverse proxier for website or API server

|               title                | authors     | reviewers | creation-date | last-updated | status |
|:----------------------------------:|-------------| --------- |---------------| ------------ | ------ |
| hermes reverse proxier             | @linda-ch   |           | 2025-09-16    |              |        |
## Summary
Hermes reverse proxier for website or API server is a custom Kubernetes Operater that allows users  
to deploy reverse proxies with caching simply by creating a Custom Resource(CR).  

It automatically provisions and manages the hermes proxiers that sits in front of an internal or  
external website/API , providing:
+ Faster access to slow or mostly-static internal services.
+ Reduced cost and rate-limit pressure on third-party APIs.
+ Avoid backend server overload.
And by encapsulating all proxy and cache configuration inside a Kubernetes resource, mamual setup effort can be saved.

## Motivation
Many internal services and external APIs respond slowly or charge per request.   
Without a proxy with caching layer, every client call hits the origin server,  
it may lead to high latency, increased backend load, and higher costs.
Furthermore, setting up reverse proxier manually for each service is repetitive and error-prone.

The Hermes which can automates deploying reverse proxiers with cache is needed.  It can simplify setup, improve response times, and reduce pressure on backend systems.

### Goals
1. Provide a unified interface(Kubernetes operator) for user to deploy reverse proxy  
   for a given website or API server.  
2. Automatically provision reverse proxiers with cache according to configuration that user expected.  
3. Numbers of reverse proxiers can be deployed to avoid a single point of failure.
4. A ClusterIP Service configured, http://clusterIP:port should be the access point for clients that want to  
   access to the website or API server.
5. If the same resources are requested, Non-changed resorces can response from cache, not query website or  
   API server again.


### Non-Goals/Future Work
1. Access can be allowed within Kubernetes cluster only.

## Proposal

### API definiton

```
GroupVersion  = schema.GroupVersion{Group: "hermes-operator.io", Version: "v1alpha1"}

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
```
### Architecture
Hermes architecture as below.

![alt text](arch.png)

+ Hermes-Controller  
  - Deploy the replicas of Hermes-Proxier for given target website/API server, create  
    ConfigMap for Nginx config, and mount the ConfigMap to each Hermes-Proxier.  
  - Deploy the ClusterIP service for all the Hermes-Proxier.  
  - Update the Status of the Hermes.  

+ Hermes-Webhook
  - Validate the spec parameters.
  - Assign the default value for option spec which are not defined.

+ Hermes-Proxier
  - Based on Nginx config, adding a cache layer to the origin sever. 
  - Receive the request and give the response. If the requested resources  
    are not changed, the reponse directly comes from cache.
  - If the origin server goes down, Hermes-Proxier can return a cached result,  
    giving the server time to recover.

+ Hermes-Service
  - This is ClusterIP service which provides a single, unified address(or endpoint)  
    for accessing the Hermes-Proxier inside a Kubernetes cluster.
  - Multiple Hermes-Proxier can be deployed, and the Hermes-Service performs  
    load balancing across them.