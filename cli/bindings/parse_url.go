/*
 * SPDX-License-Identifier: EUPL-1.2
 * SPDX-License-Name: European Union Public License 1.2
 *
 * See the NOTICE and LICENSE files in the repository root for attribution and full license details.
 */

package bindings

import (
	"net/url"
)

func ParseURL[T URL](s string) (T, error) {
	var v T

	u, err := url.Parse(s)
	if err != nil {
		return v, err
	}

	switch p := any(&v).(type) {
	case *url.URL:
		*p = *u
	case **url.URL:
		*p = u
	}

	return v, nil
}
