// Copyright 2025 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package config

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type mockCfgSecKeyGetter struct {
	vals map[CfgSecKey]string
}

func (m *mockCfgSecKeyGetter) GetValue(sec, key string) (v string, has bool) {
	v, has = m.vals[CfgSecKey{Sec: sec, Key: key}]
	return
}

type mockDynKeyGetter struct {
	revision int
	vals     map[string]string
}

func (m *mockDynKeyGetter) GetValue(ctx context.Context, key string) (v string, has bool) {
	v, has = m.vals[key]
	return
}

func (m *mockDynKeyGetter) GetRevision(ctx context.Context) int {
	return m.revision
}

func (m *mockDynKeyGetter) InvalidateCache() {}

func TestGetterSetters(t *testing.T) {
	// Test SetCfgSecKeyGetter and GetCfgSecKeyGetter
	cfgGetter := &mockCfgSecKeyGetter{}
	SetCfgSecKeyGetter(cfgGetter)
	assert.Equal(t, cfgGetter, GetCfgSecKeyGetter())

	// Test SetDynGetter and GetDynGetter
	dynGetter := &mockDynKeyGetter{}
	SetDynGetter(dynGetter)
	assert.Equal(t, dynGetter, GetDynGetter())

	// Reset
	SetCfgSecKeyGetter(nil)
	SetDynGetter(nil)
}

func TestOption(t *testing.T) {
	ctx := context.Background()

	// Setup getters
	cfgGetter := &mockCfgSecKeyGetter{
		vals: map[CfgSecKey]string{
			{Sec: "test", Key: "key1"}: `"value1"`,
		},
	}
	dynGetter := &mockDynKeyGetter{
		revision: 1,
		vals: map[string]string{
			"dynKey1": `"dynValue1"`,
		},
	}
	SetCfgSecKeyGetter(cfgGetter)
	SetDynGetter(dynGetter)
	defer func() {
		SetCfgSecKeyGetter(nil)
		SetDynGetter(nil)
	}()

	// Test WithDefaultSimple
	opt1 := NewOption[string]("dynKey1").WithDefaultSimple("default1")
	assert.Equal(t, "default1", opt1.DefaultValue())
	assert.Equal(t, "dynKey1", opt1.DynKey())

	// Test Value with dyn getter
	val, rev, has := opt1.ValueRevision(ctx)
	assert.Equal(t, "dynValue1", val)
	assert.Equal(t, 1, rev)
	assert.True(t, has)
	assert.True(t, opt1.HasValue(ctx))

	// Test revision change
	dynGetter.revision = 2
	dynGetter.vals["dynKey1"] = `"dynValue2"`
	val, rev, has = opt1.ValueRevision(ctx)
	assert.Equal(t, "dynValue2", val)
	assert.Equal(t, 2, rev)

	// Test WithFileConfig
	opt2 := NewOption[string]("dynKey2").WithFileConfig(CfgSecKey{Sec: "test", Key: "key1"}).WithDefaultSimple("default2")
	val, rev, has = opt2.ValueRevision(ctx)
	assert.Equal(t, "value1", val) // from file config
	assert.True(t, has)

	// Test WithDefaultFunc
	opt3 := NewOption[int]("dynKey3").WithDefaultFunc(func() int {
		return 42
	})
	assert.Equal(t, 42, opt3.DefaultValue())

	// Test WithEmptyAsDefault
	cfgGetter.vals[CfgSecKey{Sec: "test", Key: "key3"}] = `""`
	opt4 := NewOption[string]("dynKey4").WithFileConfig(CfgSecKey{Sec: "test", Key: "key3"}).WithEmptyAsDefault().WithDefaultSimple("default4")
	val = opt4.Value(ctx)
	assert.Equal(t, "default4", val)
	assert.False(t, opt4.HasValue(ctx))

	// Test GetConfigOption
	assert.Equal(t, opt1, GetConfigOption("dynKey1"))
}
