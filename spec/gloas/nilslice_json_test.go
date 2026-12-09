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
	"testing"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	require "github.com/stretchr/testify/require"
)

func assertEmptyArrayFields(t *testing.T, data []byte, fields []string) {
	t.Helper()

	var doc map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &doc))

	for _, field := range fields {
		raw, exists := doc[field]
		require.True(t, exists, "missing field %q", field)
		require.Equal(t, "[]", string(raw), "field %q should marshal as [] rather than null", field)
	}
}

func TestBeaconStateJSONNilSlices(t *testing.T) {
	state := &gloas.BeaconState{
		Fork:                        &phase0.Fork{},
		LatestBlockHeader:           &phase0.BeaconBlockHeader{},
		ETH1Data:                    &phase0.ETH1Data{BlockHash: make([]byte, phase0.Hash32Length)},
		JustificationBits:           bitfield.NewBitvector4(),
		PreviousJustifiedCheckpoint: &phase0.Checkpoint{},
		CurrentJustifiedCheckpoint:  &phase0.Checkpoint{},
		FinalizedCheckpoint:         &phase0.Checkpoint{},
		CurrentSyncCommittee: &altair.SyncCommittee{
			Pubkeys: []phase0.BLSPubKey{{0x01}},
		},
		NextSyncCommittee: &altair.SyncCommittee{
			Pubkeys: []phase0.BLSPubKey{{0x02}},
		},
		ExecutionPayloadAvailability: []uint8{0x01},
		LatestExecutionPayloadBid:    &gloas.ExecutionPayloadBid{},
	}

	data, err := json.Marshal(state)
	require.NoError(t, err)

	assertEmptyArrayFields(t, data, []string{
		"block_roots",
		"state_roots",
		"historical_roots",
		"eth1_data_votes",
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
	})

	// Marshaling must not mutate nil slices on the receiver.
	require.Nil(t, state.BlockRoots)
	require.Nil(t, state.StateRoots)
	require.Nil(t, state.HistoricalRoots)
	require.Nil(t, state.ETH1DataVotes)
	require.Nil(t, state.Validators)
	require.Nil(t, state.HistoricalSummaries)
	require.Nil(t, state.PendingDeposits)
	require.Nil(t, state.PendingPartialWithdrawals)
	require.Nil(t, state.PendingConsolidations)
	require.Nil(t, state.Builders)
	require.Nil(t, state.BuilderPendingPayments)
	require.Nil(t, state.BuilderPendingWithdrawals)
	require.Nil(t, state.PayloadExpectedWithdrawals)

	var decoded gloas.BeaconState
	require.NoError(t, json.Unmarshal(data, &decoded))

	reencoded, err := json.Marshal(&decoded)
	require.NoError(t, err)
	require.Equal(t, string(data), string(reencoded))
}

func TestBeaconBlockBodyJSONNilSlices(t *testing.T) {
	body := &gloas.BeaconBlockBody{
		ETH1Data:                  &phase0.ETH1Data{BlockHash: make([]byte, phase0.Hash32Length)},
		SyncAggregate:             &altair.SyncAggregate{SyncCommitteeBits: bitfield.NewBitvector512()},
		SignedExecutionPayloadBid: &gloas.SignedExecutionPayloadBid{Message: &gloas.ExecutionPayloadBid{}},
		ParentExecutionRequests:   &gloas.ExecutionRequests{},
	}

	data, err := json.Marshal(body)
	require.NoError(t, err)

	assertEmptyArrayFields(t, data, []string{
		"proposer_slashings",
		"attester_slashings",
		"attestations",
		"deposits",
		"voluntary_exits",
		"bls_to_execution_changes",
		"payload_attestations",
	})

	require.Nil(t, body.ProposerSlashings)
	require.Nil(t, body.AttesterSlashings)
	require.Nil(t, body.Attestations)
	require.Nil(t, body.Deposits)
	require.Nil(t, body.VoluntaryExits)
	require.Nil(t, body.BLSToExecutionChanges)
	require.Nil(t, body.PayloadAttestations)

	var doc map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &doc))
	assertEmptyArrayFields(t, doc["parent_execution_requests"], []string{
		"deposits",
		"withdrawals",
		"consolidations",
		"builder_deposits",
		"builder_exits",
	})

	var decoded gloas.BeaconBlockBody
	require.NoError(t, json.Unmarshal(data, &decoded))

	reencoded, err := json.Marshal(&decoded)
	require.NoError(t, err)
	require.Equal(t, string(data), string(reencoded))
}

func TestExecutionPayloadJSONNilSlices(t *testing.T) {
	payload := &gloas.ExecutionPayload{}

	data, err := json.Marshal(payload)
	require.NoError(t, err)

	assertEmptyArrayFields(t, data, []string{
		"transactions",
		"withdrawals",
	})

	require.Nil(t, payload.Transactions)
	require.Nil(t, payload.Withdrawals)

	var decoded gloas.ExecutionPayload
	require.NoError(t, json.Unmarshal(data, &decoded))

	reencoded, err := json.Marshal(&decoded)
	require.NoError(t, err)
	require.Equal(t, string(data), string(reencoded))
}

func TestExecutionRequestsJSONNilSlices(t *testing.T) {
	reqs := &gloas.ExecutionRequests{}

	data, err := json.Marshal(reqs)
	require.NoError(t, err)

	assertEmptyArrayFields(t, data, []string{
		"deposits",
		"withdrawals",
		"consolidations",
		"builder_deposits",
		"builder_exits",
	})

	require.Nil(t, reqs.Deposits)
	require.Nil(t, reqs.Withdrawals)
	require.Nil(t, reqs.Consolidations)
	require.Nil(t, reqs.BuilderDeposits)
	require.Nil(t, reqs.BuilderExits)

	var decoded gloas.ExecutionRequests
	require.NoError(t, json.Unmarshal(data, &decoded))

	reencoded, err := json.Marshal(&decoded)
	require.NoError(t, err)
	require.Equal(t, string(data), string(reencoded))
}
