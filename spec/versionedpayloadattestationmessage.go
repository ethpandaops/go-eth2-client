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
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// VersionedPayloadAttestationMessage contains a versioned payload attestation
// message (EIP-7732): the unaggregated form a single payload timeliness
// committee member broadcasts.  It is a gloas-onwards container; the wrapper
// exists so that the Eth-Consensus-Version header required when submitting one
// is derived from the caller's data rather than hard-coded.
type VersionedPayloadAttestationMessage struct {
	Version DataVersion
	Gloas   *gloas.PayloadAttestationMessage
	Heze    *gloas.PayloadAttestationMessage
	Izar    *izar.PayloadAttestationMessage
	PQ      *izar.PayloadAttestationMessage
}

// IsEmpty returns true if no fork-specific message is populated.
func (v *VersionedPayloadAttestationMessage) IsEmpty() bool {
	return v.Gloas == nil && v.Heze == nil && v.Izar == nil && v.PQ == nil
}

// String returns a string version of the structure.
func (v *VersionedPayloadAttestationMessage) String() string {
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

// ValidatorIndex returns the index of the attesting validator.
func (v *VersionedPayloadAttestationMessage) ValidatorIndex() (phase0.ValidatorIndex, error) {
	if v.Version == DataVersionIzar {
		if v.Izar == nil {
			return 0, errors.New("no izar payload attestation message")
		}

		return v.Izar.ValidatorIndex, nil
	}

	if v.Version == DataVersionPQ {
		if v.PQ == nil {
			return 0, errors.New("no pq payload attestation message")
		}

		return v.PQ.ValidatorIndex, nil
	}

	message, err := v.message()
	if err != nil {
		return 0, err
	}

	return message.ValidatorIndex, nil
}

// Data returns the data being attested to.
func (v *VersionedPayloadAttestationMessage) Data() (*gloas.PayloadAttestationData, error) {
	if v.Version == DataVersionIzar {
		if v.Izar == nil || v.Izar.Data == nil {
			return nil, errors.New("no izar payload attestation data")
		}

		return v.Izar.Data, nil
	}

	if v.Version == DataVersionPQ {
		if v.PQ == nil || v.PQ.Data == nil {
			return nil, errors.New("no pq payload attestation data")
		}

		return v.PQ.Data, nil
	}

	message, err := v.message()
	if err != nil {
		return nil, err
	}

	if message.Data == nil {
		return nil, errors.New("no gloas payload attestation data")
	}

	return message.Data, nil
}

// Signature returns the signature of the message.
func (v *VersionedPayloadAttestationMessage) Signature() (phase0.BLSSignature, error) {
	if v.Version == DataVersionIzar {
		if v.Izar == nil {
			return phase0.BLSSignature{}, errors.New("no izar payload attestation message")
		}

		return phase0.BLSSignature{}, errors.New("izar payload attestation messages carry no BLS signature")
	}

	if v.Version == DataVersionPQ {
		if v.PQ == nil {
			return phase0.BLSSignature{}, errors.New("no pq payload attestation message")
		}

		return phase0.BLSSignature{}, errors.New("pq payload attestation messages carry no BLS signature")
	}

	message, err := v.message()
	if err != nil {
		return phase0.BLSSignature{}, err
	}

	return message.Signature, nil
}

// message returns the fork-specific message, or an error explaining why there
// is none.  Every accessor funnels through here so that the version and nil
// checks cannot drift between them.
func (v *VersionedPayloadAttestationMessage) message() (*gloas.PayloadAttestationMessage, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return nil, fmt.Errorf("no payload attestation message in %s", v.Version)
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas payload attestation message")
		}

		return v.Gloas, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze payload attestation message")
		}

		return v.Heze, nil
	case DataVersionIzar:
		return nil, errors.New("izar payload attestation messages are not gloas containers")
	case DataVersionPQ:
		return nil, errors.New("pq payload attestation messages are not gloas containers")
	default:
		return nil, errors.New("unknown version")
	}
}

// XMSSSignature returns the XMSS signature of the message.
func (v *VersionedPayloadAttestationMessage) XMSSSignature() (izar.XMSSSignature, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella, DataVersionDeneb,
		DataVersionElectra, DataVersionFulu, DataVersionGloas, DataVersionHeze:
		return izar.XMSSSignature{}, errors.New("xmss signature not present before izar")
	case DataVersionIzar:
		if v.Izar == nil {
			return izar.XMSSSignature{}, errors.New("no izar payload attestation message")
		}

		return v.Izar.Signature, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return izar.XMSSSignature{}, errors.New("no pq payload attestation message")
		}

		return v.PQ.Signature, nil
	default:
		return izar.XMSSSignature{}, errors.New("unknown version")
	}
}
