// Copyright 2026 The Agent Kourier Authors
// SPDX-License-Identifier: Apache-2.0

// Package xpprovider exports the provider's constructor for
// provider-claude-managed-agents, a Crossplane provider generated with Upjet.
// Upjet runs the provider in-process and must import it, and Go forbids
// another module to import the internal package that holds NewProvider.
package xpprovider

import (
	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/hashicorp/terraform-plugin-framework/provider"
)

// GetProvider returns the Terraform Plugin Framework provider at the given
// version, as the provider binary's main package builds it.
func GetProvider(version string) provider.Provider {
	return internal.NewProvider(version)()
}
