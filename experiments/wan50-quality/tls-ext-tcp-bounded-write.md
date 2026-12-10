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
