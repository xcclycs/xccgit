// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package secrets

import (
	"errors"
	"testing"

	"gitea.dev/models/db"
	secret_model "gitea.dev/models/secret"
	"gitea.dev/models/unittest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateOrUpdateSecret(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("CreateNewSecret", func(t *testing.T) {
		secret, created, err := CreateOrUpdateSecret(ctx, 0, 1, "TEST_SECRET", "test-value", "test description")
		require.NoError(t, err)
		require.True(t, created)
		require.NotNil(t, secret)
		assert.Equal(t, "TEST_SECRET", secret.Name)
		assert.Equal(t, "test description", secret.Description)
		assert.Equal(t, int64(1), secret.RepoID)
		assert.Equal(t, int64(0), secret.OwnerID)
	})

	t.Run("UpdateExistingSecret", func(t *testing.T) {
		secret, err := secret_model.InsertEncryptedSecret(ctx, 0, 1, "EXISTING_SECRET", "old-value", "old description")
		require.NoError(t, err)

		updatedSecret, created, err := CreateOrUpdateSecret(ctx, 0, 1, "EXISTING_SECRET", "new-value", "new description")
		require.NoError(t, err)
		require.False(t, created)
		require.Equal(t, secret.ID, updatedSecret.ID)

		found, err := db.Find[secret_model.Secret](ctx, secret_model.FindSecretsOptions{SecretID: secret.ID})
		require.NoError(t, err)
		require.Len(t, found, 1)
		assert.Equal(t, "new description", found[0].Description)
	})

	t.Run("InvalidName", func(t *testing.T) {
		secret, created, err := CreateOrUpdateSecret(ctx, 0, 1, "invalid name", "value", "")
		require.Error(t, err)
		require.Nil(t, secret)
		require.False(t, created)
	})

	t.Run("ForbiddenPrefix", func(t *testing.T) {
		secret, created, err := CreateOrUpdateSecret(ctx, 0, 1, "GITEA_TEST", "value", "")
		require.Error(t, err)
		require.Nil(t, secret)
		require.False(t, created)
	})

	t.Run("CIReservedName", func(t *testing.T) {
		secret, created, err := CreateOrUpdateSecret(ctx, 0, 1, "CI", "value", "")
		require.Error(t, err)
		require.Nil(t, secret)
		require.False(t, created)
	})
}

func TestDeleteSecretByID(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("DeleteExistingSecret", func(t *testing.T) {
		secret, err := secret_model.InsertEncryptedSecret(ctx, 0, 1, "DELETE_TEST", "value", "")
		require.NoError(t, err)

		err = DeleteSecretByID(ctx, 0, 1, secret.ID)
		require.NoError(t, err)

		found, err := db.Find[secret_model.Secret](ctx, secret_model.FindSecretsOptions{SecretID: secret.ID})
		require.NoError(t, err)
		require.Len(t, found, 0)
	})

	t.Run("DeleteNonExistentSecret", func(t *testing.T) {
		err := DeleteSecretByID(ctx, 0, 1, 999999)
		require.Error(t, err)
		assert.True(t, errors.As(err, &secret_model.ErrSecretNotFound{}))
	})
}

func TestDeleteSecretByName(t *testing.T) {
	assert.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	t.Run("DeleteExistingSecret", func(t *testing.T) {
		_, err := secret_model.InsertEncryptedSecret(ctx, 0, 1, "DELETE_BY_NAME", "value", "")
		require.NoError(t, err)

		err = DeleteSecretByName(ctx, 0, 1, "DELETE_BY_NAME")
		require.NoError(t, err)

		found, err := db.Find[secret_model.Secret](ctx, secret_model.FindSecretsOptions{Name: "DELETE_BY_NAME", RepoID: 1})
		require.NoError(t, err)
		require.Len(t, found, 0)
	})

	t.Run("DeleteNonExistentSecret", func(t *testing.T) {
		err := DeleteSecretByName(ctx, 0, 1, "NONEXISTENT_SECRET")
		require.Error(t, err)
		assert.True(t, errors.As(err, &secret_model.ErrSecretNotFound{}))
	})
}