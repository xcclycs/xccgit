// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsZeroOrEmpty(t *testing.T) {
	assert.True(t, isZeroOrEmpty(nil))
	assert.True(t, isZeroOrEmpty(0))
	assert.True(t, isZeroOrEmpty(""))
	assert.True(t, isZeroOrEmpty(false))
	assert.True(t, isZeroOrEmpty([]string(nil)))
	assert.True(t, isZeroOrEmpty([]string{}))
	assert.True(t, isZeroOrEmpty(map[string]string(nil)))
	assert.True(t, isZeroOrEmpty(map[string]string{}))

	assert.False(t, isZeroOrEmpty(1))
	assert.False(t, isZeroOrEmpty("test"))
	assert.False(t, isZeroOrEmpty(true))
	assert.False(t, isZeroOrEmpty([]string{"test"}))
	assert.False(t, isZeroOrEmpty(map[string]string{"key": "value"}))
}

func TestOptionDefaultValue(t *testing.T) {
	opt := NewOption[string]("test.key")

	opt.WithDefaultSimple("simple-default")
	assert.Equal(t, "simple-default", opt.DefaultValue())

	opt.WithDefaultFunc(func() string { return "func-default" })
	assert.Equal(t, "func-default", opt.DefaultValue())
}

func TestOptionWithEmptyAsDefault(t *testing.T) {
	opt := NewOption[string]("test.key")
	opt.WithDefaultSimple("default")

	assert.False(t, opt.emptyAsDef)

	opt.WithEmptyAsDefault()
	assert.True(t, opt.emptyAsDef)
}

func TestOptionDynKey(t *testing.T) {
	opt := NewOption[string]("test.dyn.key")
	assert.Equal(t, "test.dyn.key", opt.DynKey())
}

func TestOptionGetConfigOption(t *testing.T) {
	key := "test.config.option"
	opt := NewOption[string](key)

	retrieved := GetConfigOption(key)
	assert.Same(t, opt, retrieved)

	assert.Nil(t, GetConfigOption("non.existent.key"))
}

func TestOptionWithFileConfig(t *testing.T) {
	opt := NewOption[string]("test.key")
	cfgSecKey := CfgSecKey{Sec: "section", Key: "key"}

	opt.WithFileConfig(cfgSecKey)
	assert.Equal(t, cfgSecKey, opt.cfgSecKey)
}