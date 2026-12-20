// SPDX-License-Identifier: AGPL-3.0-only

package model

const (
	KernelAlpha = "alpha"
	KernelMeta  = "meta"
)

// NormalizeKernel maps legacy or empty values onto one of the two official
// Mihomo branches.
func NormalizeKernel(id string) string {
	if id == KernelMeta {
		return KernelMeta
	}
	return KernelAlpha
}

func KernelBranches() []string { return []string{KernelAlpha, KernelMeta} }
