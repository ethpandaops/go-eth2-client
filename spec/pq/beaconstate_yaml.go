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

package pq

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
	"github.com/pkg/errors"
)

// beaconStateYAML is the spec representation of the struct.
type beaconStateYAML struct {
	GenesisTime                   uint64                              `yaml:"genesis_time"`
	GenesisValidatorsRoot         string                              `yaml:"genesis_validators_root"`
	Slot                          uint64                              `yaml:"slot"`
	Fork                          *phase0.Fork                        `yaml:"fork"`
	LatestBlockHeader             *phase0.BeaconBlockHeader           `yaml:"latest_block_header"`
	BlockRoots                    []string                            `yaml:"block_roots"`
	StateRoots                    []string                            `yaml:"state_roots"`
	HistoricalRoots               []string                            `yaml:"historical_roots"`
	ETH1Data                      *phase0.ETH1Data                    `yaml:"eth1_data"`
	ETH1DataVotes                 []*phase0.ETH1Data                  `yaml:"eth1_data_votes"`
	ETH1DepositIndex              uint64                              `yaml:"eth1_deposit_index"`
	XMSSValidators                []*Validator                        `yaml:"validators"`
	Balances                      []uint64                            `yaml:"balances"`
	RANDAOMixes                   []string                            `yaml:"randao_mixes"`
	Slashings                     []uint64                            `yaml:"slashings"`
	PreviousEpochParticipation    []uint64                            `yaml:"previous_epoch_participation"`
	CurrentEpochParticipation     []uint64                            `yaml:"current_epoch_participation"`
	JustificationBits             string                              `yaml:"justification_bits"`
	PreviousJustifiedCheckpoint   *phase0.Checkpoint                  `yaml:"previous_justified_checkpoint"`
	CurrentJustifiedCheckpoint    *phase0.Checkpoint                  `yaml:"current_justified_checkpoint"`
	FinalizedCheckpoint           *phase0.Checkpoint                  `yaml:"finalized_checkpoint"`
	InactivityScores              []uint64                            `yaml:"inactivity_scores"`
	LatestBlockHash               string                              `yaml:"latest_block_hash"`
	NextWithdrawalIndex           uint64                              `yaml:"next_withdrawal_index"`
	NextWithdrawalValidatorIndex  uint64                              `yaml:"next_withdrawal_validator_index"`
	HistoricalSummaries           []*capella.HistoricalSummary        `yaml:"historical_summaries"`
	DepositRequestsStartIndex     uint64                              `yaml:"deposit_requests_start_index"`
	DepositBalanceToConsume       uint64                              `yaml:"deposit_balance_to_consume"`
	ExitBalanceToConsume          uint64                              `yaml:"exit_balance_to_consume"`
	EarliestExitEpoch             uint64                              `yaml:"earliest_exit_epoch"`
	ConsolidationBalanceToConsume uint64                              `yaml:"consolidation_balance_to_consume"`
	EarliestConsolidationEpoch    uint64                              `yaml:"earliest_consolidation_epoch"`
	PendingDeposits               []*electra.PendingDeposit           `yaml:"pending_deposits"`
	PendingPartialWithdrawals     []*electra.PendingPartialWithdrawal `yaml:"pending_partial_withdrawals"`
	PendingConsolidations         []*electra.PendingConsolidation     `yaml:"pending_consolidations"`
	ProposerLookahead             []uint64                            `yaml:"proposer_lookahead"`
	XMSSBuilders                  []*Builder                          `yaml:"builders"`
	NextWithdrawalBuilderIndex    uint64                              `yaml:"next_withdrawal_builder_index"`
	ExecutionPayloadAvailability  string                              `yaml:"execution_payload_availability"`
	BuilderPendingPayments        []*gloas.BuilderPendingPayment      `yaml:"builder_pending_payments"`
	BuilderPendingWithdrawals     []*gloas.BuilderPendingWithdrawal   `yaml:"builder_pending_withdrawals"`
	LatestExecutionPayloadBid     *gloas.ExecutionPayloadBid          `yaml:"latest_execution_payload_bid"`
	PayloadExpectedWithdrawals    []*capella.Withdrawal               `yaml:"payload_expected_withdrawals"`
	PTCWindow                     [][]uint64                          `yaml:"ptc_window"`
	ValidatorPreregistrations     []*ValidatorPreregistration         `yaml:"validator_preregistrations"`
	BuilderPreregistrations       []*BuilderPreregistration           `yaml:"builder_preregistrations"`
	AggregationCommitteeWindow    [][][]uint64                        `yaml:"aggregation_committee_window"`
}

// MarshalYAML implements yaml.Marshaler.
func (b *BeaconState) MarshalYAML() ([]byte, error) {
	blockRoots := make([]string, len(b.BlockRoots))
	for i := range b.BlockRoots {
		blockRoots[i] = fmt.Sprintf("%#x", b.BlockRoots[i])
	}

	stateRoots := make([]string, len(b.StateRoots))
	for i := range b.StateRoots {
		stateRoots[i] = fmt.Sprintf("%#x", b.StateRoots[i])
	}

	historicalRoots := make([]string, len(b.HistoricalRoots))
	for i := range b.HistoricalRoots {
		historicalRoots[i] = fmt.Sprintf("%#x", b.HistoricalRoots[i])
	}

	eTH1DataVotes := b.ETH1DataVotes
	if eTH1DataVotes == nil {
		eTH1DataVotes = []*phase0.ETH1Data{}
	}

	xMSSValidators := b.XMSSValidators
	if xMSSValidators == nil {
		xMSSValidators = []*Validator{}
	}

	balances := make([]uint64, len(b.Balances))
	for i := range b.Balances {
		balances[i] = uint64(b.Balances[i])
	}

	rANDAOMixes := make([]string, len(b.RANDAOMixes))
	for i := range b.RANDAOMixes {
		rANDAOMixes[i] = fmt.Sprintf("%#x", b.RANDAOMixes[i])
	}

	slashings := make([]uint64, len(b.Slashings))
	for i := range b.Slashings {
		slashings[i] = uint64(b.Slashings[i])
	}

	previousEpochParticipation := make([]uint64, len(b.PreviousEpochParticipation))
	for i := range b.PreviousEpochParticipation {
		previousEpochParticipation[i] = uint64(b.PreviousEpochParticipation[i])
	}

	currentEpochParticipation := make([]uint64, len(b.CurrentEpochParticipation))
	for i := range b.CurrentEpochParticipation {
		currentEpochParticipation[i] = uint64(b.CurrentEpochParticipation[i])
	}

	historicalSummaries := b.HistoricalSummaries
	if historicalSummaries == nil {
		historicalSummaries = []*capella.HistoricalSummary{}
	}

	pendingDeposits := b.PendingDeposits
	if pendingDeposits == nil {
		pendingDeposits = []*electra.PendingDeposit{}
	}

	pendingPartialWithdrawals := b.PendingPartialWithdrawals
	if pendingPartialWithdrawals == nil {
		pendingPartialWithdrawals = []*electra.PendingPartialWithdrawal{}
	}

	pendingConsolidations := b.PendingConsolidations
	if pendingConsolidations == nil {
		pendingConsolidations = []*electra.PendingConsolidation{}
	}

	proposerLookahead := make([]uint64, len(b.ProposerLookahead))
	for i := range b.ProposerLookahead {
		proposerLookahead[i] = uint64(b.ProposerLookahead[i])
	}

	xMSSBuilders := b.XMSSBuilders
	if xMSSBuilders == nil {
		xMSSBuilders = []*Builder{}
	}

	builderPendingPayments := b.BuilderPendingPayments
	if builderPendingPayments == nil {
		builderPendingPayments = []*gloas.BuilderPendingPayment{}
	}

	builderPendingWithdrawals := b.BuilderPendingWithdrawals
	if builderPendingWithdrawals == nil {
		builderPendingWithdrawals = []*gloas.BuilderPendingWithdrawal{}
	}

	payloadExpectedWithdrawals := b.PayloadExpectedWithdrawals
	if payloadExpectedWithdrawals == nil {
		payloadExpectedWithdrawals = []*capella.Withdrawal{}
	}

	pTCWindow := make([][]uint64, len(b.PTCWindow))
	for i := range b.PTCWindow {
		pTCWindow[i] = make([]uint64, len(b.PTCWindow[i]))
		for j := range b.PTCWindow[i] {
			pTCWindow[i][j] = uint64(b.PTCWindow[i][j])
		}
	}

	validatorPreregistrations := b.ValidatorPreregistrations
	if validatorPreregistrations == nil {
		validatorPreregistrations = []*ValidatorPreregistration{}
	}

	builderPreregistrations := b.BuilderPreregistrations
	if builderPreregistrations == nil {
		builderPreregistrations = []*BuilderPreregistration{}
	}

	aggregationCommitteeWindow := make([][][]uint64, len(b.AggregationCommitteeWindow))
	for i := range b.AggregationCommitteeWindow {
		aggregationCommitteeWindow[i] = make([][]uint64, len(b.AggregationCommitteeWindow[i]))
		for j := range b.AggregationCommitteeWindow[i] {
			aggregationCommitteeWindow[i][j] = make([]uint64, len(b.AggregationCommitteeWindow[i][j]))
			for k := range b.AggregationCommitteeWindow[i][j] {
				aggregationCommitteeWindow[i][j][k] = uint64(b.AggregationCommitteeWindow[i][j][k])
			}
		}
	}

	yamlBytes, err := yaml.MarshalWithOptions(&beaconStateYAML{
		GenesisTime:                   b.GenesisTime,
		GenesisValidatorsRoot:         fmt.Sprintf("%#x", b.GenesisValidatorsRoot),
		Slot:                          uint64(b.Slot),
		Fork:                          b.Fork,
		LatestBlockHeader:             b.LatestBlockHeader,
		BlockRoots:                    blockRoots,
		StateRoots:                    stateRoots,
		HistoricalRoots:               historicalRoots,
		ETH1Data:                      b.ETH1Data,
		ETH1DataVotes:                 eTH1DataVotes,
		ETH1DepositIndex:              b.ETH1DepositIndex,
		XMSSValidators:                xMSSValidators,
		Balances:                      balances,
		RANDAOMixes:                   rANDAOMixes,
		Slashings:                     slashings,
		PreviousEpochParticipation:    previousEpochParticipation,
		CurrentEpochParticipation:     currentEpochParticipation,
		JustificationBits:             fmt.Sprintf("%#x", b.JustificationBits),
		PreviousJustifiedCheckpoint:   b.PreviousJustifiedCheckpoint,
		CurrentJustifiedCheckpoint:    b.CurrentJustifiedCheckpoint,
		FinalizedCheckpoint:           b.FinalizedCheckpoint,
		InactivityScores:              b.InactivityScores,
		LatestBlockHash:               fmt.Sprintf("%#x", b.LatestBlockHash),
		NextWithdrawalIndex:           uint64(b.NextWithdrawalIndex),
		NextWithdrawalValidatorIndex:  uint64(b.NextWithdrawalValidatorIndex),
		HistoricalSummaries:           historicalSummaries,
		DepositRequestsStartIndex:     b.DepositRequestsStartIndex,
		DepositBalanceToConsume:       uint64(b.DepositBalanceToConsume),
		ExitBalanceToConsume:          uint64(b.ExitBalanceToConsume),
		EarliestExitEpoch:             uint64(b.EarliestExitEpoch),
		ConsolidationBalanceToConsume: uint64(b.ConsolidationBalanceToConsume),
		EarliestConsolidationEpoch:    uint64(b.EarliestConsolidationEpoch),
		PendingDeposits:               pendingDeposits,
		PendingPartialWithdrawals:     pendingPartialWithdrawals,
		PendingConsolidations:         pendingConsolidations,
		ProposerLookahead:             proposerLookahead,
		XMSSBuilders:                  xMSSBuilders,
		NextWithdrawalBuilderIndex:    uint64(b.NextWithdrawalBuilderIndex),
		ExecutionPayloadAvailability:  fmt.Sprintf("%#x", b.ExecutionPayloadAvailability),
		BuilderPendingPayments:        builderPendingPayments,
		BuilderPendingWithdrawals:     builderPendingWithdrawals,
		LatestExecutionPayloadBid:     b.LatestExecutionPayloadBid,
		PayloadExpectedWithdrawals:    payloadExpectedWithdrawals,
		PTCWindow:                     pTCWindow,
		ValidatorPreregistrations:     validatorPreregistrations,
		BuilderPreregistrations:       builderPreregistrations,
		AggregationCommitteeWindow:    aggregationCommitteeWindow,
	}, yaml.Flow(true))
	if err != nil {
		return nil, err
	}

	return bytes.ReplaceAll(yamlBytes, []byte(`"`), []byte(`'`)), nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (b *BeaconState) UnmarshalYAML(input []byte) error {
	var unmarshaled beaconStateJSON
	if err := yaml.Unmarshal(input, &unmarshaled); err != nil {
		return errors.Wrap(err, "failed to unmarshal YAML")
	}
	marshaled, err := json.Marshal(unmarshaled)
	if err != nil {
		return errors.Wrap(err, "failed to marshal JSON")
	}

	return b.UnmarshalJSON(marshaled)
}
