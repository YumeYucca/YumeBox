//go:build !windows && !linux && !darwin

// SPDX-License-Identifier: AGPL-3.0-only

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

func installOSService(string) error { return errors.New("当前平台不支持内核服务") }
func restartOSService(string) error { return errors.New("当前平台不支持内核服务") }
func uninstallOSService() error     { return errors.New("当前平台不支持内核服务") }
func probePlatform() platformProbe  { return platformProbe{Detail: "不支持"} }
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
