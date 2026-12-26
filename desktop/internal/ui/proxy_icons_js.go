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
	"net/http"
	"time"

	"github.com/egoist/mygo/ui/netimage"
)

// A subscription can supply its own icon URLs. Never attach LuCI cookies,
// even when the icon happens to be on the dashboard's origin.
type browserIconTransport struct{}

func (browserIconTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("js.fetch:credentials", "omit")
	return http.DefaultTransport.RoundTrip(req)
}

func init() {
	netimage.SetClient(&http.Client{Transport: browserIconTransport{}, Timeout: 10 * time.Second})
}
