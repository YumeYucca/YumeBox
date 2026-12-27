// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package model

import (
	"maps"
	"slices"
)

type OverrideFile struct {
	ID, Name, Ext, Content string
}

type OverrideBinding struct {
	ID      string
	Enabled bool
}

// OverrideLibrary is immutable once published in a Settings snapshot.
// Files are shared across profiles, while each profile owns its execution order.
type OverrideLibrary struct {
	Files  []OverrideFile
	Chains map[string][]OverrideBinding
}

func (l *OverrideLibrary) Bindings(profileID string) []OverrideBinding {
	if l == nil {
		return nil
	}
	return l.Chains[profileID]
}

func (l *OverrideLibrary) Find(id string) (OverrideFile, bool) {
	if l != nil {
		for _, file := range l.Files {
			if file.ID == id {
				return file, true
			}
		}
	}
	return OverrideFile{}, false
}

func (l *OverrideLibrary) WithBindings(profileID string, bindings []OverrideBinding) *OverrideLibrary {
	next := l.clone()
	next.Chains = maps.Clone(next.Chains)
	if len(bindings) == 0 {
		delete(next.Chains, profileID)
	} else {
		if next.Chains == nil {
			next.Chains = make(map[string][]OverrideBinding)
		}
		next.Chains[profileID] = slices.Clone(bindings)
	}
	return next
}

func (l *OverrideLibrary) WithFiles(files ...OverrideFile) *OverrideLibrary {
	next := l.clone()
	next.Files = slices.Clone(next.Files)
	for _, file := range files {
		i := slices.IndexFunc(next.Files, func(old OverrideFile) bool { return old.ID == file.ID })
		if i < 0 {
			next.Files = append(next.Files, file)
		} else {
			next.Files[i] = file
		}
	}
	return next
}

func (l *OverrideLibrary) WithoutFile(id string) *OverrideLibrary {
	next := l.clone()
	next.Files = slices.DeleteFunc(slices.Clone(next.Files), func(file OverrideFile) bool { return file.ID == id })
	next.Chains = maps.Clone(next.Chains)
	for profileID, bindings := range next.Chains {
		bindings = slices.DeleteFunc(slices.Clone(bindings), func(binding OverrideBinding) bool { return binding.ID == id })
		if len(bindings) == 0 {
			delete(next.Chains, profileID)
		} else {
			next.Chains[profileID] = bindings
		}
	}
	return next
}

func (l *OverrideLibrary) clone() *OverrideLibrary {
	next := new(OverrideLibrary)
	if l != nil {
		*next = *l
	}
	return next
}
