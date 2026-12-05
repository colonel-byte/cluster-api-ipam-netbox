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

package netboxit

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCredential(t *testing.T) {
	tests := []struct {
		name       string
		major      int
		minor      int
		wantScheme string
	}{
		{
			name:       "classic token era",
			major:      4,
			minor:      2,
			wantScheme: "Token",
		},
		{
			name:       "last classic version",
			major:      4,
			minor:      4,
			wantScheme: "Token",
		},
		{
			name:       "first v2 token version",
			major:      4,
			minor:      5,
			wantScheme: "Bearer",
		},
		{
			name:       "newer major",
			major:      5,
			minor:      0,
			wantScheme: "Bearer",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme, token := credential(tt.major, tt.minor)
			if scheme != tt.wantScheme {
				t.Errorf("credential(%d, %d) scheme = %q, want %q", tt.major, tt.minor, scheme, tt.wantScheme)
			}
			if token == "" {
				t.Errorf("credential(%d, %d) returned an empty token", tt.major, tt.minor)
			}
		})
	}
}

func TestDiscoverRejectsMalformedDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "vnext"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Discover(root); err == nil {
		t.Fatal("Discover: want error for non-version directory, got nil")
	}
}

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"v4.10", "v4.2", "v4.5"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Non-version entries are ignored.
	if err := os.WriteFile(filepath.Join(root, "compose.common.yaml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	stacks, err := Discover(root)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	got := make([]string, len(stacks))
	for i, s := range stacks {
		got[i] = s.Version
	}
	want := []string{"v4.2", "v4.5", "v4.10"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Discover order = %v, want %v", got, want)
		}
	}
}
