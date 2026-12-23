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

//go:build !windows && !linux && !darwin

package service

import (
	"context"
	"errors"
	"fmt"
	"os"
)

func runPlatformService(*daemon) error {
	return errors.New("当前平台不支持内核服务")
}

func installOSService(string, installConfig) error {
	return errors.New("当前平台不支持内核服务")
}
func uninstallOSService() error    { return errors.New("当前平台不支持内核服务") }
func probePlatform() platformProbe { return platformProbe{Detail: "不支持"} }
func reportElevate(_ string, err error) int {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func elevateRun(context.Context, string, []string) (string, error) {
	return "", errors.New("当前平台不支持提权")
}
