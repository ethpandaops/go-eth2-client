// Copyright © 2023 Attestant Limited.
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
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/ethpandaops/go-eth2-client/spec/version"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/pk910/dynamic-ssz/sszutils"
)

var (
	_ viewProvider  = (*SignedProposerPreferences)(nil)
	_ viewer        = (*SignedProposerPreferences)(nil)
	_ fromViewer    = (*SignedProposerPreferences)(nil)
	_ versionSetter = (*SignedProposerPreferences)(nil)
)

// SignedProposerPreferences is a fork-agnostic signed proposer preferences.
type SignedProposerPreferences struct {
	Version       version.DataVersion
	Message       *gloas.ProposerPreferences
	Signature     phase0.BLSSignature
	XMSSSignature pq.XMSSSignature
}

// viewType returns the fork-specific schema type pointer used as the view
// descriptor for the active Version.
func (s *SignedProposerPreferences) viewType() (any, error) {
	switch s.Version {
	case version.DataVersionGloas,
		version.DataVersionHeze:
		return (*gloas.SignedProposerPreferences)(nil), nil
	case version.DataVersionPQ:
		return (*pq.SignedProposerPreferences)(nil), nil
	default:
		return nil, fmt.Errorf("SignedProposerPreferences: unsupported version %d", s.Version)
	}
}

// MarshalSSZDyn marshals the signed proposer preferences using the view that matches Version.
func (s *SignedProposerPreferences) MarshalSSZDyn(ds sszutils.DynamicSpecs, buf []byte) ([]byte, error) {
	view, err := s.viewType()
	if err != nil {
		return nil, err
	}

	m, ok := any(s).(sszutils.DynamicViewMarshaler)
	if !ok {
		return nil, errors.New("SignedProposerPreferences: generated SSZ code missing")
	}

	fn := m.MarshalSSZDynView(view)
	if fn == nil {
		return nil, fmt.Errorf("SignedProposerPreferences: no view marshaler for version %d", s.Version)
	}

	return fn(ds, buf)
}

// SizeSSZDyn returns the SSZ size of the signed proposer preferences for the active Version.
func (s *SignedProposerPreferences) SizeSSZDyn(ds sszutils.DynamicSpecs) int {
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

// UnmarshalSSZDyn decodes the signed proposer preferences into the view that matches Version.
func (s *SignedProposerPreferences) UnmarshalSSZDyn(ds sszutils.DynamicSpecs, buf []byte) error {
	view, err := s.viewType()
	if err != nil {
		return err
	}

	u, ok := any(s).(sszutils.DynamicViewUnmarshaler)
	if !ok {
		return errors.New("SignedProposerPreferences: generated SSZ code missing")
	}

	fn := u.UnmarshalSSZDynView(view)
	if fn == nil {
		return fmt.Errorf("SignedProposerPreferences: no view unmarshaler for version %d", s.Version)
	}

	if err := fn(ds, buf); err != nil {
		return err
	}

	s.populateVersion(s.Version)

	return nil
}

// populateVersion sets Version and propagates it to nested children.
func (s *SignedProposerPreferences) populateVersion(v version.DataVersion) {
	s.Version = v
}

// ToView returns a fresh fork-specific SignedProposerPreferences populated
// with s's fields.
func (s *SignedProposerPreferences) ToView() (any, error) {
	return toViewByCopy(s)
}

// FromView populates s from a fork-specific SignedProposerPreferences.
func (s *SignedProposerPreferences) FromView(view any) error {
	v, err := signedProposerPreferencesVersion(view)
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

// signedProposerPreferencesVersion maps a SignedProposerPreferences view type
// to its DataVersion.
func signedProposerPreferencesVersion(view any) (version.DataVersion, error) {
	switch view.(type) {
	case *gloas.SignedProposerPreferences:
		return version.DataVersionGloas, nil
	case *pq.SignedProposerPreferences:
		return version.DataVersionPQ, nil
	default:
		return version.DataVersionUnknown, fmt.Errorf("SignedProposerPreferences: unsupported view type %T", view)
	}
}

// HashTreeRootWithDyn computes the SSZ hash tree root using the active Version's view.
func (s *SignedProposerPreferences) HashTreeRootWithDyn(ds sszutils.DynamicSpecs, hh sszutils.HashWalker) error {
	view, err := s.viewType()
	if err != nil {
		return err
	}

	h, ok := any(s).(sszutils.DynamicViewHashRoot)
	if !ok {
		return errors.New("SignedProposerPreferences: generated SSZ code missing")
	}

	fn := h.HashTreeRootWithDynView(view)
	if fn == nil {
		return fmt.Errorf("SignedProposerPreferences: no view hasher for version %d", s.Version)
	}

	return fn(ds, hh)
}

// MarshalSSZ implements the fastssz.Marshaler interface.
func (s *SignedProposerPreferences) MarshalSSZ() ([]byte, error) {
	ds := dynssz.GetGlobalDynSsz()

	return s.MarshalSSZDyn(ds, make([]byte, 0, s.SizeSSZDyn(ds)))
}

// MarshalSSZTo implements the fastssz.Marshaler interface.
func (s *SignedProposerPreferences) MarshalSSZTo(dst []byte) ([]byte, error) {
	return s.MarshalSSZDyn(dynssz.GetGlobalDynSsz(), dst)
}

// UnmarshalSSZ implements the fastssz.Unmarshaler interface.
func (s *SignedProposerPreferences) UnmarshalSSZ(buf []byte) error {
	return s.UnmarshalSSZDyn(dynssz.GetGlobalDynSsz(), buf)
}

// SizeSSZ implements the fastssz.Marshaler interface.
func (s *SignedProposerPreferences) SizeSSZ() int {
	return s.SizeSSZDyn(dynssz.GetGlobalDynSsz())
}

// HashTreeRoot implements the fastssz.HashRoot interface.
func (s *SignedProposerPreferences) HashTreeRoot() ([32]byte, error) {
	return dynssz.GetGlobalDynSsz().HashTreeRoot(s)
}

// HashTreeRootWith implements the fastssz.HashRoot interface.
func (s *SignedProposerPreferences) HashTreeRootWith(hh sszutils.HashWalker) error {
	return s.HashTreeRootWithDyn(dynssz.GetGlobalDynSsz(), hh)
}

// ToVersioned converts s into a *spec.VersionedSignedProposerPreferences.
func (s *SignedProposerPreferences) ToVersioned() (*spec.VersionedSignedProposerPreferences, error) {
	out := &spec.VersionedSignedProposerPreferences{}
	if err := toVersioned(s.Version, s, out); err != nil {
		return nil, err
	}

	return out, nil
}

// FromVersioned populates s from src.
func (s *SignedProposerPreferences) FromVersioned(src *spec.VersionedSignedProposerPreferences) error {
	return fromVersioned(s, src)
}

// MarshalJSON delegates to the per-fork SignedProposerPreferences that matches Version.
func (s *SignedProposerPreferences) MarshalJSON() ([]byte, error) {
	return marshalAsView(s)
}

// UnmarshalJSON delegates to the per-fork SignedProposerPreferences that matches Version.
// Caller must set Version before calling.
func (s *SignedProposerPreferences) UnmarshalJSON(data []byte) error {
	if err := unmarshalAsView(s, data); err != nil {
		return err
	}

	s.populateVersion(s.Version)

	return nil
}

// MarshalYAML delegates to the per-fork SignedProposerPreferences that matches Version.
func (s *SignedProposerPreferences) MarshalYAML() ([]byte, error) {
	return marshalAsViewYAML(s)
}

// UnmarshalYAML delegates to the per-fork SignedProposerPreferences that matches Version.
// Caller must set Version before calling.
func (s *SignedProposerPreferences) UnmarshalYAML(data []byte) error {
	if err := unmarshalAsViewYAML(s, data); err != nil {
		return err
	}

	s.populateVersion(s.Version)

	return nil
}
