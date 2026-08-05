// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnmarshalGroupTeamMapping(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    map[string]map[string][]string
		wantErr bool
	}{
		{
			name:    "empty string returns empty map",
			raw:     "",
			want:    map[string]map[string][]string{},
			wantErr: false,
		},
		{
			name: "valid single group mapping",
			raw:  `{"cn=admins,ou=groups":{"Owners":["owner_team"]}}`,
			want: map[string]map[string][]string{
				"cn=admins,ou=groups": {
					"Owners": []string{"owner_team"},
				},
			},
			wantErr: false,
		},
		{
			name: "valid multiple groups and teams",
			raw: `{
				"cn=devs,ou=groups": {
					"Developers": ["dev_team1", "dev_team2"],
					"Readers": ["reader_team"]
				},
				"cn=ops,ou=groups": {
					"Maintainers": ["ops_maintainers"]
				}
			}`,
			want: map[string]map[string][]string{
				"cn=devs,ou=groups": {
					"Developers": []string{"dev_team1", "dev_team2"},
					"Readers":    []string{"reader_team"},
				},
				"cn=ops,ou=groups": {
					"Maintainers": []string{"ops_maintainers"},
				},
			},
			wantErr: false,
		},
		{
			name: "empty team list is valid",
			raw:  `{"cn=empty,ou=groups":{"Temp":[]}}`,
			want: map[string]map[string][]string{
				"cn=empty,ou=groups": {
					"Temp": []string{},
				},
			},
			wantErr: false,
		},
		{
			name:    "invalid JSON syntax returns error",
			raw:     `{"cn=broken":}`,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "wrong JSON type - array instead of object",
			raw:     `["not", "a", "map"]`,
			want:    nil,
			wantErr: true,
		},
		{
			name:    "wrong nested type - string instead of array",
			raw:     `{"cn=bad,ou=groups":{"Owners":"should_be_array"}}`,
			want:    nil,
			wantErr: true,
		},
		{
			name: "unicode characters in group names",
			raw:  `{"cn=開発者,ou=groups":{"オーナー":["チーム1"]}}`,
			want: map[string]map[string][]string{
				"cn=開発者,ou=groups": {
					"オーナー": []string{"チーム1"},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := UnmarshalGroupTeamMapping(tt.raw)
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, got)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
