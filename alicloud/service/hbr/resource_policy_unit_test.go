// lintignore: S013
package hbr

import (
	"reflect"
	"testing"
)

func TestUnitHbrPolicyPairTrackedRules(t *testing.T) {
	testCases := []struct {
		name     string
		refs     []hbrPolicyRuleRef
		targets  []hbrPolicyRuleRef
		expected []int
	}{
		{
			// Read after create with several declared rules of the same type
			// and no rule id in state yet: every remote rule must pair with a
			// declared ref instead of being dropped as ambiguous.
			name: "DuplicateTypeWithoutRuleIdsPairsInOrder",
			refs: []hbrPolicyRuleRef{
				{ruleType: "BACKUP"},
				{ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-1", ruleType: "BACKUP"},
				{ruleId: "rule-2", ruleType: "BACKUP"},
			},
			expected: []int{0, 1},
		},
		{
			name: "RemoteRuleWithoutIdKeepsPairingWithRemainingRefs",
			refs: []hbrPolicyRuleRef{
				{ruleType: "BACKUP"},
				{ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleType: "BACKUP"},
				{ruleType: "BACKUP"},
			},
			expected: []int{0, 1},
		},
		{
			name: "RuleIdMatchWinsOverTypeFallback",
			refs: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP"},
				{ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-b", ruleType: "BACKUP"},
				{ruleId: "rule-a", ruleType: "BACKUP"},
			},
			expected: []int{1, 0},
		},
		{
			// UpdatePolicyV2 replaces the whole rule list without ids, so the
			// remote ids regenerate on every update and the ids tracked in
			// state go stale. The regenerated rule must still pair with the
			// remaining ref of the same type instead of being dropped as
			// unmatched — a locked rule would then silently leave state.
			name: "RegeneratedRuleIdPairsByTypeFallback",
			refs: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-b", ruleType: "BACKUP"},
			},
			expected: []int{0},
		},
		{
			// Post-update read of an update that preserved an out-of-band
			// locked SECURITY rule: the BACKUP rule pairs through the stale-id
			// fallback while the SECURITY rule, tracked nowhere in state,
			// stays unmatched so Read filters it out of state.
			name: "RegeneratedIdsWithOutOfBandLockedRule",
			refs: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP"},
				{ruleId: "rule-y", ruleType: "SECURITY"},
			},
			expected: []int{0, -1},
		},
		{
			// Several same-type refs whose ids all went stale pair in order.
			name: "SeveralStaleIdsPairInOrder",
			refs: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP"},
				{ruleId: "rule-b", ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP"},
				{ruleId: "rule-y", ruleType: "BACKUP"},
			},
			expected: []int{0, 1},
		},
		{
			// A ref already claimed by an id match is never stolen by the
			// type fallback: the remaining remote rule pairs with the ref that
			// its own id did not claim.
			name: "IdPairedRefNotStolenByTypeFallback",
			refs: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP"},
				{ruleId: "rule-b", ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-b", ruleType: "BACKUP"},
				{ruleId: "rule-c", ruleType: "BACKUP"},
			},
			expected: []int{1, 0},
		},
		{
			name: "RuleIdMatchAlsoRequiresRuleTypeWhenKnown",
			refs: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "SECURITY"},
			},
			expected: []int{-1},
		},
		{
			// A locked rule created outside Terraform must not claim the
			// remaining same-type ref that belongs to the managed rule, so Read
			// keeps filtering it out of state.
			name: "LockedRemoteRuleDoesNotClaimNonLockedRef",
			refs: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP", immutable: true},
				{ruleId: "rule-y", ruleType: "BACKUP"},
			},
			expected: []int{-1, 0},
		},
		{
			// The backup lock was enabled out of band on the sole rule managed
			// in state, so its remote id is stale and the lock state disagrees.
			// The declared ref still adopts the locked remote rule, or Read
			// would drop the managed rule from state and the next apply could
			// silently manage the lock away.
			name: "LockedRemoteRuleAdoptsSoleDeclaredRef",
			refs: []hbrPolicyRuleRef{
				{ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP", immutable: true},
			},
			expected: []int{0},
		},
		{
			// Same with several declared rules: every declared ref keeps a
			// remote rule, in flag order first and by adoption afterwards, so
			// an out-of-band lock on a managed rule never drops it from state.
			name: "OutOfBandLockKeepsEveryDeclaredRef",
			refs: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP"},
				{ruleId: "rule-b", ruleType: "BACKUP"},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP", immutable: true},
				{ruleId: "rule-y", ruleType: "BACKUP"},
			},
			expected: []int{1, 0},
		},
		{
			// A locked rule managed in state (immutable = true, stale id) still
			// pairs with its regenerated remote rule.
			name: "StaleIdLockedRulePairsByImmutableFlag",
			refs: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP", immutable: true},
			},
			targets: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP", immutable: true},
			},
			expected: []int{0},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := hbrPolicyPairTrackedRules(tc.refs, tc.targets)
			if !reflect.DeepEqual(got, tc.expected) {
				t.Fatalf("expected paired indexes %v, got %v", tc.expected, got)
			}
		})
	}
}

func TestUnitHbrPolicyMatchRuleRefs(t *testing.T) {
	testCases := []struct {
		name     string
		pool     []hbrPolicyRuleRef
		planned  []hbrPolicyRuleRef
		expected []int
	}{
		{
			// A new rule without an id must not steal the remote rule that a
			// planned rule with its own id updates, even when the new rule is
			// declared first.
			name: "RuleIdPassClaimsRemoteBeforeTypeFallback",
			pool: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP"},
				{ruleId: "rule-y", ruleType: "BACKUP"},
			},
			planned: []hbrPolicyRuleRef{
				{ruleType: "BACKUP"},
				{ruleId: "rule-x", ruleType: "BACKUP"},
			},
			expected: []int{1, 0},
		},
		{
			name: "UniqueTypeFallbackPairsNewRuleWithRemoteRule",
			pool: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP"},
			},
			planned: []hbrPolicyRuleRef{
				{ruleType: "BACKUP"},
			},
			expected: []int{0},
		},
		{
			// Several remaining rules of the same type stay unmatched instead
			// of guessing which one the planned rule updates, and rules new to
			// the configuration never adopt a remote rule.
			name: "AmbiguousTypeStaysUnmatched",
			pool: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP"},
				{ruleId: "rule-y", ruleType: "BACKUP"},
			},
			planned: []hbrPolicyRuleRef{
				{ruleType: "BACKUP"},
				{ruleType: "BACKUP"},
			},
			expected: []int{-1, -1},
		},
		{
			name: "RuleIdMatchAlsoRequiresRuleTypeWhenKnown",
			pool: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP"},
			},
			planned: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "SECURITY"},
			},
			expected: []int{-1},
		},
		{
			name: "OldStateRuleIdsPairBeforeTypeFallback",
			pool: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP"},
				{ruleId: "rule-y", ruleType: "SECURITY"},
			},
			planned: []hbrPolicyRuleRef{
				{ruleId: "rule-y", ruleType: "SECURITY"},
				{ruleId: "rule-x", ruleType: "BACKUP"},
			},
			expected: []int{1, 0},
		},
		{
			// Same-type planned rules pair by the backup-lock flag when the ids
			// all went stale, so a locked remote rule is claimed by the locked
			// planned rule instead of being duplicated as out-of-band.
			name: "StaleIdSameTypePairsByImmutableFlag",
			pool: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP", immutable: true},
				{ruleId: "rule-y", ruleType: "BACKUP"},
			},
			planned: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP", immutable: true},
				{ruleId: "rule-b", ruleType: "BACKUP"},
			},
			expected: []int{0, 1},
		},
		{
			// A locked remote rule stays unclaimed when no planned rule of the
			// same lock flag exists, so Update keeps forwarding it as
			// out-of-band instead of dropping the lock.
			name: "LockedRemoteUnclaimedByNonLockedPlanned",
			pool: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP", immutable: true},
				{ruleId: "rule-y", ruleType: "BACKUP"},
			},
			planned: []hbrPolicyRuleRef{
				{ruleId: "rule-b", ruleType: "BACKUP"},
			},
			expected: []int{1},
		},
		{
			// The backup lock was enabled out of band on rules managed in
			// state, so every id is stale and only one planned rule shares the
			// lock flag with its remote rule. The remaining planned rule adopts
			// the remaining locked remote rule instead of leaving it to the
			// out-of-band handling, which would duplicate it.
			name: "OutOfBandLockAdoptedByExistingPlannedRules",
			pool: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP", immutable: true},
				{ruleId: "rule-y", ruleType: "BACKUP"},
			},
			planned: []hbrPolicyRuleRef{
				{ruleId: "rule-a", ruleType: "BACKUP"},
				{ruleId: "rule-b", ruleType: "BACKUP"},
			},
			expected: []int{1, 0},
		},
		{
			// A rule new to the configuration has no id yet and never adopts
			// the remaining locked remote rule, so the lock stays unclaimed and
			// Update forwards it instead of silently disabling it.
			name: "NewPlannedRuleDoesNotAdoptLockedRemote",
			pool: []hbrPolicyRuleRef{
				{ruleId: "rule-x", ruleType: "BACKUP", immutable: true},
				{ruleId: "rule-y", ruleType: "BACKUP"},
			},
			planned: []hbrPolicyRuleRef{
				{ruleId: "rule-b", ruleType: "BACKUP"},
				{ruleType: "BACKUP"},
			},
			expected: []int{1, -1},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := hbrPolicyMatchRuleRefs(tc.pool, tc.planned)
			if !reflect.DeepEqual(got, tc.expected) {
				t.Fatalf("expected matched indexes %v, got %v", tc.expected, got)
			}
		})
	}
}
