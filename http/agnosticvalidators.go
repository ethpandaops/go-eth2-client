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

package http

import (
	"bytes"
	"context"
	"errors"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	apiv1 "github.com/ethpandaops/go-eth2-client/api/v1"
	apiv1all "github.com/ethpandaops/go-eth2-client/api/v1/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// AgnosticValidators provides the fork-agnostic validators, with their balance and status, for the given options.
func (s *Service) AgnosticValidators(ctx context.Context,
	opts *api.ValidatorsOpts,
) (
	*api.Response[map[phase0.ValidatorIndex]*apiv1all.Validator],
	error,
) {
	if err := s.assertIsActive(ctx); err != nil {
		return nil, err
	}

	if opts == nil {
		return nil, client.ErrNoOptions
	}

	if opts.State == "" {
		return nil, errors.Join(errors.New("no state specified"), client.ErrInvalidOptions)
	}

	if validatorsOptsUnfiltered(opts) {
		return s.agnosticValidatorsFromState(ctx, opts)
	}

	httpResponse, err := s.requestValidators(ctx, opts)
	if err != nil {
		return nil, err
	}

	data, metadata, err := decodeJSONResponse(bytes.NewReader(httpResponse.body), []*apiv1all.Validator{})
	if err != nil {
		return nil, err
	}

	mapData := make(map[phase0.ValidatorIndex]*apiv1all.Validator, len(data))
	for _, validator := range data {
		mapData[validator.Index] = validator
	}

	return &api.Response[map[phase0.ValidatorIndex]*apiv1all.Validator]{
		Data:     mapData,
		Metadata: metadata,
	}, nil
}

// agnosticValidatorsFromState fetches all validators from state.
func (s *Service) agnosticValidatorsFromState(ctx context.Context,
	opts *api.ValidatorsOpts,
) (
	*api.Response[map[phase0.ValidatorIndex]*apiv1all.Validator],
	error,
) {
	stateResponse, err := s.AgnosticBeaconState(ctx, &api.BeaconStateOpts{State: opts.State, Common: opts.Common})
	if err != nil {
		return nil, err
	}

	state := stateResponse.Data
	if len(state.Balances) != len(state.Validators) {
		return nil, errors.New("validators and balances of state differ in length")
	}

	slotsPerEpoch, err := s.SlotsPerEpoch(ctx)
	if err != nil {
		return nil, err
	}

	epoch := phase0.Epoch(uint64(state.Slot) / slotsPerEpoch)

	farFutureEpoch, err := s.FarFutureEpoch(ctx)
	if err != nil {
		return nil, err
	}

	validatorStates := make(map[apiv1.ValidatorState]struct{}, len(opts.ValidatorStates))
	for _, validatorState := range opts.ValidatorStates {
		validatorStates[validatorState] = struct{}{}
	}

	res := make(map[phase0.ValidatorIndex]*apiv1all.Validator, len(state.Validators))
	for i, validator := range state.Validators {
		if validator == nil {
			return nil, errors.New("nil validator in state")
		}

		status := apiv1.ValidatorToState(&phase0.Validator{
			Slashed:                    validator.Slashed,
			ActivationEligibilityEpoch: validator.ActivationEligibilityEpoch,
			ActivationEpoch:            validator.ActivationEpoch,
			ExitEpoch:                  validator.ExitEpoch,
			WithdrawableEpoch:          validator.WithdrawableEpoch,
		}, &state.Balances[i], epoch, farFutureEpoch)
		if len(validatorStates) > 0 {
			if _, exists := validatorStates[status]; !exists {
				continue
			}
		}

		index := phase0.ValidatorIndex(i)
		res[index] = &apiv1all.Validator{
			Index:     index,
			Balance:   state.Balances[i],
			Status:    status,
			Validator: validator,
		}
	}

	return &api.Response[map[phase0.ValidatorIndex]*apiv1all.Validator]{
		Data:     res,
		Metadata: stateResponse.Metadata,
	}, nil
}
