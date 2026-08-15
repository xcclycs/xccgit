// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package timeutil

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTimeStampNow(t *testing.T) {
	now := time.Now().Unix()
	ts := TimeStampNow()
	assert.GreaterOrEqual(t, int64(ts), now-1)
	assert.LessOrEqual(t, int64(ts), now+1)
}

func TestTimeStampNow_Mock(t *testing.T) {
	mockTime := time.Date(2020, 6, 15, 12, 30, 0, 0, time.UTC)
	restore := MockSet(mockTime)
	defer restore()

	ts := TimeStampNow()
	assert.Equal(t, mockTime.Unix(), int64(ts))
}

func TestTimeStampAdd(t *testing.T) {
	ts := TimeStamp(1000)
	assert.Equal(t, TimeStamp(1100), ts.Add(100))
	assert.Equal(t, TimeStamp(900), ts.Add(-100))
}

func TestTimeStampAddDuration(t *testing.T) {
	ts := TimeStamp(1000)
	assert.Equal(t, TimeStamp(1060), ts.AddDuration(time.Minute))
	assert.Equal(t, TimeStamp(4600), ts.AddDuration(time.Hour))
}

func TestTimeStampYear(t *testing.T) {
	ts := TimeStamp(time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC).Unix())
	assert.Equal(t, 2023, ts.Year())
}

func TestTimeStampAsTime(t *testing.T) {
	ts := TimeStamp(0)
	tm := ts.AsTime()
	assert.Equal(t, time.Unix(0, 0).In(tm.Location()).Unix(), tm.Unix())
}

func TestTimeStampAsLocalTime(t *testing.T) {
	ts := TimeStamp(1700000000)
	tm := ts.AsLocalTime()
	assert.Equal(t, int64(ts), tm.Unix())
}

func TestTimeStampAsTimeInLocation(t *testing.T) {
	ts := TimeStamp(0)
	loc := time.FixedZone("TestZone", 3600)
	tm := ts.AsTimeInLocation(loc)
	assert.Equal(t, loc, tm.Location())
}

func TestTimeStampAsTimePtr(t *testing.T) {
	ts := TimeStamp(1700000000)
	tm := ts.AsTimePtr()
	assert.NotNil(t, tm)
	assert.Equal(t, int64(ts), tm.Unix())
}

func TestTimeStampAsTimePtrInLocation(t *testing.T) {
	ts := TimeStamp(1700000000)
	loc := time.FixedZone("TestZone", -3600)
	tm := ts.AsTimePtrInLocation(loc)
	assert.NotNil(t, tm)
	assert.Equal(t, loc, tm.Location())
}

func TestTimeStampFormat(t *testing.T) {
	ts := TimeStamp(time.Date(2023, 6, 15, 10, 30, 0, 0, time.UTC).Unix())
	s := ts.Format("2006-01-02 15:04")
	assert.Contains(t, s, "2023-06-15")
}

func TestTimeStampFormatInLocation(t *testing.T) {
	ts := TimeStamp(time.Date(2023, 6, 15, 10, 30, 0, 0, time.UTC).Unix())
	loc := time.UTC
	s := ts.FormatInLocation("2006-01-02 15:04", loc)
	assert.Equal(t, "2023-06-15 10:30", s)
}

func TestTimeStampFormatDate(t *testing.T) {
	ts := TimeStamp(time.Date(2023, 12, 25, 0, 0, 0, 0, time.UTC).Unix())
	assert.Equal(t, "2023-12-25", ts.FormatDate())
}

func TestTimeStampIsZero(t *testing.T) {
	assert.True(t, TimeStamp(0).IsZero())
	assert.True(t, TimeStamp(time.Time{}.Unix()).IsZero())
	assert.False(t, TimeStamp(1).IsZero())
	assert.False(t, TimeStamp(-1).IsZero())
}
