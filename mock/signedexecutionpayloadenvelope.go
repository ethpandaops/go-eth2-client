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

package mock

import (
	"context"

	"github.com/ethpandaops/go-eth2-client/api"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
)

// SignedExecutionPayloadEnvelope fetches a signed execution payload envelope given a block ID.
func (s *Service) SignedExecutionPayloadEnvelope(ctx context.Context,
	opts *api.SignedExecutionPayloadEnvelopeOpts,
) (
	*api.Response[*spec.VersionedSignedExecutionPayloadEnvelope],
	error,
) {
	if s.SignedExecutionPayloadEnvelopeFunc != nil {
		return s.SignedExecutionPayloadEnvelopeFunc(ctx, opts)
	}

	version, err := s.epbsVersion()
	if err != nil {
		return nil, err
	}

	data := &spec.VersionedSignedExecutionPayloadEnvelope{Version: version}
	if version == spec.DataVersionHeze {
		data.Heze = &heze.SignedExecutionPayloadEnvelope{
			Message: &heze.ExecutionPayloadEnvelope{
				Payload: &gloas.ExecutionPayload{
					Transactions: []bellatrix.Transaction{},
					Withdrawals:  []*capella.Withdrawal{},
				},
				ExecutionRequests: &heze.ExecutionRequests{
					Deposits:                 []*electra.DepositRequest{},
					Withdrawals:              []*electra.WithdrawalRequest{},
					Consolidations:           []*electra.ConsolidationRequest{},
					BuilderDeposits:          []*gloas.BuilderDepositRequest{},
					BuilderExits:             []*gloas.BuilderExitRequest{},
					ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{},
					BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{},
				},
			},
		}
	} else {
		data.Gloas = &gloas.SignedExecutionPayloadEnvelope{
			Message: &gloas.ExecutionPayloadEnvelope{
				Payload: &gloas.ExecutionPayload{
					Transactions: []bellatrix.Transaction{},
					Withdrawals:  []*capella.Withdrawal{},
				},
				ExecutionRequests: &gloas.ExecutionRequests{
					Deposits:        []*electra.DepositRequest{},
					Withdrawals:     []*electra.WithdrawalRequest{},
					Consolidations:  []*electra.ConsolidationRequest{},
					BuilderDeposits: []*gloas.BuilderDepositRequest{},
					BuilderExits:    []*gloas.BuilderExitRequest{},
				},
			},
		}
	}

	return &api.Response[*spec.VersionedSignedExecutionPayloadEnvelope]{
		Data:     data,
		Metadata: make(map[string]any),
	}, nil
}
