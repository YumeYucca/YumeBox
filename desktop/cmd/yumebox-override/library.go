// SPDX-License-Identifier: AGPL-3.0-or-later
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/override"
	"github.com/fastschema/qjs"
	"github.com/google/uuid"
	"go.yaml.in/yaml/v3"
)

func loadLibrary(path string) (*model.OverrideLibrary, error) {
	data, err := read(path, 512<<10)
	if err != nil {
		return nil, err
	}
	var lib model.OverrideLibrary
	if err = json.Unmarshal(data, &lib); err != nil {
		return nil, err
	}
	return &lib, nil
}

func checkLibrary(path string) error {
	lib, err := loadLibrary(path)
	if err != nil {
		return err
	}
	ids := map[string]bool{}
	for _, b := range override.BuiltIns() {
		ids[b.ID] = true
	}
	var rt *qjs.Runtime
	for _, f := range lib.Files {
		if uuid.Validate(f.ID) != nil || ids[f.ID] || strings.TrimSpace(f.Name) == "" || len(f.Name) > 256 || len(f.Content) > override.MaxSize {
			return errors.New("invalid override file")
		}
		ids[f.ID] = true
		if err := override.ValidateFile(f); err != nil {
			return err
		}
		if f.Ext == "js" {
			if rt == nil {
				rt, err = newJS(context.Background())
				if err != nil {
					return err
				}
				defer rt.Close()
			}
			if _, err = rt.Compile("override.js", qjs.Code(f.Content)); err != nil {
				return err
			}
		}
	}
	for id, chain := range lib.Chains {
		if id != "legacy" && uuid.Validate(id) != nil {
			return errors.New("unknown profile")
		}
		seen := map[string]bool{}
		for _, item := range chain {
			if !ids[item.ID] || seen[item.ID] {
				return errors.New("invalid override chain")
			}
			seen[item.ID] = true
		}
	}
	return nil
}

func newJS(ctx context.Context) (*qjs.Runtime, error) {
	// Cache only the engine's machine code in procd's private tmpfs directory.
	return qjs.New(qjs.Option{Context: ctx, CloseOnContextDone: true, CacheDir: os.Getenv("YUMEBOX_JS_CACHE"),
		DisableFilesystem: true, MemoryLimit: 32 << 20, MaxExecutionTime: 2000,
		MaxStackSize: 512 << 10, Stdout: io.Discard, Stderr: io.Discard})
}

func scriptRuntime(assets string) (*qjs.Runtime, context.CancelFunc, error) {
	prelude, err := os.ReadFile(filepath.Join(assets, "overrides/prelude.js"))
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	rt, err := newJS(ctx)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	c := rt.Context()
	for name, fn := range map[string]func([]byte) ([]byte, error){
		"__yamlParseNative": func(data []byte) ([]byte, error) {
			var v any
			if err := yaml.Unmarshal(data, &v); err != nil {
				return nil, err
			}
			return json.Marshal(v)
		},
		"__yamlStringifyNative": func(data []byte) ([]byte, error) {
			var v any
			if err := json.Unmarshal(data, &v); err != nil {
				return nil, err
			}
			return yaml.Marshal(v)
		},
		"__b64dNative": func(data []byte) ([]byte, error) { return base64.StdEncoding.DecodeString(string(data)) },
		"__b64eNative": func(data []byte) ([]byte, error) { return []byte(base64.StdEncoding.EncodeToString(data)), nil },
	} {
		c.SetFunc(name, func(t *qjs.This) (*qjs.Value, error) {
			if len(t.Args()) != 1 || !t.Args()[0].IsString() {
				return nil, errors.New("expected string")
			}
			input := t.Args()[0].String()
			if len(input) > override.MaxSize {
				return nil, errors.New("helper input too large")
			}
			out, err := fn([]byte(input))
			if err != nil {
				return nil, err
			}
			return c.NewString(string(out)), nil
		})
	}
	// User scripts have no filesystem, network or persistent logging capabilities.
	code := "const __encrypted='true',__consoleLogNative=()=>{},__fetchNative=()=>{throw Error('fetch unavailable')};\n" + string(prelude)
	value, err := c.Eval("prelude.js", qjs.Code("(()=>{"+code+"\n})()"))
	if err != nil {
		rt.Close()
		cancel()
		return nil, nil, err
	}
	value.Free()
	return rt, cancel, nil
}

func execute(rt *qjs.Runtime, source []byte, script string) ([]byte, error) {
	data, err := override.ProfileJSON(source)
	if err != nil {
		return nil, err
	}
	encoded, _ := json.Marshal(string(data))
	wrapped := "(async()=>{\n" + script + "\n;const result=await main(JSON.parse(" + string(encoded) + "));return JSON.stringify(result);})()"
	v, err := rt.Context().Eval("override.js", qjs.Code(wrapped))
	if err != nil {
		return nil, err
	}
	if v.IsPromise() {
		v, err = v.Await()
		if err != nil {
			return nil, err
		}
	}
	defer v.Free()
	if !v.IsString() {
		return nil, errors.New("expected main to return a profile")
	}
	data = []byte(v.String())
	if len(data) > 8<<20 || !json.Valid(data) || data[0] != '{' {
		return nil, errors.New("invalid JS result")
	}
	var doc yaml.Node
	if err = yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	return yaml.Marshal(&doc)
}

func applyLibrary(source []byte, path, id, assets string) ([]byte, error) {
	lib, err := loadLibrary(path)
	if err != nil {
		return nil, err
	}
	chain, err := override.Resolve(assets, id, model.Settings{OverrideLibrary: lib})
	if err != nil {
		return nil, err
	}
	var rt *qjs.Runtime
	for i, item := range chain {
		switch item.Ext {
		case "js":
			if rt == nil {
				var cancel context.CancelFunc
				rt, cancel, err = scriptRuntime(assets)
				if err != nil {
					return nil, err
				}
				defer cancel()
				defer rt.Close()
			}
			source, err = execute(rt, source, item.Content)
		case "yaml":
			source, err = override.Apply(source, item.Content)
		default:
			return nil, errors.New("unsupported override")
		}
		if err != nil {
			return nil, fmt.Errorf("override %d: %w", i+1, err)
		}
		if len(source) > 8<<20 {
			return nil, errors.New("profile too large")
		}
	}
	return source, nil
}
