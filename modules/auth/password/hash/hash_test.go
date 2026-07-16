// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package hash

import (
	"encoding/hex"
	"testing"
)

func TestParse(t *testing.T) {
	testCases := []struct {
		name     string
		spec     string
		wantNil  bool
		wantType string
	}{
		{"empty", "", false, "pbkdf2"},
		{"pbkdf2", "pbkdf2", false, "pbkdf2"},
		{"argon2", "argon2", false, "argon2"},
		{"bcrypt", "bcrypt", false, "bcrypt"},
		{"scrypt", "scrypt", false, "scrypt"},
		{"pbkdf2_v2", "pbkdf2_v2", false, "pbkdf2"},
		{"unknown", "unknown", true, ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Parse(tc.spec)
			if tc.wantNil && result != nil {
				t.Errorf("Parse(%q) = %v, want nil", tc.spec, result)
			}
			if !tc.wantNil && result == nil {
				t.Errorf("Parse(%q) = nil, want non-nil", tc.spec)
			}
			if !tc.wantNil && result != nil && result.Specification != tc.spec {
				t.Errorf("Parse(%q).Specification = %q, want %q", tc.spec, result.Specification, tc.spec)
			}
		})
	}
}

func TestHashAndVerify(t *testing.T) {
	testCases := []struct {
		name     string
		spec     string
		password string
		salt     string
	}{
		{"pbkdf2_default", "pbkdf2", "testpassword", "somesaltvalue"},
		{"argon2_default", "argon2", "testpassword", "somesaltvalue"},
		{"bcrypt_default", "bcrypt", "testpassword", "somesaltvalue"},
		{"scrypt_default", "scrypt", "testpassword", "somesaltvalue"},
		{"pbkdf2_hex_salt", "pbkdf2", "testpassword", hex.EncodeToString([]byte("somesaltvalue"))},
		{"argon2_hex_salt", "argon2", "testpassword", hex.EncodeToString([]byte("somesaltvalue"))},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			algo := Parse(tc.spec)
			if algo == nil {
				t.Fatalf("Parse(%q) returned nil", tc.spec)
			}

			hashed, err := algo.Hash(tc.password, tc.salt)
			if err != nil {
				t.Errorf("Hash() error = %v", err)
			}
			if hashed == "" {
				t.Error("Hash() returned empty string")
			}

			if !algo.VerifyPassword(tc.password, hashed, tc.salt) {
				t.Error("VerifyPassword() failed for correct password")
			}

			if algo.VerifyPassword("wrongpassword", hashed, tc.salt) {
				t.Error("VerifyPassword() returned true for wrong password")
			}
		})
	}
}

func TestHashWithSaltBytes(t *testing.T) {
	testCases := []struct {
		name     string
		spec     string
		password string
		salt     []byte
	}{
		{"pbkdf2", "pbkdf2", "testpassword", []byte("somesaltvalue")},
		{"argon2", "argon2", "testpassword", []byte("somesaltvalue")},
		{"bcrypt", "bcrypt", "testpassword", []byte("somesaltvalue")},
		{"scrypt", "scrypt", "testpassword", []byte("somesaltvalue")},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			algo := Parse(tc.spec)
			if algo == nil {
				t.Fatalf("Parse(%q) returned nil", tc.spec)
			}

			hashed := algo.HashWithSaltBytes(tc.password, tc.salt)
			if hashed == "" {
				t.Error("HashWithSaltBytes() returned empty string")
			}
		})
	}
}

func TestNilHasher(t *testing.T) {
	testCases := []struct {
		name     string
		hasher   PasswordSaltHasher
		password string
		salt     []byte
	}{
		{"nil_bcrypt", (*BcryptHasher)(nil), "test", []byte("salt")},
		{"nil_argon2", (*Argon2Hasher)(nil), "test", []byte("salt")},
		{"nil_pbkdf2", (*PBKDF2Hasher)(nil), "test", []byte("salt")},
		{"nil_scrypt", (*ScryptHasher)(nil), "test", []byte("salt")},
		{"nil_dummy", (*DummyHasher)(nil), "test", []byte("salt")},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.hasher.HashWithSaltBytes(tc.password, tc.salt)
			if result != "" {
				t.Errorf("Nil hasher should return empty string, got %q", result)
			}
		})
	}
}

func TestRegister(t *testing.T) {
	testCases := []struct {
		name    string
		register bool
		wantErr bool
	}{
		{"register_new", true, false},
		{"register_duplicate", true, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.register {
				err := Register("test_algo", func(config string) *DummyHasher {
					return &DummyHasher{}
				})
				if tc.wantErr && err == nil {
					t.Error("Register() expected error for duplicate, got nil")
				}
				if !tc.wantErr && err != nil {
					t.Errorf("Register() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestMustRegister(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Error("MustRegister() panicked for duplicate registration")
		}
	}()
	MustRegister("safe_algo", func(config string) *DummyHasher {
		return &DummyHasher{}
	})
}

func TestSetDefaultPasswordHashAlgorithm(t *testing.T) {
	testCases := []string{"pbkdf2", "argon2", "bcrypt", "scrypt"}

	for _, tc := range testCases {
		t.Run(tc, func(t *testing.T) {
			spec, algo := SetDefaultPasswordHashAlgorithm(tc)
			if algo == nil {
				t.Errorf("SetDefaultPasswordHashAlgorithm(%q) returned nil algorithm", tc)
			}
			if spec == "" {
				t.Errorf("SetDefaultPasswordHashAlgorithm(%q) returned empty spec", tc)
			}
		})
	}
}

func TestConfigHashAlgorithm(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{"pbkdf2", "pbkdf2", "pbkdf2"},
		{"pbkdf2_v2", "pbkdf2_v2", "pbkdf2"},
		{"argon2", "argon2", "argon2"},
		{"bcrypt", "bcrypt", "bcrypt"},
		{"scrypt", "scrypt", "scrypt"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ConfigHashAlgorithm(tc.input)
			if result != tc.expected {
				t.Errorf("ConfigHashAlgorithm(%q) = %q, want %q", tc.input, result, tc.expected)
			}
		})
	}
}

func TestParseWithConfig(t *testing.T) {
	testCases := []struct {
		name    string
		spec    string
		wantNil bool
	}{
		{"pbkdf2_config", "pbkdf2$10000$50", false},
		{"argon2_config", "argon2$2$65536$8$50", false},
		{"bcrypt_config", "bcrypt$10", false},
		{"scrypt_config", "scrypt$65536$16$2$50", false},
		{"argon2_invalid", "argon2$invalid$65536$8$50", true},
		{"pbkdf2_invalid", "pbkdf2$invalid", true},
		{"bcrypt_invalid", "bcrypt$invalid", true},
		{"scrypt_invalid", "scrypt$invalid$16$2$50", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Parse(tc.spec)
			if tc.wantNil && result != nil {
				t.Errorf("Parse(%q) = %v, want nil", tc.spec, result)
			}
			if !tc.wantNil && result == nil {
				t.Errorf("Parse(%q) = nil, want non-nil", tc.spec)
			}
		})
	}
}

func TestBcryptVerify(t *testing.T) {
	algo := Parse("bcrypt")
	if algo == nil {
		t.Fatal("Parse(bcrypt) returned nil")
	}

	password := "testpassword"
	salt := "somesaltvalue"

	hashed, err := algo.Hash(password, salt)
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	if !algo.VerifyPassword(password, hashed, salt) {
		t.Error("VerifyPassword() failed for correct password")
	}

	if algo.VerifyPassword("wrongpassword", hashed, salt) {
		t.Error("VerifyPassword() returned true for wrong password")
	}
}