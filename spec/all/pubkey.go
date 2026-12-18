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

package all

import (
	"errors"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/version"
)

// PubKey is a fork-agnostic public key, sized for the largest fork.
type PubKey [phase0.PublicKeyLength]byte

// ToVersioned converts p into a *spec.VersionedPubKey of the given version.
func (p *PubKey) ToVersioned(v version.DataVersion) (*spec.VersionedPubKey, error) {
	if v == version.DataVersionUnknown {
		return nil, errors.New("PubKey: unsupported version")
	}

	if v >= version.DataVersionIzar {
		key := izar.XMSSPubKey(p[:izar.XMSSPubKeySize])

		return &spec.VersionedPubKey{Version: v, XMSS: &key}, nil
	}

	key := phase0.BLSPubKey(*p)

	return &spec.VersionedPubKey{Version: v, BLS: &key}, nil
}

// FromVersioned populates p from src.
func (p *PubKey) FromVersioned(src *spec.VersionedPubKey) error {
	*p = PubKey{}

	switch {
	case src == nil:
		return errors.New("PubKey: no public key")
	case src.XMSS != nil:
		copy(p[:], src.XMSS[:])
	case src.BLS != nil:
		copy(p[:], src.BLS[:])
	default:
		return errors.New("PubKey: no public key")
	}

	return nil
}
