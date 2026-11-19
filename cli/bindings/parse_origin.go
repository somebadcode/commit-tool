/*
 * SPDX-License-Identifier: EUPL-1.2
 * SPDX-License-Name: European Union Public License 1.2
 *
 * See the NOTICE and LICENSE files in the repository root for attribution and full license details.
 */

package bindings

import (
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

func ParseOrigin(s string) (string, error) {
	s = strings.ToLower(s)

	scheme, after, ok := strings.Cut(s, "://")
	if !ok {
		return "", &InvalidOriginError{Origin: s}
	}

	host, port, err := net.SplitHostPort(after)
	if err != nil {
		return "", &InvalidOriginError{Origin: s, err: err}
	}

	_, err = strconv.ParseUint(port, 10, 16)
	if err != nil {
		return "", &InvalidOriginError{Origin: s, err: err}
	}

	if strings.HasPrefix(host, "[") {
		var addr netip.Addr

		addr, err = netip.ParseAddr(host)
		if err != nil {
			return "", &InvalidOriginError{Origin: s, err: err}
		}

		if !addr.Is6() {
			return "", &InvalidOriginError{Origin: s, err: errors.New("invalid host address")}
		}
	} else {
		_, err = netip.ParseAddr(host)
		if err != nil && !isValidHostname(host) {
			return "", &InvalidOriginError{Origin: s, err: err}
		}
	}

	if scheme != "http" && scheme != "https" {
		return "", &InvalidOriginError{Origin: s, err: errors.New("invalid scheme, expected http or https")}
	}

	return s, nil
}
