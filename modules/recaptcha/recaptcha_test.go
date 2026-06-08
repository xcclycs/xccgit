// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package recaptcha_test

import (
	"testing"

	"gitea.dev/modules/recaptcha"

	"github.com/stretchr/testify/assert"
)

// recaptcha.ErrorCode satisfies fmt.Stringer and error. The mapping is
// consulted by login / signup / forgot-password flows to surface a localized
// message back to the user. Silent regressions in the lookup produce vague
// "verification failed" UIs, so each documented code is pinned here.

func TestRecaptchaErrorCode_String(t *testing.T) {
	cases := []struct {
		code recaptcha.ErrorCode
		want string
	}{
		{recaptcha.ErrorCode("missing-input-secret"), "The secret parameter is missing."},
		{recaptcha.ErrorCode("invalid-input-secret"), "The secret parameter is invalid or malformed."},
		{recaptcha.ErrorCode("missing-input-response"), "The response parameter is missing."},
		{recaptcha.ErrorCode("invalid-input-response"), "The response parameter is invalid or malformed."},
		{recaptcha.ErrorCode("bad-request"), "The request is invalid or malformed."},
		{recaptcha.ErrorCode("timeout-or-duplicate"), "The response is no longer valid: either is too old or has been used previously."},
		// Unknown / forward-compat codes fall through and return themselves,
		// so the user still sees something meaningful rather than empty.
		{recaptcha.ErrorCode("some-future-code"), "some-future-code"},
		{recaptcha.ErrorCode(""), ""},
	}
	for _, tc := range cases {
		assert.Equalf(t, tc.want, tc.code.String(), "code=%q", tc.code)
	}
}

func TestRecaptchaErrorCode_Error(t *testing.T) {
	// Error() must delegate to String() so ErrorCode can be returned
	// through the standard error interface and behave identically.
	code := recaptcha.ErrorCode("invalid-input-response")
	assert.Equal(t, code.String(), code.Error())
	assert.Equal(t, "The response parameter is invalid or malformed.", code.Error())
}
