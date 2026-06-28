// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package jobparser

import (
	"testing"

	"gitea.com/gitea/runner/act/exprparser"
	"github.com/stretchr/testify/assert"
)

type mockInterpreter struct {
	evalFunc func(input string, defaultStatusCheck exprparser.DefaultStatusCheck) (any, error)
}

func (m *mockInterpreter) Evaluate(input string, defaultStatusCheck exprparser.DefaultStatusCheck) (any, error) {
	if m.evalFunc != nil {
		return m.evalFunc(input, defaultStatusCheck)
	}
	return input, nil
}

func TestExpressionEvaluator_Interpolate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		evalFunc func(input string, defaultStatusCheck exprparser.DefaultStatusCheck) (any, error)
		expected string
	}{
		{
			name:     "no expression",
			input:    "hello world",
			expected: "hello world",
		},
		{
			name:     "simple expression",
			input:    "${{ 'hello' }}",
			evalFunc: func(input string, d exprparser.DefaultStatusCheck) (any, error) { return "hello", nil },
			expected: "hello",
		},
		{
			name:  "expression with text",
			input: "prefix ${{ 'value' }} suffix",
			evalFunc: func(input string, d exprparser.DefaultStatusCheck) (any, error) {
				return "prefix value suffix", nil
			},
			expected: "prefix value suffix",
		},
		{
			name:  "multiple expressions",
			input: "${{ 'a' }} and ${{ 'b' }}",
			evalFunc: func(input string, d exprparser.DefaultStatusCheck) (any, error) {
				return "a and b", nil
			},
			expected: "a and b",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ee := NewExpressionEvaluator(&mockInterpreter{evalFunc: tt.evalFunc})
			result := ee.Interpolate(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestExpressionEvaluator_Interpolate_Error(t *testing.T) {
	ee := NewExpressionEvaluator(&mockInterpreter{
		evalFunc: func(input string, d exprparser.DefaultStatusCheck) (any, error) {
			return nil, assert.AnError
		},
	})
	result := ee.Interpolate("${{ 'test' }}")
	assert.Empty(t, result)
}

func TestExpressionEvaluator_Interpolate_NonStringResult(t *testing.T) {
	ee := NewExpressionEvaluator(&mockInterpreter{
		evalFunc: func(input string, d exprparser.DefaultStatusCheck) (any, error) {
			return 42, nil
		},
	})
	assert.Panics(t, func() {
		ee.Interpolate("${{ 42 }}")
	})
}

func TestEscapeFormatString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{input: "hello", expected: "hello"},
		{input: "hello {world}", expected: "hello {{world}}"},
		{input: "{a} {b}", expected: "{{a}} {{b}}"},
		{input: "{{escaped}}", expected: "{{{{escaped}}}}"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := escapeFormatString(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRewriteSubExpression(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		forceFormat bool
		expected    string
		expectErr   bool
	}{
		{
			name:     "no expression",
			input:    "plain text",
			expected: "plain text",
		},
		{
			name:     "simple expression",
			input:    "${{ expr }}",
			expected: "${{ expr }}",
		},
		{
			name:        "simple expression force format",
			input:       "${{ expr }}",
			forceFormat: true,
			expected:    "format('{0}', expr)",
		},
		{
			name:     "expression with prefix",
			input:    "prefix ${{ expr }}",
			expected: "format('prefix {0}', expr)",
		},
		{
			name:     "expression with suffix",
			input:    "${{ expr }} suffix",
			expected: "format('{0} suffix', expr)",
		},
		{
			name:     "expression with prefix and suffix",
			input:    "prefix ${{ expr }} suffix",
			expected: "format('prefix {0} suffix', expr)",
		},
		{
			name:     "multiple expressions",
			input:    "${{ a }} and ${{ b }}",
			expected: "format('{0} and {1}', a, b)",
		},
		{
			name:      "unclosed string",
			input:     "${{ 'unclosed }}",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := rewriteSubExpression(tt.input, tt.forceFormat)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}