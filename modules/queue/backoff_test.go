// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package queue

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBackoffRetErr_SuccessNoRetry(t *testing.T) {
	calls := 0
	ret, err := backoffRetErr[int](context.Background(), 1*time.Millisecond, 10*time.Millisecond, nil,
		func() (retry bool, ret int, err error) {
			calls++
			return false, 42, nil
		})
	assert.NoError(t, err)
	assert.Equal(t, 42, ret)
	assert.Equal(t, 1, calls)
}

func TestBackoffRetErr_RetryThenSuccess(t *testing.T) {
	restore := mockBackoffDuration(1 * time.Millisecond)
	defer restore()

	calls := 0
	ret, err := backoffRetErr[string](context.Background(), 1*time.Millisecond, 10*time.Millisecond, nil,
		func() (retry bool, ret string, err error) {
			calls++
			if calls < 3 {
				return true, "", nil
			}
			return false, "done", nil
		})
	assert.NoError(t, err)
	assert.Equal(t, "done", ret)
	assert.Equal(t, 3, calls)
}

func TestBackoffRetErr_FunctionErrorReturnsImmediately(t *testing.T) {
	calls := 0
	myErr := errors.New("boom")
	ret, err := backoffRetErr[bool](context.Background(), 1*time.Millisecond, 10*time.Millisecond, nil,
		func() (retry bool, ret bool, err error) {
			calls++
			return true, false, myErr
		})
	assert.ErrorIs(t, err, myErr)
	assert.Equal(t, false, ret)
	assert.Equal(t, 1, calls)
}

func TestBackoffRetErr_ContextCancelled(t *testing.T) {
	restore := mockBackoffDuration(10 * time.Millisecond)
	defer restore()

	ctx, cancel := context.WithCancel(context.Background())

	calls := atomic.Int32{}
	go func() {
		time.Sleep(5 * time.Millisecond)
		cancel()
	}()

	ret, err := backoffRetErr[struct{}](ctx, 10*time.Millisecond, 50*time.Millisecond, nil,
		func() (retry bool, ret struct{}, err error) {
			calls.Add(1)
			return true, struct{}{}, nil
		})
	assert.ErrorIs(t, err, context.Canceled)
	assert.NotNil(t, ret)
	assert.Greater(t, calls.Load(), int32(0))
}

func TestBackoffRetErr_DeadlineExceeded(t *testing.T) {
	restore := mockBackoffDuration(1 * time.Millisecond)
	defer restore()

	end := make(chan time.Time, 1)
	go func() {
		time.Sleep(5 * time.Millisecond)
		end <- time.Now()
	}()

	_, err := backoffRetErr[int](context.Background(), 1*time.Millisecond, 10*time.Millisecond, end,
		func() (retry bool, ret int, err error) {
			return true, 0, nil
		})
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestBackoffErr_Delegates(t *testing.T) {
	calls := 0
	err := backoffErr(context.Background(), 1*time.Millisecond, 5*time.Millisecond, nil,
		func() (retry bool, err error) {
			calls++
			return false, nil
		})
	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
}

func TestBackoffErr_RetryExhaustedByContext(t *testing.T) {
	restore := mockBackoffDuration(1 * time.Millisecond)
	defer restore()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(3 * time.Millisecond)
		cancel()
	}()

	calls := 0
	err := backoffErr(ctx, 1*time.Millisecond, 10*time.Millisecond, nil,
		func() (retry bool, err error) {
			calls++
			return true, nil
		})
	assert.ErrorIs(t, err, context.Canceled)
	assert.Greater(t, calls, 0)
}

func TestBackoffRetErr_ExponentialBackoff(t *testing.T) {
	restore := mockBackoffDuration(1 * time.Millisecond)
	defer restore()

	var observed []time.Duration
	start := time.Now()

	_, _ = backoffRetErr[int](context.Background(), 1*time.Millisecond, 8*time.Millisecond, nil,
		func() (retry bool, ret int, err error) {
			elapsed := time.Since(start)
			observed = append(observed, elapsed)
			if len(observed) >= 4 {
				return false, 0, nil
			}
			return true, 0, nil
		})

	assert.GreaterOrEqual(t, len(observed), 4)
	for i := 2; i < len(observed); i++ {
		assert.GreaterOrEqual(t, observed[i], observed[i-1], "each subsequent attempt should not be earlier than previous")
	}
}
