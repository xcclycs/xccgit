// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package ai

import (
	"context"
	"fmt"
	"time"

	"gitea.dev/models/db"
	"gitea.dev/modules/timeutil"
)

// AIInstance represents a Docker-based AI instance (openclaw, opencode, etc.)
type AIInstance struct {
	ID              int64                  `xorm:"pk autoincr"`
	UserID          int64                  `xorm:"index"` // owner
	Name            string                 `xorm:"varchar(255)"`
	Image           string                 `xorm:"varchar(512)"` // Docker image
	RepoID          int64                  `xorm:"index"`        // linked repo, 0=none
	Branch          string                 `xorm:"varchar(255)"` // git branch to sync
	ContainerPort   int                     // internal container port
	HostPort        int                     // auto-assigned host port
	ContainerID     string                 `xorm:"varchar(128)"` // Docker container ID
	Status          string                 `xorm:"varchar(32)"`  // running, stopped, error
	EnvVars         string                 `xorm:"text"`         // JSON extra env vars
	InstallCommands string                 `xorm:"text"`         // optional install commands
	StartCommand    string                 `xorm:"varchar(1024)"` // optional start command
	UsePreset       bool                   // whether using admin preset
	PresetName      string                 `xorm:"varchar(255)"` // admin preset name
	Created         timeutil.TimeStamp     `xorm:"created"`
	Updated         timeutil.TimeStamp     `xorm:"updated"`
}

func init() {
	db.RegisterModel(new(AIInstance))
	db.RegisterModel(new(AIPreset))
}

func (i *AIInstance) TableName() string {
	return "ai_instance"
}

// AIPreset is an admin-defined template for AI instances
type AIPreset struct {
	ID              int64              `xorm:"pk autoincr"`
	Name            string             `xorm:"varchar(255) unique"`
	Description     string             `xorm:"text"`
	Image           string             `xorm:"varchar(512)"`
	ContainerPort   int
	EnvVars         string             `xorm:"text"` // JSON env vars
	InstallCommands string             `xorm:"text"` // optional install commands
	StartCommand    string             `xorm:"varchar(1024)"` // optional start command
	Created         timeutil.TimeStamp `xorm:"created"`
	Updated         timeutil.TimeStamp `xorm:"updated"`
}

func (p *AIPreset) TableName() string {
	return "ai_preset"
}

// GetAIInstances returns all instances, optionally filtered by user
func GetAIInstances(ctx context.Context, userID int64) ([]*AIInstance, error) {
	instances := make([]*AIInstance, 0)
	e := db.GetEngine(ctx)
	if userID > 0 {
		e = e.Where("user_id = ?", userID)
	}
	return instances, e.OrderBy("created DESC").Find(&instances)
}

// GetAllAIInstances returns all instances (admin)
func GetAllAIInstances(ctx context.Context) ([]*AIInstance, error) {
	instances := make([]*AIInstance, 0)
	return instances, db.GetEngine(ctx).OrderBy("created DESC").Find(&instances)
}

// GetAIInstanceByID returns a single instance
func GetAIInstanceByID(ctx context.Context, id int64) (*AIInstance, error) {
	instance := &AIInstance{}
	has, err := db.GetEngine(ctx).ID(id).Get(instance)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, fmt.Errorf("AI instance %d not found", id)
	}
	return instance, nil
}

// SaveAIInstance creates or updates an AI instance
func SaveAIInstance(ctx context.Context, i *AIInstance) error {
	if i.ID == 0 {
		_, err := db.GetEngine(ctx).Insert(i)
		return err
	}
	_, err := db.GetEngine(ctx).ID(i.ID).Update(i)
	return err
}

// DeleteAIInstance deletes an AI instance
func DeleteAIInstance(ctx context.Context, id int64) error {
	_, err := db.GetEngine(ctx).ID(id).Delete(new(AIInstance))
	return err
}

// DeleteStoppedAIInstances deletes all instances that are stopped or in error state
func DeleteStoppedAIInstances(ctx context.Context) (int64, error) {
	return db.GetEngine(ctx).Where("status != ?", "running").Delete(new(AIInstance))
}

// StopAllAIInstances marks all running instances as stopped
func StopAllAIInstances(ctx context.Context) error {
	_, err := db.GetEngine(ctx).Where("status = ?", "running").Cols("status").Update(&AIInstance{Status: "stopped"})
	return err
}

// DeleteAllAIInstances deletes all AI instances
func DeleteAllAIInstances(ctx context.Context) (int64, error) {
	return db.GetEngine(ctx).Delete(new(AIInstance))
}

// GetAIPresets returns all admin presets
func GetAIPresets(ctx context.Context) ([]*AIPreset, error) {
	presets := make([]*AIPreset, 0)
	return presets, db.GetEngine(ctx).OrderBy("name ASC").Find(&presets)
}

// SaveAIPreset creates or updates a preset
func SaveAIPreset(ctx context.Context, p *AIPreset) error {
	if p.ID == 0 {
		_, err := db.GetEngine(ctx).Insert(p)
		return err
	}
	_, err := db.GetEngine(ctx).ID(p.ID).Update(p)
	return err
}

// DeleteAIPreset deletes a preset
func DeleteAIPreset(ctx context.Context, id int64) error {
	_, err := db.GetEngine(ctx).ID(id).Delete(new(AIPreset))
	return err
}

// GetAIPresetByName returns a preset by name
func GetAIPresetByName(ctx context.Context, name string) (*AIPreset, error) {
	preset := &AIPreset{}
	has, err := db.GetEngine(ctx).Where("name = ?", name).Get(preset)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, fmt.Errorf("preset %q not found", name)
	}
	return preset, nil
}

// Ensure time import is used
var _ = time.Now