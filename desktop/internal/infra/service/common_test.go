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

package service

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/config"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func TestServiceValidatesAndForwardsOriginalYAML(t *testing.T) {
	raw := []byte("# raw\r\ntun: &t {enable: true}\r\nmixed-port: 8171\r\nmode: rule")
	for _, want := range []request{
		{Command: cmdLaunch, Spec: &model.CoreSpec{Config: raw, Launch: model.LaunchSettings{Secret: "do-not-serialize"}}},
		{Command: cmdReload, Config: raw},
	} {
		var wire bytes.Buffer
		if err := writeMessage(&wire, want); err != nil || bytes.Contains(wire.Bytes(), []byte("do-not-serialize")) {
			t.Fatalf("invalid IPC envelope: %v", err)
		}
		var got request
		if err := readMessage(&wire, &got); err != nil {
			t.Fatal(err)
		}
		body := got.Config
		if got.Spec != nil {
			body = got.Spec.Config
		}
		fields, err := config.ParseRuntime(body)
		if err != nil {
			t.Fatal(err)
		}
		port, tun, err := config.RuntimeNetwork(fields)
		if err != nil || port != 8171 || !tun || !bytes.Equal(body, raw) {
			t.Fatal("service changed the launch or reload payload")
		}
	}
}

func TestReadMessageRejectsTruncatedHugeHeaderAndRoundtrips(t *testing.T) {
	// Bogus 64 MiB header followed immediately by EOF must fail with UnexpectedEOF
	// without allocating 64 MiB.
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], maxMessage)
	var out request
	if err := readMessage(bytes.NewReader(hdr[:]), &out); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected io.ErrUnexpectedEOF, got %v", err)
	}

	var buf bytes.Buffer
	want := request{Command: cmdPing, Token: "abcdef0123456789abcdef0123456789"}
	if err := writeMessage(&buf, want); err != nil {
		t.Fatalf("writeMessage failed: %v", err)
	}
	var got request
	if err := readMessage(&buf, &got); err != nil {
		t.Fatalf("readMessage failed: %v", err)
	}
	if got.Command != want.Command || got.Token != want.Token {
		t.Fatalf("roundtrip mismatch: got %+v, want %+v", got, want)
	}
}
