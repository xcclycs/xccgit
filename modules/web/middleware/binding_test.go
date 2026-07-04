// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package middleware

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetRuleBody(t *testing.T) {
	type testStruct struct {
		Field1 string `binding:"Size(100);MinSize(10);MaxSize(200)"`
		Field2 string `binding:"Include(test)"`
		Field3 string `binding:""`
		Field4 string
	}

	typ := reflect.TypeOf(testStruct{})

	testCases := []struct {
		name      string
		fieldName string
		prefix    string
		expected  string
	}{
		{
			name:      "Size rule",
			fieldName: "Field1",
			prefix:    "Size(",
			expected:  "100",
		},
		{
			name:      "MinSize rule",
			fieldName: "Field1",
			prefix:    "MinSize(",
			expected:  "10",
		},
		{
			name:      "MaxSize rule",
			fieldName: "Field1",
			prefix:    "MaxSize(",
			expected:  "200",
		},
		{
			name:      "Include rule",
			fieldName: "Field2",
			prefix:    "Include(",
			expected:  "test",
		},
		{
			name:      "empty binding",
			fieldName: "Field3",
			prefix:    "Size(",
			expected:  "",
		},
		{
			name:      "no binding tag",
			fieldName: "Field4",
			prefix:    "Size(",
			expected:  "",
		},
		{
			name:      "non-existent rule",
			fieldName: "Field1",
			prefix:    "NonExistent(",
			expected:  "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			field, _ := typ.FieldByName(tc.fieldName)
			result := getRuleBody(field, tc.prefix)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestGetSize(t *testing.T) {
	type testStruct struct {
		Field1 string `binding:"Size(100)"`
		Field2 string
	}

	typ := reflect.TypeOf(testStruct{})
	field1, _ := typ.FieldByName("Field1")
	field2, _ := typ.FieldByName("Field2")

	assert.Equal(t, "100", GetSize(field1))
	assert.Equal(t, "", GetSize(field2))
}

func TestGetMinSize(t *testing.T) {
	type testStruct struct {
		Field1 string `binding:"MinSize(10)"`
		Field2 string
	}

	typ := reflect.TypeOf(testStruct{})
	field1, _ := typ.FieldByName("Field1")
	field2, _ := typ.FieldByName("Field2")

	assert.Equal(t, "10", GetMinSize(field1))
	assert.Equal(t, "", GetMinSize(field2))
}

func TestGetMaxSize(t *testing.T) {
	type testStruct struct {
		Field1 string `binding:"MaxSize(200)"`
		Field2 string
	}

	typ := reflect.TypeOf(testStruct{})
	field1, _ := typ.FieldByName("Field1")
	field2, _ := typ.FieldByName("Field2")

	assert.Equal(t, "200", GetMaxSize(field1))
	assert.Equal(t, "", GetMaxSize(field2))
}

func TestGetInclude(t *testing.T) {
	type testStruct struct {
		Field1 string `binding:"Include(test)"`
		Field2 string
	}

	typ := reflect.TypeOf(testStruct{})
	field1, _ := typ.FieldByName("Field1")
	field2, _ := typ.FieldByName("Field2")

	assert.Equal(t, "test", GetInclude(field1))
	assert.Equal(t, "", GetInclude(field2))
}

func TestAssignForm(t *testing.T) {
	type testForm struct {
		Name     string `form:"name"`
		Email    string
		Ignored  string `form:"-"`
		Age      int
		IsActive bool
	}

	form := &testForm{
		Name:     "John",
		Email:    "john@example.com",
		Ignored:  "should not appear",
		Age:      30,
		IsActive: true,
	}

	data := make(map[string]any)
	AssignForm(form, data)

	assert.Equal(t, "John", data["name"])
	assert.Equal(t, "john@example.com", data["email"])
	assert.Equal(t, 30, data["age"])
	assert.Equal(t, true, data["is_active"])
	assert.NotContains(t, data, "ignored")
}

func TestAssignFormPointerFields(t *testing.T) {
	type testForm struct {
		Name  *string
		Email *string
	}

	name := "John"
	email := "john@example.com"

	form := &testForm{
		Name:  &name,
		Email: &email,
	}

	data := make(map[string]any)
	AssignForm(form, data)

	assert.Same(t, &name, data["name"])
	assert.Same(t, &email, data["email"])
}