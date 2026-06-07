// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package v1_27

import (
	"gitea.dev/models/db"

	"xorm.io/xorm"
)

func AddAIPresetInstallCommandFields(x db.EngineMigration) error {
	type AIPreset struct {
		InstallCommands string `xorm:"text"`
		StartCommand    string `xorm:"varchar(1024)"`
	}
	type AIInstance struct {
		InstallCommands string `xorm:"text"`
		StartCommand    string `xorm:"varchar(1024)"`
	}
	_, err := x.SyncWithOptions(xorm.SyncOptions{IgnoreDropIndices: true}, new(AIPreset))
	if err != nil {
		return err
	}
	_, err = x.SyncWithOptions(xorm.SyncOptions{IgnoreDropIndices: true}, new(AIInstance))
	return err
}