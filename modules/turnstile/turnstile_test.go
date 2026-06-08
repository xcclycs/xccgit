// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package turnstile_test

import (
	"testing"

	"gitea.dev/modules/turnstile"

	"github.com/stretchr/testify/assert"
)

// turnstile.ErrorCode satisfies fmt.Stringer and error. Cloudflare's docs
// list a fixed set of error codes; getting any of them wrong produces
// confusing UX on failed CAPTCHA verification, so each code is pinned.

func TestTurnstileErrorCode_String(t *testing.T) {
	cases := []struct {
		code turnstile.ErrorCode
		want string
	}{
		{turnstile.ErrorCode("missing-input-secret"), "The secret parameter was not passed."},
		{turnstile.ErrorCode("invalid-input-secret"), "The secret parameter was invalid or did not exist."},
		{turnstile.ErrorCode("missing-input-response"), "The response parameter was not passed."},
		{turnstile.ErrorCode("invalid-input-response"), "The response parameter is invalid or has expired."},
		{turnstile.ErrorCode("bad-request"), "The request was rejected because it was malformed."},
		{turnstile.ErrorCode("timeout-or-duplicate"), "The response parameter has already been validated before."},
		{turnstile.ErrorCode("internal-error"), "An internal error happened while validating the response. The request can be retried."},
		// Unknown / forward-compat codes fall through and return themselves
		// so the user still sees something meaningful.
		{turnstile.ErrorCode("some-future-code"), "some-future-code"},
		{turnstile.ErrorCode(""), ""},
	}
	for _, tc := range cases {
		assert.Equalf(t, tc.want, tc.code.String(), "code=%q", tc.code)
	}
}

func TestTurnstileErrorCode_Error(t *testing.T) {
	// Error() must delegate to String() so ErrorCode can be returned
	// through the standard error interface and behave identically.
	code := turnstile.ErrorCode("internal-error")
	assert.Equal(t, code.String(), code.Error())
	assert.Equal(t, "An internal error happened while validating the response. The request can be retried.", code.Error())
}
