package server

// A2A Issue #2 — identity isolation regression suite.
//
// Original evidence tests written by Boryac (commit 544858d in Boryac/hector)
// against the vulnerable baseline (abe472b). Those tests proved that
// client-supplied Message.Metadata["user_id"] unconditionally overwrote the
// authenticated JWT claim.
//
// This file is updated to assert the fixed behavior: JWT claim is authoritative
// for authenticated requests; metadata.user_id is a fallback only when no
// auth context is present.

import (
	"context"
	"testing"

	"github.com/a2aproject/a2a-go/a2a"
	"github.com/a2aproject/a2a-go/a2asrv"

	"github.com/verikod/hector/pkg/auth"
)

// TestToInvocationMeta_ClaimsMustNotBeOverriddenByMetadata is the regression
// test for Issue #2. An authenticated caller must not be able to rebind their
// identity via A2A message metadata.
func TestToInvocationMeta_ClaimsMustNotBeOverriddenByMetadata(t *testing.T) {
	claims := &auth.Claims{Subject: "alice"}
	ctx := auth.ContextWithClaims(context.Background(), claims)

	reqCtx := &a2asrv.RequestContext{
		ContextID: "session-abc",
		TaskID:    "task-1",
		Message: &a2a.Message{
			Metadata: map[string]any{
				// Attacker-controlled field — must be ignored when JWT is present.
				"user_id": "bob",
			},
		},
	}

	meta := toInvocationMeta(ctx, reqCtx)

	if meta.userID != "alice" {
		t.Fatalf("JWT claim overridden by metadata: got userID %q, want %q (Issue #2 regression)", meta.userID, "alice")
	}
}

// TestToInvocationMeta_UnauthenticatedCallerMetadataAlwaysDropped documents that
// metadata.user_id is ignored even for unauthenticated requests. Without a JWT
// there is no trusted identity; callers receive the anonymous identity.
func TestToInvocationMeta_UnauthenticatedCallerMetadataAlwaysDropped(t *testing.T) {
	reqCtx := &a2asrv.RequestContext{
		ContextID: "session-xyz",
		Message: &a2a.Message{
			Metadata: map[string]any{"user_id": "tenant-a"},
		},
	}

	meta := toInvocationMeta(context.Background(), reqCtx)
	if meta.userID != anonymousUserID {
		t.Fatalf("expected %q for unauthenticated request with metadata user_id, got %q", anonymousUserID, meta.userID)
	}
}

// TestToInvocationMeta_ClaimsUsedWhenNoMetadata documents the standard
// authenticated path with no metadata override attempt.
func TestToInvocationMeta_ClaimsUsedWhenNoMetadata(t *testing.T) {
	ctx := auth.ContextWithClaims(context.Background(), &auth.Claims{Subject: "alice"})
	reqCtx := &a2asrv.RequestContext{ContextID: "s1"}

	meta := toInvocationMeta(ctx, reqCtx)
	if meta.userID != "alice" {
		t.Fatalf("expected claims subject, got %q", meta.userID)
	}
}

// TestToInvocationMeta_AnonymousFallback documents that unauthenticated requests
// with no metadata receive the fixed anonymous identity, not "default".
func TestToInvocationMeta_AnonymousFallback(t *testing.T) {
	meta := toInvocationMeta(context.Background(), &a2asrv.RequestContext{})
	if meta.userID != anonymousUserID {
		t.Fatalf("expected %q, got %q", anonymousUserID, meta.userID)
	}
}
