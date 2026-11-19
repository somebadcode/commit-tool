/*
 * SPDX-License-Identifier: EUPL-1.2
 * SPDX-License-Name: European Union Public License 1.2
 *
 * See the NOTICE and LICENSE files in the repository root for attribution and full license details.
 */

package bindings

func ParseText[T any, PT TextUnmarshaler[T]](s string) (T, error) {
	var v T
	err := PT(&v).UnmarshalText([]byte(s))
	if err != nil {
		return v, err
	}

	return v, nil
}
