// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package queue

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBackoffRetErr(t *testing.T) {
	testCases := []struct {
		name      string
		fn        func() (retry bool, ret int, err error)
		timeout   time.Duration
		expectErr bool
		expected  int
	}{
		{
			name: "Succeed on first call",
			fn: func() (retry bool, ret int, err error) {
				return false, 42, nil
			},
			timeout:   100 * time.Millisecond,
			expectErr: false,
			expected:  42,
		},
		{
			name: "Retry once then succeed",
			fn: func() (retry bool, ret int, err error) {
				return true, 0, nil
			},
			timeout:   100 * time.Millisecond,
			expectErr: true,
			expected:  0,
		},
		{
			name: "Function returns error",
			fn: func() (retry bool, ret int, err error) {
				return false, 0, errors.New("test error")
			},
			timeout:   100 * time.Millisecond,
			expectErr: true,
			expected:  0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
			defer cancel()

			ret, err := backoffRetErr(ctx, 1*time.Millisecond, 10*time.Millisecond, nil, tc.fn)

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expected, ret)
			}
		})
	}
}

func TestBackoffErr(t *testing.T) {
	testCases := []struct {
		name      string
		fn        func() (retry bool, err error)
		timeout   time.Duration
		expectErr bool
	}{
		{
			name: "Succeed on first call",
			fn: func() (retry bool, err error) {
				return false, nil
			},
			timeout:   100 * time.Millisecond,
			expectErr: false,
		},
		{
			name: "Retry until timeout",
			fn: func() (retry bool, err error) {
				return true, nil
			},
			timeout:   50 * time.Millisecond,
			expectErr: true,
		},
		{
			name: "Function returns error",
			fn: func() (retry bool, err error) {
				return false, errors.New("test error")
			},
			timeout:   100 * time.Millisecond,
			expectErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), tc.timeout)
			defer cancel()

			err := backoffErr(ctx, 1*time.Millisecond, 10*time.Millisecond, nil, tc.fn)

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestBackoffWithContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	fnCalled := false
	fn := func() (retry bool, ret int, err error) {
		fnCalled = true
		return true, 0, nil
	}

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	_, err := backoffRetErr(ctx, 1*time.Millisecond, 10*time.Millisecond, nil, fn)

	assert.ErrorIs(t, err, context.Canceled)
	assert.True(t, fnCalled)
}

func TestMockBackoffDuration(t *testing.T) {
	oldBegin, oldUpper := backoffBegin, backoffUpper

	restore := mockBackoffDuration(100 * time.Millisecond)
	assert.Equal(t, 100*time.Millisecond, backoffBegin)
	assert.Equal(t, 100*time.Millisecond, backoffUpper)

	restore()
	assert.Equal(t, oldBegin, backoffBegin)
	assert.Equal(t, oldUpper, backoffUpper)
}