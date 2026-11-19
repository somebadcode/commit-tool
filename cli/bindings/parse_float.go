/*
 * SPDX-License-Identifier: EUPL-1.2
 * SPDX-License-Name: European Union Public License 1.2
 *
 * See the NOTICE and LICENSE files in the repository root for attribution and full license details.
 */

package bindings

import (
	"strconv"
	"unsafe"
)

func ParseFloat[T Float](s string) (T, error) {
	bits := int(unsafe.Sizeof(*new(T))) * 8

	v, err := strconv.ParseFloat(s, bits)

	return T(v), err
}
