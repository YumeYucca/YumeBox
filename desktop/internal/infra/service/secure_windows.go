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

//go:build windows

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
