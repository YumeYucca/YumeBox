// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package settings

import (
	"context"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

type memSettingsStore struct{ saved model.Settings }

func TestOverrideLibrarySurvivesAStalePreferenceSnapshot(t *testing.T) {
	base := model.Defaults()
	store := &memSettingsStore{saved: base}
	service := New(store, nil, base)
	library := base.OverrideLibrary.WithBindings("profile", []model.OverrideBinding{{ID: "builtin-pudding-dog"}})
	if err := service.SaveOverrideLibrary(library); err != nil {
		t.Fatal(err)
	}
	base.FontSize++
	if err := service.Save(t.Context(), 1, base); err != nil {
		t.Fatal(err)
	}
	if store.saved.OverrideLibrary != library || store.saved.FontSize != base.FontSize {
		t.Fatal("preference save overwrote the committed override library")
	}
}

func (m *memSettingsStore) LoadSettings() (model.Settings, error) { return m.saved, nil }
func (m *memSettingsStore) SaveSettings(_, next model.Settings) error {
	m.saved = next
	return nil
}

type noopSystem struct{}

func (noopSystem) SetOpenAtLogin(bool) error { return nil }

func TestSaveCanceledRevisionDoesNotDropLowerRevision(t *testing.T) {
	initial := model.Defaults()
	st := &memSettingsStore{saved: initial}
	svc := New(st, noopSystem{}, initial)

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	higher := initial
	higher.Port = 8888
	if err := svc.Save(canceled, 5, higher); err == nil {
		t.Fatal("expected canceled error")
	}

	valid := initial
	valid.Port = 9999
	if err := svc.Save(context.Background(), 3, valid); err != nil {
		t.Fatalf("lower valid revision failed: %v", err)
	}
	if st.saved.Port != 9999 {
		t.Fatalf("saved Port = %d, want 9999", st.saved.Port)
	}
}
