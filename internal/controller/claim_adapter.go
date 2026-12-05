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
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"sync"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/cluster-api-ipam-provider-in-cluster/pkg/ipamutil"
	ipampredicates "sigs.k8s.io/cluster-api-ipam-provider-in-cluster/pkg/predicates"
	ipamv1 "sigs.k8s.io/cluster-api/api/ipam/v1beta2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	v1alpha1 "github.com/colonel-byte/cluster-api-ipam-provider-netbox/api/v1alpha1"
	"github.com/colonel-byte/cluster-api-ipam-provider-netbox/internal/netbox"
)

// +kubebuilder:rbac:groups=ipam.cluster.x-k8s.io,resources=ipaddressclaims,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=ipam.cluster.x-k8s.io,resources=ipaddressclaims/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ipam.cluster.x-k8s.io,resources=ipaddressclaims/finalizers,verbs=update
// +kubebuilder:rbac:groups=ipam.cluster.x-k8s.io,resources=ipaddresses,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=cluster.x-k8s.io,resources=clusters,verbs=get;list;watch

const (
	// poolKind is the namespaced pool kind claims reference.
	poolKind = "NetBoxIPPool"
	// globalPoolKind is the cluster-scoped pool kind claims reference.
	globalPoolKind = "GlobalNetBoxIPPool"
)

// poolLocks serializes NetBox allocations per pool, so concurrent claims
// against the same prefix from this controller don't race between the
// find-by-UID lookup and the allocation call.
var (
	poolLocksMu sync.Mutex
	poolLocks   = map[string]*sync.Mutex{}
)

// lockForPool returns the mutex guarding one pool's allocations.
func lockForPool(key string) *sync.Mutex {
	poolLocksMu.Lock()
	defer poolLocksMu.Unlock()
	if m, ok := poolLocks[key]; ok {
		return m
	}
	m := &sync.Mutex{}
	poolLocks[key] = m
	return m
}

// NetBoxProviderAdapter plugs NetBox-backed pools into ipamutil's generic
// IPAddressClaim reconciler.
type NetBoxProviderAdapter struct{}

var _ ipamutil.ProviderAdapter = (*NetBoxProviderAdapter)(nil)

// SetupWithManager limits the claim reconciler to claims referencing this
// provider's pool kinds.
func (a *NetBoxProviderAdapter) SetupWithManager(_ context.Context, b *ctrl.Builder) error {
	b.For(&ipamv1.IPAddressClaim{}, builder.WithPredicates(
		predicate.Or(
			ipampredicates.ClaimReferencesPoolKind(metav1.GroupKind{
				Group: v1alpha1.GroupVersion.Group,
				Kind:  poolKind,
			}),
			ipampredicates.ClaimReferencesPoolKind(metav1.GroupKind{
				Group: v1alpha1.GroupVersion.Group,
				Kind:  globalPoolKind,
			}),
		),
	)).Named("ipaddressclaim")
	return nil
}

// ClaimHandlerFor returns the handler reconciling one claim.
func (a *NetBoxProviderAdapter) ClaimHandlerFor(c client.Client, claim *ipamv1.IPAddressClaim) ipamutil.ClaimHandler {
	return &netboxClaimHandler{client: c, claim: claim}
}

type netboxClaimHandler struct {
	client client.Client
	claim  *ipamv1.IPAddressClaim
	pool   pool
}

var _ ipamutil.ClaimHandler = (*netboxClaimHandler)(nil)

// FetchPool loads the referenced NetBoxIPPool or GlobalNetBoxIPPool.
func (h *netboxClaimHandler) FetchPool(ctx context.Context) (client.Object, *ctrl.Result, error) {
	switch h.claim.Spec.PoolRef.Kind {
	case poolKind:
		p := &v1alpha1.NetBoxIPPool{}
		key := types.NamespacedName{Namespace: h.claim.Namespace, Name: h.claim.Spec.PoolRef.Name}
		if err := h.client.Get(ctx, key, p); err != nil {
			return nil, nil, err
		}
		h.pool = p
	case globalPoolKind:
		p := &v1alpha1.GlobalNetBoxIPPool{}
		if err := h.client.Get(ctx, types.NamespacedName{Name: h.claim.Spec.PoolRef.Name}, p); err != nil {
			return nil, nil, err
		}
		h.pool = p
	default:
		return nil, nil, fmt.Errorf("unsupported pool kind %q", h.claim.Spec.PoolRef.Kind)
	}
	return h.pool, nil, nil
}

// EnsureAddress finds or reserves the claim's IP in NetBox and fills in the
// IPAddress spec.
func (h *netboxClaimHandler) EnsureAddress(ctx context.Context, address *ipamv1.IPAddress) (*ctrl.Result, error) {
	if !poolIsReady(h.pool) {
		return nil, fmt.Errorf("pool %s is not ready", h.pool.GetName())
	}
	spec := h.pool.PoolSpec()
	st := h.pool.PoolStatus()

	nb, err := h.netboxClient(ctx)
	if err != nil {
		return nil, err
	}

	// One allocation at a time per pool prefix.
	mu := lockForPool(spec.NetBox.URL + "#" + strconv.FormatInt(st.ResolvedPrefixID, 10))
	mu.Lock()
	defer mu.Unlock()

	uid := string(h.claim.UID)
	desired := netbox.NewAllocateIPRequest(
		spec.Allocation.Status,
		"",
		fmt.Sprintf("cluster-api claim %s/%s", h.claim.Namespace, h.claim.Name),
		spec.Allocation.Tags,
		map[string]any{claimUIDField(spec): uid},
	)
	ip, err := nb.FindIPByClaimUID(ctx, uid)
	switch {
	case errors.Is(err, netbox.ErrNotFound):
		ip, err = nb.AllocateNextIP(ctx, st.ResolvedPrefixID, desired)
	case err == nil && !desired.Matches(ip):
		// The IP exists but drifted in NetBox; overwrite the managed
		// fields with the desired state.
		ip, err = nb.UpdateIP(ctx, ip.ID, desired)
	}
	if err != nil {
		return nil, fmt.Errorf("reserving ip for claim %s: %w", h.claim.Name, err)
	}

	addr, err := netip.ParsePrefix(ip.Address)
	if err != nil {
		return nil, fmt.Errorf("netbox returned unparsable address %q: %w", ip.Address, err)
	}
	address.Spec.Address = addr.Addr().String()
	address.Spec.Prefix = ptr.To(int32(addr.Bits()))
	address.Spec.Gateway = st.Gateway
	return nil, nil
}

// ReleaseAddress deletes or deprecates the claim's IP in NetBox, tolerating
// an IP that is already gone.
func (h *netboxClaimHandler) ReleaseAddress(ctx context.Context) (*ctrl.Result, error) {
	log := logf.FromContext(ctx)
	if h.pool == nil {
		// shortcut: with the pool deleted there are no NetBox credentials to release with, so the IP leaks in NetBox; revisit if pools get a deletion-ordering finalizer
		log.Info("pool is gone, skipping NetBox release", "claim", h.claim.Name)
		return nil, nil
	}
	nb, err := h.netboxClient(ctx)
	if err != nil {
		return nil, err
	}
	ip, err := nb.FindIPByClaimUID(ctx, string(h.claim.UID))
	if errors.Is(err, netbox.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if h.pool.PoolSpec().Allocation.ReleaseAction == "deprecate" {
		return nil, nb.DeprecateIP(ctx, ip.ID)
	}
	return nil, nb.DeleteIP(ctx, ip.ID)
}

func (h *netboxClaimHandler) netboxClient(ctx context.Context) (netbox.Client, error) {
	defaultNS := ""
	if h.pool.GetNamespace() != "" {
		defaultNS = h.pool.GetNamespace()
	}
	return netboxClientFor(ctx, h.client, h.pool, defaultNS)
}
