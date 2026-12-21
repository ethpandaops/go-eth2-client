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

	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// VersionedSingleAttestation contains a versioned single attestation.
type VersionedSingleAttestation struct {
	Version DataVersion
	Electra *electra.SingleAttestation
	Fulu    *electra.SingleAttestation
	Gloas   *electra.SingleAttestation
	Heze    *electra.SingleAttestation
	Izar    *izar.SingleAttestation
	PQ      *izar.SingleAttestation
}

// IsEmpty returns true if no fork-specific single attestation is populated.
func (v *VersionedSingleAttestation) IsEmpty() bool {
	return v.Electra == nil && v.Fulu == nil && v.Gloas == nil && v.Heze == nil && v.Izar == nil && v.PQ == nil
}

// String returns a string version of the structure.
func (v *VersionedSingleAttestation) String() string {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb:
		return ""
	case DataVersionElectra:
		if v.Electra == nil {
			return ""
		}

		return v.Electra.String()
	case DataVersionFulu:
		if v.Fulu == nil {
			return ""
		}

		return v.Fulu.String()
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

// CommitteeIndex returns the index of the committee of the attester.
func (v *VersionedSingleAttestation) CommitteeIndex() (phase0.CommitteeIndex, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb:
		return 0, fmt.Errorf("no single attestation in %s", v.Version)
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no electra single attestation")
		}

		return v.Electra.CommitteeIndex, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no fulu single attestation")
		}

		return v.Fulu.CommitteeIndex, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas single attestation")
		}

		return v.Gloas.CommitteeIndex, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze single attestation")
		}

		return v.Heze.CommitteeIndex, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar single attestation")
		}

		return v.Izar.CommitteeIndex, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq single attestation")
		}

		return v.PQ.CommitteeIndex, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// AttesterIndex returns the index of the attester.
func (v *VersionedSingleAttestation) AttesterIndex() (phase0.ValidatorIndex, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb:
		return 0, fmt.Errorf("no single attestation in %s", v.Version)
	case DataVersionElectra:
		if v.Electra == nil {
			return 0, errors.New("no electra single attestation")
		}

		return v.Electra.AttesterIndex, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return 0, errors.New("no fulu single attestation")
		}

		return v.Fulu.AttesterIndex, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas single attestation")
		}

		return v.Gloas.AttesterIndex, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze single attestation")
		}

		return v.Heze.AttesterIndex, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar single attestation")
		}

		return v.Izar.AttesterIndex, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq single attestation")
		}

		return v.PQ.AttesterIndex, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// Data returns the attestation data.
func (v *VersionedSingleAttestation) Data() (*phase0.AttestationData, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb:
		return nil, fmt.Errorf("no single attestation in %s", v.Version)
	case DataVersionElectra:
		if v.Electra == nil {
			return nil, errors.New("no electra single attestation")
		}

		return v.Electra.Data, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return nil, errors.New("no fulu single attestation")
		}

		return v.Fulu.Data, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas single attestation")
		}

		return v.Gloas.Data, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze single attestation")
		}

		return v.Heze.Data, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar single attestation")
		}

		return v.Izar.Data, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq single attestation")
		}

		return v.PQ.Data, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// Signature returns the BLS signature of the single attestation.
func (v *VersionedSingleAttestation) Signature() (phase0.BLSSignature, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb:
		return phase0.BLSSignature{}, fmt.Errorf("no single attestation in %s", v.Version)
	case DataVersionElectra:
		if v.Electra == nil {
			return phase0.BLSSignature{}, errors.New("no electra single attestation")
		}

		return v.Electra.Signature, nil
	case DataVersionFulu:
		if v.Fulu == nil {
			return phase0.BLSSignature{}, errors.New("no fulu single attestation")
		}

		return v.Fulu.Signature, nil
	case DataVersionGloas:
		if v.Gloas == nil {
			return phase0.BLSSignature{}, errors.New("no gloas single attestation")
		}

		return v.Gloas.Signature, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return phase0.BLSSignature{}, errors.New("no heze single attestation")
		}

		return v.Heze.Signature, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return phase0.BLSSignature{}, errors.New("no izar single attestation")
		}

		return phase0.BLSSignature{}, errors.New("izar single attestations carry an XMSS signature")
	case DataVersionPQ:
		if v.PQ == nil {
			return phase0.BLSSignature{}, errors.New("no pq single attestation")
		}

		return phase0.BLSSignature{}, errors.New("pq single attestations carry an XMSS signature")
	default:
		return phase0.BLSSignature{}, errors.New("unknown version")
	}
}

// XMSSSignature returns the XMSS signature of the single attestation.
func (v *VersionedSingleAttestation) XMSSSignature() (izar.XMSSSignature, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb:
		return izar.XMSSSignature{}, fmt.Errorf("no single attestation in %s", v.Version)
	case DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return izar.XMSSSignature{}, fmt.Errorf("no xmss signature in %s", v.Version)
	case DataVersionIzar:
		if v.Izar == nil {
			return izar.XMSSSignature{}, errors.New("no izar single attestation")
		}

		return v.Izar.Signature, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return izar.XMSSSignature{}, errors.New("no pq single attestation")
		}

		return v.PQ.Signature, nil
	default:
		return izar.XMSSSignature{}, errors.New("unknown version")
	}
}
