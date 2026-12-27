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

package process

import (
	"os/exec"

	"golang.org/x/sys/windows"
)

// The kernel's pipe has no HTTP authentication. Limit it to the launching
// desktop user and LocalSystem. The service uses the owner of the desktop's
// token file, not a security descriptor supplied by an IPC request.
func configureIPC(cmd *exec.Cmd, endpoint, ownerFile string) error {
	var user string
	if ownerFile == "" {
		u, err := windows.GetCurrentProcessToken().GetTokenUser()
		if err != nil {
			return err
		}
		user = u.User.Sid.String()
	} else {
		sd, err := windows.GetNamedSecurityInfo(ownerFile, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
		if err != nil {
			return err
		}
		sid, _, err := sd.Owner()
		if err != nil {
			return err
		}
		user = sid.String()
	}
	cmd.Env = append(cmd.Env, "LISTEN_NAMEDPIPE_SDDL=D:P(A;;GA;;;SY)(A;;GA;;;"+user+")")
	cmd.Args = append(cmd.Args, "-ext-ctl-pipe", endpoint)
	return nil
}
