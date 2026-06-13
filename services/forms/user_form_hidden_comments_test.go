// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package forms

import (
	"math/big"
	"net/http"
	"net/url"
	"testing"

	issues_model "gitea.dev/models/issues"
	"gitea.dev/services/context"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newBoolRequestContext builds a minimal *context.Context whose Base has only the
// request populated. This is sufficient for UserHiddenCommentTypesFromRequest
// because the function only relies on ctx.FormBool, which reads from Base.Req.Form.
func newBoolRequestContext(t *testing.T, query string) *context.Context {
	t.Helper()
	u, err := url.Parse("/user/settings/appearance" + query)
	require.NoError(t, err)
	req := &http.Request{
		Method: http.MethodGet,
		URL:    u,
		Header: http.Header{},
		Form:   url.Values{},
	}
	if query != "" {
		req.Form, err = url.ParseQuery(u.RawQuery)
		require.NoError(t, err)
	}
	return &context.Context{Base: &context.Base{Req: req}}
}

func TestUserHiddenCommentTypesFromRequest_NoGroupsChecked(t *testing.T) {
	ctx := newBoolRequestContext(t, "")
	bitset := UserHiddenCommentTypesFromRequest(ctx)
	require.NotNil(t, bitset)
	assert.Equal(t, 0, bitset.Sign(), "expected empty bitset when no groups are checked")
}

func TestUserHiddenCommentTypesFromRequest_SingleGroupChecked(t *testing.T) {
	// "label" group contains only CommentTypeLabel (7). The resulting bitset must
	// have bit 7 set and every other bit cleared.
	ctx := newBoolRequestContext(t, "?label=on")
	bitset := UserHiddenCommentTypesFromRequest(ctx)
	require.NotNil(t, bitset)
	assert.Equal(t, uint(1), bitset.Bit(int(issues_model.CommentTypeLabel)))
	for _, ct := range []issues_model.CommentType{
		issues_model.CommentTypeIssueRef,
		issues_model.CommentTypeMilestone,
		issues_model.CommentTypeLock,
		issues_model.CommentTypePRScheduledToAutoMerge,
	} {
		assert.Equal(t, uint(0), bitset.Bit(int(ct)), "bit %d must be 0", ct)
	}
}

func TestUserHiddenCommentTypesFromRequest_MultipleGroupsChecked(t *testing.T) {
	// Enabling "lock" must set both CommentTypeLock (23) and CommentTypeUnlock (24).
	// Enabling "label" must set CommentTypeLabel (7). Other sampled bits must be 0.
	ctx := newBoolRequestContext(t, "?lock=on&label=on")
	bitset := UserHiddenCommentTypesFromRequest(ctx)
	require.NotNil(t, bitset)
	assert.Equal(t, uint(1), bitset.Bit(int(issues_model.CommentTypeLock)))
	assert.Equal(t, uint(1), bitset.Bit(int(issues_model.CommentTypeUnlock)))
	assert.Equal(t, uint(1), bitset.Bit(int(issues_model.CommentTypeLabel)))
	assert.Equal(t, uint(0), bitset.Bit(int(issues_model.CommentTypeMilestone)))
}

func TestUserHiddenCommentTypesFromRequest_AllGroupsChecked(t *testing.T) {
	// Build a query string with every known group enabled, then assert every
	// comment type in every group has its bit set.
	values := url.Values{}
	for group := range hiddenCommentTypeGroups {
		values.Set(group, "on")
	}
	ctx := newBoolRequestContext(t, "?"+values.Encode())
	bitset := UserHiddenCommentTypesFromRequest(ctx)
	require.NotNil(t, bitset)

	for _, commentTypes := range hiddenCommentTypeGroups {
		for _, ct := range commentTypes {
			assert.Equal(t, uint(1), bitset.Bit(int(ct)),
				"bit %d (in group) should be set when all groups are checked", ct)
		}
	}

	// A comment type that no group maps to must remain 0.
	unmapped := issues_model.CommentType(0) // CommentTypeComment
	assert.Equal(t, uint(0), bitset.Bit(int(unmapped)))
}

func TestUserHiddenCommentTypesFromRequest_TruthyValuesAreTreatedAsOn(t *testing.T) {
	// FormBool accepts "1", "true", "on" (case-insensitive for "on"). Each of
	// these should activate the corresponding group's bits.
	cases := []string{"1", "true", "TRUE", "on", "On"}
	for _, val := range cases {
		t.Run(val, func(t *testing.T) {
			ctx := newBoolRequestContext(t, "?label="+url.QueryEscape(val))
			bitset := UserHiddenCommentTypesFromRequest(ctx)
			require.NotNil(t, bitset)
			assert.Equal(t, uint(1), bitset.Bit(int(issues_model.CommentTypeLabel)),
				`label form value %q should enable the "label" group`, val)
		})
	}
}

func TestUserHiddenCommentTypesFromRequest_EmptyStringDoesNotEnable(t *testing.T) {
	// An empty value must not enable the group, even though the form key exists.
	ctx := newBoolRequestContext(t, "?label=")
	bitset := UserHiddenCommentTypesFromRequest(ctx)
	require.NotNil(t, bitset)
	assert.Equal(t, uint(0), bitset.Bit(int(issues_model.CommentTypeLabel)))
}

func TestIsUserHiddenCommentTypeGroupChecked_NilBitset(t *testing.T) {
	// A nil bitset (e.g. from a user with no preference stored) must report
	// every group as unchecked.
	for group := range hiddenCommentTypeGroups {
		assert.False(t, IsUserHiddenCommentTypeGroupChecked(group, nil),
			"group %q should be unchecked for a nil bitset", group)
	}
}

func TestIsUserHiddenCommentTypeGroupChecked_EmptyBitset(t *testing.T) {
	bitset := new(big.Int)
	for group := range hiddenCommentTypeGroups {
		assert.False(t, IsUserHiddenCommentTypeGroupChecked(group, bitset),
			"group %q should be unchecked for an empty bitset", group)
	}
}

func TestIsUserHiddenCommentTypeGroupChecked_UnknownGroup(t *testing.T) {
	// Unknown group names must return false rather than panicking; the function
	// is also expected to log an error, but logging is not asserted here.
	bitset := new(big.Int).SetBit(new(big.Int), int(issues_model.CommentTypeLabel), 1)
	assert.False(t, IsUserHiddenCommentTypeGroupChecked("this_group_does_not_exist", bitset))
}

func TestIsUserHiddenCommentTypeGroupChecked_FullGroupEnabled(t *testing.T) {
	// When all bits of a group are set, IsUserHiddenCommentTypeGroupChecked
	// must return true.
	ctx := newBoolRequestContext(t, "?label=on&lock=on&title=on")
	bitset := UserHiddenCommentTypesFromRequest(ctx)
	require.NotNil(t, bitset)
	assert.True(t, IsUserHiddenCommentTypeGroupChecked("label", bitset))
	assert.True(t, IsUserHiddenCommentTypeGroupChecked("lock", bitset))
	assert.True(t, IsUserHiddenCommentTypeGroupChecked("title", bitset))
}

func TestIsUserHiddenCommentTypeGroupChecked_GroupFullyDisabled(t *testing.T) {
	// Enable one group and verify that other groups (whose bits are still 0)
	// are reported as unchecked.
	ctx := newBoolRequestContext(t, "?label=on")
	bitset := UserHiddenCommentTypesFromRequest(ctx)
	require.NotNil(t, bitset)
	assert.True(t, IsUserHiddenCommentTypeGroupChecked("label", bitset))
	assert.False(t, IsUserHiddenCommentTypeGroupChecked("lock", bitset))
	assert.False(t, IsUserHiddenCommentTypeGroupChecked("title", bitset))
	assert.False(t, IsUserHiddenCommentTypeGroupChecked("reference", bitset))
}

func TestIsUserHiddenCommentTypeGroupChecked_OneBitSetIsEnough(t *testing.T) {
	// The function short-circuits as soon as a single bit in the group is
	// observed. This behaviour is intentional: a fully-checked group on the UI
	// is the only way a single bit can be set, since UserHiddenCommentTypesFromRequest
	// sets the entire group at once. We assert that short-circuit semantics are
	// preserved by setting only a single bit inside an existing group.
	bitset := new(big.Int).SetBit(new(big.Int), int(issues_model.CommentTypeLock), 1)
	assert.True(t, IsUserHiddenCommentTypeGroupChecked("lock", bitset),
		"a single bit in the group should still register the group as checked")

	bitset = new(big.Int).SetBit(new(big.Int), int(issues_model.CommentTypeChangeTimeEstimate), 1)
	assert.True(t, IsUserHiddenCommentTypeGroupChecked("time_tracking", bitset),
		"a single bit in the time_tracking group should still register as checked")
}

func TestHiddenCommentTypeGroups_AllValuesAreValidCommentTypes(t *testing.T) {
	// Each comment type referenced by hiddenCommentTypeGroups must correspond
	// to a real value in issues_model.CommentType. A typo or off-by-one in the
	// mapping would otherwise cause the function to set a bit that has no real
	// meaning, silently misclassifying a comment.
	maxKnown := issues_model.CommentTypeChangeTimeEstimate
	for group, commentTypes := range hiddenCommentTypeGroups {
		for _, ct := range commentTypes {
			assert.GreaterOrEqual(t, int(ct), 1, "group %q contains a zero/unset comment type", group)
			assert.LessOrEqual(t, int(ct), int(maxKnown),
				"group %q references unknown comment type %d (max known is %d)", group, ct, maxKnown)
		}
	}
}

// Ensure the test helper itself can construct a context usable by the production code.
func TestNewBoolRequestContext_FormBoolReadsQueryString(t *testing.T) {
	ctx := newBoolRequestContext(t, "?foo=on&bar=1&baz=true&qux=off")
	assert.True(t, ctx.FormBool("foo"))
	assert.True(t, ctx.FormBool("bar"))
	assert.True(t, ctx.FormBool("baz"))
	assert.False(t, ctx.FormBool("qux"))
	assert.False(t, ctx.FormBool("missing"))
}
