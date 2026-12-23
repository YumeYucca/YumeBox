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

package model

// ServiceStatus reports the platform privileged kernel service installed and
// managed by YumeBox. TUN mode runs the kernel through this service so the
// user does not have to start the whole desktop app as administrator/root.
type ServiceStatus struct {
	Supported bool
	Installed bool
	Running   bool
	// The OS can report Running even when this user cannot use the service.
	NeedsRepair bool
	Detail      string
}

// Ready reports whether the kernel service can accept privileged launches.
func (s ServiceStatus) Ready() bool {
	return s.Supported && s.Installed && s.Running && !s.NeedsRepair
}
