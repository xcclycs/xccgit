// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package actions

import (
	"errors"
	"testing"

	actions_model "gitea.dev/models/actions"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/util"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateVariable(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("valid variable", func(t *testing.T) {
		v, err := CreateVariable(ctx, 0, 1, "TEST_VAR", "test-value", "test description")
		assert.NoError(t, err)
		assert.NotNil(t, v)
		assert.Equal(t, int64(0), v.OwnerID)
		assert.Equal(t, int64(1), v.RepoID)
		assert.Equal(t, "TEST_VAR", v.Name)
		assert.Equal(t, "test-value", v.Data)
		assert.Equal(t, "test description", v.Description)
	})

	t.Run("invalid name", func(t *testing.T) {
		v, err := CreateVariable(ctx, 0, 1, "", "test-value", "")
		assert.Error(t, err)
		assert.Nil(t, v)
	})

	t.Run("org level variable", func(t *testing.T) {
		v, err := CreateVariable(ctx, 1, 0, "ORG_VAR", "org-value", "")
		assert.NoError(t, err)
		assert.NotNil(t, v)
		assert.Equal(t, int64(1), v.OwnerID)
		assert.Equal(t, int64(0), v.RepoID)
		assert.Equal(t, "ORG_VAR", v.Name)
	})
}

func TestUpdateVariableNameData(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	v, err := CreateVariable(ctx, 0, 1, "OLD_VAR", "old-value", "old desc")
	require.NoError(t, err)

	t.Run("update successfully", func(t *testing.T) {
		v.Name = "NEW_VAR"
		v.Data = "new-value\nwith\nnewlines"
		v.Description = "new description"

		updated, err := UpdateVariableNameData(ctx, v)
		assert.NoError(t, err)
		assert.True(t, updated)

		found, err := GetVariable(ctx, actions_model.FindVariablesOpts{
			RepoID: 1,
			Name:   "NEW_VAR",
		})
		assert.NoError(t, err)
		assert.Equal(t, "NEW_VAR", found.Name)
		assert.Equal(t, "new-value\nwith\nnewlines", found.Data)
		assert.Equal(t, "new description", found.Description)
	})

	t.Run("invalid name", func(t *testing.T) {
		v.Name = ""
		updated, err := UpdateVariableNameData(ctx, v)
		assert.Error(t, err)
		assert.False(t, updated)
	})
}

func TestGetVariable(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	v, err := CreateVariable(ctx, 0, 1, "GET_TEST", "get-value", "")
	require.NoError(t, err)

	t.Run("find by name", func(t *testing.T) {
		found, err := GetVariable(ctx, actions_model.FindVariablesOpts{
			RepoID: 1,
			Name:   "GET_TEST",
		})
		assert.NoError(t, err)
		assert.Equal(t, v.ID, found.ID)
		assert.Equal(t, "GET_TEST", found.Name)
	})

	t.Run("not found", func(t *testing.T) {
		found, err := GetVariable(ctx, actions_model.FindVariablesOpts{
			RepoID: 1,
			Name:   "NOT_EXIST",
		})
		assert.Error(t, err)
		assert.True(t, errors.Is(err, util.ErrNotExist))
		assert.Nil(t, found)
	})
}

func TestDeleteVariableByID(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	v, err := CreateVariable(ctx, 0, 1, "DELETE_BY_ID", "value", "")
	require.NoError(t, err)

	t.Run("delete existing", func(t *testing.T) {
		err := DeleteVariableByID(ctx, v.ID)
		assert.NoError(t, err)

		found, err := GetVariable(ctx, actions_model.FindVariablesOpts{
			RepoID: 1,
			Name:   "DELETE_BY_ID",
		})
		assert.Error(t, err)
		assert.True(t, errors.Is(err, util.ErrNotExist))
		assert.Nil(t, found)
	})

	t.Run("delete non-existing", func(t *testing.T) {
		err := DeleteVariableByID(ctx, 99999)
		assert.NoError(t, err)
	})
}

func TestDeleteVariableByName(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	_, err := CreateVariable(ctx, 0, 1, "DELETE_BY_NAME", "value", "")
	require.NoError(t, err)

	t.Run("delete existing", func(t *testing.T) {
		err := DeleteVariableByName(ctx, 0, 1, "DELETE_BY_NAME")
		assert.NoError(t, err)

		found, err := GetVariable(ctx, actions_model.FindVariablesOpts{
			RepoID: 1,
			Name:   "DELETE_BY_NAME",
		})
		assert.Error(t, err)
		assert.True(t, errors.Is(err, util.ErrNotExist))
		assert.Nil(t, found)
	})

	t.Run("delete non-existing", func(t *testing.T) {
		err := DeleteVariableByName(ctx, 0, 1, "NOT_EXIST")
		assert.Error(t, err)
		assert.True(t, errors.Is(err, util.ErrNotExist))
	})
}