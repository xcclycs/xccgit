// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package timeutil

import (
	"testing"
	"time"

	"gitea.dev/modules/setting"

	"github.com/stretchr/testify/assert"
)

func TestTimeStampNow(t *testing.T) {
	now := time.Now()
	ts := TimeStampNow()
	assert.GreaterOrEqual(t, int64(ts), now.Unix())
	assert.LessOrEqual(t, int64(ts), now.Unix()+2)
}

func TestTimeStampMock(t *testing.T) {
	mockTime := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC)
	unmock := MockSet(mockTime)
	defer unmock()

	ts := TimeStampNow()
	assert.Equal(t, TimeStamp(mockTime.Unix()), ts)

	MockUnset()
	ts = TimeStampNow()
	assert.NotEqual(t, TimeStamp(mockTime.Unix()), ts)
}

func TestTimeStampAdd(t *testing.T) {
	ts := TimeStamp(1000)
	assert.Equal(t, TimeStamp(1000+3600), ts.Add(3600))
	assert.Equal(t, TimeStamp(1000-3600), ts.Add(-3600))
	assert.Equal(t, TimeStamp(1000), ts.Add(0))
}

func TestTimeStampAddDuration(t *testing.T) {
	ts := TimeStamp(1000)
	assert.Equal(t, TimeStamp(1000+3600), ts.AddDuration(time.Hour))
	assert.Equal(t, TimeStamp(1000-3600), ts.AddDuration(-time.Hour))
	assert.Equal(t, TimeStamp(1000), ts.AddDuration(0))
	assert.Equal(t, TimeStamp(1000+1), ts.AddDuration(time.Second))
}

func TestTimeStampYear(t *testing.T) {
	ts := TimeStamp(time.Date(2025, time.June, 15, 0, 0, 0, 0, time.UTC).Unix())
	assert.Equal(t, 2025, ts.Year())

	ts = TimeStamp(time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC).Unix())
	assert.Equal(t, 2000, ts.Year())
}

func TestTimeStampAsTime(t *testing.T) {
	setting.DefaultUILocation = time.UTC
	unixTime := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC).Unix()
	ts := TimeStamp(unixTime)

	tm := ts.AsTime()
	assert.Equal(t, 2025, tm.Year())
	assert.Equal(t, time.June, tm.Month())
	assert.Equal(t, 15, tm.Day())
	assert.Equal(t, 10, tm.Hour())
	assert.Equal(t, 30, tm.Minute())
}

func TestTimeStampAsLocalTime(t *testing.T) {
	unixTime := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC).Unix()
	ts := TimeStamp(unixTime)

	tm := ts.AsLocalTime()
	assert.Equal(t, 2025, tm.Year())
	assert.Equal(t, time.June, tm.Month())
	assert.Equal(t, 15, tm.Day())
}

func TestTimeStampAsTimeInLocation(t *testing.T) {
	unixTime := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC).Unix()
	ts := TimeStamp(unixTime)

	tm := ts.AsTimeInLocation(time.UTC)
	assert.Equal(t, 10, tm.Hour())

	loc := time.FixedZone("UTC+8", 8*3600)
	tm = ts.AsTimeInLocation(loc)
	assert.Equal(t, 18, tm.Hour())
}

func TestTimeStampAsTimePtr(t *testing.T) {
	setting.DefaultUILocation = time.UTC
	unixTime := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC).Unix()
	ts := TimeStamp(unixTime)

	tmPtr := ts.AsTimePtr()
	assert.NotNil(t, tmPtr)
	assert.Equal(t, 2025, tmPtr.Year())
	assert.Equal(t, time.June, tmPtr.Month())
	assert.Equal(t, 15, tmPtr.Day())
}

func TestTimeStampAsTimePtrInLocation(t *testing.T) {
	unixTime := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC).Unix()
	ts := TimeStamp(unixTime)

	loc := time.FixedZone("UTC+8", 8*3600)
	tmPtr := ts.AsTimePtrInLocation(loc)
	assert.NotNil(t, tmPtr)
	assert.Equal(t, 18, tmPtr.Hour())
}

func TestTimeStampFormat(t *testing.T) {
	setting.DefaultUILocation = time.UTC
	unixTime := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC).Unix()
	ts := TimeStamp(unixTime)

	assert.Equal(t, "2025-06-15 10:30:00", ts.Format("2006-01-02 15:04:05"))
	assert.Equal(t, "15/06/2025", ts.Format("02/01/2006"))
}

func TestTimeStampFormatInLocation(t *testing.T) {
	unixTime := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC).Unix()
	ts := TimeStamp(unixTime)

	assert.Equal(t, "2025-06-15 10:30:00", ts.FormatInLocation("2006-01-02 15:04:05", time.UTC))

	loc := time.FixedZone("UTC+8", 8*3600)
	assert.Equal(t, "2025-06-15 18:30:00", ts.FormatInLocation("2006-01-02 15:04:05", loc))
}

func TestTimeStampFormatDate(t *testing.T) {
	setting.DefaultUILocation = time.UTC
	unixTime := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC).Unix()
	ts := TimeStamp(unixTime)

	assert.Equal(t, "2025-06-15", ts.FormatDate())
}

func TestTimeStampIsZero(t *testing.T) {
	assert.True(t, TimeStamp(0).IsZero())
	assert.True(t, TimeStamp(timeZeroUnix).IsZero())
	assert.False(t, TimeStamp(1).IsZero())
	assert.False(t, TimeStamp(time.Now().Unix()).IsZero())
}

func TestTimeStampNanoNow(t *testing.T) {
	before := time.Now().UnixNano()
	tsn := TimeStampNanoNow()
	after := time.Now().UnixNano()

	assert.GreaterOrEqual(t, int64(tsn), before)
	assert.LessOrEqual(t, int64(tsn), after)
}

func TestTimeStampNanoAsTime(t *testing.T) {
	setting.DefaultUILocation = time.UTC
	nanoTime := time.Date(2025, time.June, 15, 10, 30, 0, 123456789, time.UTC).UnixNano()
	tsn := TimeStampNano(nanoTime)

	tm := tsn.AsTime()
	assert.Equal(t, 2025, tm.Year())
	assert.Equal(t, time.June, tm.Month())
	assert.Equal(t, 15, tm.Day())
	assert.Equal(t, 10, tm.Hour())
	assert.Equal(t, 30, tm.Minute())
	assert.Equal(t, 123456789, tm.Nanosecond())
}

func TestTimeStampNanoAsTimeInLocation(t *testing.T) {
	nanoTime := time.Date(2025, time.June, 15, 10, 30, 0, 0, time.UTC).UnixNano()
	tsn := TimeStampNano(nanoTime)

	tm := tsn.AsTimeInLocation(time.UTC)
	assert.Equal(t, 10, tm.Hour())

	loc := time.FixedZone("UTC+8", 8*3600)
	tm = tsn.AsTimeInLocation(loc)
	assert.Equal(t, 18, tm.Hour())
}
