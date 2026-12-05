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

package controller

import (
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

// The metric names follow dist/PLAN.md §8. Both land on controller-runtime's
// registry, so they ship on the manager's existing metrics endpoint.
var (
	// netboxAPIRequests counts every NetBox API response the controllers
	// receive, by HTTP method and status code.
	netboxAPIRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "netbox_api_requests_total",
		Help: "NetBox API responses received, by HTTP method and status code.",
	}, []string{"method", "code"})

	// ipAllocations counts NetBox IP allocation attempts by outcome:
	// "allocated" for a new NetBox IP, "failed" for an allocation error.
	ipAllocations = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "ip_allocations_total",
		Help: "NetBox IP allocation attempts, by outcome (allocated or failed).",
	}, []string{"outcome"})
)

func init() {
	metrics.Registry.MustRegister(netboxAPIRequests, ipAllocations)
}
