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

// validatorJSON is the spec representation of the struct.
type validatorJSON struct {
	PublicKey                  string `json:"pubkey"`
	VRFRoot                    string `json:"vrf_root"`
	WithdrawalCredentials      string `json:"withdrawal_credentials"`
	EffectiveBalance           string `json:"effective_balance"`
	Slashed                    bool   `json:"slashed"`
	ActivationEligibilityEpoch string `json:"activation_eligibility_epoch"`
	ActivationEpoch            string `json:"activation_epoch"`
	ExitEpoch                  string `json:"exit_epoch"`
	WithdrawableEpoch          string `json:"withdrawable_epoch"`
}

// MarshalJSON implements json.Marshaler.
func (v *Validator) MarshalJSON() ([]byte, error) {
	return json.Marshal(&validatorJSON{
		PublicKey:                  fmt.Sprintf("%#x", v.PublicKey),
		VRFRoot:                    fmt.Sprintf("%#x", v.VRFRoot),
		WithdrawalCredentials:      fmt.Sprintf("%#x", v.WithdrawalCredentials),
		EffectiveBalance:           fmt.Sprintf("%d", v.EffectiveBalance),
		Slashed:                    v.Slashed,
		ActivationEligibilityEpoch: fmt.Sprintf("%d", v.ActivationEligibilityEpoch),
		ActivationEpoch:            fmt.Sprintf("%d", v.ActivationEpoch),
		ExitEpoch:                  fmt.Sprintf("%d", v.ExitEpoch),
		WithdrawableEpoch:          fmt.Sprintf("%d", v.WithdrawableEpoch),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *Validator) UnmarshalJSON(input []byte) error {
	var data validatorJSON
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

	if data.EffectiveBalance == "" {
		return errors.New("effective balance missing")
	}
	effectiveBalance, err := strconv.ParseUint(data.EffectiveBalance, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for effective balance")
	}
	v.EffectiveBalance = phase0.Gwei(effectiveBalance)

	v.Slashed = data.Slashed

	if data.ActivationEligibilityEpoch == "" {
		return errors.New("activation eligibility epoch missing")
	}
	activationEligibilityEpoch, err := strconv.ParseUint(data.ActivationEligibilityEpoch, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for activation eligibility epoch")
	}
	v.ActivationEligibilityEpoch = phase0.Epoch(activationEligibilityEpoch)

	if data.ActivationEpoch == "" {
		return errors.New("activation epoch missing")
	}
	activationEpoch, err := strconv.ParseUint(data.ActivationEpoch, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for activation epoch")
	}
	v.ActivationEpoch = phase0.Epoch(activationEpoch)

	if data.ExitEpoch == "" {
		return errors.New("exit epoch missing")
	}
	exitEpoch, err := strconv.ParseUint(data.ExitEpoch, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for exit epoch")
	}
	v.ExitEpoch = phase0.Epoch(exitEpoch)

	if data.WithdrawableEpoch == "" {
		return errors.New("withdrawable epoch missing")
	}
	withdrawableEpoch, err := strconv.ParseUint(data.WithdrawableEpoch, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for withdrawable epoch")
	}
	v.WithdrawableEpoch = phase0.Epoch(withdrawableEpoch)

	return nil
}
