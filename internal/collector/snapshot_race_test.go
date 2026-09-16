// Copyright 2026 Optiqor contributors
// SPDX-License-Identifier: Apache-2.0

package collector

import (
	"sync"
	"testing"

	"github.com/optiqor/kerno/internal/bpf"
)

func makeTCPEvent(comm string, sport, dport uint16, typ bpf.TCPEventType, rttUs uint32) *bpf.TCPEvent {
	e := &bpf.TCPEvent{
		SAddr:     0x0100007F,
		DAddr:     0x0200007F,
		SPort:     sport,
		DPort:     dport,
		EventType: typ,
		RTTUs:     rttUs,
	}
	copy(e.Comm[:], comm)
	return e
}

func makeSchedEvent(comm string, pid uint32, delayNs uint64) *bpf.SchedEvent {
	e := &bpf.SchedEvent{
		RunqDelayNs: delayNs,
		PID:         pid,
	}
	copy(e.Comm[:], comm)
	return e
}

func makeFDEvent(comm string, pid uint32, op bpf.FDOp) *bpf.FDEvent {
	e := &bpf.FDEvent{
		PID: pid,
		Op:  op,
	}
	copy(e.Comm[:], comm)
	return e
}

func TestTCPSnapshotConcurrentRecord(t *testing.T) {
	c := NewTCPCollector(newSilentLogger(), nil)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				c.record(makeTCPEvent("app", uint16(1000+w), 80, bpf.TCPEventRetransmit, 100))
			}
		}(w)
	}
	for i := 0; i < 50; i++ {
		_ = c.Snapshot()
	}
	wg.Wait()
}

func TestSchedSnapshotConcurrentRecord(t *testing.T) {
	c := NewSchedCollector(newSilentLogger(), nil)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				c.record(makeSchedEvent("app", uint32(100+w), 1000))
			}
		}(w)
	}
	for i := 0; i < 50; i++ {
		_ = c.Snapshot()
	}
	wg.Wait()
}

func TestFDSnapshotConcurrentRecord(t *testing.T) {
	c := NewFDCollector(newSilentLogger(), nil)
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				c.record(makeFDEvent("app", uint32(100+w), bpf.FDOpOpen))
			}
		}(w)
	}
	for i := 0; i < 50; i++ {
		_ = c.Snapshot()
	}
	wg.Wait()
}
