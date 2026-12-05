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

//go:build mage
// +build mage

package main

import (
	"fmt"

	"github.com/colonel-byte/cluster-api-ipam-provider-netbox/magefiles/pkg/netboxit"
	"github.com/magefile/mage/mg"
)

type (
	Test mg.Namespace
)

// Integration runs the NetBox client integration tests against every versioned stack under
// test/netbox/, one stack at a time (parallel boots race on image pulls). Needs Docker; each
// first boot pulls images and runs migrations, so the full matrix takes a while.
func (Test) Integration() error {
	stacks, err := netboxit.Discover("test/netbox")
	if err != nil {
		return err
	}
	for _, s := range stacks {
		if err := s.Run(); err != nil {
			return err
		}
	}
	return nil
}

// IntegrationVersion runs the NetBox client integration tests against a single versioned
// stack: `test:integrationVersion v4.7`.
func (Test) IntegrationVersion(version string) error {
	s, err := stack(version)
	if err != nil {
		return err
	}
	return s.Run()
}

// E2E runs the controller end-to-end suite - the real controllers under envtest allocating
// from a live NetBox - against every versioned stack under test/netbox/. Needs Docker and
// envtest binaries (KUBEBUILDER_ASSETS, staged via `make setup-envtest`).
func (Test) E2E() error {
	stacks, err := netboxit.Discover("test/netbox")
	if err != nil {
		return err
	}
	for _, s := range stacks {
		if err := s.RunE2E(); err != nil {
			return err
		}
	}
	return nil
}

// E2EVersion runs the controller end-to-end suite against a single versioned stack:
// `test:e2eVersion v4.7`.
func (Test) E2EVersion(version string) error {
	s, err := stack(version)
	if err != nil {
		return err
	}
	return s.RunE2E()
}

func stack(version string) (netboxit.Stack, error) {
	stacks, err := netboxit.Discover("test/netbox")
	if err != nil {
		return netboxit.Stack{}, err
	}
	for _, s := range stacks {
		if s.Version == version {
			return s, nil
		}
	}
	return netboxit.Stack{}, fmt.Errorf("no stack %q under test/netbox", version)
}
