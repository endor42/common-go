# Bug Report: AuthorizationContext missing Owner field

**Date:** 2026-08-06
**Severity:** Critical
**Component:** http/security/voter/AuthorizationContext
**Status:** Fixed
**Github issue:** [endor42/common-go#47](https://github.com/endor42/common-go/issues/47)
**Bug type:** Internal

## Summary

AuthorizationContext has no way to express the organisation that owns the resource being accessed. Voters can verify that a user has a given permission within their own organisation, but cannot verify that the target resource belongs to that same organisation. This enables cross-organisation data mutation -- a user in Org A with iam:subjects:delete can delete a subject owned by Org B.

## Symptoms

- Any service using the checker/voter pattern for org-scoped resources has no way to enforce resource ownership at the authorization layer.
- Mutating operations (delete, update) on org-scoped resources can be performed cross-organisation by any user who holds the correct permission mask in their own org.
- Read operations may also be affected depending on the service implementation.

## Expected Behavior

When a resource is org-scoped, the authorization layer should be able to deny access if the caller's organisation (from the JWT) does not match the resource's owning organisation. This should be opt-in -- resources that are not org-scoped should continue to work without change.

## Root Cause

AuthorizationContext carries Organisation (the caller's org from the token) but has no field for the resource's owning organisation. The VoterInterface.HasPermission method therefore cannot compare the two.

**File:** http/security/voter/authorization_context.go

## Applied Fix

1. Added `Owner string` field to `AuthorizationContext`.
2. When `Owner` is non-empty, `Checker.HasPermission` denies access if `Owner != Organisation` before consulting any voters. When empty, behaves as before (no ownership check).
3. Updated `DenyAccessUnlessGranted` signature to accept a `resourceOwner` parameter (breaking change). Pass `""` for non-org-scoped resources.
4. Ownership check is enforced in `Checker.HasPermission` (not individual voters) to act as a cross-cutting guardrail.

Note: The original plan suggested adding a separate `DenyAccessUnlessGrantedForResource` method. Instead, we modified the existing `DenyAccessUnlessGranted` signature directly since the library is in early development (v0.x.x) and we control all consumers. This keeps the API cleaner with a single method.

## Verification

- [x] Owner field added to AuthorizationContext
- [x] DenyAccessUnlessGranted updated with resourceOwner parameter
- [x] Existing tests pass (updated for new signature)
- [x] New unit tests verify ownership check when Owner is set
- [x] New unit tests verify no ownership check when Owner is empty
