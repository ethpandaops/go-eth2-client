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

package heze

import (
	"encoding/json"
	"fmt"

	"github.com/ethpandaops/go-eth2-client/codecs"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/pkg/errors"
)

// executionRequestsJSON is the spec representation of the struct.
type executionRequestsJSON struct {
	Deposits                 []*electra.DepositRequest         `json:"deposits"`
	Withdrawals              []*electra.WithdrawalRequest      `json:"withdrawals"`
	Consolidations           []*electra.ConsolidationRequest   `json:"consolidations"`
	BuilderDeposits          []*gloas.BuilderDepositRequest    `json:"builder_deposits"`
	BuilderExits             []*gloas.BuilderExitRequest       `json:"builder_exits"`
	ValidatorPQRegistrations []*ValidatorPQRegistrationRequest `json:"validator_pq_registrations"`
	BuilderPQRegistrations   []*BuilderPQRegistrationRequest   `json:"builder_pq_registrations"`
	SweepThresholds          []*SetSweepThresholdRequest       `json:"sweep_thresholds"`
}

// MarshalJSON implements json.Marshaler.
func (e *ExecutionRequests) MarshalJSON() ([]byte, error) {
	deposits := e.Deposits
	if deposits == nil {
		deposits = []*electra.DepositRequest{}
	}

	withdrawals := e.Withdrawals
	if withdrawals == nil {
		withdrawals = []*electra.WithdrawalRequest{}
	}

	consolidations := e.Consolidations
	if consolidations == nil {
		consolidations = []*electra.ConsolidationRequest{}
	}

	builderDeposits := e.BuilderDeposits
	if builderDeposits == nil {
		builderDeposits = []*gloas.BuilderDepositRequest{}
	}

	builderExits := e.BuilderExits
	if builderExits == nil {
		builderExits = []*gloas.BuilderExitRequest{}
	}

	validatorPQRegistrations := e.ValidatorPQRegistrations
	if validatorPQRegistrations == nil {
		validatorPQRegistrations = []*ValidatorPQRegistrationRequest{}
	}

	builderPQRegistrations := e.BuilderPQRegistrations
	if builderPQRegistrations == nil {
		builderPQRegistrations = []*BuilderPQRegistrationRequest{}
	}

	sweepThresholds := e.SweepThresholds
	if sweepThresholds == nil {
		sweepThresholds = []*SetSweepThresholdRequest{}
	}

	return json.Marshal(&executionRequestsJSON{
		Deposits:                 deposits,
		Withdrawals:              withdrawals,
		Consolidations:           consolidations,
		BuilderDeposits:          builderDeposits,
		BuilderExits:             builderExits,
		ValidatorPQRegistrations: validatorPQRegistrations,
		BuilderPQRegistrations:   builderPQRegistrations,
		SweepThresholds:          sweepThresholds,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (e *ExecutionRequests) UnmarshalJSON(input []byte) error {
	raw, err := codecs.RawJSON(&executionRequestsJSON{}, input)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(raw["deposits"], &e.Deposits); err != nil {
		return errors.Wrap(err, "deposits")
	}

	for i := range e.Deposits {
		if e.Deposits[i] == nil {
			return fmt.Errorf("deposits entry %d missing", i)
		}
	}

	if err := json.Unmarshal(raw["withdrawals"], &e.Withdrawals); err != nil {
		return errors.Wrap(err, "withdrawals")
	}

	for i := range e.Withdrawals {
		if e.Withdrawals[i] == nil {
			return fmt.Errorf("withdrawals entry %d missing", i)
		}
	}

	if err := json.Unmarshal(raw["consolidations"], &e.Consolidations); err != nil {
		return errors.Wrap(err, "consolidations")
	}

	for i := range e.Consolidations {
		if e.Consolidations[i] == nil {
			return fmt.Errorf("consolidation requests entry %d missing", i)
		}
	}

	if err := json.Unmarshal(raw["builder_deposits"], &e.BuilderDeposits); err != nil {
		return errors.Wrap(err, "builder_deposits")
	}

	for i := range e.BuilderDeposits {
		if e.BuilderDeposits[i] == nil {
			return fmt.Errorf("builder deposits entry %d missing", i)
		}
	}

	if err := json.Unmarshal(raw["builder_exits"], &e.BuilderExits); err != nil {
		return errors.Wrap(err, "builder_exits")
	}

	for i := range e.BuilderExits {
		if e.BuilderExits[i] == nil {
			return fmt.Errorf("builder exits entry %d missing", i)
		}
	}

	if err := json.Unmarshal(raw["validator_pq_registrations"], &e.ValidatorPQRegistrations); err != nil {
		return errors.Wrap(err, "validator_pq_registrations")
	}

	for i := range e.ValidatorPQRegistrations {
		if e.ValidatorPQRegistrations[i] == nil {
			return fmt.Errorf("validator pq registrations entry %d missing", i)
		}
	}

	if err := json.Unmarshal(raw["builder_pq_registrations"], &e.BuilderPQRegistrations); err != nil {
		return errors.Wrap(err, "builder_pq_registrations")
	}

	for i := range e.BuilderPQRegistrations {
		if e.BuilderPQRegistrations[i] == nil {
			return fmt.Errorf("builder pq registrations entry %d missing", i)
		}
	}

	if err := json.Unmarshal(raw["sweep_thresholds"], &e.SweepThresholds); err != nil {
		return errors.Wrap(err, "sweep_thresholds")
	}

	for i := range e.SweepThresholds {
		if e.SweepThresholds[i] == nil {
			return fmt.Errorf("sweep thresholds entry %d missing", i)
		}
	}

	return nil
}
