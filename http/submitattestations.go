// Copyright © 2020 - 2026 Attestant Limited.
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
	"encoding/json"
	"errors"
	"strings"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	"github.com/ethpandaops/go-eth2-client/spec"
)

// SubmitAttestations submits versioned attestations.
func (s *Service) SubmitAttestations(ctx context.Context, opts *api.SubmitAttestationsOpts) error {
	if err := s.assertIsSynced(ctx); err != nil {
		return err
	}

	if opts == nil {
		return client.ErrNoOptions
	}

	if len(opts.Attestations) == 0 && len(opts.SingleAttestations) == 0 {
		return errors.Join(errors.New("no attestations supplied"), client.ErrInvalidOptions)
	}

	if len(opts.Attestations) > 0 && len(opts.SingleAttestations) > 0 {
		return errors.Join(errors.New("attestations and single attestations supplied"), client.ErrInvalidOptions)
	}

	unversionedAttestations, version, err := s.unversionedAttestationsFromOpts(opts)
	if err != nil {
		return err
	}

	specJSON, err := json.Marshal(unversionedAttestations)
	if err != nil {
		return errors.Join(errors.New("failed to marshal JSON"), err)
	}

	endpoint := "/eth/v2/beacon/pool/attestations"
	query := ""

	headers := make(map[string]string)

	headers["Eth-Consensus-Version"] = strings.ToLower(version.String())
	if _, err = s.post(ctx,
		endpoint,
		query,
		&opts.Common,
		bytes.NewReader(specJSON),
		ContentTypeJSON,
		headers,
	); err != nil {
		return errors.Join(errors.New("failed to submit versioned beacon attestations"), err)
	}

	return nil
}

func (s *Service) unversionedAttestationsFromOpts(opts *api.SubmitAttestationsOpts) ([]any, spec.DataVersion, error) {
	if len(opts.SingleAttestations) > 0 {
		return createUnversionedSingleAttestations(opts.SingleAttestations)
	}

	unversionedAttestations, err := s.createUnversionedAttestations(opts.Attestations)
	if err != nil {
		return nil, spec.DataVersionUnknown, err
	}

	return unversionedAttestations, opts.Attestations[0].Version, nil
}

func (s *Service) createUnversionedAttestations(attestations []*spec.VersionedAttestation) ([]any, error) {
	var (
		version                 spec.DataVersion
		unversionedAttestations []any
	)

	for i := range attestations {
		if attestations[i] == nil {
			return nil, errors.Join(errors.New("nil attestation version supplied"), client.ErrInvalidOptions)
		}

		// Ensure consistent versioning.
		if version == spec.DataVersionUnknown {
			version = attestations[i].Version
		} else if version != attestations[i].Version {
			return nil, errors.Join(errors.New("attestations must all be of the same version"), client.ErrInvalidOptions)
		}

		// Append to unversionedAttestations.
		switch attestations[i].Version {
		case spec.DataVersionPhase0:
			unversionedAttestations = append(unversionedAttestations, attestations[i].Phase0)
		case spec.DataVersionAltair:
			unversionedAttestations = append(unversionedAttestations, attestations[i].Altair)
		case spec.DataVersionBellatrix:
			unversionedAttestations = append(unversionedAttestations, attestations[i].Bellatrix)
		case spec.DataVersionCapella:
			unversionedAttestations = append(unversionedAttestations, attestations[i].Capella)
		case spec.DataVersionDeneb:
			unversionedAttestations = append(unversionedAttestations, attestations[i].Deneb)
		case spec.DataVersionElectra:
			singleAttestation, err := attestations[i].Electra.ToSingleAttestation(attestations[i].ValidatorIndex)
			if err != nil {
				s.log.Warn().Err(err).Msg("Failed to convert attestation to single attestation")

				continue
			}

			unversionedAttestations = append(unversionedAttestations, singleAttestation)
		case spec.DataVersionFulu:
			singleAttestation, err := attestations[i].Fulu.ToSingleAttestation(attestations[i].ValidatorIndex)
			if err != nil {
				s.log.Warn().Err(err).Msg("Failed to convert attestation to single attestation")

				continue
			}

			unversionedAttestations = append(unversionedAttestations, singleAttestation)
		case spec.DataVersionGloas:
			if attestations[i].Gloas == nil {
				return nil, errors.Join(errors.New("nil gloas attestation supplied"), client.ErrInvalidOptions)
			}

			singleAttestation, err := attestations[i].Gloas.ToSingleAttestation(attestations[i].ValidatorIndex)
			if err != nil {
				s.log.Warn().Err(err).Msg("Failed to convert attestation to single attestation")

				continue
			}

			unversionedAttestations = append(unversionedAttestations, singleAttestation)
		case spec.DataVersionHeze:
			if attestations[i].Heze == nil {
				return nil, errors.Join(errors.New("nil heze attestation supplied"), client.ErrInvalidOptions)
			}

			singleAttestation, err := attestations[i].Heze.ToSingleAttestation(attestations[i].ValidatorIndex)
			if err != nil {
				s.log.Warn().Err(err).Msg("Failed to convert attestation to single attestation")

				continue
			}

			unversionedAttestations = append(unversionedAttestations, singleAttestation)
		case spec.DataVersionIzar:
			return nil, errors.Join(
				errors.New("izar attestations are submitted as single attestations"),
				client.ErrInvalidOptions,
			)
		case spec.DataVersionPQ:
			return nil, errors.Join(
				errors.New("pq attestations are submitted as single attestations"),
				client.ErrInvalidOptions,
			)
		default:
			return nil, errors.Join(errors.New("unknown attestation version"), client.ErrInvalidOptions)
		}
	}

	return unversionedAttestations, nil
}

func createUnversionedSingleAttestations(attestations []*spec.VersionedSingleAttestation) (
	[]any,
	spec.DataVersion,
	error,
) {
	var (
		version     spec.DataVersion
		unversioned = make([]any, 0, len(attestations))
	)

	for i := range attestations {
		if attestations[i] == nil {
			return nil, spec.DataVersionUnknown,
				errors.Join(errors.New("nil single attestation supplied"), client.ErrInvalidOptions)
		}

		if version == spec.DataVersionUnknown {
			version = attestations[i].Version
		} else if version != attestations[i].Version {
			return nil, spec.DataVersionUnknown,
				errors.Join(errors.New("single attestations must all be of the same version"), client.ErrInvalidOptions)
		}

		switch attestations[i].Version {
		case spec.DataVersionElectra:
			if attestations[i].Electra == nil {
				return nil, spec.DataVersionUnknown,
					errors.Join(errors.New("nil electra single attestation supplied"), client.ErrInvalidOptions)
			}

			unversioned = append(unversioned, attestations[i].Electra)
		case spec.DataVersionFulu:
			if attestations[i].Fulu == nil {
				return nil, spec.DataVersionUnknown,
					errors.Join(errors.New("nil fulu single attestation supplied"), client.ErrInvalidOptions)
			}

			unversioned = append(unversioned, attestations[i].Fulu)
		case spec.DataVersionGloas:
			if attestations[i].Gloas == nil {
				return nil, spec.DataVersionUnknown,
					errors.Join(errors.New("nil gloas single attestation supplied"), client.ErrInvalidOptions)
			}

			unversioned = append(unversioned, attestations[i].Gloas)
		case spec.DataVersionHeze:
			if attestations[i].Heze == nil {
				return nil, spec.DataVersionUnknown,
					errors.Join(errors.New("nil heze single attestation supplied"), client.ErrInvalidOptions)
			}

			unversioned = append(unversioned, attestations[i].Heze)
		case spec.DataVersionIzar:
			if attestations[i].Izar == nil {
				return nil, spec.DataVersionUnknown,
					errors.Join(errors.New("nil izar single attestation supplied"), client.ErrInvalidOptions)
			}

			unversioned = append(unversioned, attestations[i].Izar)
		case spec.DataVersionPQ:
			if attestations[i].PQ == nil {
				return nil, spec.DataVersionUnknown,
					errors.Join(errors.New("nil pq single attestation supplied"), client.ErrInvalidOptions)
			}

			unversioned = append(unversioned, attestations[i].PQ)
		default:
			return nil, spec.DataVersionUnknown,
				errors.Join(errors.New("unknown single attestation version"), client.ErrInvalidOptions)
		}
	}

	return unversioned, version, nil
}
