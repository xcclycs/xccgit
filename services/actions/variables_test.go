// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"testing"

	actions_model "gitea.dev/models/actions"
	"gitea.dev/models/db"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/util"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateVariable(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("creates valid variable", func(t *testing.T) {
		v, err := CreateVariable(ctx, 1, 4, "TEST_VAR", "test-value", "test description")
		require.NoError(t, err)
		assert.Equal(t, "TEST_VAR", v.Name)
		assert.Equal(t, "test-value", v.Data)
		assert.Equal(t, "test description", v.Description)
	})

	t.Run("rejects invalid variable name", func(t *testing.T) {
		_, err := CreateVariable(ctx, 1, 4, "invalid name", "value", "")
		assert.Error(t, err)
	})

	t.Run("normalizes EOL in data", func(t *testing.T) {
		v, err := CreateVariable(ctx, 1, 4, "EOL_VAR", "line1\r\nline2\nline3", "")
		require.NoError(t, err)
		assert.Equal(t, "line1\nline2\nline3", v.Data)
	})
}

func TestUpdateVariableNameData(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("updates existing variable", func(t *testing.T) {
		v, err := CreateVariable(ctx, 1, 4, "UPDATE_TEST", "original", "")
		require.NoError(t, err)

		v.Name = "UPDATED_NAME"
		v.Data = "updated value"
		v.Description = "updated desc"

		updated, err := UpdateVariableNameData(ctx, v)
		require.NoError(t, err)
		assert.True(t, updated)

		refetched, err := GetVariable(ctx, actions_model.FindVariablesOpts{
			OwnerID: 1,
			RepoID:  4,
			Name:    "UPDATED_NAME",
		})
		require.NoError(t, err)
		assert.Equal(t, "updated value", refetched.Data)
		assert.Equal(t, "updated desc", refetched.Description)
	})

	t.Run("rejects invalid name during update", func(t *testing.T) {
		v, err := CreateVariable(ctx, 1, 4, "VALID_VAR", "value", "")
		require.NoError(t, err)

		v.Name = "invalid name"
		_, err = UpdateVariableNameData(ctx, v)
		assert.Error(t, err)
	})
}

func TestDeleteVariableByID(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("deletes existing variable", func(t *testing.T) {
		v, err := CreateVariable(ctx, 1, 4, "DELETE_ME", "value", "")
		require.NoError(t, err)

		err = DeleteVariableByID(ctx, v.ID)
		assert.NoError(t, err)

		_, err = GetVariable(ctx, actions_model.FindVariablesOpts{
			OwnerID: 1,
			RepoID:  4,
			Name:    "DELETE_ME",
		})
		assert.Error(t, err)
		assert.True(t, util.IsErrNotExist(err))
	})

	t.Run("fails on non-existent variable", func(t *testing.T) {
		err := DeleteVariableByID(ctx, 999999)
		assert.Error(t, err)
	})
}

func TestDeleteVariableByName(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("deletes variable by name", func(t *testing.T) {
		_, err := CreateVariable(ctx, 1, 4, "DELETE_BY_NAME", "value", "")
		require.NoError(t, err)

		err = DeleteVariableByName(ctx, 1, 4, "DELETE_BY_NAME")
		assert.NoError(t, err)

		_, err = GetVariable(ctx, actions_model.FindVariablesOpts{
			OwnerID: 1,
			RepoID:  4,
			Name:    "DELETE_BY_NAME",
		})
		assert.Error(t, err)
	})
}

func TestGetVariable(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("retrieves existing variable", func(t *testing.T) {
		v, err := CreateVariable(ctx, 1, 4, "GET_TEST", "value", "")
		require.NoError(t, err)

		retrieved, err := GetVariable(ctx, actions_model.FindVariablesOpts{
			OwnerID: 1,
			RepoID:  4,
			Name:    "GET_TEST",
		})
		require.NoError(t, err)
		assert.Equal(t, v.ID, retrieved.ID)
	})

	t.Run("returns error for non-existent variable", func(t *testing.T) {
		_, err := GetVariable(ctx, actions_model.FindVariablesOpts{
			OwnerID: 1,
			RepoID:  4,
			Name:    "NON_EXISTENT",
		})
		assert.Error(t, err)
		assert.True(t, util.IsErrNotExist(err))
	})
}

func TestMain(m *testing.M) {
	unittest.MainTest(m)
}