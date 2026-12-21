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

// builderJSON is the spec representation of the struct.
type builderJSON struct {
	PublicKey         string `json:"pubkey"`
	Version           string `json:"version"`
	ExecutionAddress  string `json:"execution_address"`
	Balance           string `json:"balance"`
	DepositEpoch      string `json:"deposit_epoch"`
	WithdrawableEpoch string `json:"withdrawable_epoch"`
}

// MarshalJSON implements json.Marshaler.
func (b *Builder) MarshalJSON() ([]byte, error) {
	return json.Marshal(&builderJSON{
		PublicKey:         fmt.Sprintf("%#x", b.PublicKey),
		Version:           fmt.Sprintf("%d", b.BuilderVersion),
		ExecutionAddress:  b.ExecutionAddress.String(),
		Balance:           fmt.Sprintf("%d", b.Balance),
		DepositEpoch:      fmt.Sprintf("%d", b.DepositEpoch),
		WithdrawableEpoch: fmt.Sprintf("%d", b.WithdrawableEpoch),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (b *Builder) UnmarshalJSON(input []byte) error {
	var data builderJSON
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

	if data.Version == "" {
		return errors.New("version missing")
	}
	version, err := strconv.ParseUint(data.Version, 10, 8)
	if err != nil {
		return errors.Wrap(err, "invalid value for version")
	}
	b.BuilderVersion = uint8(version)

	if data.ExecutionAddress == "" {
		return errors.New("execution address missing")
	}
	executionAddress, err := hex.DecodeString(strings.TrimPrefix(data.ExecutionAddress, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for execution address")
	}
	if len(executionAddress) != len(b.ExecutionAddress) {
		return fmt.Errorf("incorrect length %d for execution address", len(executionAddress))
	}
	copy(b.ExecutionAddress[:], executionAddress)

	if data.Balance == "" {
		return errors.New("balance missing")
	}
	balance, err := strconv.ParseUint(data.Balance, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for balance")
	}
	b.Balance = phase0.Gwei(balance)

	if data.DepositEpoch == "" {
		return errors.New("deposit epoch missing")
	}
	depositEpoch, err := strconv.ParseUint(data.DepositEpoch, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for deposit epoch")
	}
	b.DepositEpoch = phase0.Epoch(depositEpoch)

	if data.WithdrawableEpoch == "" {
		return errors.New("withdrawable epoch missing")
	}
	withdrawableEpoch, err := strconv.ParseUint(data.WithdrawableEpoch, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for withdrawable epoch")
	}
	b.WithdrawableEpoch = phase0.Epoch(withdrawableEpoch)

	return nil
}
