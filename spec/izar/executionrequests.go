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
	"errors"
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/goccy/go-yaml"
)

// ExecutionRequests represents the execution layer triggered requests of an Izar payload.
type ExecutionRequests struct {
	Deposits                 []*electra.DepositRequest              `ssz-index:"0"                                                   ssz-type:"progressive-list"`
	Withdrawals              []*electra.WithdrawalRequest           `dynssz-max:"MAX_WITHDRAWAL_REQUESTS_PER_PAYLOAD"                ssz-index:"1"               ssz-max:"16"   ssz-type:"progressive-list"`
	Consolidations           []*electra.ConsolidationRequest        `dynssz-max:"MAX_CONSOLIDATION_REQUESTS_PER_PAYLOAD"             ssz-index:"2"               ssz-max:"2"    ssz-type:"progressive-list"`
	LegacyBuilderDeposits    []*gloas.BuilderDepositRequest         `dynssz-max:"MAX_LEGACY_BUILDER_DEPOSIT_REQUESTS_PER_PAYLOAD"    ssz-index:"3"               ssz-max:"64"   ssz-type:"progressive-list"`
	BuilderExits             []*gloas.BuilderExitRequest            `dynssz-max:"MAX_BUILDER_EXIT_REQUESTS_PER_PAYLOAD"              ssz-index:"4"               ssz-max:"16"   ssz-type:"progressive-list"`
	ValidatorPQRegistrations []*heze.ValidatorPQRegistrationRequest `dynssz-max:"MAX_VALIDATOR_PQ_REGISTRATION_REQUESTS_PER_PAYLOAD" ssz-index:"5"               ssz-max:"1024" ssz-type:"progressive-list"`
	BuilderPQRegistrations   []*heze.BuilderPQRegistrationRequest   `dynssz-max:"MAX_BUILDER_PQ_REGISTRATION_REQUESTS_PER_PAYLOAD"   ssz-index:"6"               ssz-max:"1024" ssz-type:"progressive-list"`
	ValidatorDeposits        []*ValidatorDepositRequest             `dynssz-max:"MAX_VALIDATOR_DEPOSIT_REQUESTS_PER_PAYLOAD"         ssz-index:"7"               ssz-max:"64"   ssz-type:"progressive-list"`
	IzarBuilderDeposits      []*BuilderDepositRequest               `dynssz-max:"MAX_BUILDER_DEPOSIT_REQUESTS_PER_PAYLOAD"           ssz-index:"8"               ssz-max:"64"   ssz-type:"progressive-list"`
}

type executionRequestsWire struct {
	Deposits                 []*electra.DepositRequest              `json:"deposits"                   yaml:"deposits"`
	Withdrawals              []*electra.WithdrawalRequest           `json:"withdrawals"                yaml:"withdrawals"`
	Consolidations           []*electra.ConsolidationRequest        `json:"consolidations"             yaml:"consolidations"`
	LegacyBuilderDeposits    []*gloas.BuilderDepositRequest         `json:"legacy_builder_deposits"    yaml:"legacy_builder_deposits"`
	BuilderExits             []*gloas.BuilderExitRequest            `json:"builder_exits"              yaml:"builder_exits"`
	ValidatorPQRegistrations []*heze.ValidatorPQRegistrationRequest `json:"validator_pq_registrations" yaml:"validator_pq_registrations"`
	BuilderPQRegistrations   []*heze.BuilderPQRegistrationRequest   `json:"builder_pq_registrations"   yaml:"builder_pq_registrations"`
	ValidatorDeposits        []*ValidatorDepositRequest             `json:"validator_deposits"         yaml:"validator_deposits"`
	IzarBuilderDeposits      []*BuilderDepositRequest               `json:"builder_deposits"           yaml:"builder_deposits"`
}

func presentRequests[T any](requests []*T) []*T {
	if requests == nil {
		return []*T{}
	}

	return requests
}

func (e *ExecutionRequests) wire() executionRequestsWire {
	return executionRequestsWire{
		Deposits:                 presentRequests(e.Deposits),
		Withdrawals:              presentRequests(e.Withdrawals),
		Consolidations:           presentRequests(e.Consolidations),
		LegacyBuilderDeposits:    presentRequests(e.LegacyBuilderDeposits),
		BuilderExits:             presentRequests(e.BuilderExits),
		ValidatorPQRegistrations: presentRequests(e.ValidatorPQRegistrations),
		BuilderPQRegistrations:   presentRequests(e.BuilderPQRegistrations),
		ValidatorDeposits:        presentRequests(e.ValidatorDeposits),
		IzarBuilderDeposits:      presentRequests(e.IzarBuilderDeposits),
	}
}

// MarshalJSON implements json.Marshaler.
func (e *ExecutionRequests) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.wire())
}

// UnmarshalJSON implements json.Unmarshaler.
func (e *ExecutionRequests) UnmarshalJSON(input []byte) error {
	var data executionRequestsWire
	if err := json.Unmarshal(input, &data); err != nil {
		return err
	}

	return e.unpack(data)
}

// MarshalYAML implements yaml.Marshaler.
func (e *ExecutionRequests) MarshalYAML() ([]byte, error) {
	return yaml.MarshalWithOptions(e.wire(), yaml.Flow(true))
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (e *ExecutionRequests) UnmarshalYAML(input []byte) error {
	var data executionRequestsWire
	if err := yaml.Unmarshal(input, &data); err != nil {
		return err
	}

	return e.unpack(data)
}

func (e *ExecutionRequests) unpack(data executionRequestsWire) error {
	if data.Deposits == nil {
		return errors.New("deposits missing")
	}
	if data.Withdrawals == nil {
		return errors.New("withdrawals missing")
	}
	if data.Consolidations == nil {
		return errors.New("consolidations missing")
	}
	if data.LegacyBuilderDeposits == nil {
		return errors.New("legacy_builder_deposits missing")
	}
	if data.BuilderExits == nil {
		return errors.New("builder_exits missing")
	}
	if data.ValidatorPQRegistrations == nil {
		return errors.New("validator_pq_registrations missing")
	}
	if data.BuilderPQRegistrations == nil {
		return errors.New("builder_pq_registrations missing")
	}
	if data.ValidatorDeposits == nil {
		return errors.New("validator_deposits missing")
	}
	if data.IzarBuilderDeposits == nil {
		return errors.New("builder_deposits missing")
	}
	*e = ExecutionRequests(data)

	return nil
}

// String returns a string version of the structure.
func (e *ExecutionRequests) String() string {
	data, err := yaml.Marshal(e)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
