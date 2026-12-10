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
