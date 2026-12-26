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

package controller

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
)

func TestBrowserSnapshotMatchesController(t *testing.T) {
	for _, raw := range []string{
		`{"connections":null,"memory":42}`,
		`{"connections":[]}`,
		`{"downloadTotal":9007199254740993,"other":[{}],"connections":[{"id":"x","metadata":{"host":"abc"},"chains":["a"],"upload":8}],"uploadTotal":13,"memory":91}`,
	} {
		var got, want traffic.Metrics
		if json.Unmarshal([]byte(raw), &want) != nil || decodeConnections(t.Context(), []byte(raw), &got) != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("snapshot mismatch for %s: %+v", raw, got)
		}
	}
	for _, raw := range []string{`{"connections":[{}`, `{"connections":{}}`, `{}{}`, `{"connections":[{"id":2}]}`} {
		if decodeConnections(t.Context(), []byte(raw), new(traffic.Metrics)) == nil {
			t.Fatal(raw)
		}
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if decodeConnections(ctx, []byte(`{}`), new(traffic.Metrics)) != context.Canceled {
		t.Fatal("published canceled snapshot")
	}
}
