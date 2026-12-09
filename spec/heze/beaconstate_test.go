// Copyright © 2026 Attestant Limited.
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package heze_test

import (
	"encoding/json"
	"testing"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/deneb"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/require"
)

// populatedHezeBeaconState builds a Heze BeaconState with non-empty validator
// and builder PQ registrations. When mainnetSizes is true, fixed-size vectors
// have full mainnet preset lengths so SSZ marshaling and HashTreeRoot succeed;
// when false, vectors are kept compact for fast JSON/YAML round-trip tests.
func populatedHezeBeaconState(mainnetSizes bool) *heze.BeaconState {
	blockRootsLen := 2
	randaoLen := 2
	slashingsLen := 2
	syncLen := 2
	proposerLookaheadLen := 2
	availabilityLen := 2
	paymentsLen := 2
	ptcOuter, ptcInner := 2, 2

	if mainnetSizes {
		blockRootsLen = 8192
		randaoLen = 65536
		slashingsLen = 8192
		syncLen = 512
		proposerLookaheadLen = 64
		availabilityLen = 1024
		paymentsLen = 64
		ptcOuter, ptcInner = 96, 512
	}

	ptcWindow := make([][]phase0.ValidatorIndex, ptcOuter)
	for i := range ptcWindow {
		ptcWindow[i] = make([]phase0.ValidatorIndex, ptcInner)
	}
	ptcWindow[0][0] = 7

	builderPendingPayments := make([]*gloas.BuilderPendingPayment, paymentsLen)
	for i := range builderPendingPayments {
		builderPendingPayments[i] = &gloas.BuilderPendingPayment{
			Withdrawal: &gloas.BuilderPendingWithdrawal{},
		}
	}

	valPQ := &heze.ValidatorPQRegistration{ValidatorIndex: 42}
	copy(valPQ.PQData[:], filledSlice(0xaa, 64))

	bldPQ := &heze.BuilderPQRegistration{BuilderPubkey: phase0.BLSPubKey{0xbb}}
	copy(bldPQ.PQData[:], filledSlice(0xcc, 32))

	return &heze.BeaconState{
		GenesisTime:           1,
		GenesisValidatorsRoot: phase0.Root{0x01},
		Slot:                  2,
		Fork: &phase0.Fork{
			PreviousVersion: phase0.Version{0x07},
			CurrentVersion:  phase0.Version{0x08},
			Epoch:           3,
		},
		LatestBlockHeader: &phase0.BeaconBlockHeader{
			Slot:          4,
			ProposerIndex: 5,
			ParentRoot:    phase0.Root{0x04},
			StateRoot:     phase0.Root{0x05},
			BodyRoot:      phase0.Root{0x06},
		},
		BlockRoots:      make([]phase0.Root, blockRootsLen),
		StateRoots:      make([]phase0.Root, blockRootsLen),
		HistoricalRoots: []phase0.Root{{0x07}},
		Validators: []*phase0.Validator{{
			PublicKey:                  phase0.BLSPubKey{0x08},
			WithdrawalCredentials:      make([]byte, 32),
			EffectiveBalance:           32_000_000_000,
			ActivationEligibilityEpoch: 0,
			ActivationEpoch:            0,
			ExitEpoch:                  ^phase0.Epoch(0),
			WithdrawableEpoch:          ^phase0.Epoch(0),
		}},
		Balances:                    []phase0.Gwei{32_000_000_000},
		RANDAOMixes:                 make([]phase0.Root, randaoLen),
		Slashings:                   make([]phase0.Gwei, slashingsLen),
		PreviousEpochParticipation:  []altair.ParticipationFlags{1},
		CurrentEpochParticipation:   []altair.ParticipationFlags{2},
		JustificationBits:           bitfield.Bitvector4{0x0b},
		PreviousJustifiedCheckpoint: &phase0.Checkpoint{Epoch: 1, Root: phase0.Root{0x09}},
		CurrentJustifiedCheckpoint:  &phase0.Checkpoint{Epoch: 2, Root: phase0.Root{0x0a}},
		FinalizedCheckpoint:         &phase0.Checkpoint{Epoch: 1, Root: phase0.Root{0x0b}},
		InactivityScores:            []uint64{0},
		CurrentSyncCommittee: &altair.SyncCommittee{
			Pubkeys:         make([]phase0.BLSPubKey, syncLen),
			AggregatePubkey: phase0.BLSPubKey{0x0c},
		},
		NextSyncCommittee: &altair.SyncCommittee{
			Pubkeys:         make([]phase0.BLSPubKey, syncLen),
			AggregatePubkey: phase0.BLSPubKey{0x0d},
		},
		LatestBlockHash:               phase0.Hash32{0x0e},
		NextWithdrawalIndex:           10,
		NextWithdrawalValidatorIndex:  11,
		HistoricalSummaries:           []*capella.HistoricalSummary{{BlockSummaryRoot: phase0.Root{0x0f}, StateSummaryRoot: phase0.Root{0x10}}},
		DepositBalanceToConsume:       12,
		ExitBalanceToConsume:          13,
		EarliestExitEpoch:             14,
		ConsolidationBalanceToConsume: 15,
		EarliestConsolidationEpoch:    16,
		PendingDeposits:               []*electra.PendingDeposit{},
		PendingPartialWithdrawals:     []*electra.PendingPartialWithdrawal{},
		PendingConsolidations:         []*electra.PendingConsolidation{},
		ProposerLookahead:             make([]phase0.ValidatorIndex, proposerLookaheadLen),
		Builders: []*gloas.Builder{{
			PublicKey:         phase0.BLSPubKey{0x11},
			ExecutionAddress:  bellatrix.ExecutionAddress{0x12},
			Balance:           1_000_000_000,
			DepositEpoch:      1,
			WithdrawableEpoch: ^phase0.Epoch(0),
		}},
		NextWithdrawalBuilderIndex:   0,
		ExecutionPayloadAvailability: make([]uint8, availabilityLen),
		BuilderPendingPayments:       builderPendingPayments,
		BuilderPendingWithdrawals:    []*gloas.BuilderPendingWithdrawal{},
		LatestExecutionPayloadBid: &gloas.ExecutionPayloadBid{
			ParentBlockHash:       phase0.Hash32{0x13},
			ParentBlockRoot:       phase0.Root{0x14},
			BlockHash:             phase0.Hash32{0x15},
			PrevRandao:            phase0.Root{0x16},
			FeeRecipient:          bellatrix.ExecutionAddress{0x17},
			GasLimit:              30_000_000,
			BuilderIndex:          1,
			Slot:                  2,
			Value:                 100,
			ExecutionPayment:      50,
			BlobKZGCommitments:    []deneb.KZGCommitment{},
			ExecutionRequestsRoot: phase0.Root{0x18},
		},
		PayloadExpectedWithdrawals: []*capella.Withdrawal{},
		PTCWindow:                  ptcWindow,
		ValidatorPQRegistrations:   []*heze.ValidatorPQRegistration{valPQ},
		BuilderPQRegistrations:     []*heze.BuilderPQRegistration{bldPQ},
	}
}

func TestBeaconStateRoundTrip(t *testing.T) {
	t.Run("SSZ", func(t *testing.T) {
		state := populatedHezeBeaconState(true)

		wantRoot, err := state.HashTreeRoot()
		require.NoError(t, err)

		encoded, err := state.MarshalSSZ()
		require.NoError(t, err)

		var decoded heze.BeaconState
		require.NoError(t, decoded.UnmarshalSSZ(encoded))

		gotRoot, err := decoded.HashTreeRoot()
		require.NoError(t, err)
		require.Equal(t, wantRoot, gotRoot)
		require.Equal(t, state.ValidatorPQRegistrations, decoded.ValidatorPQRegistrations)
		require.Equal(t, state.BuilderPQRegistrations, decoded.BuilderPQRegistrations)
	})

	t.Run("JSON", func(t *testing.T) {
		state := populatedHezeBeaconState(false)

		encoded, err := json.Marshal(state)
		require.NoError(t, err)

		var decoded heze.BeaconState
		require.NoError(t, json.Unmarshal(encoded, &decoded))
		require.Equal(t, state, &decoded)
	})

	t.Run("YAML", func(t *testing.T) {
		state := populatedHezeBeaconState(false)

		encoded, err := yaml.Marshal(state)
		require.NoError(t, err)

		var decoded heze.BeaconState
		require.NoError(t, yaml.Unmarshal(encoded, &decoded))
		require.Equal(t, state, &decoded)
	})
}

func TestBeaconStateJSONNullPQRegistrationEntries(t *testing.T) {
	state := populatedHezeBeaconState(false)
	baseJSON, err := json.Marshal(state)
	require.NoError(t, err)

	t.Run("NullValidatorPQRegistration", func(t *testing.T) {
		m := make(map[string]any)
		require.NoError(t, json.Unmarshal(baseJSON, &m))
		m["validator_pq_registrations"] = []any{nil}
		mutated, err := json.Marshal(m)
		require.NoError(t, err)

		var decoded heze.BeaconState
		require.EqualError(t, json.Unmarshal(mutated, &decoded), "validator pq registrations entry 0 missing")
	})

	t.Run("NullBuilderPQRegistration", func(t *testing.T) {
		m := make(map[string]any)
		require.NoError(t, json.Unmarshal(baseJSON, &m))
		m["builder_pq_registrations"] = []any{nil}
		mutated, err := json.Marshal(m)
		require.NoError(t, err)

		var decoded heze.BeaconState
		require.EqualError(t, json.Unmarshal(mutated, &decoded), "builder pq registrations entry 0 missing")
	})
}

func TestBeaconStateMarshalJSONEmptySlices(t *testing.T) {
	encoded, err := json.Marshal(&heze.BeaconState{})
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &fields))

	for _, key := range []string{
		"block_roots",
		"state_roots",
		"historical_roots",
		"validators",
		"balances",
		"randao_mixes",
		"slashings",
		"previous_epoch_participation",
		"current_epoch_participation",
		"inactivity_scores",
		"historical_summaries",
		"pending_deposits",
		"pending_partial_withdrawals",
		"pending_consolidations",
		"proposer_lookahead",
		"builders",
		"builder_pending_payments",
		"builder_pending_withdrawals",
		"payload_expected_withdrawals",
		"ptc_window",
		"validator_pq_registrations",
		"builder_pq_registrations",
	} {
		require.Equal(t, "[]", string(fields[key]), "field %s should marshal nil slice as []", key)
	}
}

func TestBeaconBlockBodyMarshalJSONEmptySlices(t *testing.T) {
	encoded, err := json.Marshal(&heze.BeaconBlockBody{})
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &fields))

	for _, key := range []string{
		"proposer_slashings",
		"attester_slashings",
		"attestations",
		"voluntary_exits",
		"bls_to_execution_changes",
		"payload_attestations",
	} {
		require.Equal(t, "[]", string(fields[key]), "field %s should marshal nil slice as []", key)
	}
}
