// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package timeutil

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTimeStampNanoNow(t *testing.T) {
	before := time.Now().UnixNano()
	tsn := TimeStampNanoNow()
	after := time.Now().UnixNano()

	assert.GreaterOrEqual(t, int64(tsn), before)
	assert.LessOrEqual(t, int64(tsn), after)
}

func TestTimeStampNanoAsTimeInLocation(t *testing.T) {
	ref := time.Date(2024, time.March, 15, 12, 30, 45, 123456789, time.UTC)
	tsn := TimeStampNano(ref.UnixNano())

	utc := tsn.AsTimeInLocation(time.UTC)
	assert.True(t, utc.Equal(ref), "got %v want %v", utc, ref)
	assert.Equal(t, time.UTC, utc.Location())
	// nanosecond precision is preserved by time.Unix(0, n)
	assert.Equal(t, ref.Nanosecond(), utc.Nanosecond())

	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("cannot load America/New_York: %v", err)
	}
	converted := tsn.AsTimeInLocation(ny)
	assert.True(t, converted.Equal(ref), "got %v want %v", converted, ref)
	assert.Equal(t, ny, converted.Location())
}
