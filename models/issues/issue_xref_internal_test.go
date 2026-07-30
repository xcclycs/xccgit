// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package issues

import (
	"testing"

	"gitea.dev/modules/references"

	"github.com/stretchr/testify/assert"
)

func TestUpdateCrossReferenceList(t *testing.T) {
	t.Run("IgnoresSelfReference", func(t *testing.T) {
		// A self-reference (xref points at the issue doing the referencing) must be skipped
		// to prevent an issue from cross-referencing itself.
		issue := &Issue{ID: 1}
		list := []*crossReference{{Issue: &Issue{ID: 2}, Action: references.XRefActionNone}}
		xref := &crossReference{Issue: issue, Action: references.XRefActionCloses}

		out := issue.updateCrossReferenceList(list, xref)
		assert.Equal(t, list, out)
	})

	t.Run("AppendsNewIssue", func(t *testing.T) {
		// A reference to a previously-unseen issue is appended.
		issue := &Issue{ID: 1}
		list := []*crossReference{{Issue: &Issue{ID: 2}, Action: references.XRefActionNone}}
		xref := &crossReference{Issue: &Issue{ID: 3}, Action: references.XRefActionCloses}

		out := issue.updateCrossReferenceList(list, xref)
		assert.Len(t, out, 2)
		assert.Equal(t, int64(2), out[0].Issue.ID)
		assert.Equal(t, int64(3), out[1].Issue.ID)
		assert.Equal(t, references.XRefActionCloses, out[1].Action)
	})

	t.Run("DeduplicatesSameIssue", func(t *testing.T) {
		// A reference to an already-listed issue must not produce a duplicate entry.
		issue := &Issue{ID: 1}
		target := &Issue{ID: 2}
		list := []*crossReference{{Issue: target, Action: references.XRefActionNone}}
		xref := &crossReference{Issue: target, Action: references.XRefActionNone}

		out := issue.updateCrossReferenceList(list, xref)
		assert.Len(t, out, 1)
	})

	t.Run("UpgradesActionOnDuplicate", func(t *testing.T) {
		// When the same issue is referenced again with a non-None action, the action
		// in the list is upgraded (e.g. "none" -> "closes") to retain the strongest signal.
		issue := &Issue{ID: 1}
		target := &Issue{ID: 2}
		list := []*crossReference{{Issue: target, Action: references.XRefActionNone}}
		xref := &crossReference{Issue: target, Action: references.XRefActionCloses}

		out := issue.updateCrossReferenceList(list, xref)
		assert.Len(t, out, 1)
		assert.Equal(t, references.XRefActionCloses, out[0].Action)
	})

	t.Run("PreservesActionOnNoneDuplicate", func(t *testing.T) {
		// A duplicate reference carrying the None action must not downgrade an
		// already-stronger action recorded for the same issue.
		issue := &Issue{ID: 1}
		target := &Issue{ID: 2}
		list := []*crossReference{{Issue: target, Action: references.XRefActionCloses}}
		xref := &crossReference{Issue: target, Action: references.XRefActionNone}

		out := issue.updateCrossReferenceList(list, xref)
		assert.Len(t, out, 1)
		assert.Equal(t, references.XRefActionCloses, out[0].Action)
	})

	t.Run("EmptyList", func(t *testing.T) {
		// Starting from an empty list, the new reference is the only entry.
		issue := &Issue{ID: 1}
		xref := &crossReference{Issue: &Issue{ID: 2}, Action: references.XRefActionCloses}

		out := issue.updateCrossReferenceList(nil, xref)
		assert.Len(t, out, 1)
		assert.Equal(t, int64(2), out[0].Issue.ID)
	})
}
