// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package tailmsg

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecordBasic(t *testing.T) {
	r := NewMsgRecorder(5)
	r.Record("a")
	r.Record("b")

	recs := r.GetRecords()
	require.Len(t, recs, 2)
	assert.Equal(t, "a", recs[0].Content)
	assert.Equal(t, "b", recs[1].Content)
	assert.False(t, recs[0].Time.IsZero())
	assert.False(t, recs[1].Time.IsZero())
}

func TestRecordRingBuffer(t *testing.T) {
	r := NewMsgRecorder(3)
	r.Record("a")
	r.Record("b")
	r.Record("c")
	r.Record("d")
	r.Record("e")

	recs := r.GetRecords()
	require.Len(t, recs, 3)
	assert.Equal(t, "c", recs[0].Content)
	assert.Equal(t, "d", recs[1].Content)
	assert.Equal(t, "e", recs[2].Content)
}

func TestRecordZeroLimit(t *testing.T) {
	r := NewMsgRecorder(0)
	r.Record("a")
	r.Record("b")

	// limit=0 -> every record exceeds limit, should be empty
	recs := r.GetRecords()
	assert.Empty(t, recs)
}

func TestGetRecordsReturnsCopy(t *testing.T) {
	r := NewMsgRecorder(10)
	r.Record("a")

	recs1 := r.GetRecords()
	recs1[0].Content = "mutated"

	recs2 := r.GetRecords()
	require.Len(t, recs2, 1)
	assert.Equal(t, "a", recs2[0].Content)
}

func TestConcurrentAccess(t *testing.T) {
	r := NewMsgRecorder(1000)

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				r.Record("w")
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = r.GetRecords()
			}
		}()
	}
	wg.Wait()

	recs := r.GetRecords()
	assert.LessOrEqual(t, len(recs), 1000)
}

func TestManagerSingletons(t *testing.T) {
	m1 := GetManager()
	m2 := GetManager()
	assert.Same(t, m1, m2)

	assert.NotNil(t, m1.GetTraceRecorder())
	assert.NotNil(t, m1.GetLogRecorder())

	m1.GetTraceRecorder().Record("trace-1")
	m1.GetLogRecorder().Record("log-1")

	assert.Len(t, m1.GetTraceRecorder().GetRecords(), 1)
	assert.Len(t, m1.GetLogRecorder().GetRecords(), 1)
}
