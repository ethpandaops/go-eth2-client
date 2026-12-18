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

package spec

import (
	"errors"

	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// VersionedExecutionPayloadEnvelope contains a versioned execution payload
// envelope (EIP-7732). The envelope is a gloas-onwards container; this
// wrapper exists so callers can treat it uniformly with other versioned types.
type VersionedExecutionPayloadEnvelope struct {
	Version DataVersion
	Gloas   *gloas.ExecutionPayloadEnvelope
	Heze    *heze.ExecutionPayloadEnvelope
	Izar    *izar.ExecutionPayloadEnvelope
	PQ      *izar.ExecutionPayloadEnvelope
}

// IsEmpty returns true if no fork-specific envelope is populated.
func (v *VersionedExecutionPayloadEnvelope) IsEmpty() bool {
	return v.Gloas == nil && v.Heze == nil && v.Izar == nil && v.PQ == nil
}

// String returns a string version of the structure.
func (v *VersionedExecutionPayloadEnvelope) String() string {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return ""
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

// Payload returns the execution payload of the envelope.
func (v *VersionedExecutionPayloadEnvelope) Payload() (*gloas.ExecutionPayload, error) {
	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("no execution payload envelope in phase0")
	case DataVersionAltair:
		return nil, errors.New("no execution payload envelope in altair")
	case DataVersionBellatrix:
		return nil, errors.New("no execution payload envelope in bellatrix")
	case DataVersionCapella:
		return nil, errors.New("no execution payload envelope in capella")
	case DataVersionDeneb:
		return nil, errors.New("no execution payload envelope in deneb")
	case DataVersionElectra:
		return nil, errors.New("no execution payload envelope in electra")
	case DataVersionFulu:
		return nil, errors.New("no execution payload envelope in fulu")
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas execution payload envelope")
		}

		return v.Gloas.Payload, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze execution payload envelope")
		}

		return v.Heze.Payload, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution payload envelope")
		}

		return v.Izar.Payload, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution payload envelope")
		}

		return v.PQ.Payload, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// ExecutionRequests returns the execution requests of the envelope.
func (v *VersionedExecutionPayloadEnvelope) ExecutionRequests() (*VersionedExecutionRequests, error) {
	switch v.Version {
	case DataVersionPhase0:
		return nil, errors.New("no execution payload envelope in phase0")
	case DataVersionAltair:
		return nil, errors.New("no execution payload envelope in altair")
	case DataVersionBellatrix:
		return nil, errors.New("no execution payload envelope in bellatrix")
	case DataVersionCapella:
		return nil, errors.New("no execution payload envelope in capella")
	case DataVersionDeneb:
		return nil, errors.New("no execution payload envelope in deneb")
	case DataVersionElectra:
		return nil, errors.New("no execution payload envelope in electra")
	case DataVersionFulu:
		return nil, errors.New("no execution payload envelope in fulu")
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas execution payload envelope")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionGloas,
			Gloas:   v.Gloas.ExecutionRequests,
		}, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze execution payload envelope")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionHeze,
			Heze:    v.Heze.ExecutionRequests,
		}, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar execution payload envelope")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionIzar,
			Izar:    v.Izar.ExecutionRequests,
		}, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq execution payload envelope")
		}

		return &VersionedExecutionRequests{
			Version: DataVersionPQ,
			PQ:      v.PQ.ExecutionRequests,
		}, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// BuilderIndex returns the builder index of the envelope.
func (v *VersionedExecutionPayloadEnvelope) BuilderIndex() (gloas.BuilderIndex, error) {
	switch v.Version {
	case DataVersionPhase0:
		return 0, errors.New("no execution payload envelope in phase0")
	case DataVersionAltair:
		return 0, errors.New("no execution payload envelope in altair")
	case DataVersionBellatrix:
		return 0, errors.New("no execution payload envelope in bellatrix")
	case DataVersionCapella:
		return 0, errors.New("no execution payload envelope in capella")
	case DataVersionDeneb:
		return 0, errors.New("no execution payload envelope in deneb")
	case DataVersionElectra:
		return 0, errors.New("no execution payload envelope in electra")
	case DataVersionFulu:
		return 0, errors.New("no execution payload envelope in fulu")
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas execution payload envelope")
		}

		return v.Gloas.BuilderIndex, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze execution payload envelope")
		}

		return v.Heze.BuilderIndex, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar execution payload envelope")
		}

		return v.Izar.BuilderIndex, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq execution payload envelope")
		}

		return v.PQ.BuilderIndex, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// BeaconBlockRoot returns the beacon block root of the envelope.
func (v *VersionedExecutionPayloadEnvelope) BeaconBlockRoot() (phase0.Root, error) {
	switch v.Version {
	case DataVersionPhase0:
		return phase0.Root{}, errors.New("no execution payload envelope in phase0")
	case DataVersionAltair:
		return phase0.Root{}, errors.New("no execution payload envelope in altair")
	case DataVersionBellatrix:
		return phase0.Root{}, errors.New("no execution payload envelope in bellatrix")
	case DataVersionCapella:
		return phase0.Root{}, errors.New("no execution payload envelope in capella")
	case DataVersionDeneb:
		return phase0.Root{}, errors.New("no execution payload envelope in deneb")
	case DataVersionElectra:
		return phase0.Root{}, errors.New("no execution payload envelope in electra")
	case DataVersionFulu:
		return phase0.Root{}, errors.New("no execution payload envelope in fulu")
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.Root{}, errors.New("no gloas execution payload envelope")
		}

		return v.Gloas.BeaconBlockRoot, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.Root{}, errors.New("no heze execution payload envelope")
		}

		return v.Heze.BeaconBlockRoot, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.Root{}, errors.New("no izar execution payload envelope")
		}

		return v.Izar.BeaconBlockRoot, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.Root{}, errors.New("no pq execution payload envelope")
		}

		return v.PQ.BeaconBlockRoot, nil
	default:
		return phase0.Root{}, errors.New("unknown version")
	}
}

// ParentBeaconBlockRoot returns the parent beacon block root of the envelope.
func (v *VersionedExecutionPayloadEnvelope) ParentBeaconBlockRoot() (phase0.Root, error) {
	switch v.Version {
	case DataVersionPhase0:
		return phase0.Root{}, errors.New("no execution payload envelope in phase0")
	case DataVersionAltair:
		return phase0.Root{}, errors.New("no execution payload envelope in altair")
	case DataVersionBellatrix:
		return phase0.Root{}, errors.New("no execution payload envelope in bellatrix")
	case DataVersionCapella:
		return phase0.Root{}, errors.New("no execution payload envelope in capella")
	case DataVersionDeneb:
		return phase0.Root{}, errors.New("no execution payload envelope in deneb")
	case DataVersionElectra:
		return phase0.Root{}, errors.New("no execution payload envelope in electra")
	case DataVersionFulu:
		return phase0.Root{}, errors.New("no execution payload envelope in fulu")
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.Root{}, errors.New("no gloas execution payload envelope")
		}

		return v.Gloas.ParentBeaconBlockRoot, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.Root{}, errors.New("no heze execution payload envelope")
		}

		return v.Heze.ParentBeaconBlockRoot, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.Root{}, errors.New("no izar execution payload envelope")
		}

		return v.Izar.ParentBeaconBlockRoot, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.Root{}, errors.New("no pq execution payload envelope")
		}

		return v.PQ.ParentBeaconBlockRoot, nil
	default:
		return phase0.Root{}, errors.New("unknown version")
	}
}
