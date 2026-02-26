/*
Copyright 2026 The Kubernetes Authors.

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

package kubeapiserver

import (
	"testing"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/kubernetes/pkg/apis/storagemigration"
)

func TestSpecialDefaultResourcePrefixesIncludeStorageMigrationAndStorageVersions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		resource schema.GroupResource
		want     string
	}{
		{
			name:     "storage version migrations",
			resource: schema.GroupResource{Group: "storagemigration.k8s.io", Resource: "storageversionmigrations"},
			want:     "storageversionmigrations",
		},
		{
			name:     "internal storage versions",
			resource: schema.GroupResource{Group: "internal.apiserver.k8s.io", Resource: "storageversions"},
			want:     "storageversions",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, ok := SpecialDefaultResourcePrefixes[tc.resource]
			if !ok {
				t.Fatalf("missing prefix override for %v", tc.resource)
			}
			if got != tc.want {
				t.Fatalf("unexpected prefix override for %v: got %q, want %q", tc.resource, got, tc.want)
			}
		})
	}

	incorrect := []schema.GroupResource{
		{Group: "storagemigration.k8s.io", Resource: "storagemigrations"},
		{Group: "apiserverinternal.k8s.io", Resource: "storageversions"},
	}

	for _, resource := range incorrect {
		if _, ok := SpecialDefaultResourcePrefixes[resource]; ok {
			t.Fatalf("found stale prefix override for %v", resource)
		}
	}
}

func TestStorageVersionMigrationOverrideUsesStorageVersionMigrationsResource(t *testing.T) {
	t.Parallel()

	config := NewStorageFactoryConfig()
	want := storagemigration.Resource("storageversionmigrations").WithVersion("v1beta1")
	if !containsResourceEncodingOverride(config.ResourceEncodingOverrides, want) {
		t.Fatalf("expected ResourceEncodingOverrides to contain %v", want)
	}

	stale := storagemigration.Resource("storagemigrations").WithVersion("v1beta1")
	if containsResourceEncodingOverride(config.ResourceEncodingOverrides, stale) {
		t.Fatalf("found stale ResourceEncodingOverride %v", stale)
	}
}

func containsResourceEncodingOverride(overrides []schema.GroupVersionResource, target schema.GroupVersionResource) bool {
	for _, override := range overrides {
		if override == target {
			return true
		}
	}
	return false
}
