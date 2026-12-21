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

package izar

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// builderPreregistrationJSON is the spec representation of the struct.
type builderPreregistrationJSON struct {
	PublicKey             string `json:"pubkey"`
	WithdrawalCredentials string `json:"withdrawal_credentials"`
	ExpiryEpoch           string `json:"expiry_epoch"`
}

// MarshalJSON implements json.Marshaler.
func (b *BuilderPreregistration) MarshalJSON() ([]byte, error) {
	return json.Marshal(&builderPreregistrationJSON{
		PublicKey:             fmt.Sprintf("%#x", b.PublicKey),
		WithdrawalCredentials: fmt.Sprintf("%#x", b.WithdrawalCredentials),
		ExpiryEpoch:           fmt.Sprintf("%d", b.ExpiryEpoch),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (b *BuilderPreregistration) UnmarshalJSON(input []byte) error {
	var data builderPreregistrationJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.PublicKey == "" {
		return errors.New("pubkey missing")
	}
	publicKey, err := hex.DecodeString(strings.TrimPrefix(data.PublicKey, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for pubkey")
	}
	if len(publicKey) != len(b.PublicKey) {
		return fmt.Errorf("incorrect length %d for pubkey", len(publicKey))
	}
	copy(b.PublicKey[:], publicKey)

	if data.WithdrawalCredentials == "" {
		return errors.New("withdrawal credentials missing")
	}
	withdrawalCredentials, err := hex.DecodeString(strings.TrimPrefix(data.WithdrawalCredentials, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for withdrawal credentials")
	}
	if len(withdrawalCredentials) != 32 {
		return fmt.Errorf("incorrect length %d for withdrawal credentials", len(withdrawalCredentials))
	}
	b.WithdrawalCredentials = withdrawalCredentials

	if data.ExpiryEpoch == "" {
		return errors.New("expiry epoch missing")
	}
	expiryEpoch, err := strconv.ParseUint(data.ExpiryEpoch, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for expiry epoch")
	}
	b.ExpiryEpoch = phase0.Epoch(expiryEpoch)

	return nil
}
