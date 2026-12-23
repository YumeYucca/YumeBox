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

package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func assetsDir() string {
	path, _ := os.Executable()
	dir := filepath.Dir(path)
	if filepath.Base(dir) == "MacOS" && filepath.Base(filepath.Dir(dir)) == "Contents" {
		return filepath.Join(filepath.Dir(dir), "Resources")
	}
	return dir
}

func (a *workspace) ticks() {
	a.workers.Add(1)
	ticker := time.NewTicker(time.Second)
	go func() {
		defer ticker.Stop()
		defer a.workers.Done()
		for {
			select {
			case <-a.background.Done():
				return
			case now := <-ticker.C:
				events := a.core.Events()
				a.update(func() {
					a.events.Set(events)
					a.tick(now)
				})
			}
		}
	}()
}

func (a *workspace) scheduleRestart() {
	if a.cfg.Peek().Restart && a.restartAttempts < 3 && !a.remote.Peek() {
		a.restartAttempts++
		a.restartAt = time.Now().Add(time.Second * time.Duration(1<<a.restartAttempts))
		a.notice.Set(fmt.Sprintf("内核意外退出，即将重试 %d/3", a.restartAttempts))
	}
}

func (a *workspace) startup() {
	if a.remote.Peek() {
		a.attachRemote()
		return
	}
	cfg := a.cfg.Peek()
	p, ok := a.library.Peek().Current()
	update := ok && cfg.UpdateOnStart && p.Remote()
	a.launchNetwork(cfg.Network, update)
}
