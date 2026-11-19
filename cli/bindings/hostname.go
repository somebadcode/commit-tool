/*
 * SPDX-License-Identifier: EUPL-1.2
 * SPDX-License-Name: European Union Public License 1.2
 *
 * See the NOTICE and LICENSE files in the repository root for attribution and full license details.
 */

package bindings

import (
	"strings"
)

func isValidHostname(hostname string) bool {
	hostname = strings.TrimSuffix(hostname, ".")

	if !(len(hostname) >= 1 && len(hostname) <= 253) {
		return false
	}

	var lastLabel string

	for label := range strings.SplitSeq(hostname, ".") {
		lastLabel = label

		if !(len(label) >= 1 && len(label) <= 63) {
			return false
		}

		if strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}

		invalid := strings.ContainsFunc(label, func(r rune) bool {
			return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-')
		})

		if invalid {
			return false
		}
	}

	hasNonDigit := strings.ContainsFunc(lastLabel, func(r rune) bool {
		return r < '0' || r > '9'
	})

	return hasNonDigit
}
