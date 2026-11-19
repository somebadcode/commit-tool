/*
 * SPDX-License-Identifier: EUPL-1.2
 * SPDX-License-Name: European Union Public License 1.2
 *
 * See the NOTICE and LICENSE files in the repository root for attribution and full license details.
 */

package bindings

import (
	"time"
)

func ParseTime(layout string) func(string) (time.Time, error) {
	return func(s string) (time.Time, error) {
		t, err := time.Parse(layout, s)
		return t, err
	}
}
