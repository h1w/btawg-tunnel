# First real grouped Ext/TCP downlink pair

**Both receipts verified. Neither arm qualified.** This was one seed,
47031 forward and 147031 reverse, 100 ms / 1% independently each way
before attach, with an 8-second send window. Stock ran first. Both
arms used the same exact fixture app and origin, one SOCKS CONNECT,
one AWG peer, and the same private real TUN and NAT topology.

| Arm | Phase | SHA-verified bytes | Elapsed s | Goodput Mbps | Ready RTT ms | Loaded p95 ms | Ping misses |
|---|---|---:|---:|---:|---:|---:|---:|
| Exact stock | verified | 2,720,020 | 8.926599 | 2.438 | 200.671 | 459 | 0/40 |
| Grouped | verified | 1,514,124 | 9.142793 | 1.325 | 1663.314 | 411 | 0/40 |

- Stock receipt SHA-256 `922a80d527e2906df65d6adb6467aefbc2bb7594514b8e4b90eb329ea1fadbe5`
- Grouped receipt SHA-256 `421dc03e6f2b0662dfd05fd7faf4ea9730e8c22fb055ca7d2f3d5b7aab87dab0`

| Arm | c2h delivered / dropped / loss | h2c delivered / dropped / loss |
|---|---|---|
| Stock | 1,794 / 22 / 1.2115% | 2,567 / 27 / 1.0409% |
| Grouped | 2,224 / 29 / 1.2872% | 2,561 / 26 / 1.0050% |

Both shapers drained, both hub engine queue-drop deltas were zero, and
the outer sockets remained attested. The grouped in-gate samples, which
extend through drain, show hub TX/client RX **847/818** datagrams on
lane 0 and **848/818** on lane 1. These are endpoint counter deltas
over slightly different sample intervals. They establish activity on
both actual sockets, not how much application bulk each delivered.

The adapter used two independent bounded domains above stock pinned
padded records with 128 packets and 256 KiB composite-owned payload
per lane per direction (256 packets / 512 KiB per group per direction).
Stock record, TLS and kernel queues are additional. Datagram cap was
2,046 B and existing record packing at most 8 KiB. No ambiguous retry.

Median origin TCP samples during the send window changed from 63 to
32 cwnd segments and 250.607 to 217.455 ms smoothed RTT (15 samples per
arm). These do not identify reorder or startup delay. Matching netem
seeds does not reproduce the packet loss schedule once traffic differs.

## Provenance

Production `de769cf082b5be5c19f4d1a0c6c404a75205870f`. Hub assembly
`7fb1e599c76e6b099a86261326e9b276f031ce23`, client
`34c28a0b0d407ca9e48e4788eeb52c721bd9b101`, scheduler
`1b0213f9aae4103a4f2f2df8841e77a3108274b2`, exact fixture source
`23b9f7d63b64a25008814c8d510dcf1acda15a7b`, launcher `1a8a751`.
Logical raw source `wan50-quality-measure/.omp/grouped-first-exact-47031`.

| Object | SHA-256 |
|---|---|
| Exact stock fixture | `f9100918d81bc9bc7592c8eeaef85e4c33d5013657d25e472f2c9f8243ea2d3d` |
| Grouped fixture | `d0cf4a9d880b495d77be6bc371a60f639cab4cc260a859532c76dafd4177897c` |
| Candidate provenance JSON | `0e51e20bc6441cb4f3421459c331a43d54cbe4b92cf6ae74faeea06a8f6598fb` |
| Private fixture group manifest | `011015bf833dd2f25ae8b2a8ad883e463c6a311fa6a8c04c6bdc8ccc13cbdad1` |

## Next discriminator

Stage identical passive header capture in both arms. Start before
readiness, record that probe and attach separately from the gated
transfer, and match inner TCP byte ranges and ACKs at origin,
hub TUN and client TUN. Compare reordering/late-range delivery with
timing from both existing outer TCP sockets. A header capture cannot
identify the encrypted lane of a specific inner segment without
additional correlation. If reordered delivery dominates and tracks
outer lane stalls, consider one separately authorized bounded
contiguous-chunk scheduler comparison. Do not retry merely to get a
better score.

## Independent socket-counter check

The grouped client's inner TCP `rcv_ooopack` reached 363 by the last
in-window sample and 428 including the drain samples. The grouped origin
reported `reord_seen=243` and `dsack_dups=23`. Those fields were not present
in the corresponding stock inner/origin dumps. These counters establish
observed inner reordering in the grouped arm. They cannot assign specific
segments to lanes or prove that striping caused the goodput change.

A complementary control is the same grouped build, two live authenticated
sockets and the same readiness phase in both arms. Switch only the
experiment's local scheduling policy before starting the application
connection, and compare the current round-robin policy with a lane-0 pin.
The pinned arm is diagnostic only and never qualifies as two-lane
delivery. There is no new wire field or extra warmup in the comparison.
