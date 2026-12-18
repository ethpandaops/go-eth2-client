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
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// VersionedPubKey contains a versioned validator public key.
type VersionedPubKey struct {
	Version DataVersion
	BLS     *phase0.BLSPubKey
	XMSS    *izar.XMSSPubKey
}

// VersionedPubKeyFromBytes returns the versioned public key for the given bytes.
func VersionedPubKeyFromBytes(data []byte) (VersionedPubKey, error) {
	switch len(data) {
	case phase0.PublicKeyLength:
		key := phase0.BLSPubKey(data)

		return VersionedPubKey{Version: DataVersionPhase0, BLS: &key}, nil
	case izar.XMSSPubKeySize:
		key := izar.XMSSPubKey(data)

		return VersionedPubKey{Version: DataVersionIzar, XMSS: &key}, nil
	default:
		return VersionedPubKey{}, fmt.Errorf("incorrect length %d for public key", len(data))
	}
}

// IsEmpty returns true if no public key is populated.
func (v *VersionedPubKey) IsEmpty() bool {
	return v.BLS == nil && v.XMSS == nil
}

// String returns a string version of the structure.
func (v VersionedPubKey) String() string {
	switch {
	case v.XMSS != nil:
		return fmt.Sprintf("%#x", v.XMSS[:])
	case v.BLS != nil:
		return fmt.Sprintf("%#x", v.BLS[:])
	default:
		return ""
	}
}

// BLSPubKey returns the BLS public key.
func (v *VersionedPubKey) BLSPubKey() (phase0.BLSPubKey, error) {
	if v.BLS == nil {
		return phase0.BLSPubKey{}, errors.New("no bls public key")
	}

	return *v.BLS, nil
}

// XMSSPubKey returns the XMSS public key.
func (v *VersionedPubKey) XMSSPubKey() (izar.XMSSPubKey, error) {
	if v.XMSS == nil {
		return izar.XMSSPubKey{}, errors.New("no xmss public key")
	}

	return *v.XMSS, nil
}

// MarshalJSON implements json.Marshaler.
func (v VersionedPubKey) MarshalJSON() ([]byte, error) {
	if v.IsEmpty() {
		return nil, errors.New("no public key")
	}

	return json.Marshal(v.String())
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *VersionedPubKey) UnmarshalJSON(input []byte) error {
	var encoded string
	if err := json.Unmarshal(input, &encoded); err != nil {
		return errors.Join(errors.New("invalid JSON"), err)
	}

	data, err := hex.DecodeString(strings.TrimPrefix(encoded, "0x"))
	if err != nil {
		return errors.Join(errors.New("invalid value for public key"), err)
	}

	key, err := VersionedPubKeyFromBytes(data)
	if err != nil {
		return err
	}

	*v = key

	return nil
}
