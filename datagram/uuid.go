/*************************************************************************
 * Copyright 2026 Gravwell, Inc. All rights reserved.
 * Contact: <legal@gravwell.io>
 *
 * This software may be modified and distributed under the terms of the
 * BSD 2-clause license. See the LICENSE file for details.
 **************************************************************************/

package datagram

import (
	"fmt"
	"strings"
)

// SFlowUUID is a fixed 16-byte UUID per RFC 4122.
// The sFlow spec (https://sflow.org/sflow_host.txt) notates this as "opaque uuid<16>"
// but both host-sflow and sflowtool treat it as a fixed array with no length prefix.
// See:
//
// - https://github.com/sflow/host-sflow/blob/master/src/AIX/readHidCounters.c#L43
//
// - https://github.com/sflow/sflowtool/blob/master/src/sflowtool.c#L4586
type SFlowUUID [16]byte

// String returns the UUID in the standard RFC 4122 text format:
// xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx (8-4-4-4-12 hex characters).
// See https://datatracker.ietf.org/doc/html/rfc4122
func (sui SFlowUUID) String() string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "%08x", sui[:4])
	sb.WriteByte('-')
	fmt.Fprintf(&sb, "%04x", sui[4:6])
	sb.WriteByte('-')
	fmt.Fprintf(&sb, "%04x", sui[6:8])
	sb.WriteByte('-')
	fmt.Fprintf(&sb, "%04x", sui[8:10])
	sb.WriteByte('-')
	fmt.Fprintf(&sb, "%012x", sui[10:16])

	return sb.String()
}
