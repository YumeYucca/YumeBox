// SPDX-License-Identifier: AGPL-3.0-only
package connection

import "github.com/YumeYucca/YumeBox/internal/model"

type Record = model.Record

func Filter(records []Record, query string) []Record { return model.Filter(records, query) }
