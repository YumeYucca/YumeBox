// SPDX-License-Identifier: AGPL-3.0-only
package runtime

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
)

// Give each revision its own immutable file so an unsuccessful update cannot
// overwrite a provider that the previous core still reads.
func stageProviders(home string, p profile.Profile, cfg map[string]any) error {
	if err := p.CheckFiles(); err != nil {
		return err
	}
	for _, field := range []string{"proxy-providers", "rule-providers"} {
		entries, _ := cfg[field].(map[string]any)
		for name, raw := range entries {
			item, ok := raw.(map[string]any)
			if !ok || item["type"] != "file" {
				continue
			}
			path, _ := item["path"].(string)
			key, err := profile.ProviderPath(path)
			if err != nil {
				return err
			}
			data, found := p.Files[key]
			if !found {
				return fmt.Errorf("请在编辑器中为 %s 添加文件 %s", name, key)
			}
			digest := sha256.Sum256(data)
			rel := fmt.Sprintf("providers/local-%x", digest)
			dest := filepath.Join(home, rel)
			if err = stageFile(dest, data); err != nil {
				return err
			}
			item["path"] = rel
		}
	}
	return nil
}
func stageFile(dest string, data []byte) error {
	old, err := os.ReadFile(dest)
	if err == nil && bytes.Equal(old, data) {
		return nil
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(dest), ".provider-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = temp.Write(data)
	closeErr := temp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), dest)
}
