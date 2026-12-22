//go:build windows

// SPDX-License-Identifier: AGPL-3.0-only

package service

import "golang.org/x/sys/windows"

// secureSystemFile restricts the root-only service configuration to SYSTEM
// and Administrators so the authentication token is never readable by other
// local users.
func secureSystemFile(path string) error {
	return securePath(path, "D:P(A;;FA;;;SY)(A;;FA;;;BA)")
}

func secureServiceRoot(path string) error {
	return securePath(path, "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
}

func securePath(path, acl string) error {
	sd, err := windows.SecurityDescriptorFromString(acl)
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil,
		nil,
		dacl,
		nil,
	)
}
