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
	"bytes"
	"encoding/json"

	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/goccy/go-yaml"
	"github.com/pkg/errors"
)

// executionRequestsYAML is the spec representation of the struct.
type executionRequestsYAML struct {
	Deposits                  []*electra.DepositRequest              `yaml:"deposits"`
	Withdrawals               []*electra.WithdrawalRequest           `yaml:"withdrawals"`
	Consolidations            []*electra.ConsolidationRequest        `yaml:"consolidations"`
	BuilderDeposits           []*gloas.BuilderDepositRequest         `yaml:"builder_deposits"`
	BuilderExits              []*gloas.BuilderExitRequest            `yaml:"builder_exits"`
	ValidatorPQRegistrations  []*heze.ValidatorPQRegistrationRequest `yaml:"validator_pq_registrations"`
	BuilderPQRegistrations    []*heze.BuilderPQRegistrationRequest   `yaml:"builder_pq_registrations"`
	ValidatorPreregistrations []*ValidatorPreregistrationRequest     `yaml:"validator_preregistrations"`
	BuilderPreregistrations   []*BuilderPreregistrationRequest       `yaml:"builder_preregistrations"`
	VoluntaryExits            []*VoluntaryExitRequest                `yaml:"voluntary_exits"`
	SweepThresholds           []*SetSweepThresholdRequest            `yaml:"sweep_thresholds"`
}

// MarshalYAML implements yaml.Marshaler.
func (e *ExecutionRequests) MarshalYAML() ([]byte, error) {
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

	yamlBytes, err := yaml.MarshalWithOptions(&executionRequestsYAML{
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
	}, yaml.Flow(true))
	if err != nil {
		return nil, err
	}

	return bytes.ReplaceAll(yamlBytes, []byte(`"`), []byte(`'`)), nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (e *ExecutionRequests) UnmarshalYAML(input []byte) error {
	var unmarshaled executionRequestsJSON
	if err := yaml.Unmarshal(input, &unmarshaled); err != nil {
		return errors.Wrap(err, "failed to unmarshal YAML")
	}
	marshaled, err := json.Marshal(unmarshaled)
	if err != nil {
		return errors.Wrap(err, "failed to marshal JSON")
	}

	return e.UnmarshalJSON(marshaled)
}
