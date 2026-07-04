// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package process

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestProcessToProcess(t *testing.T) {
	now := time.Now()
	cancelCalled := false
	cancelFunc := func(cause ...error) {
		cancelCalled = true
	}

	p := &process{
		PID:         IDType("123"),
		ParentPID:   IDType("456"),
		Description: "test process",
		Start:       now,
		Cancel:      cancelFunc,
		Type:        NormalProcessType,
	}

	result := p.toProcess()

	assert.Equal(t, IDType("123"), result.PID)
	assert.Equal(t, IDType("456"), result.ParentPID)
	assert.Equal(t, "test process", result.Description)
	assert.Equal(t, now, result.Start)
	assert.Equal(t, NormalProcessType, result.Type)

	p.Cancel()
	assert.True(t, cancelCalled)
}

func TestProcessTypes(t *testing.T) {
	assert.Equal(t, "system", SystemProcessType)
	assert.Equal(t, "request", RequestProcessType)
	assert.Equal(t, "normal", NormalProcessType)
	assert.Equal(t, "none", NoneProcessType)
}