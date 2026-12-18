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

	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// VersionedBuilder contains a versioned builder.
type VersionedBuilder struct {
	Version DataVersion
	Gloas   *gloas.Builder
	Heze    *gloas.Builder
	Izar    *izar.Builder
	PQ      *izar.Builder
}

// IsEmpty returns true if no fork-specific builder is populated.
func (v *VersionedBuilder) IsEmpty() bool {
	return v.Gloas == nil && v.Heze == nil && v.Izar == nil && v.PQ == nil
}

// String returns a string version of the structure.
func (v *VersionedBuilder) String() string {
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

// PublicKey returns the public key of the builder.
func (v *VersionedBuilder) PublicKey() (*VersionedPubKey, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return nil, fmt.Errorf("no builder in %s", v.Version)
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas builder")
		}

		return &VersionedPubKey{Version: DataVersionGloas, BLS: &v.Gloas.PublicKey}, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze builder")
		}

		return &VersionedPubKey{Version: DataVersionHeze, BLS: &v.Heze.PublicKey}, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar builder")
		}

		return &VersionedPubKey{Version: DataVersionIzar, XMSS: &v.Izar.PublicKey}, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq builder")
		}

		return &VersionedPubKey{Version: DataVersionPQ, XMSS: &v.PQ.PublicKey}, nil
	default:
		return nil, errors.New("unknown version")
	}
}

// BuilderVersion returns the version of the builder.
func (v *VersionedBuilder) BuilderVersion() (uint8, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return 0, fmt.Errorf("no builder in %s", v.Version)
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas builder")
		}

		return v.Gloas.BuilderVersion, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze builder")
		}

		return v.Heze.BuilderVersion, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar builder")
		}

		return v.Izar.BuilderVersion, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq builder")
		}

		return v.PQ.BuilderVersion, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// ExecutionAddress returns the execution address of the builder.
func (v *VersionedBuilder) ExecutionAddress() (bellatrix.ExecutionAddress, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return bellatrix.ExecutionAddress{}, fmt.Errorf("no builder in %s", v.Version)
	case DataVersionGloas:
		if v.Gloas == nil {
			return bellatrix.ExecutionAddress{}, errors.New("no gloas builder")
		}

		return v.Gloas.ExecutionAddress, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return bellatrix.ExecutionAddress{}, errors.New("no heze builder")
		}

		return v.Heze.ExecutionAddress, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return bellatrix.ExecutionAddress{}, errors.New("no izar builder")
		}

		return v.Izar.ExecutionAddress, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return bellatrix.ExecutionAddress{}, errors.New("no pq builder")
		}

		return v.PQ.ExecutionAddress, nil
	default:
		return bellatrix.ExecutionAddress{}, errors.New("unknown version")
	}
}

// Balance returns the balance of the builder.
func (v *VersionedBuilder) Balance() (phase0.Gwei, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return 0, fmt.Errorf("no builder in %s", v.Version)
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas builder")
		}

		return v.Gloas.Balance, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze builder")
		}

		return v.Heze.Balance, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar builder")
		}

		return v.Izar.Balance, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq builder")
		}

		return v.PQ.Balance, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// DepositEpoch returns the deposit epoch of the builder.
func (v *VersionedBuilder) DepositEpoch() (phase0.Epoch, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return 0, fmt.Errorf("no builder in %s", v.Version)
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas builder")
		}

		return v.Gloas.DepositEpoch, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze builder")
		}

		return v.Heze.DepositEpoch, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar builder")
		}

		return v.Izar.DepositEpoch, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq builder")
		}

		return v.PQ.DepositEpoch, nil
	default:
		return 0, errors.New("unknown version")
	}
}

// WithdrawableEpoch returns the epoch at which the builder can withdraw.
func (v *VersionedBuilder) WithdrawableEpoch() (phase0.Epoch, error) {
	switch v.Version {
	case DataVersionPhase0, DataVersionAltair, DataVersionBellatrix, DataVersionCapella,
		DataVersionDeneb, DataVersionElectra, DataVersionFulu:
		return 0, fmt.Errorf("no builder in %s", v.Version)
	case DataVersionGloas:
		if v.Gloas == nil {
			return 0, errors.New("no gloas builder")
		}

		return v.Gloas.WithdrawableEpoch, nil
	case DataVersionHeze:
		if v.Heze == nil {
			return 0, errors.New("no heze builder")
		}

		return v.Heze.WithdrawableEpoch, nil
	case DataVersionIzar:
		if v.Izar == nil {
			return 0, errors.New("no izar builder")
		}

		return v.Izar.WithdrawableEpoch, nil
	case DataVersionPQ:
		if v.PQ == nil {
			return 0, errors.New("no pq builder")
		}

		return v.PQ.WithdrawableEpoch, nil
	default:
		return 0, errors.New("unknown version")
	}
}
