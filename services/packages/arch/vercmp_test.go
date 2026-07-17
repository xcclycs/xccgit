// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package arch

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompareVersions(t *testing.T) {
	// https://man.archlinux.org/man/vercmp.8.en
	checks := [][]string{
		{"1.0a", "1.0b", "1.0beta", "1.0p", "1.0pre", "1.0rc", "1.0", "1.0.a", "1.0.1"},
		{"1", "1.0", "1.1", "1.1.1", "1.2", "2.0", "3.0.0"},
	}
	for _, check := range checks {
		for i := 0; i < len(check)-1; i++ {
			require.Equal(t, -1, compareVersions(check[i], check[i+1]))
			require.Equal(t, 1, compareVersions(check[i+1], check[i]))
		}
	}
	require.Equal(t, 1, compareVersions("1.0-2", "1.0"))
	require.Equal(t, 0, compareVersions("0:1.0-1", "1.0"))
	require.Equal(t, 1, compareVersions("1:1.0-1", "2.0"))
}

func TestCompareVersions_BoundaryConditions(t *testing.T) {
	testCases := []struct {
		name     string
		a        string
		b        string
		expected int
	}{
		{"empty strings", "", "", 0},
		{"empty vs non-empty", "", "1.0", -1},
		{"non-empty vs empty", "1.0", "", 1},
		{"same version", "1.0.0", "1.0.0", 0},
		{"numeric comparison", "1.0", "2.0", -1},
		{"numeric comparison reversed", "2.0", "1.0", 1},
		{"epoch comparison", "2:1.0", "1:2.0", 1},
		{"release comparison", "1.0-1", "1.0-2", -1},
		{"release comparison reversed", "1.0-2", "1.0-1", 1},
		{"missing epoch", "1.0", "0:1.0", 0},
		{"missing release", "1.0", "1.0-1", 0},
		{"alpha ordering", "1.0a", "1.0b", -1},
		{"numeric before alpha", "1.0", "1.0a", 1},
		{"long version strings", "1.2.3.4.5", "1.2.3.4.6", -1},
		{"mixed numeric and alpha", "1.0alpha1", "1.0alpha2", -1},
		{"different epoch", "0:1.0", "1:1.0", -1},
		{"different epoch reversed", "1:1.0", "0:1.0", 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := compareVersions(tc.a, tc.b)
			require.Equal(t, tc.expected, result, "compareVersions(%q, %q)", tc.a, tc.b)
		})
	}
}

func TestParseEVR(t *testing.T) {
	testCases := []struct {
		name        string
		evr         string
		wantEpoch   string
		wantVersion string
		wantRelease string
	}{
		{"full evr", "2:1.0-3", "2", "1.0", "3"},
		{"no epoch", "1.0-3", "0", "1.0", "3"},
		{"no release", "1.0", "0", "1.0", "1"},
		{"only epoch", "2:", "2", "", "1"},
		{"empty", "", "0", "", "1"},
		{"complex version", "1:2.3.4-alpha1-5", "1", "2.3.4", "alpha1-5"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			epoch, version, release := parseEVR(tc.evr)
			require.Equal(t, tc.wantEpoch, epoch)
			require.Equal(t, tc.wantVersion, version)
			require.Equal(t, tc.wantRelease, release)
		})
	}
}
