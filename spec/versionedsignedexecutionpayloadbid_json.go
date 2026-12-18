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
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
)

// versionedSignedExecutionPayloadBidJSON is the spec representation of the struct.
type versionedSignedExecutionPayloadBidJSON struct {
	Version DataVersion     `json:"version"`
	Data    json.RawMessage `json:"data"`
}

// bidIdentificationJSON contains fields that identify the fork of an unversioned bid.
type bidIdentificationJSON struct {
	Signature string `json:"signature"`
}

// isXMSSSignatureJSON reports whether a hex-encoded signature is an XMSS signature.
func isXMSSSignatureJSON(signature string) bool {
	return len(strings.TrimPrefix(signature, "0x")) == 2*izar.XMSSSignatureSize
}

// MarshalJSON implements json.Marshaler.
func (v *VersionedSignedExecutionPayloadBid) MarshalJSON() ([]byte, error) {
	var data any

	switch v.Version {
	case DataVersionGloas:
		if v.Gloas == nil {
			return nil, errors.New("no gloas bid")
		}

		data = v.Gloas
	case DataVersionHeze:
		if v.Heze == nil {
			return nil, errors.New("no heze bid")
		}

		data = v.Heze
	case DataVersionIzar:
		if v.Izar == nil {
			return nil, errors.New("no izar bid")
		}

		data = v.Izar
	case DataVersionPQ:
		if v.PQ == nil {
			return nil, errors.New("no pq bid")
		}

		data = v.PQ
	default:
		return nil, fmt.Errorf("unsupported bid version %s", v.Version)
	}

	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return json.Marshal(&versionedSignedExecutionPayloadBidJSON{
		Version: v.Version,
		Data:    encoded,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *VersionedSignedExecutionPayloadBid) UnmarshalJSON(input []byte) error {
	var wrapper versionedSignedExecutionPayloadBidJSON
	if err := json.Unmarshal(input, &wrapper); err != nil {
		return errors.Join(errors.New("invalid JSON"), err)
	}

	version := wrapper.Version
	data := []byte(wrapper.Data)
	isWrapped := version != DataVersionUnknown || len(data) > 0

	switch {
	case !isWrapped:
		var id bidIdentificationJSON
		if err := json.Unmarshal(input, &id); err != nil {
			return errors.Join(errors.New("invalid JSON"), err)
		}

		if isXMSSSignatureJSON(id.Signature) {
			version = DataVersionIzar
		} else {
			version = DataVersionGloas
		}

		data = input
	case version == DataVersionUnknown:
		return errors.New("version missing")
	case len(data) == 0 || string(data) == "null":
		return errors.New("data missing")
	}

	v.Version = version
	v.Gloas = nil
	v.Heze = nil
	v.Izar = nil
	v.PQ = nil

	switch version {
	case DataVersionGloas:
		v.Gloas = &gloas.SignedExecutionPayloadBid{}

		return json.Unmarshal(data, v.Gloas)
	case DataVersionHeze:
		v.Heze = &gloas.SignedExecutionPayloadBid{}

		return json.Unmarshal(data, v.Heze)
	case DataVersionIzar:
		v.Izar = &izar.SignedExecutionPayloadBid{}

		return json.Unmarshal(data, v.Izar)
	case DataVersionPQ:
		v.PQ = &izar.SignedExecutionPayloadBid{}

		return json.Unmarshal(data, v.PQ)
	default:
		return fmt.Errorf("unsupported bid version %s", version)
	}
}
