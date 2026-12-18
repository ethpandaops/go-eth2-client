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
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/goccy/go-yaml"
)

// ExecutionRequests are the Izar execution layer requests.
type ExecutionRequests struct {
	Deposits                  []*electra.DepositRequest              `ssz-index:"0"                                                   ssz-type:"progressive-list"`
	Withdrawals               []*electra.WithdrawalRequest           `dynssz-max:"MAX_WITHDRAWAL_REQUESTS_PER_PAYLOAD"                ssz-index:"1"               ssz-max:"16"   ssz-type:"progressive-list"`
	Consolidations            []*electra.ConsolidationRequest        `dynssz-max:"MAX_CONSOLIDATION_REQUESTS_PER_PAYLOAD"             ssz-index:"2"               ssz-max:"2"    ssz-type:"progressive-list"`
	BuilderDeposits           []*gloas.BuilderDepositRequest         `dynssz-max:"MAX_BUILDER_DEPOSIT_REQUESTS_PER_PAYLOAD"           ssz-index:"3"               ssz-max:"64"   ssz-type:"progressive-list"`
	BuilderExits              []*gloas.BuilderExitRequest            `dynssz-max:"MAX_BUILDER_EXIT_REQUESTS_PER_PAYLOAD"              ssz-index:"4"               ssz-max:"16"   ssz-type:"progressive-list"`
	ValidatorPQRegistrations  []*heze.ValidatorPQRegistrationRequest `dynssz-max:"MAX_VALIDATOR_PQ_REGISTRATION_REQUESTS_PER_PAYLOAD" ssz-index:"5"               ssz-max:"1024" ssz-type:"progressive-list"`
	BuilderPQRegistrations    []*heze.BuilderPQRegistrationRequest   `dynssz-max:"MAX_BUILDER_PQ_REGISTRATION_REQUESTS_PER_PAYLOAD"   ssz-index:"6"               ssz-max:"1024" ssz-type:"progressive-list"`
	ValidatorPreregistrations []*ValidatorPreregistrationRequest     `dynssz-max:"MAX_VALIDATOR_PREREGISTRATION_REQUESTS_PER_PAYLOAD" ssz-index:"7"               ssz-max:"64"   ssz-type:"progressive-list"`
	BuilderPreregistrations   []*BuilderPreregistrationRequest       `dynssz-max:"MAX_BUILDER_PREREGISTRATION_REQUESTS_PER_PAYLOAD"   ssz-index:"8"               ssz-max:"4"    ssz-type:"progressive-list"`
	VoluntaryExits            []*VoluntaryExitRequest                `dynssz-max:"MAX_VOLUNTARY_EXIT_REQUESTS_PER_PAYLOAD"            ssz-index:"9"               ssz-max:"16"   ssz-type:"progressive-list"`
	SweepThresholds           []*SetSweepThresholdRequest            `dynssz-max:"MAX_SET_SWEEP_THRESHOLD_REQUESTS_PER_PAYLOAD"       ssz-index:"10"              ssz-max:"16"   ssz-type:"progressive-list"`
}

// String returns a string version of the structure.
func (e *ExecutionRequests) String() string {
	data, err := yaml.Marshal(e)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
