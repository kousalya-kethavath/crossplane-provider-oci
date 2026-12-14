/*
 * Copyright (c) 2026 Oracle and/or its affiliates
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package dns

import (
	"testing"

	"github.com/crossplane/upjet/v2/pkg/config"
)

func TestDNSReferences(t *testing.T) {
	tests := map[string]struct {
		configure func(*config.Resource)
		field     string
		want      string
	}{
		"resolver": {
			configure: configureResolver,
			field:     "resolver_id",
			want:      "oci_dns_resolver",
		},
		"resolver endpoint": {
			configure: configureResolverEndpoint,
			field:     "resolver_id",
			want:      "oci_dns_resolver",
		},
		"RRSet": {
			configure: configureRRSet,
			field:     "view_id",
			want:      "oci_dns_view",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := &config.Resource{References: map[string]config.Reference{}}
			tt.configure(r)
			if got := r.References[tt.field].TerraformName; got != tt.want {
				t.Fatalf("reference %q targets %q, want %q", tt.field, got, tt.want)
			}
		})
	}
}
