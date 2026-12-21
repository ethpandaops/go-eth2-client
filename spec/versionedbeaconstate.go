// Copyright © 2021 - 2026 Attestant Limited.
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

package spec

import (
	"errors"

	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/deneb"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/fulu"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	proofutil "github.com/ethpandaops/go-eth2-client/util/proof"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/pk910/dynamic-ssz/treeproof"
)

// VersionedBeaconState contains a versioned beacon state.
type VersionedBeaconState struct {
	Version   DataVersion
	Phase0    *phase0.BeaconState
	Altair    *altair.BeaconState
	Bellatrix *bellatrix.BeaconState
	Capella   *capella.BeaconState
	Deneb     *deneb.BeaconState
	Electra   *electra.BeaconState
	Fulu      *fulu.BeaconState
	Gloas     *gloas.BeaconState
	Heze      *heze.BeaconState
	Izar      *izar.BeaconState
	PQ        *pq.BeaconState
}

// IsEmpty returns true if there is no block.
func (v *VersionedBeaconState) IsEmpty() bool {
	return v.Phase0 == nil && v.Altair == nil && v.Bellatrix == nil &&
		v.Capella == nil && v.Deneb == nil && v.Electra == nil && v.Fulu == nil && v.Gloas == nil && v.Heze == nil &&
		v.Izar == nil && v.PQ == nil
}

// Slot returns the slot of the state.
func (v *VersionedBeaconState) Slot() (phase0.Slot, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return 0, errors.New("no Phase0 state")
		}

		return v.Phase0.Slot, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return 0, errors.New("no Altair state")
		}

		return v.Altair.Slot, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return 0, errors.New("no Bellatrix state")
		}

		return v.Bellatrix.Slot, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no Capella state")
		}

		return v.Capella.Slot, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no Deneb state")
		}

		return v.Deneb.Slot, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no Electra state")
		}

		return v.Electra.Slot, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no Fulu state")
		}

		return v.Fulu.Slot, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no Gloas state")
		}

		return v.Gloas.Slot, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no Heze state")
		}

		return v.Heze.Slot, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar state")
		}

		return v.Izar.Slot, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq state")
		}

		return v.PQ.Slot, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// NextWithdrawalValidatorIndex returns the next withdrawal validator index of the state.
func (v *VersionedBeaconState) NextWithdrawalValidatorIndex() (phase0.ValidatorIndex, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix:
		return 0, errors.New("state does not provide next withdrawal validator index")
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no Capella state")
		}

		return v.Capella.NextWithdrawalValidatorIndex, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no Deneb state")
		}

		return v.Deneb.NextWithdrawalValidatorIndex, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no Electra state")
		}

		return v.Electra.NextWithdrawalValidatorIndex, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no Fulu state")
		}

		return v.Fulu.NextWithdrawalValidatorIndex, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no Gloas state")
		}

		return v.Gloas.NextWithdrawalValidatorIndex, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no Heze state")
		}

		return v.Heze.NextWithdrawalValidatorIndex, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar state")
		}

		return v.Izar.NextWithdrawalValidatorIndex, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq state")
		}

		return v.PQ.NextWithdrawalValidatorIndex, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// Validators returns the validators of the state.
//
//nolint:gocyclo
func (v *VersionedBeaconState) Validators() ([]VersionedValidator, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no phase0 state")
		}

		versioned := make([]VersionedValidator, len(v.Phase0.Validators))
		for i, item := range v.Phase0.Validators {
			versioned[i] = VersionedValidator{
				Version: DataVersionPhase0,
				Phase0:  item,
			}
		}

		return versioned, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no altair state")
		}

		versioned := make([]VersionedValidator, len(v.Altair.Validators))
		for i, item := range v.Altair.Validators {
			versioned[i] = VersionedValidator{
				Version: DataVersionAltair,
				Altair:  item,
			}
		}

		return versioned, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no bellatrix state")
		}

		versioned := make([]VersionedValidator, len(v.Bellatrix.Validators))
		for i, item := range v.Bellatrix.Validators {
			versioned[i] = VersionedValidator{
				Version:   DataVersionBellatrix,
				Bellatrix: item,
			}
		}

		return versioned, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no capella state")
		}

		versioned := make([]VersionedValidator, len(v.Capella.Validators))
		for i, item := range v.Capella.Validators {
			versioned[i] = VersionedValidator{
				Version: DataVersionCapella,
				Capella: item,
			}
		}

		return versioned, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no deneb state")
		}

		versioned := make([]VersionedValidator, len(v.Deneb.Validators))
		for i, item := range v.Deneb.Validators {
			versioned[i] = VersionedValidator{
				Version: DataVersionDeneb,
				Deneb:   item,
			}
		}

		return versioned, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra state")
		}

		versioned := make([]VersionedValidator, len(v.Electra.Validators))
		for i, item := range v.Electra.Validators {
			versioned[i] = VersionedValidator{
				Version: DataVersionElectra,
				Electra: item,
			}
		}

		return versioned, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu state")
		}

		versioned := make([]VersionedValidator, len(v.Fulu.Validators))
		for i, item := range v.Fulu.Validators {
			versioned[i] = VersionedValidator{
				Version: DataVersionFulu,
				Fulu:    item,
			}
		}

		return versioned, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas state")
		}

		versioned := make([]VersionedValidator, len(v.Gloas.Validators))
		for i, item := range v.Gloas.Validators {
			versioned[i] = VersionedValidator{
				Version: DataVersionGloas,
				Gloas:   item,
			}
		}

		return versioned, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze state")
		}

		versioned := make([]VersionedValidator, len(v.Heze.Validators))
		for i, item := range v.Heze.Validators {
			versioned[i] = VersionedValidator{
				Version: DataVersionHeze,
				Heze:    item,
			}
		}

		return versioned, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		versioned := make([]VersionedValidator, len(v.Izar.Validators))
		for i, item := range v.Izar.Validators {
			versioned[i] = VersionedValidator{
				Version: DataVersionIzar,
				Izar:    item,
			}
		}

		return versioned, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		versioned := make([]VersionedValidator, len(v.PQ.Validators))
		for i, item := range v.PQ.Validators {
			versioned[i] = VersionedValidator{
				Version: DataVersionPQ,
				PQ:      item,
			}
		}

		return versioned, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ValidatorBalances returns the validator balances of the state.
func (v *VersionedBeaconState) ValidatorBalances() ([]phase0.Gwei, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no Phase0 state")
		}

		return v.Phase0.Balances, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no Altair state")
		}

		return v.Altair.Balances, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no Bellatrix state")
		}

		return v.Bellatrix.Balances, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no Capella state")
		}

		return v.Capella.Balances, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no Deneb state")
		}

		return v.Deneb.Balances, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no Electra state")
		}

		return v.Electra.Balances, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no Fulu state")
		}

		return v.Fulu.Balances, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no Gloas state")
		}

		return v.Gloas.Balances, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no Heze state")
		}

		return v.Heze.Balances, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		return v.Izar.Balances, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		return v.PQ.Balances, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// DepositRequestsStartIndex returns the deposit requests start index of the state.
func (v *VersionedBeaconState) DepositRequestsStartIndex() (uint64, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return 0, errors.New("state does not provide deposit requests start index")
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no Electra state")
		}

		return v.Electra.DepositRequestsStartIndex, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no Fulu state")
		}

		return v.Fulu.DepositRequestsStartIndex, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no Gloas state")
		}

		return v.Gloas.DepositRequestsStartIndex, nil
	case DataVersionHeze, DataVersionIzar, DataVersionPQ:
		return 0, errors.New("state does not provide deposit requests start index")
	default:
		return 0, errors.New("unknown version")
	}
}

// DepositBalanceToConsume returns the deposit balance to consume of the state.
func (v *VersionedBeaconState) DepositBalanceToConsume() (phase0.Gwei, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return 0, errors.New("state does not provide deposit balance to consume")
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no Electra state")
		}

		return v.Electra.DepositBalanceToConsume, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no Fulu state")
		}

		return v.Fulu.DepositBalanceToConsume, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no Gloas state")
		}

		return v.Gloas.DepositBalanceToConsume, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no Heze state")
		}

		return v.Heze.DepositBalanceToConsume, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar state")
		}

		return v.Izar.DepositBalanceToConsume, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq state")
		}

		return v.PQ.DepositBalanceToConsume, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// ExitBalanceToConsume returns the deposit balance to consume of the state.
func (v *VersionedBeaconState) ExitBalanceToConsume() (phase0.Gwei, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return 0, errors.New("state does not provide exit balance to consume")
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no Electra state")
		}

		return v.Electra.ExitBalanceToConsume, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no Fulu state")
		}

		return v.Fulu.ExitBalanceToConsume, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no Gloas state")
		}

		return v.Gloas.ExitBalanceToConsume, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no Heze state")
		}

		return v.Heze.ExitBalanceToConsume, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar state")
		}

		return v.Izar.ExitBalanceToConsume, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq state")
		}

		return v.PQ.ExitBalanceToConsume, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// EarliestExitEpoch returns the earliest exit epoch of the state.
func (v *VersionedBeaconState) EarliestExitEpoch() (phase0.Epoch, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return 0, errors.New("state does not provide earliest exit epoch")
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no Electra state")
		}

		return v.Electra.EarliestExitEpoch, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no Fulu state")
		}

		return v.Fulu.EarliestExitEpoch, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no Gloas state")
		}

		return v.Gloas.EarliestExitEpoch, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no Heze state")
		}

		return v.Heze.EarliestExitEpoch, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar state")
		}

		return v.Izar.EarliestExitEpoch, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq state")
		}

		return v.PQ.EarliestExitEpoch, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// ConsolidationBalanceToConsume returns the consolidation balance to consume of the state.
func (v *VersionedBeaconState) ConsolidationBalanceToConsume() (phase0.Gwei, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return 0, errors.New("state does not provide consolidation balance to consume")
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no Electra state")
		}

		return v.Electra.ConsolidationBalanceToConsume, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no Fulu state")
		}

		return v.Fulu.ConsolidationBalanceToConsume, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no Gloas state")
		}

		return v.Gloas.ConsolidationBalanceToConsume, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no Heze state")
		}

		return v.Heze.ConsolidationBalanceToConsume, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar state")
		}

		return v.Izar.ConsolidationBalanceToConsume, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq state")
		}

		return v.PQ.ConsolidationBalanceToConsume, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// EarliestConsolidationEpoch returns the earliest consolidation epoch of the state.
func (v *VersionedBeaconState) EarliestConsolidationEpoch() (phase0.Epoch, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return 0, errors.New("state does not provide earliest consolidation epoch")
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no Electra state")
		}

		return v.Electra.EarliestConsolidationEpoch, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no Fulu state")
		}

		return v.Fulu.EarliestConsolidationEpoch, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no Gloas state")
		}

		return v.Gloas.EarliestConsolidationEpoch, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no Heze state")
		}

		return v.Heze.EarliestConsolidationEpoch, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar state")
		}

		return v.Izar.EarliestConsolidationEpoch, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq state")
		}

		return v.PQ.EarliestConsolidationEpoch, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// PendingDeposits returns the pending deposits of the state.
func (v *VersionedBeaconState) PendingDeposits() ([]*electra.PendingDeposit, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return nil, errors.New("state does not provide pending deposits")
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no Electra state")
		}

		return v.Electra.PendingDeposits, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no Fulu state")
		}

		return v.Fulu.PendingDeposits, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no Gloas state")
		}

		return v.Gloas.PendingDeposits, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no Heze state")
		}

		return v.Heze.PendingDeposits, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		return v.Izar.PendingDeposits, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		return v.PQ.PendingDeposits, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// PendingPartialWithdrawals returns the pending partial withdrawals of the state.
func (v *VersionedBeaconState) PendingPartialWithdrawals() ([]*electra.PendingPartialWithdrawal, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return nil, errors.New("state does not provide pending partial withdrawals")
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no Electra state")
		}

		return v.Electra.PendingPartialWithdrawals, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no Fulu state")
		}

		return v.Fulu.PendingPartialWithdrawals, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no Gloas state")
		}

		return v.Gloas.PendingPartialWithdrawals, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no Heze state")
		}

		return v.Heze.PendingPartialWithdrawals, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		return v.Izar.PendingPartialWithdrawals, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		return v.PQ.PendingPartialWithdrawals, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// PendingConsolidations returns the pending consolidations of the state.
func (v *VersionedBeaconState) PendingConsolidations() ([]*electra.PendingConsolidation, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb:
		return nil, errors.New("state does not provide pending consolidations")
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no Electra state")
		}

		return v.Electra.PendingConsolidations, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no Fulu state")
		}

		return v.Fulu.PendingConsolidations, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no Gloas state")
		}

		return v.Gloas.PendingConsolidations, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no Heze state")
		}

		return v.Heze.PendingConsolidations, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		return v.Izar.PendingConsolidations, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		return v.PQ.PendingConsolidations, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// Builders returns the builders of the state.
func (v *VersionedBeaconState) Builders() ([]VersionedBuilder, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return nil, errors.New("state does not provide builders")
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas state")
		}

		versioned := make([]VersionedBuilder, len(v.Gloas.Builders))
		for i, item := range v.Gloas.Builders {
			versioned[i] = VersionedBuilder{
				Version: DataVersionGloas,
				Gloas:   item,
			}
		}

		return versioned, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze state")
		}

		versioned := make([]VersionedBuilder, len(v.Heze.Builders))
		for i, item := range v.Heze.Builders {
			versioned[i] = VersionedBuilder{
				Version: DataVersionHeze,
				Heze:    item,
			}
		}

		return versioned, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		versioned := make([]VersionedBuilder, len(v.Izar.Builders))
		for i, item := range v.Izar.Builders {
			versioned[i] = VersionedBuilder{
				Version: DataVersionIzar,
				Izar:    item,
			}
		}

		return versioned, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		versioned := make([]VersionedBuilder, len(v.PQ.Builders))
		for i, item := range v.PQ.Builders {
			versioned[i] = VersionedBuilder{
				Version: DataVersionPQ,
				PQ:      item,
			}
		}

		return versioned, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ExecutionPayloadAvailability returns the execution payload availability of the state.
func (v *VersionedBeaconState) ExecutionPayloadAvailability() ([]uint8, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return nil, errors.New("state does not provide execution payload availability")
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no Gloas state")
		}

		return v.Gloas.ExecutionPayloadAvailability, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no Heze state")
		}

		return v.Heze.ExecutionPayloadAvailability, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		return v.Izar.ExecutionPayloadAvailability, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		return v.PQ.ExecutionPayloadAvailability, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ValidatorAtIndex returns the validator at the given index.
// This is a convenience method that handles accessing the validators array.
// Parameters:
//   - index: The index of the validator to retrieve
//
// Returns:
//   - *VersionedValidator: The validator at the given index
//   - error: If the index is invalid or there's an error accessing the validators
//
//nolint:gocyclo
func (v *VersionedBeaconState) ValidatorAtIndex(index phase0.ValidatorIndex) (*VersionedValidator, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no phase0 state")
		}

		if index >= phase0.ValidatorIndex(len(v.Phase0.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionPhase0, Phase0: v.Phase0.Validators[index]}, nil
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no altair state")
		}

		if index >= phase0.ValidatorIndex(len(v.Altair.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionAltair, Altair: v.Altair.Validators[index]}, nil
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no bellatrix state")
		}

		if index >= phase0.ValidatorIndex(len(v.Bellatrix.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionBellatrix, Bellatrix: v.Bellatrix.Validators[index]}, nil
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no capella state")
		}

		if index >= phase0.ValidatorIndex(len(v.Capella.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionCapella, Capella: v.Capella.Validators[index]}, nil
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no deneb state")
		}

		if index >= phase0.ValidatorIndex(len(v.Deneb.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionDeneb, Deneb: v.Deneb.Validators[index]}, nil
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra state")
		}

		if index >= phase0.ValidatorIndex(len(v.Electra.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionElectra, Electra: v.Electra.Validators[index]}, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu state")
		}

		if index >= phase0.ValidatorIndex(len(v.Fulu.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionFulu, Fulu: v.Fulu.Validators[index]}, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas state")
		}

		if index >= phase0.ValidatorIndex(len(v.Gloas.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionGloas, Gloas: v.Gloas.Validators[index]}, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze state")
		}

		if index >= phase0.ValidatorIndex(len(v.Heze.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionHeze, Heze: v.Heze.Validators[index]}, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		if index >= phase0.ValidatorIndex(len(v.Izar.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionIzar, Izar: v.Izar.Validators[index]}, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		if index >= phase0.ValidatorIndex(len(v.PQ.Validators)) {
			return nil, errors.New("validator index out of bounds")
		}

		return &VersionedValidator{Version: DataVersionPQ, PQ: v.PQ.Validators[index]}, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ValidatorBalance returns the balance of the validator at the given index.
// This is a convenience method that handles accessing the balances array.
// Parameters:
//   - index: The index of the validator whose balance to retrieve
//
// Returns:
//   - phase0.Gwei: The balance in Gwei
//   - error: If the index is invalid or there's an error accessing the balances
func (v *VersionedBeaconState) ValidatorBalance(index phase0.ValidatorIndex) (phase0.Gwei, error) {
	balances, err := v.ValidatorBalances()
	if err != nil {
		return 0, err
	}

	if index >= phase0.ValidatorIndex(len(balances)) {
		return 0, errors.New("validator index out of bounds")
	}

	return balances[index], nil
}

// GetTree returns the GetTree of the specific beacon state version.
func (v *VersionedBeaconState) GetTree() (*treeproof.Node, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return nil, errors.New("no Phase0 state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.Phase0)
	case DataVersionAltair:
		if v.Altair == nil {
			return nil, errors.New("no Altair state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.Altair)
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return nil, errors.New("no Bellatrix state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.Bellatrix)
	case DataVersionCapella:
		if v.Capella == nil {
			return nil, errors.New("no Capella state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.Capella)
	case DataVersionDeneb:
		if v.Deneb == nil {
			return nil, errors.New("no Deneb state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.Deneb)
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no Electra state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.Electra)
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no Fulu state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.Fulu)
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no Gloas state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.Gloas)
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no Heze state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.Heze)
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.Izar)
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		return dynssz.GetGlobalDynSsz().GetTree(v.PQ)
	default:
		return nil, errors.New("unknown version")
	}
}

// HashTreeRoot returns the HashTreeRoot of the specific beacon state version.
func (v *VersionedBeaconState) HashTreeRoot() (phase0.Hash32, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return phase0.Hash32{}, errors.New("no Phase0 state")
		}

		return v.Phase0.HashTreeRoot()
	case DataVersionAltair:
		if v.Altair == nil {
			return phase0.Hash32{}, errors.New("no Altair state")
		}

		return v.Altair.HashTreeRoot()
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return phase0.Hash32{}, errors.New("no Bellatrix state")
		}

		return v.Bellatrix.HashTreeRoot()
	case DataVersionCapella:
		if v.Capella == nil {
			return phase0.Hash32{}, errors.New("no Capella state")
		}

		return v.Capella.HashTreeRoot()
	case DataVersionDeneb:
		if v.Deneb == nil {
			return phase0.Hash32{}, errors.New("no Deneb state")
		}

		return v.Deneb.HashTreeRoot()
	case DataVersionElectra:
		if v.Electra == nil {
			return phase0.Hash32{}, errors.New("no Electra state")
		}

		return v.Electra.HashTreeRoot()
	case DataVersionFulu:
		if v.Fulu == nil {
			return phase0.Hash32{}, errors.New("no Fulu state")
		}

		return v.Fulu.HashTreeRoot()
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.Hash32{}, errors.New("no Gloas state")
		}

		return v.Gloas.HashTreeRoot()
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.Hash32{}, errors.New("no Heze state")
		}

		return v.Heze.HashTreeRoot()
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.Hash32{}, errors.New("no izar state")
		}

		return v.Izar.HashTreeRoot()
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.Hash32{}, errors.New("no pq state")
		}

		return v.PQ.HashTreeRoot()
	default:
		return phase0.Hash32{}, errors.New("unknown version")
	}
}

// FieldIndex returns the struct field index for a given field name.
// The index represents the field's position in the struct's memory layout.
// Returns an error if the field doesn't exist or the state is empty.
func (v *VersionedBeaconState) FieldIndex(name string) (int, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return 0, errors.New("no Phase0 state")
		}

		return proofutil.FieldIndex(v.Phase0, name)
	case DataVersionAltair:
		if v.Altair == nil {
			return 0, errors.New("no Altair state")
		}

		return proofutil.FieldIndex(v.Altair, name)
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return 0, errors.New("no Bellatrix state")
		}

		return proofutil.FieldIndex(v.Bellatrix, name)
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no Capella state")
		}

		return proofutil.FieldIndex(v.Capella, name)
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no Deneb state")
		}

		return proofutil.FieldIndex(v.Deneb, name)
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no Electra state")
		}

		return proofutil.FieldIndex(v.Electra, name)
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no Fulu state")
		}

		return proofutil.FieldIndex(v.Fulu, name)
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no Gloas state")
		}

		return proofutil.FieldIndex(v.Gloas, name)
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no Heze state")
		}

		return proofutil.FieldIndex(v.Heze, name)
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar state")
		}

		return proofutil.FieldIndex(v.Izar, name)
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq state")
		}

		return proofutil.FieldIndex(v.PQ, name)
	default:
		return 0, errors.New("unknown version")
	}
}

// FieldGeneralizedIndex returns the generalized index for a given field name.
// The generalized index represents the field's absolute position in the Merkle tree.
// This is used for generating and verifying Merkle proofs.
// Returns an error if the field doesn't exist or the state is empty.
func (v *VersionedBeaconState) FieldGeneralizedIndex(name string) (int, error) {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return 0, errors.New("no Phase0 state")
		}

		return proofutil.FieldGeneralizedIndex(v.Phase0, name)
	case DataVersionAltair:
		if v.Altair == nil {
			return 0, errors.New("no Altair state")
		}

		return proofutil.FieldGeneralizedIndex(v.Altair, name)
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return 0, errors.New("no Bellatrix state")
		}

		return proofutil.FieldGeneralizedIndex(v.Bellatrix, name)
	case DataVersionCapella:
		if v.Capella == nil {
			return 0, errors.New("no Capella state")
		}

		return proofutil.FieldGeneralizedIndex(v.Capella, name)
	case DataVersionDeneb:
		if v.Deneb == nil {
			return 0, errors.New("no Deneb state")
		}

		return proofutil.FieldGeneralizedIndex(v.Deneb, name)
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no Electra state")
		}

		return proofutil.FieldGeneralizedIndex(v.Electra, name)
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no Fulu state")
		}

		return proofutil.FieldGeneralizedIndex(v.Fulu, name)
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no Gloas state")
		}

		return proofutil.FieldGeneralizedIndex(v.Gloas, name)
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no Heze state")
		}

		return proofutil.FieldGeneralizedIndex(v.Heze, name)
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar state")
		}

		return proofutil.FieldGeneralizedIndex(v.Izar, name)
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq state")
		}

		return proofutil.FieldGeneralizedIndex(v.PQ, name)
	default:
		return 0, errors.New("unknown version")
	}
}

// FieldRoot returns the SSZ hash root of a specific field in the beacon state.
// Parameters:
//   - name: The name of the field to get the root for
//
// Returns:
//   - phase0.Hash32: The SSZ hash root of the field
//   - error: If the field doesn't exist, the state is empty, or the field is not hash tree rootable
func (v *VersionedBeaconState) FieldRoot(name string) (phase0.Hash32, error) {
	fieldTree, err := v.FieldTree(name)
	if err != nil {
		return phase0.Hash32{}, err
	}

	var root phase0.Hash32
	copy(root[:], fieldTree.Hash())

	return root, nil
}

// FieldTree returns the Merkle subtree for a specific field in the beacon state.
func (v *VersionedBeaconState) FieldTree(name string) (*treeproof.Node, error) {
	stateTree, err := v.GetTree()
	if err != nil {
		return nil, err
	}

	fieldGeneralizedIndex, err := v.FieldGeneralizedIndex(name)
	if err != nil {
		return nil, err
	}

	return stateTree.Get(fieldGeneralizedIndex)
}

// ProveField generates a Merkle proof for a specific field against the beacon state root.
// Parameters:
//   - name: The name of the field to generate a proof for
//
// Returns:
//   - []phase0.Hash32: The Merkle proof as a sequence of 32-byte hashes
//   - error: If the field doesn't exist or there's an error generating the proof
func (v *VersionedBeaconState) ProveField(name string) ([]phase0.Hash32, error) {
	stateTree, err := v.GetTree()
	if err != nil {
		return nil, err
	}

	fieldGeneralizedIndex, err := v.FieldGeneralizedIndex(name)
	if err != nil {
		return nil, err
	}

	proof, err := stateTree.Prove(fieldGeneralizedIndex)
	if err != nil {
		return nil, err
	}

	proofBytes := make([]phase0.Hash32, len(proof.Hashes))
	for i, hash := range proof.Hashes {
		copy(proofBytes[i][:], hash)
	}

	return proofBytes, nil
}

// VerifyFieldProof verifies a Merkle proof for a field against the beacon state root.
// Parameters:
//   - proof: The Merkle proof as a sequence of 32-byte hashes
//   - name: The name of the field the proof is for
//
// Returns:
//   - bool: True if the proof is valid, false otherwise
//   - error: If there's an error during verification
func (v *VersionedBeaconState) VerifyFieldProof(proof []phase0.Hash32, name string) (bool, error) {
	// Get the state root
	stateRoot, err := v.HashTreeRoot()
	if err != nil {
		return false, err
	}

	// Get the field's generalized index
	fieldGeneralizedIndex, err := v.FieldGeneralizedIndex(name)
	if err != nil {
		return false, err
	}

	// Get the field's root
	fieldRoot, err := v.FieldRoot(name)
	if err != nil {
		return false, err
	}

	// Convert proof to ssz.Proof format
	proofHashes := make([][]byte, len(proof))
	for i, hash := range proof {
		proofHashes[i] = make([]byte, 32)
		copy(proofHashes[i], hash[:])
	}

	// Create and verify the proof
	sszProof := &treeproof.Proof{
		Index:  fieldGeneralizedIndex,
		Leaf:   fieldRoot[:],
		Hashes: proofHashes,
	}

	return treeproof.VerifyProof(stateRoot[:], sszProof)
}

// String returns a string version of the structure.
func (v *VersionedBeaconState) String() string {
	switch v.Version {
	case DataVersionPhase0:
		if v.Phase0 == nil {
			return ""
		}

		return v.Phase0.String()
	case DataVersionAltair:
		if v.Altair == nil {
			return ""
		}

		return v.Altair.String()
	case DataVersionBellatrix:
		if v.Bellatrix == nil {
			return ""
		}

		return v.Bellatrix.String()
	case DataVersionCapella:
		if v.Capella == nil {
			return ""
		}

		return v.Capella.String()
	case DataVersionDeneb:
		if v.Deneb == nil {
			return ""
		}

		return v.Deneb.String()
	case DataVersionElectra:
		if v.Electra == nil {
			return ""
		}

		return v.Electra.String()
	case DataVersionFulu:
		if v.Fulu == nil {
			return ""
		}

		return v.Fulu.String()
	case DataVersionGloas:
		if v.Gloas == nil {
			return ""
		}

		return v.Gloas.String()
	case DataVersionHeze:
		if v.Heze == nil {
			return ""
		}

		return v.Heze.String()
	case DataVersionIzar:
		if v.Izar == nil {
			return ""
		}

		return v.Izar.String()
	case DataVersionPQ:
		if v.PQ == nil {
			return ""
		}

		return v.PQ.String()
	default:
		return "unknown version"
	}
}

// ValidatorPreregistrations returns the validator preregistrations of the state.
func (v *VersionedBeaconState) ValidatorPreregistrations() ([]*izar.ValidatorPreregistration, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return nil, errors.New("validator preregistrations not present before izar")
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		return v.Izar.ValidatorPreregistrations, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		return v.PQ.ValidatorPreregistrations, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// BuilderPreregistrations returns the builder preregistrations of the state.
func (v *VersionedBeaconState) BuilderPreregistrations() ([]*izar.BuilderPreregistration, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return nil, errors.New("builder preregistrations not present before izar")
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar state")
		}

		return v.Izar.BuilderPreregistrations, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		return v.PQ.BuilderPreregistrations, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ValidatorPQRegistrations returns the validator PQ registrations of the state (EIP-8483, heze).
func (v *VersionedBeaconState) ValidatorPQRegistrations() ([]*heze.ValidatorPQRegistration, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas:
		return nil, errors.New("validator pq registrations not present before heze")
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze state")
		}

		return v.Heze.ValidatorPQRegistrations, nil
	case DataVersionIzar:
		return nil, errors.New("validator pq registrations not present in izar")
	case DataVersionPQ:
		return nil, errors.New("validator pq registrations not present in pq")
	default:
		return nil, errors.New("unknown version")
	}
}

// BuilderPQRegistrations returns the builder PQ registrations of the state (EIP-8483, heze).
func (v *VersionedBeaconState) BuilderPQRegistrations() ([]*heze.BuilderPQRegistration, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas:
		return nil, errors.New("builder pq registrations not present before heze")
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze state")
		}

		return v.Heze.BuilderPQRegistrations, nil
	case DataVersionIzar:
		return nil, errors.New("builder pq registrations not present in izar")
	case DataVersionPQ:
		return nil, errors.New("builder pq registrations not present in pq")
	default:
		return nil, errors.New("unknown version")
	}
}

// AttestingSets returns the attesting sets of the previous, current and next epochs, indexed by epoch modulo ATTESTING_SET_EPOCHS.
func (v *VersionedBeaconState) AttestingSets() ([]*pq.AttestingSet, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze, DataVersionIzar:
		return nil, errors.New("attesting sets not present before pq")
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq state")
		}

		return v.PQ.AttestingSets, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// CoreEntryBalance returns the entry budget kept for waiting core entrants.
func (v *VersionedBeaconState) CoreEntryBalance() (phase0.Gwei, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze, DataVersionIzar:
		return 0, errors.New("core entry balance not present before pq")
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq state")
		}

		return v.PQ.CoreEntryBalance, nil
	default:
		return 0, errors.New("unknown version")
	}
}
