// Licensed to Elasticsearch B.V. under one or more contributor
// license agreements. See the NOTICE file distributed with
// this work for additional information regarding copyright
// ownership. Elasticsearch B.V. licenses this file to you under
// the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package v1

// PointerEmbeddedDetail holds additional configuration for PointerEmbeddedConfig.
type PointerEmbeddedDetail struct {
	// Value is the detail value.
	Value string `json:"value,omitempty"`
}

// PointerEmbeddedConfig configures a pointer-embedded inline type.
type PointerEmbeddedConfig struct {
	// Mode selects the configuration mode.
	Mode string `json:"mode,omitempty"`
	// Detail holds additional configuration.
	Detail PointerEmbeddedDetail `json:"detail,omitempty"`
}

// PointerEmbedded embeds a configuration through a pointer.
type PointerEmbedded struct {
	*PointerEmbeddedConfig `json:",inline"`
}

// AliasedStatus is a Go type alias for StatusTarget.
type AliasedStatus = StatusTarget

// StatusDetail holds additional status detail.
type StatusDetail struct {
	// Value is the detail value.
	Value string `json:"value,omitempty"`
}

// StatusTarget holds the fields of the aliased status.
type StatusTarget struct {
	// ID identifies the target.
	ID string `json:"id,omitempty"`
	// Detail holds additional status detail.
	Detail StatusDetail `json:"detail,omitempty"`
}

// AliasEmbedded embeds a Go type alias inline.
type AliasEmbedded struct {
	AliasedStatus `json:",inline"`
}
