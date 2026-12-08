// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file is not part of upstream Go. It belongs to the fork at
// github.com/mahdihagh80/go, which the LiveKit server images are built with.
//
// Work moved out of the GC's sweep-termination stop-the-world pause. Unlike the
// knobs in lkgctune.go this is not configurable: it is always on.

package runtime

// lkClearSudogCache drops the central sudog free list. gcStart calls it once per
// GC cycle, just before it stops the world.
//
// Stock Go does this in clearpools, with the world stopped: it walks the list and
// clears every next pointer, so that a stale reference to one entry cannot keep
// the entries behind it alive. The entries are scattered over the heap, so each
// step is a cache and TLB miss, and one thread does it while every P waits. On a
// LiveKit node with about 5,000 participants per process the list held several
// thousand entries at a typical GC and the walk took 2 ms on average and up to
// 9 ms, half of the pause and nearly all of its variation.
//
// The list does not need the world stopped: sched.sudoglock protects it, and
// once the head is detached no other thread can reach the entries. So this
// detaches the list under the lock and unlinks it after releasing the lock,
// while the other Ps keep running. clearpools no longer walks the list.
//
// The entries are unreachable before marking starts, so the cycle that is
// starting frees them, as in stock Go. Sudogs that overflow to the central list
// between this call and the stop stay on it: this cycle marks them, and they are
// either reused or dropped by the next cycle's call. A non-empty central list
// during a GC cycle is nothing new, since Ps push to it during the mark phase.
//
// The caller holds gcsema and worldsema and the GC phase is _GCoff, so no other
// GC cycle or stop-the-world can start while this runs, and the write barrier is
// off. Every entry was either marked by the previous cycle or allocated after
// it, so a sweep that is still finishing cannot free an entry under the walk.
func lkClearSudogCache() {
	lock(&sched.sudoglock)
	sg := sched.sudogcache
	sched.sudogcache = nil
	unlock(&sched.sudoglock)

	for sg != nil {
		next := sg.next
		sg.next = nil
		sg = next
	}
}
