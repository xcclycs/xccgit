// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogIndexes_EmptyIndexes(t *testing.T) {
	indexes := LogIndexes{}
	data, err := indexes.ToDB()
	assert.NoError(t, err)
	assert.Empty(t, data)

	var decoded LogIndexes
	err = decoded.FromDB(data)
	assert.NoError(t, err)
	assert.Empty(t, decoded)
}

func TestLogIndexes_LargeValues(t *testing.T) {
	indexes := LogIndexes{int64(1) << 62, -(int64(1) << 62)}
	data, err := indexes.ToDB()
	assert.NoError(t, err)

	var decoded LogIndexes
	err = decoded.FromDB(data)
	assert.NoError(t, err)
	assert.Equal(t, indexes, decoded)
}

func TestLogIndexes_RoundTrip(t *testing.T) {
	testCases := []struct {
		name    string
		indexes LogIndexes
	}{
		{"single_value", LogIndexes{1}},
		{"multiple_values", LogIndexes{1, 100, 500, 1000}},
		{"negative_values", LogIndexes{-1, -100, -500}},
		{"mixed_values", LogIndexes{0, -1, 1, -100, 100}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.indexes.ToDB()
			assert.NoError(t, err)

			var decoded LogIndexes
			err = decoded.FromDB(data)
			assert.NoError(t, err)
			assert.Equal(t, tc.indexes, decoded)
		})
	}
}