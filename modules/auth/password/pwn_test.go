// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package password

import (
	"context"
	"errors"
	"testing"

	"gitea.dev/modules/setting"

	"github.com/stretchr/testify/assert"
)

func TestIsPwned(t *testing.T) {
	original := setting.PasswordCheckPwn
	defer func() { setting.PasswordCheckPwn = original }()

	t.Run("pwn check disabled", func(t *testing.T) {
		setting.PasswordCheckPwn = false
		err := IsPwned(context.Background(), "anypassword")
		assert.NoError(t, err)
	})
}

func TestIsErrIsPwnedRequest(t *testing.T) {
	err := ErrIsPwnedRequest{err: errors.New("test error")}
	assert.True(t, IsErrIsPwnedRequest(err))
	assert.False(t, IsErrIsPwnedRequest(errors.New("other error")))
	assert.False(t, IsErrIsPwnedRequest(nil))
}

func TestErrIsPwnedRequestMethods(t *testing.T) {
	originalErr := errors.New("underlying error")
	err := ErrIsPwnedRequest{err: originalErr}

	assert.Contains(t, err.Error(), "Have-I-Been-Pwned")
	assert.Contains(t, err.Error(), "underlying error")
	assert.Equal(t, originalErr, err.Unwrap())
}