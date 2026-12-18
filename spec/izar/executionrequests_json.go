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

package izar

import (
	"encoding/json"

	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/pkg/errors"
)

// executionRequestsJSON is the spec representation of the struct.
type executionRequestsJSON struct {
	Deposits                  []*electra.DepositRequest              `json:"deposits"`
	Withdrawals               []*electra.WithdrawalRequest           `json:"withdrawals"`
	Consolidations            []*electra.ConsolidationRequest        `json:"consolidations"`
	BuilderDeposits           []*gloas.BuilderDepositRequest         `json:"builder_deposits"`
	BuilderExits              []*gloas.BuilderExitRequest            `json:"builder_exits"`
	ValidatorPQRegistrations  []*heze.ValidatorPQRegistrationRequest `json:"validator_pq_registrations"`
	BuilderPQRegistrations    []*heze.BuilderPQRegistrationRequest   `json:"builder_pq_registrations"`
	ValidatorPreregistrations []*ValidatorPreregistrationRequest     `json:"validator_preregistrations"`
	BuilderPreregistrations   []*BuilderPreregistrationRequest       `json:"builder_preregistrations"`
	VoluntaryExits            []*VoluntaryExitRequest                `json:"voluntary_exits"`
	SweepThresholds           []*SetSweepThresholdRequest            `json:"sweep_thresholds"`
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
		validatorPQRegistrations = []*heze.ValidatorPQRegistrationRequest{}
	}

	builderPQRegistrations := e.BuilderPQRegistrations
	if builderPQRegistrations == nil {
		builderPQRegistrations = []*heze.BuilderPQRegistrationRequest{}
	}

	validatorPreregistrations := e.ValidatorPreregistrations
	if validatorPreregistrations == nil {
		validatorPreregistrations = []*ValidatorPreregistrationRequest{}
	}

	builderPreregistrations := e.BuilderPreregistrations
	if builderPreregistrations == nil {
		builderPreregistrations = []*BuilderPreregistrationRequest{}
	}

	voluntaryExits := e.VoluntaryExits
	if voluntaryExits == nil {
		voluntaryExits = []*VoluntaryExitRequest{}
	}

	sweepThresholds := e.SweepThresholds
	if sweepThresholds == nil {
		sweepThresholds = []*SetSweepThresholdRequest{}
	}

	return json.Marshal(&executionRequestsJSON{
		Deposits:                  deposits,
		Withdrawals:               withdrawals,
		Consolidations:            consolidations,
		BuilderDeposits:           builderDeposits,
		BuilderExits:              builderExits,
		ValidatorPQRegistrations:  validatorPQRegistrations,
		BuilderPQRegistrations:    builderPQRegistrations,
		ValidatorPreregistrations: validatorPreregistrations,
		BuilderPreregistrations:   builderPreregistrations,
		VoluntaryExits:            voluntaryExits,
		SweepThresholds:           sweepThresholds,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (e *ExecutionRequests) UnmarshalJSON(input []byte) error {
	var data executionRequestsJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.Deposits == nil {
		return errors.New("deposits missing")
	}
	e.Deposits = data.Deposits

	if data.Withdrawals == nil {
		return errors.New("withdrawals missing")
	}
	e.Withdrawals = data.Withdrawals

	if data.Consolidations == nil {
		return errors.New("consolidations missing")
	}
	e.Consolidations = data.Consolidations

	if data.BuilderDeposits == nil {
		return errors.New("builder deposits missing")
	}
	e.BuilderDeposits = data.BuilderDeposits

	if data.BuilderExits == nil {
		return errors.New("builder exits missing")
	}
	e.BuilderExits = data.BuilderExits

	if data.ValidatorPQRegistrations == nil {
		return errors.New("validator pq registrations missing")
	}
	e.ValidatorPQRegistrations = data.ValidatorPQRegistrations

	if data.BuilderPQRegistrations == nil {
		return errors.New("builder pq registrations missing")
	}
	e.BuilderPQRegistrations = data.BuilderPQRegistrations

	if data.ValidatorPreregistrations == nil {
		return errors.New("validator preregistrations missing")
	}
	e.ValidatorPreregistrations = data.ValidatorPreregistrations

	if data.BuilderPreregistrations == nil {
		return errors.New("builder preregistrations missing")
	}
	e.BuilderPreregistrations = data.BuilderPreregistrations

	if data.VoluntaryExits == nil {
		return errors.New("voluntary exits missing")
	}
	e.VoluntaryExits = data.VoluntaryExits

	if data.SweepThresholds == nil {
		return errors.New("sweep thresholds missing")
	}
	e.SweepThresholds = data.SweepThresholds

	return nil
}
