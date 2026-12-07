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
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
)

// VersionedSignedProposerPreferences contains a versioned signed proposer preferences.
type VersionedSignedProposerPreferences struct {
	Version DataVersion
	Gloas   *gloas.SignedProposerPreferences
	Heze    *gloas.SignedProposerPreferences
	PQ      *pq.SignedProposerPreferences
}

// IsEmpty returns true if no fork-specific signed proposer preferences is populated.
func (v *VersionedSignedProposerPreferences) IsEmpty() bool {
	return v.Gloas == nil && v.Heze == nil && v.PQ == nil
}

// String returns a string version of the structure.
func (v *VersionedSignedProposerPreferences) String() string {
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
	case DataVersionPQ:
		if v.PQ == nil {
			return ""
		}

		return v.PQ.String()
	default:
		return "unknown version"
	}
}

// Message returns the proposer preferences.
func (v *VersionedSignedProposerPreferences) Message() (*gloas.ProposerPreferences, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return nil, fmt.Errorf("no signed proposer preferences in %s", v.Version)
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas signed proposer preferences")
		}

		return v.Gloas.Message, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze signed proposer preferences")
		}

		return v.Heze.Message, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq signed proposer preferences")
		}

		return v.PQ.Message, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// Signature returns the BLS signature of the proposer preferences.
func (v *VersionedSignedProposerPreferences) Signature() (phase0.BLSSignature, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return phase0.BLSSignature{}, fmt.Errorf("no signed proposer preferences in %s", v.Version)
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.BLSSignature{}, errors.New("no gloas signed proposer preferences")
		}

		return v.Gloas.Signature, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.BLSSignature{}, errors.New("no heze signed proposer preferences")
		}

		return v.Heze.Signature, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.BLSSignature{}, errors.New("no pq signed proposer preferences")
		}

		return phase0.BLSSignature{}, errors.New("pq signed proposer preferences carry an XMSS signature")
	default:
		return phase0.BLSSignature{}, errors.New("unknown version")
	}
}

// XMSSSignature returns the XMSS signature of the proposer preferences.
func (v *VersionedSignedProposerPreferences) XMSSSignature() (pq.XMSSSignature, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return pq.XMSSSignature{}, fmt.Errorf("no signed proposer preferences in %s", v.Version)
	case DataVersionGloas, DataVersionHeze:
		return pq.XMSSSignature{}, fmt.Errorf("no xmss signature in %s", v.Version)
	case DataVersionPQ:
		if v.PQ == nil {
			return pq.XMSSSignature{}, errors.New("no pq signed proposer preferences")
		}

		return v.PQ.XMSSSignature, nil
	default:
		return pq.XMSSSignature{}, errors.New("unknown version")
	}
}
