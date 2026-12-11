# TLS Ext/TCP bounded-write diagnostic

One matched downlink diagnostic at 200 ms RTT and 1% independently
injected packet loss in each direction, seeds 47031/147031. Both arms
used the same reviewed hub binary and stock client, origin and app from
production ancestry `de769cf`. Each used one real SOCKS flow and the
same cold eight-second send window. The policy was attested before
SOCKS CONNECT and before the send gate, on one stable outer socket
pair. Both arms used the same maximum four-entry nonblocking drain.
Only call granularity differed. `packet` wrote whole IP packets one at
a time, and `coalesce` wrote the same kind of ready groups in FIFO order.

| Policy | SHA-verified bytes | Elapsed s | Goodput Mbps | Loaded p95 / max ms | Loaded replies | Ready RTT ms |
|---|---:|---:|---:|---:|:---:|---:|
| Packet writes | 4,619,736 | 9.088776 | 4.066 | 510 / 603 | 40/40 | 201.741 |
| Bounded coalescing | 3,906,268 | 9.380763 | 3.331 | 636 / 708 | 40/40 | 200.551 |

Both arms exercised the shared ready drain, with 1,147 and 1,015
multi-packet reads. Complete encrypted TLS records went from 3,807 to
1,146, or **864.1 → 307.6 per verified MiB**. Carrier calls per verified
MiB went from 864.1 to 710.8. No partial or unparsed ciphertext writes
were reported. Record and call counters cover the established session
lifetime. The denominators are verified file bytes, not wire bytes.

Sampled hub TCP `notsent` p95 rose from 72,786 B to 182,830 B, with
15 samples per arm; the retransmitted byte delta was 40,212 → 32,414 B
over the sampled span. This is neither packet-level dwell nor a direct
measurement of causality. Both arms reported zero hub engine queue
drops and no socket changes. The observed c2h/h2c netem drop rates were
1.2962/0.9117% and 1.4305/0.9991%. A shared seed is not the same loss
sequence across differing packet schedules.

**Do not advance.** The coalescer materially changed the intended
record granularity, but verified goodput fell 18% and loaded p95 rose
126 ms. This rejects the tested writer optimization for the current
joint objective; it does not prove which downstream stage caused the
regression or that write granularity is irrelevant under all paths.

Source `wan50-tls-bounded-write-lab`, candidate source `fa16ee1`, guarded
launcher `7dc9006`, result `tls-bounded-write-pair-47031`. Reviewed
fixture SHA-256 `7cdd445fb321678ad89ade0d6998201e7ad13d0384545ed824d7469782271b96`.
Pair-results SHA-256 `4cadf70b515d88b362d70a8fe650bea08bd52491ff681159aa06c71d37098852`.

## Independent TLS release component

`wan50-tls-independent-release-lab` commit `e91035f` holds a bulk TLS
record before ciphertext reaches its carrier. Two packets from a
different generic TCP five-tuple travel through a separate authenticated
TLS stream and arrive in order while the original is held. The proof
checks byte integrity, distinct enrolled TLS sessions, stale/foreign
lane rejection and teardown when either lane fails. It uses stock Ext
or Req framing and packet decoding in memory for all four TLS mode
selections. It does not exercise the underlying TCP/uTP sockets, real
TUN or SOCKS, or any WAN impairment.

The current hub owns one TLS session per mode/address entry and the
client one active TLS session per TUN. A second connection is not an
independent delivery domain in the current production ownership model.
The next integration must establish generation-bound grouped ownership
and independent authenticated streams while retaining the existing
packet path. The source and ownership integration map is `c97eece` in
the same lab branch. The in-memory result does not improve the speed of one
bulk stream or qualify any matrix row.

Hub increment `728a2f1` stages the exact stock accept and router paths
with an archive-only paired owner. Two pinned sessions are required
before it publishes one stock engine route. The bounded-memory tests
also keep a TUN write pending during retirement and verify that primary
and reverse routes are fenced before that write drains. They establish
neither a kernel TUN write deadline nor any performance improvement.
The paired client owner, fixture hooks and live measurement remain
separate work.

Client and fixture revision `b052640` stages two exact private stock
Ext/TCP connections, both with the existing TLS pins, under one active
foreground TUN owner. Both directions use the same staged stock flow
key. Fixture opt-in is explicit and invalid or incomplete pairs have
no singleton fallback. The offline client and server race suites and
fixture compilation passed. The fixture has not been run on real
TCP/TUN. Its first real paired-versus-single run would compare compound
architectures and must keep the original SOCKS stream, readiness, loss
profile, application receipt and loaded latency probes unchanged.

The exact `b052640` offline fixture artifact has binary SHA-256
`41d5407822e8a53347bff2db54fc610806c2d69d7bb2344bfca4135e82a2d46d`
and manifest SHA-256
`cecf5c4c4eaec3e1c399ecd19ac3377f4397d0424b9530c2ec63b2159dda2f86`.
Both endpoint race suites and fixture preflight passed. Internal
per-lane queue telemetry is not included in this binary. A real pair
can still measure receipt goodput and loaded p95 with authenticated
readiness and observed socket activity; report unavailable internal
counters separately and do not infer isolation if one lane is idle.

## First real single-session versus paired TLS run

Launcher `059a23a` used the exact same `b052640` fixture executable
for hub and client in both arms. Only the paired arm opted in to two
authenticated sessions. Both arms used the original SOCKS5/TUN/NAT
download, an 8 s send window and cold netem at 100 ms / 1% in each
direction before the first outer SYN (seeds `47031` and `147031`).
The goodput column divides verified payload by measured transfer time,
including drain. Each arm's own SHA receipt passed.

| Arm | Verified bytes | Goodput, Mbit/s | Ready RTT, ms | Loaded p95 / max, ms | Replies | Hub engine queue drops |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Single session | 4,080,772 | 3.645 | 200.708 | 489 / 600 | 40/40 | 0 |
| Two sessions | 391,732 | 0.334 | 202.676 | 607 / 646 | 40/40 | 35 |

All original carrier sockets stayed present and unchanged. Both netem
queues drained. Observed netem drops were 31/2296 and 34/3478 in
the single arm, and 7/407 and 6/414 in the paired arm, oriented
client-to-hub and hub-to-client. Non-netem qdisc drop deltas were zero.
During the paired arm the hub's sampled TCP transmit deltas were
312,310 and 4,958 bytes. Both lanes were active but the split was
highly skewed. These encrypted-socket counts do not identify which
plaintext flowed on each lane and do not prove independent release.

The paired hub has a four-packet TX queue per lane with drop-on-full.
The aggregate hub counter is consistent with queue pressure, but the
binary cannot identify the lane, packet or enqueue site for each drop.
Flow affinity also keeps one bulk flow on one lane. This comparison
changes architecture and socket count together. It rejects this
candidate as a performance improvement for the tested row, without
isolating queue size or proving that flow isolation cannot help.
There was one seed and one direction, so neither arm qualifies.
Raw `pair-results.json` SHA-256 was
`a43563177c9f3232c63c8aa988cef316a0c1a94bb95a7816874c2d2c19e726ed`.

## Queue drop attribution witness

Staged revision `470974b` preserves the four-slot hub queues and
separately counts per-lane queue-full drops and the stock dispatch and
injection drop sites. It emits one generation-scoped aggregate at
whole-hub close. Queue age stops at dequeue, and write success is
local, not delivery. This is diagnostic instrumentation only.

The focused race replay blocks a writer with one packet in flight,
then offers eight more packets from the same flow. The stock engine
absorbs all eight. The paired four-slot queue writes four and drops
four. A test-only eight-slot sensitivity absorbs that specific burst.
Another replay hits both stock router drop sites without recording
any lane-full drops. The staged package race and fixture tests pass.
This establishes a mechanism for short bursts under a stalled writer,
not the source of the earlier run's 35 aggregate drops or the cause of
its full regression. Attribute drops in a real measured transfer before
screening a queue-size change.

## Live four-slot drop attribution

The single instrumented `2e2c2e8` run used the exact 470974b witness
with the queue sizes unchanged, original SOCKS5/TUN/NAT, the same
8 s down window and the same pre-attach 200 ms RTT / 1% impairment
and seeds. This was an attribution run, not a simultaneous comparison
with the prior non-instrumented baseline.

The SHA receipt verified 423,660 bytes in 9.706822 s (**0.349 Mbps**).
Loaded ping p95/max were **207/209 ms**, 40/40 replies. All original
sockets stayed stable, the netem queues drained, and other qdisc drops
were zero. Configured netem loss produced 6/434 and 6/436 drops.

| Lifetime counter | Lane 0 | Lane 1 |
| --- | ---: | ---: |
| Admitted and locally written | 41 | 351 |
| Full-queue drops | 0 | 35 |
| Max enqueue-to-dequeue time | 0.149 ms | 3.153 ms |
| Buffered packets after close | 0 | 0 |

Stock router dispatch-full and injection-full counters were both zero.
The router aggregate rose from 0 to 35 over the same lifetime, and the
35 lane-1 drops account for all of it. Lane 1 also carried 365,698 of
the 370,790 hub TCP transmit bytes seen in sampled window deltas. The
queue dropped 35 of 386 attempted admissions on that lane, about 9.1%.
The counters cover publication through close, not only the load gate.
They prove an additional local drop source on this run. They do not
prove that eliminating these drops will recover bulk goodput or keep
the latency low once bulk throughput rises. The differing flow/socket
activity and instrumentation do not support claiming a latency win
over the earlier 607 ms paired result.

Next compare four versus eight slots in the same instrumented binary
as a bounded diagnostic, with both flow placement and loaded p95 visible.
Do not treat this transcript as a qualifying run or change production
defaults. Raw result SHA-256
`e48f70ab2b4085d4fa4ff94a8da391373dbd49412a44a5765f67b8b0b9ebdbcb`,
evidence-list SHA-256
`f86fc3038189b3443235b013ca47de9db7b851251a69c2af22bd082c66873e9b`.

## Four versus eight slots in one binary

The single cold down pair at `b949560` used one exact queue-selector
fixture (`13bd120`, SHA-256
`5d4cf14dacc43bb33839f6f414e107d802748ead3aa206373d09ff259c824c35`).
Only the selected hub queue size changed. Client capacity, stock app
and origin, auth, seed, 8 s send window and pre-attach impairment were
unchanged. Startup and close independently attested the capacities.

| Slots per hub lane | SHA goodput, Mbps | Loaded p95 / max, ms | Replies | Hub lane-full drops | Max queue age on active lane |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 4 | 0.387 | 601 / 602 | 39/40 | 23 of 411 | 0.144 ms |
| 8 | 0.735 | 419 / 570 | 40/40 | 14 of 732 | 0.111 ms |

Both receipts verified, netem drained, TCP identities stayed stable,
and non-netem qdiscs and other router drop sites reported zero. The
natural hash selected lane 0 in the four-slot arm and lane 1 in the
eight-slot arm. The other lane saw no TCP byte activity in the sampled
window of either arm. Read these as two real measured runs, not a pure
queue-capacity effect or evidence of independent bulk release. The
best observed result is still below 1 Mbps and exceeds the latency
gate. Do not advance queue depth alone. The extra lossy handoff and
the concentration of a single flow on one ordered connection remain
separate design constraints. Raw pair SHA-256
`7ba5183979c39a14e1c57f6766c6a6d9f6a822a722d0f02bacadd084729c2ef9`,
sealed evidence-list SHA-256
`9095e7f2c1ad6a7fc9e249126192e4363c8f2b39325d66fe3691d7c6a0fa9f80`.

## Offline same-flow dispatcher witness

`12cdb6f` replaces the second FIFO in the controlled model with one
stock-sized 256-packet budget including pending and in-flight writes.
The comparison uses genuine mutually pinned TLS and Ext framing over
memory lanes. With the first ciphertext write held, fixed affinity
delivers none of the next packets. The bounded ready-lane variant
delivers the next two complete IP packets from the **same TCP flow**
byte-for-byte, then holds the fourth at the local overtaking bound.
Releasing the held writer delivers the original once. Retiring it
instead fences the late record and reclaims the budget when its writer
finishes. Staged race checks pass with no live sockets.

This changes neither the real router nor TCP release semantics yet.
The existing paired receiver also enforces fixed affinity, so both
authenticated endpoints would need to opt in to an explicit scoped
lab mode to allow the eligible complete packet on either lane. Early
IP delivery is not early in-order TCP application data. A real A/B
must keep the same queue budget in both arms and demonstrate benefit
without extra local drops or regressions on mixed flows.

Revision `5ba13a6` stages the actual stock TLS downlink router handoff.
It transfers the original router packet once, keeps pending and active
writes under the same 256-packet budget, and rechecks the live route
before starting a write. Fixed-affinity and ready-lane modes share
that budget. The staged endpoint race tests cover another flow passing
a held flow, exact buffer ownership, revoked routes, and retirement
after a short or ambiguous write. The compiled lab artifact SHA-256 is
`08fe9ac201110a6ae9fbb982c08d6c119e45564d15347b8908a0105793e5020a`.
That artifact and those tests do not establish live performance. A
separate paired runner must show both authenticated lanes and the actual
gate-bound work before the effect can be measured.

## First live fixed-versus-ready dispatcher pair

`bb16a2b` used the same `5ba13a6` fixture in both arms. One stock
SOCKS5/TUN/NAT downlink ran at 200 ms RTT and 1% independently in
each direction before attach, seeds 47031/147031, 8-second send
window. Only the staged downstream dispatcher strategy changed.
Uplink affinity, authentication, traffic, and the original shared
256-packet budget per group were unchanged.

| Policy | Verified bytes | Goodput | Loaded p95 / max | Hub queue drops | Peak owned packets |
| --- | ---: | ---: | ---: | ---: | ---: |
| Fixed affinity | 3,252,972 | 2.817 Mbps | 602 / 646 ms | 0 | 98 |
| Ready lane | 5,121,972 | 4.339 Mbps | 424 / 453 ms | 0 | 180 |

Both runs had 40/40 replies, stable carriers, drained netem and
no other measured qdisc drops. Every admitted packet credit was
reclaimed. The fixed arm's sampled hub TCP TX was 5,360/2,766,684 B
on lanes 0/1, versus 2,151,036/2,137,854 B for ready. Local overtakes
were 0 versus 2, the configured bound. Hub maximum queue age was
3.967 versus 10.003 ms, and max local writer hold was 2.028 versus
8.227 ms. These are local grouped counters for publication through
close, not WAN reordering or a mapping of any specific encrypted
byte to flow progress. The SHA receipts establish real app goodput.

The single pair showed higher verified delivery and lower loaded
p95 with balanced lane use and no extra drops. Neither arm approaches
the joint target. Do not equate this with validated bidirectional
isolation, promote it, or compare it as a matched control to the
earlier FIFO arm. Raw pair SHA-256
`18c9f82dff09efe7f3416d61917f7066c9ef09f74d856b147a52c287c15356d0`,
evidence-list SHA-256
`cc0da175e87d9afe4acafb0434382ce966f21e5424fc985f59a01ee5a4b84e97`.
