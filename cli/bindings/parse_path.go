/*
 * SPDX-License-Identifier: EUPL-1.2
 * SPDX-License-Name: European Union Public License 1.2
 *
 * See the NOTICE and LICENSE files in the repository root for attribution and full license details.
 */

package bindings

import (
	"io/fs"
	"path/filepath"
)

func ParsePath(s string) (path string, err error) {
	if s == "" {
		return "", &fs.PathError{
			Op:   "parse",
			Path: s,
			Err:  fs.ErrInvalid,
		}
	}

	return filepath.Clean(s), nil
}
