// Copyright 2026 colonel-byte
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package netbox is a minimal typed client for the NetBox IPAM REST API,
// covering only the operations the CAPI IPAM controllers need. It targets
// NetBox v3.x and v4.x with plain net/http rather than a generated SDK.
package netbox

// list is the envelope every NetBox list endpoint returns.
type list[T any] struct {
	Count   int    `json:"count"`
	Next    string `json:"next"`
	Results []T    `json:"results"`
}

// ref is a nested related object; only the fields we read.
type ref struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// status is NetBox's {"value": ..., "label": ...} choice field.
type status struct {
	Value string `json:"value"`
}

// Prefix is a NetBox IPAM prefix.
type Prefix struct {
	ID           int64          `json:"id"`
	Prefix       string         `json:"prefix"`
	IsPool       bool           `json:"is_pool"`
	VRF          *ref           `json:"vrf"`
	CustomFields map[string]any `json:"custom_fields"`
}

// IPAddress is a NetBox IPAM IP address. Address carries the mask,
// e.g. "10.0.0.5/24".
type IPAddress struct {
	ID           int64          `json:"id"`
	Address      string         `json:"address"`
	Status       status         `json:"status"`
	DNSName      string         `json:"dns_name"`
	Description  string         `json:"description"`
	Tags         []ref          `json:"tags"`
	CustomFields map[string]any `json:"custom_fields"`
}

// IPRange is a NetBox IPAM IP range. Start and end addresses carry the
// subnet mask, e.g. "10.20.0.10/24".
type IPRange struct {
	ID           int64          `json:"id"`
	StartAddress string         `json:"start_address"`
	EndAddress   string         `json:"end_address"`
	Size         int64          `json:"size"`
	VRF          *ref           `json:"vrf"`
	CustomFields map[string]any `json:"custom_fields"`
}

// Capacity is the computed utilization of a prefix.
type Capacity struct {
	Total     int64
	Used      int64
	Available int64
}

// PrefixSelector locates exactly one prefix. PrefixID wins when set;
// otherwise Prefix (CIDR) is required and VRF/Tenant/Site/Tags narrow the
// match. VRF is a VRF name; Tenant, Site, and Tags are NetBox slugs.
type PrefixSelector struct {
	PrefixID int64
	Prefix   string
	VRF      string
	Tenant   string
	Site     string
	Tags     []string
}

// tagRef is the shape NetBox accepts for tags on writes.
type tagRef struct {
	Name string `json:"name"`
}

// AllocateIPRequest is the body for reserving the next available IP.
type AllocateIPRequest struct {
	Status       string         `json:"status,omitempty"`
	DNSName      string         `json:"dns_name,omitempty"`
	Description  string         `json:"description,omitempty"`
	Tags         []tagRef       `json:"tags,omitempty"`
	CustomFields map[string]any `json:"custom_fields,omitempty"`
}

// NewAllocateIPRequest builds an allocation request, converting tag names to
// NetBox's write shape.
func NewAllocateIPRequest(ipStatus, dnsName, description string, tags []string, customFields map[string]any) AllocateIPRequest {
	req := AllocateIPRequest{
		Status:       ipStatus,
		DNSName:      dnsName,
		Description:  description,
		CustomFields: customFields,
	}
	for _, t := range tags {
		req.Tags = append(req.Tags, tagRef{Name: t})
	}
	return req
}

// Matches reports whether ip already carries the request's desired state on
// every field the request manages: status, dns_name, description, tags, and
// the request's custom field keys. Fields NetBox manages (address, ID) and
// custom fields the request does not set are ignored.
func (r AllocateIPRequest) Matches(ip *IPAddress) bool {
	if ip.Status.Value != r.Status || ip.DNSName != r.DNSName || ip.Description != r.Description {
		return false
	}
	if len(ip.Tags) != len(r.Tags) {
		return false
	}
	have := make(map[string]bool, len(ip.Tags))
	for _, t := range ip.Tags {
		have[t.Name] = true
	}
	for _, t := range r.Tags {
		if !have[t.Name] {
			return false
		}
	}
	for k, v := range r.CustomFields {
		if ip.CustomFields[k] != v {
			return false
		}
	}
	return true
}

// updateIPBody is the PATCH body for drift correction. Unlike
// AllocateIPRequest it sends every managed field, so a value drifted in
// NetBox is overwritten even when the desired value is empty. CustomFields
// keeps omitempty because NetBox merges provided keys and nulling the rest is
// never desired.
type updateIPBody struct {
	Status       string         `json:"status"`
	DNSName      string         `json:"dns_name"`
	Description  string         `json:"description"`
	Tags         []tagRef       `json:"tags"`
	CustomFields map[string]any `json:"custom_fields,omitempty"`
}
