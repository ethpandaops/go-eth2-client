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
	"fmt"
	nethttp "net/http"
	"strings"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
)

type proposerPreferencesList[T interface{ MarshalSSZ() ([]byte, error) }] []T

// staticProposerPreferencesLimit is the mainnet-preset proposer lookahead length,
// used whenever the chain's own values are not available.
const staticProposerPreferencesLimit uint64 = 64

// proposerPreferencesLimit returns the maximum number of proposer preferences that
// may be submitted at once: the proposer lookahead length,
// (MIN_SEED_LOOKAHEAD + 1) * SLOTS_PER_EPOCH.
//
// This is a client-side sanity bound and the node remains the authority on what it
// accepts, so every way of failing to derive the chain's own value falls back to the
// mainnet preset rather than failing the submission.  That is what allows the limit
// to be derived unconditionally: Spec() is cached, and a node that does not publish
// the spec, or publishes it without these keys, costs a fallback rather than an error.
func (s *Service) proposerPreferencesLimit(ctx context.Context) uint64 {
	response, err := s.Spec(ctx, &api.SpecOpts{})
	if err != nil {
		return staticProposerPreferencesLimit
	}

	minSeedLookahead, ok := response.Data["MIN_SEED_LOOKAHEAD"].(uint64)
	if !ok {
		return staticProposerPreferencesLimit
	}
	slotsPerEpoch, ok := response.Data["SLOTS_PER_EPOCH"].(uint64)
	if !ok {
		return staticProposerPreferencesLimit
	}
	if minSeedLookahead == ^uint64(0) || slotsPerEpoch > ^uint64(0)/(minSeedLookahead+1) {
		return staticProposerPreferencesLimit
	}

	return (minSeedLookahead + 1) * slotsPerEpoch
}

// MarshalSSZ encodes the list as an SSZ list of fixed-size elements, which is the
// concatenation of the elements' own encodings.
func (p proposerPreferencesList[T]) MarshalSSZ() ([]byte, error) {
	var body []byte

	for _, preference := range p {
		encoded, err := preference.MarshalSSZ()
		if err != nil {
			return nil, err
		}

		if body == nil {
			body = make([]byte, 0, len(p)*len(encoded))
		}

		body = append(body, encoded...)
	}

	return body, nil
}

// SubmitProposerPreferences submits signed proposer preferences.
func (s *Service) SubmitProposerPreferences(ctx context.Context, opts *api.SubmitProposerPreferencesOpts) error {
	if err := s.assertIsSynced(ctx); err != nil {
		return err
	}

	if opts == nil {
		return client.ErrNoOptions
	}

	if uint64(len(opts.Preferences)) > s.proposerPreferencesLimit(ctx) {
		return errors.Join(errors.New("too many proposer preferences"), client.ErrInvalidOptions)
	}
	requestPreferences, version, err := createUnversionedProposerPreferences(opts.Preferences)
	if err != nil {
		return err
	}

	body, contentType, err := s.marshalRequestBody(ctx, requestPreferences)
	if err != nil {
		return err
	}

	response, err := s.post(ctx,
		"/eth/v1/validator/proposer_preferences",
		"",
		&opts.Common,
		bytes.NewReader(body),
		contentType,
		map[string]string{"Eth-Consensus-Version": strings.ToLower(version.String())},
	)
	if err != nil {
		return errors.Join(errors.New("failed to submit proposer preferences"), err)
	}
	if response.statusCode != nethttp.StatusOK {
		return errors.Join(
			errors.New("failed to submit proposer preferences"),
			fmt.Errorf("unexpected status code %d", response.statusCode),
		)
	}

	return nil
}

func createUnversionedProposerPreferences(preferences []*spec.VersionedSignedProposerPreferences) (
	any,
	spec.DataVersion,
	error,
) {
	version := spec.DataVersionGloas
	if len(preferences) > 0 && preferences[0] != nil {
		version = preferences[0].Version
	}

	blsPreferences := make(proposerPreferencesList[*gloas.SignedProposerPreferences], 0, len(preferences))
	izarPreferences := make(proposerPreferencesList[*izar.SignedProposerPreferences], 0, len(preferences))

	for _, preference := range preferences {
		if preference == nil {
			return nil, spec.DataVersionUnknown,
				errors.Join(errors.New("nil proposer preference supplied"), client.ErrInvalidOptions)
		}

		if preference.Version != version {
			return nil, spec.DataVersionUnknown,
				errors.Join(errors.New("proposer preferences must all be of the same version"), client.ErrInvalidOptions)
		}

		message, err := preference.Message()
		if err != nil {
			return nil, spec.DataVersionUnknown, errors.Join(err, client.ErrInvalidOptions)
		}

		// SSZ marshaling substitutes a zero value for a nil message.
		if message == nil {
			return nil, spec.DataVersionUnknown,
				errors.Join(errors.New("nil proposer preference message supplied"), client.ErrInvalidOptions)
		}

		switch preference.Version {
		case spec.DataVersionGloas:
			blsPreferences = append(blsPreferences, preference.Gloas)
		case spec.DataVersionHeze:
			blsPreferences = append(blsPreferences, preference.Heze)
		case spec.DataVersionIzar:
			izarPreferences = append(izarPreferences, preference.Izar)
		case spec.DataVersionPQ:
			izarPreferences = append(izarPreferences, preference.PQ)
		default:
			return nil, spec.DataVersionUnknown, errors.Join(
				fmt.Errorf("unsupported proposer preferences version %s", preference.Version),
				client.ErrInvalidOptions,
			)
		}
	}

	if version == spec.DataVersionIzar || version == spec.DataVersionPQ {
		return izarPreferences, version, nil
	}

	return blsPreferences, version, nil
}
