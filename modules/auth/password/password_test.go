// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package password

import (
	"testing"
)

func TestIsComplexEnough(t *testing.T) {
	originalRequiredList := requiredList
	originalValidChars := validChars
	defer func() {
		requiredList = originalRequiredList
		validChars = originalValidChars
	}()

	testCases := []struct {
		name       string
		complexity []string
		password   string
		expected   bool
	}{
		{"off_all", []string{"off"}, "weak", true},
		{"lower_only", []string{"lower"}, "alllowercase", true},
		{"lower_only_fail", []string{"lower"}, "ALLUPPER", false},
		{"upper_only", []string{"upper"}, "ALLUPPER", true},
		{"upper_only_fail", []string{"upper"}, "alllower", false},
		{"digit_only", []string{"digit"}, "123456", true},
		{"digit_only_fail", []string{"digit"}, "nodigits", false},
		{"spec_only", []string{"spec"}, "!@#$%", true},
		{"spec_only_fail", []string{"spec"}, "nospecials", false},
		{"lower_upper", []string{"lower", "upper"}, "MixedCase", true},
		{"lower_upper_fail", []string{"lower", "upper"}, "alllower", false},
		{"lower_digit", []string{"lower", "digit"}, "lower123", true},
		{"lower_digit_fail", []string{"lower", "digit"}, "nodigits", false},
		{"all_complex", []string{"lower", "upper", "digit", "spec"}, "Passw0rd!", true},
		{"all_complex_missing_lower", []string{"lower", "upper", "digit", "spec"}, "PASSW0RD!", false},
		{"all_complex_missing_upper", []string{"lower", "upper", "digit", "spec"}, "passw0rd!", false},
		{"all_complex_missing_digit", []string{"lower", "upper", "digit", "spec"}, "Password!", false},
		{"all_complex_missing_spec", []string{"lower", "upper", "digit", "spec"}, "Passw0rd", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setupComplexity(tc.complexity)

			result := IsComplexEnough(tc.password)
			if result != tc.expected {
				t.Errorf("IsComplexEnough(%q) with complexity %v = %v, want %v", tc.password, tc.complexity, result, tc.expected)
			}
		})
	}
}

func TestSetupComplexityDefaults(t *testing.T) {
	originalRequiredList := requiredList
	originalValidChars := validChars
	defer func() {
		requiredList = originalRequiredList
		validChars = originalValidChars
	}()

	setupComplexity([]string{"invalid"})
	if len(requiredList) != 4 {
		t.Errorf("setupComplexity with invalid values should use all classes as default, got %d", len(requiredList))
	}

	setupComplexity([]string{})
	if len(requiredList) != 4 {
		t.Errorf("setupComplexity with empty values should use all classes as default, got %d", len(requiredList))
	}

	setupComplexity([]string{"off"})
	if len(requiredList) != 0 {
		t.Errorf("setupComplexity with off should have no required classes, got %d", len(requiredList))
	}
}

func TestGenerate(t *testing.T) {
	originalRequiredList := requiredList
	originalValidChars := validChars
	defer func() {
		requiredList = originalRequiredList
		validChars = originalValidChars
	}()

	setupComplexity([]string{"lower", "upper", "digit"})

	password, err := Generate(16)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if len(password) != 16 {
		t.Errorf("Generate(16) returned password of length %d, want 16", len(password))
	}

	if !IsComplexEnough(password) {
		t.Errorf("Generated password %q is not complex enough", password)
	}

	if password[0] == ' ' || password[15] == ' ' {
		t.Errorf("Generated password %q should not start or end with space", password)
	}
}