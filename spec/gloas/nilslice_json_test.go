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

package gloas_test

import (
	"encoding/json"
	"reflect"
	"testing"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	require "github.com/stretchr/testify/require"
)

func assertEmptyArrayRoundTrip(t *testing.T, input, target any, fields []string, nilSlices ...any) map[string]json.RawMessage {
	t.Helper()

	data, err := json.Marshal(input)
	require.NoError(t, err)

	var doc map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &doc))

	for _, field := range fields {
		raw, exists := doc[field]
		require.True(t, exists, "missing field %q", field)
		require.Equal(t, "[]", string(raw), "field %q should marshal as []", field)
	}

	for i, s := range nilSlices {
		require.True(t, reflect.ValueOf(s).IsNil(), "receiver slice %d was mutated", i)
	}

	require.NoError(t, json.Unmarshal(data, target))

	reencoded, err := json.Marshal(target)
	require.NoError(t, err)
	require.Equal(t, string(data), string(reencoded))

	return doc
}

func TestBeaconStateJSONNilSlices(t *testing.T) {
	state := &gloas.BeaconState{
		Fork:                         &phase0.Fork{},
		LatestBlockHeader:            &phase0.BeaconBlockHeader{},
		ETH1Data:                     &phase0.ETH1Data{BlockHash: make([]byte, phase0.Hash32Length)},
		JustificationBits:            bitfield.NewBitvector4(),
		PreviousJustifiedCheckpoint:  &phase0.Checkpoint{},
		CurrentJustifiedCheckpoint:   &phase0.Checkpoint{},
		FinalizedCheckpoint:          &phase0.Checkpoint{},
		CurrentSyncCommittee:         &altair.SyncCommittee{Pubkeys: []phase0.BLSPubKey{{0x01}}},
		NextSyncCommittee:            &altair.SyncCommittee{Pubkeys: []phase0.BLSPubKey{{0x02}}},
		ExecutionPayloadAvailability: []uint8{0x01},
		LatestExecutionPayloadBid:    &gloas.ExecutionPayloadBid{},
	}

	assertEmptyArrayRoundTrip(t, state, &gloas.BeaconState{}, []string{
		"block_roots", "state_roots", "historical_roots", "eth1_data_votes",
		"validators", "balances", "randao_mixes", "slashings",
		"previous_epoch_participation", "current_epoch_participation",
		"inactivity_scores", "historical_summaries", "pending_deposits",
		"pending_partial_withdrawals", "pending_consolidations",
		"proposer_lookahead", "builders", "builder_pending_payments",
		"builder_pending_withdrawals", "payload_expected_withdrawals", "ptc_window",
	},
		state.BlockRoots, state.StateRoots, state.HistoricalRoots, state.ETH1DataVotes,
		state.Validators, state.HistoricalSummaries, state.PendingDeposits,
		state.PendingPartialWithdrawals, state.PendingConsolidations, state.Builders,
		state.BuilderPendingPayments, state.BuilderPendingWithdrawals,
		state.PayloadExpectedWithdrawals,
	)
}

func TestBeaconBlockBodyJSONNilSlices(t *testing.T) {
	body := &gloas.BeaconBlockBody{
		ETH1Data:                  &phase0.ETH1Data{BlockHash: make([]byte, phase0.Hash32Length)},
		SyncAggregate:             &altair.SyncAggregate{SyncCommitteeBits: bitfield.NewBitvector512()},
		SignedExecutionPayloadBid: &gloas.SignedExecutionPayloadBid{Message: &gloas.ExecutionPayloadBid{}},
		ParentExecutionRequests:   &gloas.ExecutionRequests{},
	}

	doc := assertEmptyArrayRoundTrip(t, body, &gloas.BeaconBlockBody{}, []string{
		"proposer_slashings", "attester_slashings", "attestations", "deposits",
		"voluntary_exits", "bls_to_execution_changes", "payload_attestations",
	},
		body.ProposerSlashings, body.AttesterSlashings, body.Attestations,
		body.Deposits, body.VoluntaryExits, body.BLSToExecutionChanges,
		body.PayloadAttestations,
	)

	var reqs map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(doc["parent_execution_requests"], &reqs))
	for _, field := range []string{"deposits", "withdrawals", "consolidations", "builder_deposits", "builder_exits"} {
		require.Equal(t, "[]", string(reqs[field]))
	}
}

func TestExecutionPayloadAndRequestsJSONNilSlices(t *testing.T) {
	payload := &gloas.ExecutionPayload{}
	assertEmptyArrayRoundTrip(t, payload, &gloas.ExecutionPayload{},
		[]string{"transactions", "withdrawals"},
		payload.Transactions, payload.Withdrawals,
	)

	reqs := &gloas.ExecutionRequests{}
	assertEmptyArrayRoundTrip(t, reqs, &gloas.ExecutionRequests{},
		[]string{"deposits", "withdrawals", "consolidations", "builder_deposits", "builder_exits"},
		reqs.Deposits, reqs.Withdrawals, reqs.Consolidations, reqs.BuilderDeposits, reqs.BuilderExits,
	)
}
