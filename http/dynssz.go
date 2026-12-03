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

package http

import (
	"reflect"
	"sync"

	dynssz "github.com/pk910/dynamic-ssz"
)

// specDynSSZ holds the codec built for one spec snapshot.
type specDynSSZ struct {
	mu sync.Mutex
	// spec is the snapshot the codec was built for.  Holding the map keeps it
	// alive, so its address cannot be handed to a later snapshot.
	spec  map[string]any
	codec *dynssz.DynSsz
}

// dynSSZForSpec returns the codec for the given spec, as returned by Spec().
//
// Building a codec is cheap but filling its type cache is not, so the codec is
// kept for as long as Spec() keeps returning the same snapshot.  Spec() hands
// out the map it caches, so the map's identity tells the snapshots apart: once
// the cached spec is cleared and fetched again the map is a new one, and so is
// the codec.
func (s *Service) dynSSZForSpec(spec map[string]any) *dynssz.DynSsz {
	s.dynSSZ.mu.Lock()
	defer s.dynSSZ.mu.Unlock()

	if s.dynSSZ.codec == nil || !sameMap(s.dynSSZ.spec, spec) {
		s.dynSSZ.codec = dynssz.NewDynSsz(spec)
		s.dynSSZ.spec = spec
	}

	return s.dynSSZ.codec
}

// sameMap reports whether a and b are the same map, rather than equal ones.
func sameMap(a, b map[string]any) bool {
	return reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}
