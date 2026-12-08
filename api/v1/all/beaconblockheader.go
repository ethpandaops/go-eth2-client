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
	"encoding/json"
	"errors"
	"fmt"

	apiv1 "github.com/ethpandaops/go-eth2-client/api/v1"
	"github.com/ethpandaops/go-eth2-client/spec"
	specall "github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// BeaconBlockHeader is the data providing information about beacon blocks, with a fork-agnostic header.
type BeaconBlockHeader struct {
	Root      phase0.Root
	Canonical bool
	Header    *specall.SignedBeaconBlockHeader
}

// beaconBlockHeaderJSON is the spec representation of the struct.
type beaconBlockHeaderJSON struct {
	Root      phase0.Root     `json:"root"`
	Canonical bool            `json:"canonical"`
	Header    json.RawMessage `json:"header"`
}

// MarshalJSON implements json.Marshaler.
func (b *BeaconBlockHeader) MarshalJSON() ([]byte, error) {
	if b.Header == nil {
		return nil, errors.New("header missing")
	}

	header, err := json.Marshal(b.Header)
	if err != nil {
		return nil, err
	}

	return json.Marshal(&beaconBlockHeaderJSON{
		Root:      b.Root,
		Canonical: b.Canonical,
		Header:    header,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (b *BeaconBlockHeader) UnmarshalJSON(input []byte) error {
	var data beaconBlockHeaderJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Join(errors.New("invalid JSON"), err)
	}

	if len(data.Header) == 0 || string(data.Header) == "null" {
		return errors.New("header missing")
	}

	versioned := &spec.VersionedSignedBeaconBlockHeader{}
	if err := json.Unmarshal(data.Header, versioned); err != nil {
		return errors.Join(errors.New("invalid header"), err)
	}

	header := &specall.SignedBeaconBlockHeader{}
	if err := header.FromVersioned(versioned); err != nil {
		return err
	}

	b.Root = data.Root
	b.Canonical = data.Canonical
	b.Header = header

	return nil
}

// String returns a string version of the structure.
func (b *BeaconBlockHeader) String() string {
	data, err := json.Marshal(b)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}

// ToVersioned converts b into a *apiv1.BeaconBlockHeader.
func (b *BeaconBlockHeader) ToVersioned() (*apiv1.BeaconBlockHeader, error) {
	if b.Header == nil {
		return nil, errors.New("header missing")
	}

	header, err := b.Header.ToVersioned()
	if err != nil {
		return nil, err
	}

	return &apiv1.BeaconBlockHeader{
		Root:      b.Root,
		Canonical: b.Canonical,
		Header:    header,
	}, nil
}

// FromVersioned populates b from src.
func (b *BeaconBlockHeader) FromVersioned(src *apiv1.BeaconBlockHeader) error {
	if src == nil || src.Header == nil {
		return errors.New("header missing")
	}

	header := &specall.SignedBeaconBlockHeader{}
	if err := header.FromVersioned(src.Header); err != nil {
		return err
	}

	b.Root = src.Root
	b.Canonical = src.Canonical
	b.Header = header

	return nil
}
