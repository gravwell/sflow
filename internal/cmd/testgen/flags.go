/*************************************************************************
 * Copyright 2026 Gravwell, Inc. All rights reserved.
 * Contact: <legal@gravwell.io>
 *
 * This software may be modified and distributed under the terms of the
 * BSD 2-clause license. See the LICENSE file for details.
 **************************************************************************/

package main

import "flag"

var (
	port         int
	datagramSize int
	testsDir     string
	force        bool
)

func init() {
	flag.IntVar(&port, "port", 6343, "UDP port to listen on for sFlow packets")
	flag.IntVar(&datagramSize, "datagram-size", 2048, "Maximum datagram size in bytes")
	flag.StringVar(&testsDir, "tests-dir", "./tests", "Directory to save test files")
	flag.BoolVar(&force, "force", true, "override test file if already present")
}
