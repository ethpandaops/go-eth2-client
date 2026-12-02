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

package pq

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// validatorPreregistrationJSON is the spec representation of the struct.
type validatorPreregistrationJSON struct {
	PublicKey             string `json:"pubkey"`
	WithdrawalCredentials string `json:"withdrawal_credentials"`
	VRFRoot               string `json:"vrf_root"`
	ExpirySlot            string `json:"expiry_slot"`
}

// MarshalJSON implements json.Marshaler.
func (v *ValidatorPreregistration) MarshalJSON() ([]byte, error) {
	return json.Marshal(&validatorPreregistrationJSON{
		PublicKey:             fmt.Sprintf("%#x", v.PublicKey),
		WithdrawalCredentials: fmt.Sprintf("%#x", v.WithdrawalCredentials),
		VRFRoot:               fmt.Sprintf("%#x", v.VRFRoot),
		ExpirySlot:            fmt.Sprintf("%d", v.ExpirySlot),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *ValidatorPreregistration) UnmarshalJSON(input []byte) error {
	var data validatorPreregistrationJSON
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
	if len(publicKey) != len(v.PublicKey) {
		return fmt.Errorf("incorrect length %d for pubkey", len(publicKey))
	}
	copy(v.PublicKey[:], publicKey)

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
	v.WithdrawalCredentials = withdrawalCredentials

	if data.VRFRoot == "" {
		return errors.New("vrf root missing")
	}
	vRFRoot, err := hex.DecodeString(strings.TrimPrefix(data.VRFRoot, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for vrf root")
	}
	if len(vRFRoot) != len(v.VRFRoot) {
		return fmt.Errorf("incorrect length %d for vrf root", len(vRFRoot))
	}
	copy(v.VRFRoot[:], vRFRoot)

	if data.ExpirySlot == "" {
		return errors.New("expiry slot missing")
	}
	expirySlot, err := strconv.ParseUint(data.ExpirySlot, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for expiry slot")
	}
	v.ExpirySlot = phase0.Slot(expirySlot)

	return nil
}
