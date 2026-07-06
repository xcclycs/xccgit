// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package tailmsg

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewMsgRecorder(t *testing.T) {
	recorder := NewMsgRecorder(10)
	assert.NotNil(t, recorder)
	assert.Empty(t, recorder.GetRecords())
}

func TestMsgRecorderRecordAndGet(t *testing.T) {
	recorder := NewMsgRecorder(10)

	recorder.Record("message 1")
	recorder.Record("message 2")
	recorder.Record("message 3")

	records := recorder.GetRecords()
	assert.Len(t, records, 3)
	assert.Equal(t, "message 1", records[0].Content)
	assert.Equal(t, "message 2", records[1].Content)
	assert.Equal(t, "message 3", records[2].Content)

	assert.False(t, records[0].Time.IsZero())
	assert.False(t, records[1].Time.IsZero())
	assert.False(t, records[2].Time.IsZero())
}

func TestMsgRecorderLimit(t *testing.T) {
	recorder := NewMsgRecorder(3)

	recorder.Record("msg 1")
	recorder.Record("msg 2")
	recorder.Record("msg 3")
	recorder.Record("msg 4")
	recorder.Record("msg 5")

	records := recorder.GetRecords()
	assert.Len(t, records, 3)
	assert.Equal(t, "msg 3", records[0].Content)
	assert.Equal(t, "msg 4", records[1].Content)
	assert.Equal(t, "msg 5", records[2].Content)
}

func TestMsgRecorderLimitExact(t *testing.T) {
	recorder := NewMsgRecorder(2)

	recorder.Record("msg 1")
	recorder.Record("msg 2")

	records := recorder.GetRecords()
	assert.Len(t, records, 2)
	assert.Equal(t, "msg 1", records[0].Content)
	assert.Equal(t, "msg 2", records[1].Content)
}

func TestMsgRecorderEmpty(t *testing.T) {
	recorder := NewMsgRecorder(5)
	records := recorder.GetRecords()
	assert.Empty(t, records)
	assert.NotNil(t, records)
}

func TestMsgRecorderGetRecordsCopy(t *testing.T) {
	recorder := NewMsgRecorder(10)
	recorder.Record("original")
	recorder.Record("second")

	records := recorder.GetRecords()
	assert.Len(t, records, 2)

	records = append(records, &MsgRecord{Content: "extra"})

	records2 := recorder.GetRecords()
	assert.Len(t, records2, 2)
}

func TestMsgRecorderConcurrent(t *testing.T) {
	recorder := NewMsgRecorder(1000)
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			recorder.Record("msg")
		}(i)
	}
	wg.Wait()

	records := recorder.GetRecords()
	assert.Len(t, records, 100)
}

func TestMsgRecorderConcurrentWithLimit(t *testing.T) {
	recorder := NewMsgRecorder(50)
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			recorder.Record("msg")
		}(i)
	}
	wg.Wait()

	records := recorder.GetRecords()
	assert.Len(t, records, 50)
}

func TestManagerGetters(t *testing.T) {
	manager := GetManager()
	assert.NotNil(t, manager)
	assert.NotNil(t, manager.GetTraceRecorder())
	assert.NotNil(t, manager.GetLogRecorder())

	assert.Same(t, manager, GetManager())
}

func TestManagerTraceRecorderLimit(t *testing.T) {
	manager := GetManager()
	traceRecorder := manager.GetTraceRecorder()

	for i := 0; i < 200; i++ {
		traceRecorder.Record("trace")
	}

	records := traceRecorder.GetRecords()
	assert.Len(t, records, 100)
}

func TestManagerLogRecorderLimit(t *testing.T) {
	manager := GetManager()
	logRecorder := manager.GetLogRecorder()

	for i := 0; i < 2000; i++ {
		logRecorder.Record("log")
	}

	records := logRecorder.GetRecords()
	assert.Len(t, records, 1000)
}
