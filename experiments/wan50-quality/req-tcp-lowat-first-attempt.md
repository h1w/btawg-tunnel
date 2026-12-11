# AWG Req/TCP accepted-socket LOWAT diagnostic

**Invalid comparison.** The 64 KiB hub arm produced a verified receipt.
The stock arm stopped before attach and never started SOCKS traffic.
Do not compare the capped arm to the historical stock matrix or treat
the absent stock receipt as zero throughput.

The one attempted pair used the same staged hub binary in both arms,
the exact stock client, origin and app from production `de769cf`, one
SOCKS flow, fixed eight-second gate and combined WAN impairment
(100 ms and 1% independently each way, seeds 47031/147031). No kernel
option other than the one socket's TCP_NOTSENT_LOWAT was intentionally
changed between the arms.

- **Stock, no option set**. The kernel reported raw 4,294,967,295 for
  TCP_NOTSENT_LOWAT on the accepted socket. The guard incorrectly
  required zero and stopped attach. No receipt or loaded RTT exists.
- **Hub cap**. Raw LOWAT readback 65,536 on the matching accepted hub
  socket. The app verified 2,058,128 B in 8.951532 s (**1.839 Mbps**).
  Loaded ping p95/max were **575/783 ms**, 40/40 replies. Across 15 hub
  window samples the `notsent` p95 was 59,368 B and retransmitted bytes
  increased by 17,688 over the sampled span. The bounded credit-wait
  logger reported no events meeting its 1 ms threshold on this arm.
  Without stock observations, this does not establish a cap effect or
  exclude credit limits on other runs. Samples are not packet dwell.

An independent loopback-only check reproduced the readback difference
inside a fresh namespace with the unlimited namespace default. Plain
TCP listener/accepted socket returned 0/0. A Linux MPTCP listener and
plain TCP peer returned 0/4,294,967,295 on listener/accepted socket.
An unbound socket test did not cover that production socket path.
The stock arm must keep setting no option and verify its actual
accepted socket's unlimited readback and stock namespace default.

Source `wan50-req-lowat-lab`, guarded launcher `6820d88`, artifact
`req-lowat-pair-47031-6820d88`. The staged hub fixture SHA-256 was
`752e7402fa7fb73db0f559ab6e0249372d2f73fd4a7cb3d0b11f305f57cb6dde`.
Source pair-results SHA-256
`c3f26b8177dfa8b63c7332cfb2f4de9c8fbb37c5ddf64c7a79ac2c41f5901a81`.

## Corrected same-binary pair

`be81e5a` attests both unlimited accepted stock encodings without
issuing `setsockopt` in the control arm. It rereads the unlimited
namespace default and still requires 65,536 on the capped arm. The
actual corrected stock socket reported 4,294,967,295. Both arms
verified, using the same schema-3 hub binary and otherwise the same
8-second, 200 ms/1% AWG Req/TCP download procedure as above.

| Accepted hub policy | SHA-verified bytes | Elapsed s | Goodput Mbps | Loaded p95 / max ms | Loaded replies | Ready RTT ms |
|---|---:|---:|---:|---:|---:|---:|
| Stock unlimited | 2,835,452 | 9.438652 | 2.403 | 603 / 670 | 40/40 | 200.872 |
| 64 KiB LOWAT | 3,023,336 | 9.631152 | 2.511 | 605 / 626 | 40/40 | 200.737 |

The cap did not lower sampled hub `notsent` p95 (42,143 → 50,030 B,
15 samples per arm), and sampled hub retransmitted-byte delta was
26,346 → 30,320 B. The hub marker reported three completed empty-credit
waits of at least 1 ms that overlapped the send window in each arm,
about 24.7 → 33.5 ms total after clipping to the gate. There was no
reported event-budget clipping. This instrument does not measure waits
below 1 ms or the origin of delayed credits. The observed c2h/h2c drop
percentages were 1.1302/0.8931 and 1.1398/0.8684 respectively.

**Do not advance the cap.** It did not improve loaded p95 or reduce
the measured queue tail. The queueing mechanism was not successfully
isolated, so this is not a general falsification of sender queueing.
It also does not support tuning credit limits as the first response to
this run's stall. Neither arm approaches qualification.

Source `wan50-req-lowat-lab`, `be81e5a`, `req-lowat-pair-47031-be81e5a`.
Reviewed fixture SHA-256
`ad5e32425df6050a9dbd887242f0e5ae1ee8711e9f822e2048b5f7e949366b6f`.
Pair-results SHA-256
`be011ddc7c80da9c9a121bb6401f53363bc663af4a9ae1f4758c5e4e995b8679`.

## Stock delay-only versus combined profile

The passive observer `2a272db` kept the exact stock `de769cf` fixture
(`f9100918`), one original real SOCKS/TUN/NAT AWG Req/TCP download,
and the 8-second cold send gate. In both runs, 100 ms delay per
direction was applied before attach. The second run also had 1% loss
independently in each direction, seeds 47031/147031. No production
socket or framing changes were applied.

| WAN profile | Verified bytes | Goodput, Mbps | Loaded p95, ms | Replies |
| --- | ---: | ---: | ---: | ---: |
| 200 ms, no added loss | 21,266,504 | 19.852 | 226 | 40/40 |
| 200 ms, 1% loss each way | 2,244,784 | 1.946 | 556 | 40/40 |

Both SHA receipts verified and both netem queues drained. The original
attribution verdict remains **unjoinable**. The first delay-only witness
was a false candidate: a 1,448 B range already arrived 5.308 µs before
the later segment, despite a repeated cumulative ACK. In the combined
raw headers the first 1,448 B range appeared on retransmit as
1,436 + 12 B. Both parts reached the client 208.703 ms after the
observed later segment. The exact-segment comparison rejected the
split; this is independent header evidence, not a joined inner TUN
release or measurement of Piece completion. Neither capture reported
socket drops, capped records or missing timestamps.

The loss arm was about ten times slower, but even delay-only was below
50 Mbps. A larger trace budget or a broader receive window alone is not
an established fix. Use bounded sequence interval coverage, including
data already received before the witness, to replay the existing trace
before another capture. Stock Piece completion remains unavailable.
Raw pair-results SHA-256
`09dfa07da59d4443002be8981975704843379711054d6bd5eb0212d83df8f997`.

## Independent offline interval replay

`e99cca0` reruns the saved metadata without changing either original
verdict or starting traffic. Seven focused checks cover prior receipt,
split repair, interval overlap, and complete ACK/readback constraints.
It found 58 already-covered repeated-ACK candidates and no qualifying
uncovered range in delay-only. In the combined arm the matched missing
range was fully repaired 208.703 ms after later data, 315.996 ms after
the original send. The advancing ACK reached the hub another 100.105 ms
later. No client TUN bulk data was observed during that gap. A separately
joined inner range was present on the hub TUN before repair and arrived
on the client TUN 0.200 ms after it. This is a timing match, not a byte
mapping through encryption or a Piece completion measurement.

The delay-only receiver's last 1.09 s between samples ran at 35.75 Mbps
by TCP counters, not a separate SHA receipt. In the window, the outer
hub sender was reported app-limited in 15/15 delay-only and 14/15
combined samples while the origin sender had data queued. Changing only
the controlled origin from CUBIC to BBR is a useful diagnostic for the
inner ramp. It cannot change a remote Internet origin and would not by
itself remove the observed outer delivery stall.

## Controlled origin CUBIC versus BBR

One cold `ec47c7f` pair used the same archived stock fixture and
the same single real SOCKS/TUN/NAT AWG Req/TCP download with an
8-second sending window. It kept the combined 200 ms RTT / 1% loss
profile, both direction seeds, carrier sockets, and framing. Only the
private origin's TCP congestion control changed. Both treatments were
checked on the actual accepted origin socket at connection time and
through 15 live samples each.

| Accepted origin CC | Verified bytes | Goodput, Mbps | Loaded p95 / max, ms | Replies |
| --- | ---: | ---: | ---: | ---: |
| CUBIC | 1,948,836 | 1.730 | 667 / 700 | 40/40 |
| BBR | 11,471,976 | 9.814 | 601 / 837 | 40/40 |

Both SHA receipts verified, netem drained, and no socket replacement
or hub engine queue drops were recorded. The result supports an inner
sender ramp limit in addition to the prior outer release stall. It does
not remove the outer stall or pass either joint performance gate. BBR
raised the observed maximum ping despite a lower p95. This diagnostic
does not control arbitrary remote destinations. Raw pair SHA-256
`b3f18f27d35b155637eb69d6b940a71be22839c56606c89cd0087f8517ba3124`.
