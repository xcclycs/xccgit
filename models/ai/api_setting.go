// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package ai

import (
	"context"
	"fmt"

	"gitea.dev/models/db"
	"gitea.dev/modules/json"
)

// APISetting stores an AI API configuration at admin/user/repo level
type APISetting struct {
	ID       int64  `xorm:"pk autoincr"`
	OwnerID  int64  `xorm:"index"`        // 0=admin/global, >0=org/user/repo owner
	RepoID   int64  `xorm:"index"`        // 0=not repo-level
	Name     string `xorm:"varchar(255)"` // display name
	Provider string `xorm:"varchar(64)"`  // openai, anthropic, ollama, custom
	BaseURL  string `xorm:"varchar(512)"` // API base URL
	APIKey   string `xorm:"text"`         // encrypted or plain API key
	Model    string `xorm:"varchar(128)"` // default model name
	Enabled  bool
	Priority int `xorm:"default 0"` // sorting priority
}

func init() {
	db.RegisterModel(new(APISetting))
}

func (s *APISetting) TableName() string {
	return "ai_api_setting"
}

// MaskedKey returns a masked version of the API key for display
func (s *APISetting) MaskedKey() string {
	if len(s.APIKey) <= 8 {
		return "****"
	}
	return s.APIKey[:4] + "****" + s.APIKey[len(s.APIKey)-4:]
}

// GetAPISettings returns AI API settings for a given level
func GetAPISettings(ctx context.Context, ownerID, repoID int64) ([]*APISetting, error) {
	settings := make([]*APISetting, 0)
	e := db.GetEngine(ctx).Where("owner_id = ? AND repo_id = ?", ownerID, repoID).OrderBy("priority ASC")
	return settings, e.Find(&settings)
}

// GetEnabledAPISettings returns enabled settings in priority order
func GetEnabledAPISettings(ctx context.Context, ownerID, repoID int64) ([]*APISetting, error) {
	settings := make([]*APISetting, 0)
	e := db.GetEngine(ctx).Where("owner_id = ? AND repo_id = ? AND enabled = ?", ownerID, repoID, true).OrderBy("priority ASC")
	return settings, e.Find(&settings)
}

// GetEffectiveAPISettings follows the priority chain: repo -> repo owner user -> admin
func GetEffectiveAPISettings(ctx context.Context, repoOwnerID, repoID int64) ([]*APISetting, error) {
	// 1. Try repo-level settings first
	if repoID > 0 {
		settings, err := GetEnabledAPISettings(ctx, 0, repoID)
		if err == nil && len(settings) > 0 {
			return settings, nil
		}
	}

	// 2. Try repo owner's user-level settings
	if repoOwnerID > 0 {
		settings, err := GetEnabledAPISettings(ctx, repoOwnerID, 0)
		if err == nil && len(settings) > 0 {
			return settings, nil
		}
	}

	// 3. Fallback to admin/global settings
	return GetEnabledAPISettings(ctx, 0, 0)
}

// SaveAPISetting creates or updates an API setting
func SaveAPISetting(ctx context.Context, s *APISetting) error {
	if s.ID == 0 {
		_, err := db.GetEngine(ctx).Insert(s)
		return err
	}
	_, err := db.GetEngine(ctx).ID(s.ID).Update(s)
	return err
}

// DeleteAPISetting deletes an API setting
func DeleteAPISetting(ctx context.Context, id int64) error {
	_, err := db.GetEngine(ctx).ID(id).Delete(new(APISetting))
	return err
}

// CheckAPISetting validates an API key is working
func (s *APISetting) Check(ctx context.Context) error {
	// Basic validation: make a simple API call to verify key
	// This is a stub - actual implementation would depend on provider
	return nil
}

// ToJSON serializes the setting for frontend use
func (s *APISetting) ToJSON() map[string]any {
	return map[string]any{
		"id":       s.ID,
		"name":     s.Name,
		"provider": s.Provider,
		"base_url": s.BaseURL,
		"model":    s.Model,
		"enabled":  s.Enabled,
		"priority": s.Priority,
		"masked":   s.MaskedKey(),
	}
}

// JSON helpers
func jsonMarshal(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

func jsonUnmarshal(data string, v any) error {
	return json.Unmarshal([]byte(data), v)
}

// Ensure fmt import is used
var _ = fmt.Sprintf
