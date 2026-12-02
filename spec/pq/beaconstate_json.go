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
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// beaconStateJSON is the spec representation of the struct.
type beaconStateJSON struct {
	GenesisTime                   string                              `json:"genesis_time"`
	GenesisValidatorsRoot         string                              `json:"genesis_validators_root"`
	Slot                          string                              `json:"slot"`
	Fork                          *phase0.Fork                        `json:"fork"`
	LatestBlockHeader             *phase0.BeaconBlockHeader           `json:"latest_block_header"`
	BlockRoots                    []string                            `json:"block_roots"`
	StateRoots                    []string                            `json:"state_roots"`
	HistoricalRoots               []string                            `json:"historical_roots"`
	ETH1Data                      *phase0.ETH1Data                    `json:"eth1_data"`
	ETH1DataVotes                 []*phase0.ETH1Data                  `json:"eth1_data_votes"`
	ETH1DepositIndex              string                              `json:"eth1_deposit_index"`
	XMSSValidators                []*Validator                        `json:"validators"`
	Balances                      []string                            `json:"balances"`
	RANDAOMixes                   []string                            `json:"randao_mixes"`
	Slashings                     []string                            `json:"slashings"`
	PreviousEpochParticipation    []string                            `json:"previous_epoch_participation"`
	CurrentEpochParticipation     []string                            `json:"current_epoch_participation"`
	JustificationBits             string                              `json:"justification_bits"`
	PreviousJustifiedCheckpoint   *phase0.Checkpoint                  `json:"previous_justified_checkpoint"`
	CurrentJustifiedCheckpoint    *phase0.Checkpoint                  `json:"current_justified_checkpoint"`
	FinalizedCheckpoint           *phase0.Checkpoint                  `json:"finalized_checkpoint"`
	InactivityScores              []string                            `json:"inactivity_scores"`
	LatestBlockHash               string                              `json:"latest_block_hash"`
	NextWithdrawalIndex           string                              `json:"next_withdrawal_index"`
	NextWithdrawalValidatorIndex  string                              `json:"next_withdrawal_validator_index"`
	HistoricalSummaries           []*capella.HistoricalSummary        `json:"historical_summaries"`
	DepositRequestsStartIndex     string                              `json:"deposit_requests_start_index"`
	DepositBalanceToConsume       string                              `json:"deposit_balance_to_consume"`
	ExitBalanceToConsume          string                              `json:"exit_balance_to_consume"`
	EarliestExitEpoch             string                              `json:"earliest_exit_epoch"`
	ConsolidationBalanceToConsume string                              `json:"consolidation_balance_to_consume"`
	EarliestConsolidationEpoch    string                              `json:"earliest_consolidation_epoch"`
	PendingDeposits               []*electra.PendingDeposit           `json:"pending_deposits"`
	PendingPartialWithdrawals     []*electra.PendingPartialWithdrawal `json:"pending_partial_withdrawals"`
	PendingConsolidations         []*electra.PendingConsolidation     `json:"pending_consolidations"`
	ProposerLookahead             []string                            `json:"proposer_lookahead"`
	XMSSBuilders                  []*Builder                          `json:"builders"`
	NextWithdrawalBuilderIndex    string                              `json:"next_withdrawal_builder_index"`
	ExecutionPayloadAvailability  string                              `json:"execution_payload_availability"`
	BuilderPendingPayments        []*gloas.BuilderPendingPayment      `json:"builder_pending_payments"`
	BuilderPendingWithdrawals     []*gloas.BuilderPendingWithdrawal   `json:"builder_pending_withdrawals"`
	LatestExecutionPayloadBid     *gloas.ExecutionPayloadBid          `json:"latest_execution_payload_bid"`
	PayloadExpectedWithdrawals    []*capella.Withdrawal               `json:"payload_expected_withdrawals"`
	PTCWindow                     [][]string                          `json:"ptc_window"`
	ValidatorPreregistrations     []*ValidatorPreregistration         `json:"validator_preregistrations"`
	BuilderPreregistrations       []*BuilderPreregistration           `json:"builder_preregistrations"`
	AggregationCommitteeWindow    [][][]string                        `json:"aggregation_committee_window"`
}

// MarshalJSON implements json.Marshaler.
func (b *BeaconState) MarshalJSON() ([]byte, error) {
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

	balances := make([]string, len(b.Balances))
	for i := range b.Balances {
		balances[i] = fmt.Sprintf("%d", b.Balances[i])
	}

	rANDAOMixes := make([]string, len(b.RANDAOMixes))
	for i := range b.RANDAOMixes {
		rANDAOMixes[i] = fmt.Sprintf("%#x", b.RANDAOMixes[i])
	}

	slashings := make([]string, len(b.Slashings))
	for i := range b.Slashings {
		slashings[i] = fmt.Sprintf("%d", b.Slashings[i])
	}

	previousEpochParticipation := make([]string, len(b.PreviousEpochParticipation))
	for i := range b.PreviousEpochParticipation {
		previousEpochParticipation[i] = fmt.Sprintf("%d", b.PreviousEpochParticipation[i])
	}

	currentEpochParticipation := make([]string, len(b.CurrentEpochParticipation))
	for i := range b.CurrentEpochParticipation {
		currentEpochParticipation[i] = fmt.Sprintf("%d", b.CurrentEpochParticipation[i])
	}

	inactivityScores := make([]string, len(b.InactivityScores))
	for i := range b.InactivityScores {
		inactivityScores[i] = fmt.Sprintf("%d", b.InactivityScores[i])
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

	proposerLookahead := make([]string, len(b.ProposerLookahead))
	for i := range b.ProposerLookahead {
		proposerLookahead[i] = fmt.Sprintf("%d", b.ProposerLookahead[i])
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

	pTCWindow := make([][]string, len(b.PTCWindow))
	for i := range b.PTCWindow {
		pTCWindow[i] = make([]string, len(b.PTCWindow[i]))
		for j := range b.PTCWindow[i] {
			pTCWindow[i][j] = fmt.Sprintf("%d", b.PTCWindow[i][j])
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

	aggregationCommitteeWindow := make([][][]string, len(b.AggregationCommitteeWindow))
	for i := range b.AggregationCommitteeWindow {
		aggregationCommitteeWindow[i] = make([][]string, len(b.AggregationCommitteeWindow[i]))
		for j := range b.AggregationCommitteeWindow[i] {
			aggregationCommitteeWindow[i][j] = make([]string, len(b.AggregationCommitteeWindow[i][j]))
			for k := range b.AggregationCommitteeWindow[i][j] {
				aggregationCommitteeWindow[i][j][k] = fmt.Sprintf("%d", b.AggregationCommitteeWindow[i][j][k])
			}
		}
	}

	return json.Marshal(&beaconStateJSON{
		GenesisTime:                   fmt.Sprintf("%d", b.GenesisTime),
		GenesisValidatorsRoot:         fmt.Sprintf("%#x", b.GenesisValidatorsRoot),
		Slot:                          fmt.Sprintf("%d", b.Slot),
		Fork:                          b.Fork,
		LatestBlockHeader:             b.LatestBlockHeader,
		BlockRoots:                    blockRoots,
		StateRoots:                    stateRoots,
		HistoricalRoots:               historicalRoots,
		ETH1Data:                      b.ETH1Data,
		ETH1DataVotes:                 eTH1DataVotes,
		ETH1DepositIndex:              fmt.Sprintf("%d", b.ETH1DepositIndex),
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
		InactivityScores:              inactivityScores,
		LatestBlockHash:               fmt.Sprintf("%#x", b.LatestBlockHash),
		NextWithdrawalIndex:           fmt.Sprintf("%d", b.NextWithdrawalIndex),
		NextWithdrawalValidatorIndex:  fmt.Sprintf("%d", b.NextWithdrawalValidatorIndex),
		HistoricalSummaries:           historicalSummaries,
		DepositRequestsStartIndex:     fmt.Sprintf("%d", b.DepositRequestsStartIndex),
		DepositBalanceToConsume:       fmt.Sprintf("%d", b.DepositBalanceToConsume),
		ExitBalanceToConsume:          fmt.Sprintf("%d", b.ExitBalanceToConsume),
		EarliestExitEpoch:             fmt.Sprintf("%d", b.EarliestExitEpoch),
		ConsolidationBalanceToConsume: fmt.Sprintf("%d", b.ConsolidationBalanceToConsume),
		EarliestConsolidationEpoch:    fmt.Sprintf("%d", b.EarliestConsolidationEpoch),
		PendingDeposits:               pendingDeposits,
		PendingPartialWithdrawals:     pendingPartialWithdrawals,
		PendingConsolidations:         pendingConsolidations,
		ProposerLookahead:             proposerLookahead,
		XMSSBuilders:                  xMSSBuilders,
		NextWithdrawalBuilderIndex:    fmt.Sprintf("%d", b.NextWithdrawalBuilderIndex),
		ExecutionPayloadAvailability:  fmt.Sprintf("%#x", b.ExecutionPayloadAvailability),
		BuilderPendingPayments:        builderPendingPayments,
		BuilderPendingWithdrawals:     builderPendingWithdrawals,
		LatestExecutionPayloadBid:     b.LatestExecutionPayloadBid,
		PayloadExpectedWithdrawals:    payloadExpectedWithdrawals,
		PTCWindow:                     pTCWindow,
		ValidatorPreregistrations:     validatorPreregistrations,
		BuilderPreregistrations:       builderPreregistrations,
		AggregationCommitteeWindow:    aggregationCommitteeWindow,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
//
//nolint:gocyclo
func (b *BeaconState) UnmarshalJSON(input []byte) error {
	var data beaconStateJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.GenesisTime == "" {
		return errors.New("genesis time missing")
	}
	genesisTime, err := strconv.ParseUint(data.GenesisTime, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for genesis time")
	}
	b.GenesisTime = genesisTime

	if data.GenesisValidatorsRoot == "" {
		return errors.New("genesis validators root missing")
	}
	genesisValidatorsRoot, err := hex.DecodeString(strings.TrimPrefix(data.GenesisValidatorsRoot, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for genesis validators root")
	}
	if len(genesisValidatorsRoot) != len(b.GenesisValidatorsRoot) {
		return fmt.Errorf("incorrect length %d for genesis validators root", len(genesisValidatorsRoot))
	}
	copy(b.GenesisValidatorsRoot[:], genesisValidatorsRoot)

	if data.Slot == "" {
		return errors.New("slot missing")
	}
	slot, err := strconv.ParseUint(data.Slot, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for slot")
	}
	b.Slot = phase0.Slot(slot)

	if data.Fork == nil {
		return errors.New("fork missing")
	}
	b.Fork = data.Fork

	if data.LatestBlockHeader == nil {
		return errors.New("latest block header missing")
	}
	b.LatestBlockHeader = data.LatestBlockHeader

	if data.BlockRoots == nil {
		return errors.New("block roots missing")
	}
	b.BlockRoots = make([]phase0.Root, len(data.BlockRoots))
	for i := range data.BlockRoots {
		root, err := hex.DecodeString(strings.TrimPrefix(data.BlockRoots[i], "0x"))
		if err != nil {
			return errors.Wrap(err, "invalid value for block roots")
		}
		if len(root) != phase0.RootLength {
			return fmt.Errorf("incorrect length %d for block roots", len(root))
		}
		copy(b.BlockRoots[i][:], root)
	}

	if data.StateRoots == nil {
		return errors.New("state roots missing")
	}
	b.StateRoots = make([]phase0.Root, len(data.StateRoots))
	for i := range data.StateRoots {
		root, err := hex.DecodeString(strings.TrimPrefix(data.StateRoots[i], "0x"))
		if err != nil {
			return errors.Wrap(err, "invalid value for state roots")
		}
		if len(root) != phase0.RootLength {
			return fmt.Errorf("incorrect length %d for state roots", len(root))
		}
		copy(b.StateRoots[i][:], root)
	}

	if data.HistoricalRoots == nil {
		return errors.New("historical roots missing")
	}
	b.HistoricalRoots = make([]phase0.Root, len(data.HistoricalRoots))
	for i := range data.HistoricalRoots {
		root, err := hex.DecodeString(strings.TrimPrefix(data.HistoricalRoots[i], "0x"))
		if err != nil {
			return errors.Wrap(err, "invalid value for historical roots")
		}
		if len(root) != phase0.RootLength {
			return fmt.Errorf("incorrect length %d for historical roots", len(root))
		}
		copy(b.HistoricalRoots[i][:], root)
	}

	if data.ETH1Data == nil {
		return errors.New("eth1 data missing")
	}
	b.ETH1Data = data.ETH1Data

	if data.ETH1DataVotes == nil {
		return errors.New("eth1 data votes missing")
	}
	b.ETH1DataVotes = data.ETH1DataVotes

	if data.ETH1DepositIndex == "" {
		return errors.New("eth1 deposit index missing")
	}
	eTH1DepositIndex, err := strconv.ParseUint(data.ETH1DepositIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for eth1 deposit index")
	}
	b.ETH1DepositIndex = eTH1DepositIndex

	if data.XMSSValidators == nil {
		return errors.New("validators missing")
	}
	b.XMSSValidators = data.XMSSValidators

	if data.Balances == nil {
		return errors.New("balances missing")
	}
	b.Balances = make([]phase0.Gwei, len(data.Balances))
	for i := range data.Balances {
		value, err := strconv.ParseUint(data.Balances[i], 10, 64)
		if err != nil {
			return errors.Wrap(err, "invalid value for balances")
		}
		b.Balances[i] = phase0.Gwei(value)
	}

	if data.RANDAOMixes == nil {
		return errors.New("randao mixes missing")
	}
	b.RANDAOMixes = make([]phase0.Root, len(data.RANDAOMixes))
	for i := range data.RANDAOMixes {
		root, err := hex.DecodeString(strings.TrimPrefix(data.RANDAOMixes[i], "0x"))
		if err != nil {
			return errors.Wrap(err, "invalid value for randao mixes")
		}
		if len(root) != phase0.RootLength {
			return fmt.Errorf("incorrect length %d for randao mixes", len(root))
		}
		copy(b.RANDAOMixes[i][:], root)
	}

	if data.Slashings == nil {
		return errors.New("slashings missing")
	}
	b.Slashings = make([]phase0.Gwei, len(data.Slashings))
	for i := range data.Slashings {
		value, err := strconv.ParseUint(data.Slashings[i], 10, 64)
		if err != nil {
			return errors.Wrap(err, "invalid value for slashings")
		}
		b.Slashings[i] = phase0.Gwei(value)
	}

	if data.PreviousEpochParticipation == nil {
		return errors.New("previous epoch participation missing")
	}
	b.PreviousEpochParticipation = make([]altair.ParticipationFlags, len(data.PreviousEpochParticipation))
	for i := range data.PreviousEpochParticipation {
		value, err := strconv.ParseUint(data.PreviousEpochParticipation[i], 10, 8)
		if err != nil {
			return errors.Wrap(err, "invalid value for previous epoch participation")
		}
		b.PreviousEpochParticipation[i] = altair.ParticipationFlags(value)
	}

	if data.CurrentEpochParticipation == nil {
		return errors.New("current epoch participation missing")
	}
	b.CurrentEpochParticipation = make([]altair.ParticipationFlags, len(data.CurrentEpochParticipation))
	for i := range data.CurrentEpochParticipation {
		value, err := strconv.ParseUint(data.CurrentEpochParticipation[i], 10, 8)
		if err != nil {
			return errors.Wrap(err, "invalid value for current epoch participation")
		}
		b.CurrentEpochParticipation[i] = altair.ParticipationFlags(value)
	}

	if data.JustificationBits == "" {
		return errors.New("justification bits missing")
	}
	justificationBits, err := hex.DecodeString(strings.TrimPrefix(data.JustificationBits, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for justification bits")
	}
	if len(justificationBits) != 1 {
		return fmt.Errorf("incorrect length %d for justification bits", len(justificationBits))
	}
	b.JustificationBits = bitfield.Bitvector4(justificationBits)

	if data.PreviousJustifiedCheckpoint == nil {
		return errors.New("previous justified checkpoint missing")
	}
	b.PreviousJustifiedCheckpoint = data.PreviousJustifiedCheckpoint

	if data.CurrentJustifiedCheckpoint == nil {
		return errors.New("current justified checkpoint missing")
	}
	b.CurrentJustifiedCheckpoint = data.CurrentJustifiedCheckpoint

	if data.FinalizedCheckpoint == nil {
		return errors.New("finalized checkpoint missing")
	}
	b.FinalizedCheckpoint = data.FinalizedCheckpoint

	if data.InactivityScores == nil {
		return errors.New("inactivity scores missing")
	}
	b.InactivityScores = make([]uint64, len(data.InactivityScores))
	for i := range data.InactivityScores {
		value, err := strconv.ParseUint(data.InactivityScores[i], 10, 64)
		if err != nil {
			return errors.Wrap(err, "invalid value for inactivity scores")
		}
		b.InactivityScores[i] = value
	}

	if data.LatestBlockHash == "" {
		return errors.New("latest block hash missing")
	}
	latestBlockHash, err := hex.DecodeString(strings.TrimPrefix(data.LatestBlockHash, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for latest block hash")
	}
	if len(latestBlockHash) != len(b.LatestBlockHash) {
		return fmt.Errorf("incorrect length %d for latest block hash", len(latestBlockHash))
	}
	copy(b.LatestBlockHash[:], latestBlockHash)

	if data.NextWithdrawalIndex == "" {
		return errors.New("next withdrawal index missing")
	}
	nextWithdrawalIndex, err := strconv.ParseUint(data.NextWithdrawalIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for next withdrawal index")
	}
	b.NextWithdrawalIndex = capella.WithdrawalIndex(nextWithdrawalIndex)

	if data.NextWithdrawalValidatorIndex == "" {
		return errors.New("next withdrawal validator index missing")
	}
	nextWithdrawalValidatorIndex, err := strconv.ParseUint(data.NextWithdrawalValidatorIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for next withdrawal validator index")
	}
	b.NextWithdrawalValidatorIndex = phase0.ValidatorIndex(nextWithdrawalValidatorIndex)

	if data.HistoricalSummaries == nil {
		return errors.New("historical summaries missing")
	}
	b.HistoricalSummaries = data.HistoricalSummaries

	if data.DepositRequestsStartIndex == "" {
		return errors.New("deposit requests start index missing")
	}
	depositRequestsStartIndex, err := strconv.ParseUint(data.DepositRequestsStartIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for deposit requests start index")
	}
	b.DepositRequestsStartIndex = depositRequestsStartIndex

	if data.DepositBalanceToConsume == "" {
		return errors.New("deposit balance to consume missing")
	}
	depositBalanceToConsume, err := strconv.ParseUint(data.DepositBalanceToConsume, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for deposit balance to consume")
	}
	b.DepositBalanceToConsume = phase0.Gwei(depositBalanceToConsume)

	if data.ExitBalanceToConsume == "" {
		return errors.New("exit balance to consume missing")
	}
	exitBalanceToConsume, err := strconv.ParseUint(data.ExitBalanceToConsume, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for exit balance to consume")
	}
	b.ExitBalanceToConsume = phase0.Gwei(exitBalanceToConsume)

	if data.EarliestExitEpoch == "" {
		return errors.New("earliest exit epoch missing")
	}
	earliestExitEpoch, err := strconv.ParseUint(data.EarliestExitEpoch, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for earliest exit epoch")
	}
	b.EarliestExitEpoch = phase0.Epoch(earliestExitEpoch)

	if data.ConsolidationBalanceToConsume == "" {
		return errors.New("consolidation balance to consume missing")
	}
	consolidationBalanceToConsume, err := strconv.ParseUint(data.ConsolidationBalanceToConsume, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for consolidation balance to consume")
	}
	b.ConsolidationBalanceToConsume = phase0.Gwei(consolidationBalanceToConsume)

	if data.EarliestConsolidationEpoch == "" {
		return errors.New("earliest consolidation epoch missing")
	}
	earliestConsolidationEpoch, err := strconv.ParseUint(data.EarliestConsolidationEpoch, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for earliest consolidation epoch")
	}
	b.EarliestConsolidationEpoch = phase0.Epoch(earliestConsolidationEpoch)

	if data.PendingDeposits == nil {
		return errors.New("pending deposits missing")
	}
	b.PendingDeposits = data.PendingDeposits

	if data.PendingPartialWithdrawals == nil {
		return errors.New("pending partial withdrawals missing")
	}
	b.PendingPartialWithdrawals = data.PendingPartialWithdrawals

	if data.PendingConsolidations == nil {
		return errors.New("pending consolidations missing")
	}
	b.PendingConsolidations = data.PendingConsolidations

	if data.ProposerLookahead == nil {
		return errors.New("proposer lookahead missing")
	}
	b.ProposerLookahead = make([]phase0.ValidatorIndex, len(data.ProposerLookahead))
	for i := range data.ProposerLookahead {
		value, err := strconv.ParseUint(data.ProposerLookahead[i], 10, 64)
		if err != nil {
			return errors.Wrap(err, "invalid value for proposer lookahead")
		}
		b.ProposerLookahead[i] = phase0.ValidatorIndex(value)
	}

	if data.XMSSBuilders == nil {
		return errors.New("builders missing")
	}
	b.XMSSBuilders = data.XMSSBuilders

	if data.NextWithdrawalBuilderIndex == "" {
		return errors.New("next withdrawal builder index missing")
	}
	nextWithdrawalBuilderIndex, err := strconv.ParseUint(data.NextWithdrawalBuilderIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for next withdrawal builder index")
	}
	b.NextWithdrawalBuilderIndex = gloas.BuilderIndex(nextWithdrawalBuilderIndex)

	if data.ExecutionPayloadAvailability == "" {
		return errors.New("execution payload availability missing")
	}
	executionPayloadAvailability, err := hex.DecodeString(strings.TrimPrefix(data.ExecutionPayloadAvailability, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for execution payload availability")
	}
	b.ExecutionPayloadAvailability = executionPayloadAvailability

	if data.BuilderPendingPayments == nil {
		return errors.New("builder pending payments missing")
	}
	b.BuilderPendingPayments = data.BuilderPendingPayments

	if data.BuilderPendingWithdrawals == nil {
		return errors.New("builder pending withdrawals missing")
	}
	b.BuilderPendingWithdrawals = data.BuilderPendingWithdrawals

	if data.LatestExecutionPayloadBid == nil {
		return errors.New("latest execution payload bid missing")
	}
	b.LatestExecutionPayloadBid = data.LatestExecutionPayloadBid

	if data.PayloadExpectedWithdrawals == nil {
		return errors.New("payload expected withdrawals missing")
	}
	b.PayloadExpectedWithdrawals = data.PayloadExpectedWithdrawals

	if data.PTCWindow == nil {
		return errors.New("ptc window missing")
	}
	b.PTCWindow = make([][]phase0.ValidatorIndex, len(data.PTCWindow))
	for i := range data.PTCWindow {
		b.PTCWindow[i] = make([]phase0.ValidatorIndex, len(data.PTCWindow[i]))
		for j := range data.PTCWindow[i] {
			value, err := strconv.ParseUint(data.PTCWindow[i][j], 10, 64)
			if err != nil {
				return errors.Wrap(err, "invalid value for ptc window")
			}
			b.PTCWindow[i][j] = phase0.ValidatorIndex(value)
		}
	}

	if data.ValidatorPreregistrations == nil {
		return errors.New("validator preregistrations missing")
	}
	b.ValidatorPreregistrations = data.ValidatorPreregistrations

	if data.BuilderPreregistrations == nil {
		return errors.New("builder preregistrations missing")
	}
	b.BuilderPreregistrations = data.BuilderPreregistrations

	if data.AggregationCommitteeWindow == nil {
		return errors.New("aggregation committee window missing")
	}
	b.AggregationCommitteeWindow = make([][][]phase0.ValidatorIndex, len(data.AggregationCommitteeWindow))
	for i := range data.AggregationCommitteeWindow {
		b.AggregationCommitteeWindow[i] = make([][]phase0.ValidatorIndex, len(data.AggregationCommitteeWindow[i]))
		for j := range data.AggregationCommitteeWindow[i] {
			b.AggregationCommitteeWindow[i][j] = make([]phase0.ValidatorIndex, len(data.AggregationCommitteeWindow[i][j]))
			for k := range data.AggregationCommitteeWindow[i][j] {
				value, err := strconv.ParseUint(data.AggregationCommitteeWindow[i][j][k], 10, 64)
				if err != nil {
					return errors.Wrap(err, "invalid value for aggregation committee window")
				}
				b.AggregationCommitteeWindow[i][j][k] = phase0.ValidatorIndex(value)
			}
		}
	}

	return nil
}
