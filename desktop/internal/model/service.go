// SPDX-License-Identifier: AGPL-3.0-only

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
