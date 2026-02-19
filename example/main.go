/*************************************************************************
 * Copyright 2026 Gravwell, Inc. All rights reserved.
 * Contact: <legal@gravwell.io>
 *
 * This software may be modified and distributed under the terms of the
 * BSD 2-clause license. See the LICENSE file for details.
 **************************************************************************/

package main

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gravwell/sflow"
	"github.com/gravwell/sflow/datagram"
)

const (
	Port       = 6343
	BufferSize = 2048
)

func main() {
	addr := fmt.Sprintf(":%d", Port)
	udpAddr, err := net.ResolveUDPAddr("udp", addr)

	if err != nil {
		log.Fatalf("Failed to resolve UDP address: %v", err)
	}

	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		log.Fatalf("Failed to listen on UDP port %d: %v", Port, err)
	}
	defer conn.Close()

	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)
	buffer := make([]byte, BufferSize)
	packetCount := 0
	successCount := 0
	failCount := 0

	for {
		select {
		case <-stopChan:
			log.Printf("\nCollection complete: %d total packets, %d decoded successfully, %d failed",
				packetCount, successCount, failCount)
			log.Println("\nReceived interrupt signal, shutting down...")
			return
		default:
			conn.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
			n, remoteAddr, err := conn.ReadFromUDP(buffer)
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				log.Printf("Error reading from UDP: %v", err)
				continue
			}

			packetCount++
			packetData := make([]byte, n)
			copy(packetData, buffer[:n])

			decoder := sflow.NewDecoder(bytes.NewReader(packetData))
			dgram, err := decoder.Decode()

			if err != nil {
				failCount++
				log.Printf("[FAIL] Packet #%d from %s: decode error: %v", packetCount, remoteAddr, err)
			} else {
				successCount++
				log.Printf("[OK] Packet #%d from %s: Version:%d IPVersion:%d AgentIP:%s SubAgentID:%d SequenceNumber:%d Uptime:%d SamplesCount:%d",
					packetCount, remoteAddr, dgram.Version, dgram.IPVersion, dgram.AgentIP, dgram.SubAgentID, dgram.SequenceNumber, dgram.Uptime, dgram.SamplesCount)
				for i, sample := range dgram.Samples {
					var records []datagram.Record
					switch s := sample.(type) {
					case *datagram.FlowSample:
						log.Printf("  Sample[%d] FlowSample: Format:%d Length:%d SequenceNum:%d SFlowDataSource:%d SamplingRate:%d SamplePool:%d Drops:%d Input:%d Output:%d RecordCount:%d",
							i, s.Format, s.Length, s.SequenceNum, s.SFlowDataSource, s.SamplingRate, s.SamplePool, s.Drops, s.Input, s.Output, len(s.Records))
						records = s.Records
					case *datagram.FlowSampleExpanded:
						log.Printf("  Sample[%d] FlowSampleExpanded: Format:%d Length:%d SequenceNum:%d SourceIDType:%d SourceIDIndex:%d SamplingRate:%d SamplePool:%d Drops:%d Input:{%d %d} Output:{%d %d} RecordCount:%d",
							i, s.Format, s.Length, s.SequenceNum, s.SourceIDType, s.SourceIDIndex, s.SamplingRate, s.SamplePool, s.Drops, s.Input.Format, s.Input.Value, s.Output.Format, s.Output.Value, len(s.Records))
						records = s.Records
					case *datagram.CounterSample:
						log.Printf("  Sample[%d] CounterSample: Format:%d Length:%d SequenceNum:%d SFlowDataSource:%d RecordCount:%d",
							i, s.Format, s.Length, s.SequenceNum, s.SFlowDataSource, len(s.Records))
						records = s.Records
					case *datagram.CounterSampleExpanded:
						log.Printf("  Sample[%d] CounterSampleExpanded: Format:%d Length:%d SequenceNum:%d SourceIDType:%d SourceIDIndex:%d RecordCount:%d",
							i, s.Format, s.Length, s.SequenceNum, s.SourceIDType, s.SourceIDIndex, len(s.Records))
						records = s.Records
					case *datagram.DiscardedPacket:
						log.Printf("  Sample[%d] DiscardedPacket: Format:%d Length:%d SequenceNum:%d SourceIDType:%d SourceIDIndex:%d Drops:%d Input:%d Output:%d DiscardReason:%d RecordCount:%d",
							i, s.Format, s.Length, s.SequenceNum, s.SourceIDType, s.SourceIDIndex, s.Drops, s.Input, s.Output, s.DiscardReason, len(s.Records))
						records = s.Records
					case *datagram.UnknownSample:
						log.Printf("    Unknown sample format: %d", s.Format)
					default:
						log.Printf("    Unexpected sample type %T — please open an issue at https://github.com/gravwell/sflow", sample)
					}
					for j, record := range records {
						log.Printf("    Record[%d] %T: %+v", j, record, record)
					}
				}
			}
		}
	}
}
