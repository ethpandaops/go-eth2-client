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
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/version"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/pk910/dynamic-ssz/sszutils"
)

var (
	_ viewProvider  = (*ProposerSlashing)(nil)
	_ viewer        = (*ProposerSlashing)(nil)
	_ fromViewer    = (*ProposerSlashing)(nil)
	_ versionSetter = (*ProposerSlashing)(nil)
)

// ProposerSlashing is a fork-agnostic proposer slashing.
type ProposerSlashing struct {
	Version       version.DataVersion
	SignedHeader1 *SignedBeaconBlockHeader
	SignedHeader2 *SignedBeaconBlockHeader
}

// viewType returns the fork-specific schema type pointer used as the view
// descriptor for the active Version.
func (s *ProposerSlashing) viewType() (any, error) {
	switch s.Version {
	case version.DataVersionPhase0,
		version.DataVersionAltair,
		version.DataVersionBellatrix,
		version.DataVersionCapella,
		version.DataVersionDeneb,
		version.DataVersionElectra,
		version.DataVersionFulu,
		version.DataVersionGloas,
		version.DataVersionHeze:
		return (*phase0.ProposerSlashing)(nil), nil
	case version.DataVersionIzar:
		return (*izar.ProposerSlashing)(nil), nil
	case version.DataVersionPQ:
		return (*izar.ProposerSlashing)(nil), nil
	default:
		return nil, fmt.Errorf("ProposerSlashing: unsupported version %d", s.Version)
	}
}

// MarshalSSZDyn marshals the proposer slashing using the view that matches Version.
func (s *ProposerSlashing) MarshalSSZDyn(ds sszutils.DynamicSpecs, buf []byte) ([]byte, error) {
	view, err := s.viewType()
	if err != nil {
		return nil, err
	}

	m, ok := any(s).(sszutils.DynamicViewMarshaler)
	if !ok {
		return nil, errors.New("ProposerSlashing: generated SSZ code missing")
	}

	fn := m.MarshalSSZDynView(view)
	if fn == nil {
		return nil, fmt.Errorf("ProposerSlashing: no view marshaler for version %d", s.Version)
	}

	return fn(ds, buf)
}

// SizeSSZDyn returns the SSZ size of the proposer slashing for the active Version.
func (s *ProposerSlashing) SizeSSZDyn(ds sszutils.DynamicSpecs) int {
	view, err := s.viewType()
	if err != nil {
		return 0
	}

	sz, ok := any(s).(sszutils.DynamicViewSizer)
	if !ok {
		return 0
	}

	fn := sz.SizeSSZDynView(view)
	if fn == nil {
		return 0
	}

	return fn(ds)
}

// UnmarshalSSZDyn decodes the proposer slashing into the view that matches Version.
func (s *ProposerSlashing) UnmarshalSSZDyn(ds sszutils.DynamicSpecs, buf []byte) error {
	view, err := s.viewType()
	if err != nil {
		return err
	}

	u, ok := any(s).(sszutils.DynamicViewUnmarshaler)
	if !ok {
		return errors.New("ProposerSlashing: generated SSZ code missing")
	}

	fn := u.UnmarshalSSZDynView(view)
	if fn == nil {
		return fmt.Errorf("ProposerSlashing: no view unmarshaler for version %d", s.Version)
	}

	if err := fn(ds, buf); err != nil {
		return err
	}

	s.populateVersion(s.Version)

	return nil
}

// populateVersion sets Version and propagates it to nested children.
func (s *ProposerSlashing) populateVersion(v version.DataVersion) {
	s.Version = v

	if s.SignedHeader1 != nil {
		s.SignedHeader1.populateVersion(v)
	}

	if s.SignedHeader2 != nil {
		s.SignedHeader2.populateVersion(v)
	}
}

// ToView returns a fresh fork-specific ProposerSlashing populated
// with s's fields.
func (s *ProposerSlashing) ToView() (any, error) {
	return toViewByCopy(s)
}

// FromView populates s from a fork-specific ProposerSlashing.
func (s *ProposerSlashing) FromView(view any) error {
	v, err := proposerSlashingVersion(view)
	if err != nil {
		return err
	}

	if s.Version == version.DataVersionUnknown {
		s.Version = v
	}

	if err := copyByName(view, s); err != nil {
		return err
	}

	s.populateVersion(s.Version)

	return nil
}

// proposerSlashingVersion maps a ProposerSlashing view type
// to its DataVersion.
func proposerSlashingVersion(view any) (version.DataVersion, error) {
	switch view.(type) {
	case *phase0.ProposerSlashing:
		return version.DataVersionPhase0, nil
	case *izar.ProposerSlashing:
		return version.DataVersionIzar, nil
	default:
		return version.DataVersionUnknown, fmt.Errorf("ProposerSlashing: unsupported view type %T", view)
	}
}

// HashTreeRootWithDyn computes the SSZ hash tree root using the active Version's view.
func (s *ProposerSlashing) HashTreeRootWithDyn(ds sszutils.DynamicSpecs, hh sszutils.HashWalker) error {
	view, err := s.viewType()
	if err != nil {
		return err
	}

	h, ok := any(s).(sszutils.DynamicViewHashRoot)
	if !ok {
		return errors.New("ProposerSlashing: generated SSZ code missing")
	}

	fn := h.HashTreeRootWithDynView(view)
	if fn == nil {
		return fmt.Errorf("ProposerSlashing: no view hasher for version %d", s.Version)
	}

	return fn(ds, hh)
}

// MarshalSSZ implements the fastssz.Marshaler interface.
func (s *ProposerSlashing) MarshalSSZ() ([]byte, error) {
	ds := dynssz.GetGlobalDynSsz()

	return s.MarshalSSZDyn(ds, make([]byte, 0, s.SizeSSZDyn(ds)))
}

// MarshalSSZTo implements the fastssz.Marshaler interface.
func (s *ProposerSlashing) MarshalSSZTo(dst []byte) ([]byte, error) {
	return s.MarshalSSZDyn(dynssz.GetGlobalDynSsz(), dst)
}

// UnmarshalSSZ implements the fastssz.Unmarshaler interface.
func (s *ProposerSlashing) UnmarshalSSZ(buf []byte) error {
	return s.UnmarshalSSZDyn(dynssz.GetGlobalDynSsz(), buf)
}

// SizeSSZ implements the fastssz.Marshaler interface.
func (s *ProposerSlashing) SizeSSZ() int {
	return s.SizeSSZDyn(dynssz.GetGlobalDynSsz())
}

// HashTreeRoot implements the fastssz.HashRoot interface.
func (s *ProposerSlashing) HashTreeRoot() ([32]byte, error) {
	return dynssz.GetGlobalDynSsz().HashTreeRoot(s)
}

// HashTreeRootWith implements the fastssz.HashRoot interface.
func (s *ProposerSlashing) HashTreeRootWith(hh sszutils.HashWalker) error {
	return s.HashTreeRootWithDyn(dynssz.GetGlobalDynSsz(), hh)
}

// ToVersioned converts s into a *spec.VersionedProposerSlashing.
func (s *ProposerSlashing) ToVersioned() (*spec.VersionedProposerSlashing, error) {
	out := &spec.VersionedProposerSlashing{}
	if err := toVersioned(s.Version, s, out); err != nil {
		return nil, err
	}

	return out, nil
}

// FromVersioned populates s from src.
func (s *ProposerSlashing) FromVersioned(src *spec.VersionedProposerSlashing) error {
	return fromVersioned(s, src)
}

// MarshalJSON delegates to the per-fork ProposerSlashing that matches Version.
func (s *ProposerSlashing) MarshalJSON() ([]byte, error) {
	return marshalAsView(s)
}

// UnmarshalJSON delegates to the per-fork ProposerSlashing that matches Version.
// Caller must set Version before calling.
func (s *ProposerSlashing) UnmarshalJSON(data []byte) error {
	if err := unmarshalAsView(s, data); err != nil {
		return err
	}

	s.populateVersion(s.Version)

	return nil
}

// MarshalYAML delegates to the per-fork ProposerSlashing that matches Version.
func (s *ProposerSlashing) MarshalYAML() ([]byte, error) {
	return marshalAsViewYAML(s)
}

// UnmarshalYAML delegates to the per-fork ProposerSlashing that matches Version.
// Caller must set Version before calling.
func (s *ProposerSlashing) UnmarshalYAML(data []byte) error {
	if err := unmarshalAsViewYAML(s, data); err != nil {
		return err
	}

	s.populateVersion(s.Version)

	return nil
}
