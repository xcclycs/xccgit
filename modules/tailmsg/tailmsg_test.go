// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package tailmsg

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMsgRecorder_BasicRecordAndRetrieve(t *testing.T) {
	r := NewMsgRecorder(10)
	r.Record("first")
	r.Record("second")

	got := r.GetRecords()
	assert.Len(t, got, 2)
	assert.Equal(t, "first", got[0].Content)
	assert.Equal(t, "second", got[1].Content)
	assert.WithinDuration(t, time.Now(), got[0].Time, time.Second)
}

func TestMsgRecorder_HonorsLimit(t *testing.T) {
	const limit = 3
	r := NewMsgRecorder(limit)
	for i := 0; i < 10; i++ {
		r.Record(string(rune('a' + i)))
	}
	got := r.GetRecords()
	assert.Len(t, got, limit)
	// Oldest entries must be dropped; the latest 3 should remain in order.
	assert.Equal(t, "h", got[0].Content)
	assert.Equal(t, "i", got[1].Content)
	assert.Equal(t, "j", got[2].Content)
}

func TestMsgRecorder_GetReturnsCopy(t *testing.T) {
	// The returned slice must be a copy: mutating it must not affect the
	// recorder's internal state, and vice-versa.
	r := NewMsgRecorder(5)
	r.Record("a")

	got := r.GetRecords()
	got[0] = nil // mutate caller's copy
	again := r.GetRecords()
	assert.Equal(t, "a", again[0].Content)
}

func TestMsgRecorder_ConcurrentAccess(t *testing.T) {
	// Race-detector friendly: many writers and readers running in parallel
	// must not panic, must keep the limit invariant, and must never see a
	// torn write on the record slice.
	const (
		limit     = 100
		writers   = 8
		perWriter = 500
		readers   = 8
		readIters = 200
	)
	r := NewMsgRecorder(limit)

	var wg sync.WaitGroup
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWriter; j++ {
				r.Record("msg")
			}
		}()
	}
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < readIters; j++ {
				got := r.GetRecords()
				assert.LessOrEqual(t, len(got), limit,
					"recorder must never expose more than the limit")
			}
		}()
	}
	wg.Wait()
}

func TestGetManager_Singleton(t *testing.T) {
	// The Manager is created exactly once across calls. Both recorders must
	// be non-nil and independent (recording on one does not appear on the
	// other).
	m1 := GetManager()
	m2 := GetManager()
	assert.Same(t, m1, m2, "GetManager must return the same instance")

	trace := m1.GetTraceRecorder()
	log := m1.GetLogRecorder()
	assert.NotNil(t, trace)
	assert.NotNil(t, log)

	// Record a sentinel on the trace recorder; the log recorder must not
	// observe it. This proves the two recorders do not share storage.
	trace.Record("only-on-trace")
	for _, rec := range log.GetRecords() {
		assert.NotEqual(t, "only-on-trace", rec.Content,
			"trace and log recorders must not share backing storage")
	}
}
