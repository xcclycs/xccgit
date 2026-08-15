// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package timeutil

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTimeStampNanoNow(t *testing.T) {
	now := time.Now().UnixNano()
	tsn := TimeStampNanoNow()
	assert.GreaterOrEqual(t, int64(tsn), now-1_000_000)
	assert.LessOrEqual(t, int64(tsn), now+1_000_000)
}

func TestTimeStampNanoAsTime(t *testing.T) {
	tsn := TimeStampNano(time.Date(2024, 3, 1, 14, 0, 0, 123456789, time.UTC).UnixNano())
	tm := tsn.AsTime()
	assert.Equal(t, int64(tsn), tm.UnixNano())
}

func TestTimeStampNanoAsTimeInLocation(t *testing.T) {
	tsn := TimeStampNano(0)
	loc := time.FixedZone("NanoTest", 7200)
	tm := tsn.AsTimeInLocation(loc)
	assert.Equal(t, loc, tm.Location())
}
