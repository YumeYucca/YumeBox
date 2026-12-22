// SPDX-License-Identifier: AGPL-3.0-only

package model

import "encoding/json"

type Provider struct {
	Name, Kind, VehicleType, UpdatedAt, Behavior, Format string
	Proxies                                              []json.RawMessage
	RuleCount                                            int
}
