# AWG Ext/uTP continuous flight feasibility

One private SOCKS download started at 200 ms RTT with no loss injected
by netem. At about 20.45 s into the same 36-second send window, two existing
netem qdiscs gained independent 1% loss (seeds 47031/147031) without
changing handles or resetting counters. The two changes took 13.66 ms.
This mixed-condition run is not an 8-second cold score or a matched
qualification input. The private hub TBF read back at 80 Mbps with a
180,000 B limit. The largest sampled TBF backlog was 5,796 B, but the
packet counter already recorded 161 TBF drops by +1.571 s and stayed at
161 through drain. The sampled backlog missed that startup overflow.
The delay-only phase was not a loss-free headroom calibration.

The original receiver verified **21,692,416 bytes at 4.153 Mbps over
41.790083 s** for the whole mixed run. Readiness RTT was 201.577 ms.
Loaded ping p95 was **19,162 ms**, max 20,815 ms, 180/180 replies.
There was no observed carrier replacement or hub reattachment. The
post-transition counters reported 1.4011% client-to-hub and 0.8649%
hub-to-client loss. These are aggregate observed percentages, not the
configured independent per-direction loss rate.

Hub uTP telemetry reported 87 samples on one connection and no telemetry
drops. None of those samples reached 1,250,000 bytes of in-flight data.
The maximum anywhere in the run was 632,398 bytes. Around the loss
transition, congestion window and flight moved from 360,357/358,997 B
at +20.706 s to 97,588/97,007 B at +21.206 s while the advertised peer
window was still about 25 MB. Across the 30 samples conservatively
inside the loss epoch, median/max flight were 20,386/97,007 B. This is
evidence of insufficient measured flight and a collapsing congestion
window, not a way to attribute the collapse to particular repair callbacks.

Client ordered uTP delivery advanced 2,178,924 B across the two
loss-epoch sample endpoints spanning 15.021 s. The application read
**zero payload bytes** in the separated interval (+20.711 to +36.000 s).
The last observed read before the interval was at +20.542 s, at byte
18,872,688. The next was at +41.178 s. These userspace offsets are
covered by the whole-stream SHA receipt and are not an independent epoch
receipt. They do not identify the cause of the inner TCP stall.

The saved client TCP socket series narrows the stall further. Contiguous
`bytes_received` stayed at 18,872,688 while `rcv_ooopack` rose from 184
to 1,157 and receive memory rose from 790,528 to 4,969,984 bytes. The
advertised receive window stayed about 7.24 MB. Ordered outer uTP bytes
advanced in all 30 sampled loss-epoch intervals. The inner receiver was
seeing later data behind a byte gap. Neither complete stoppage of data
supply nor one continuously blocking outer uTP hole explains the whole
stall. Origin sender snapshots exist only at setup and the cross-endpoint
packet join was censored. This record cannot place the first missing TCP
range at origin egress, hub TUN or client TUN, or attest when a repair ran.
The next stock AWG Ext/uTP run should observe those boundaries and record
actual uTP retry and ordered release events on one bracketed clock, with
no change to congestion control, pacing or the 8-second cold profile.

Independent sender/receiver header capture reported zero kernel drops
but failed its predeclared clock comparison, at about -3.369/-8.053 ms
against a 1 ms bound. Its end clock reads straddle capture socket stats
and close. The run did not independently verify epoch alignment or
unique-arrival rate. Do not waive that bound after the run. The whole
SHA receipt and sampled flight do not depend on cross-capture joins.

**Do not advance this high-flight configuration.** The necessary
high-flight condition was not exercised. This run cannot separate
ordered delivery from repair, and it does not support a fixed-rate or
minimum-window workaround. The next controller candidate needs a
testable high-BDP growth/recovery behavior with bounded pacing and a
robust reaction to persistent congestion. A future paired capture also
needs bracketed clock anchors to separate scheduling gaps from drift.

Source `wan50-quality-utp`, observer `e868b6c`, raw readback fix
`df18551`, diagnostic `utp-high-flight-df18551-20261210T215907Z`.
Fixture SHA-256 `b312e2cca8054d798644753d531dc6e1f6ec274911a670d5e249de5d58d65746`.
Observation JSON SHA-256 `2433697cad83544b380a487e8d8aaf0772e95544562ed919d1bc75bc9a5e0a50`.

## First cold AWG Ext/uTP trace

Observer `edda543` added three bounded inner TCP header taps and
the actual uTP send, accepted DATA and ordered-release events, without
changing the stock cold path, packet policy or workload. One real
SOCKS5/TUN/NAT download at 200 ms RTT and 1% per direction, seeds
47031/147031, verified 1,247,648 bytes in 13.169323 s (**0.758 Mbps**).
Loaded p95/max were **1,231/1,350 ms**, 40/40 replies, with 202.534 ms
readiness RTT. Netem drained and no local qdisc or hub engine drops
were recorded. The fixture SHA-256 is
`e8fb1b4a6c3bf76483bc5fa929959ecc8181b8966a9c8548d6ee96e1219beaa1`.

**Cross-layer attribution remains censored.** The hub and client TCP
timestamp anchors each contained a sample exceeding the predeclared
100 µs bracket cap (200.936 and 171.463 µs). All taps reported zero
kernel capture drops or missing packet timestamps. Preserve the censor.
Fix the anchor collection prospectively, rather than weakening the
bound or using this run to time a specific TCP byte range across layers.

The independent same-monotonic-clock uTP event join did pass. It joined
1,603 observations and found eight in-window SACK retries, all second
attempts. The first observed gap released after 207.528 ms. No event
links one of those retries to an inner TCP range in this record.
The hub used at least 90% of its transport window in 15 of 16
heartbeats (median 97.214%). The largest sampled window was 48,194 B,
and outstanding flight peaked at 48,172 B. That window is under 4%
of the 1.25 MB useful-flight requirement for 50 Mbps at 200 ms RTT.
These are sampled transport counters, not a proof of continuous app
supply or measured bottleneck capacity. They support investigating
window growth and recovery in addition to ordered release, not turning
up a fixed minimum window or RTO. Raw `attribution.json` SHA-256 is
`f19e9c00a40730f0d92abb11b4df31d41585db36960d6d6f72abec8331e3e1ab`.

## Cold uTP window-cut readback

The single observation-only rerun with `227879d` kept the stock
controller, real cold SOCKS workload, 8-second send window and
47031/147031 seeds. The corrected artifact SHA-256 is
`5e93e1d5dc2eb871794f1ca1ec5dddce241258be596cc049f0f7373ceb98f074`.
It verified 928,368 bytes in 10.283327 s (**0.722 Mbps**) and loaded
p95/max **1,208/1,212 ms**, 40/40 replies, with 203.299 ms readiness
RTT. This is diagnostic, not a comparison of controller treatments.

All three clock anchor series passed the predeclared checks. The
origin tap had one or more records outside the 10 ms dequeue-lag
bound (maximum bound 12.605 ms), so cross-layer attribution is still
censored. There were no socket capture drops, missing timestamps, or
invalid headers. The independent shared-monotonic uTP evidence passed:

- 1,199 accepted-to-send observations and eight forward SACK repairs,
  all on the second attempt. The first observed outer gap released
  208.837 ms after detection.
- **13 actual window decreases**, all SACK-triggered: seven on the hub
  and six on the client. No RTO, idle or delay-controller decreases
  occurred in the reviewed eight-second interval.
- In 15 of 16 hub heartbeats a write had bytes waiting for admission.
  Median in-flight data was 98.742% of the current congestion window
  by per-sample ratio, while the median peer-advertised window was
  25,165,824 B. Outstanding bytes can exceed the locally reduced window
  immediately after a cut. This supports a sender congestion-window
  limit over receiver credit starvation at the sampled times.

Next test recovery after actual cuts while preserving fast repair and
normal reaction to a growing queue, RTO, or capacity contraction.
Sparse-loss behavior alone is insufficient. A roughly 1.25 MB flight
at 50 Mbps and 200 ms RTT contains on the order of nine forward losses
per flight at 1% independent packet loss. A design that needs an entire
loss-free round to grow may not reach the user's target. Raw result
SHA-256 `787c316f3ded64bd9f748013dba891ed38f9222431a811fa5e1ca3af848c8630`.

## First live uTP recovery-credit pair

`81e75d6` adds a lab-only post-cut credit mechanism. It retains
stock SACK repair and the immediate ordinary window decrease. After a
fresh quiet interval it may restore only bounded, newly acknowledged
non-retry bytes, up to the pre-cut window and existing peer/write caps.
It retires the credit on loss, timeout, adverse or stale feedback.
Both roles attested the exact off/on setting with the same executable
SHA-256 `d7bf05462e63ef626bc9503e43162ac707f83970b1055aa31e40558ce7c8444d`.

| Cold real AWG Ext/uTP SOCKS down arm | Verified bytes | Goodput | Loaded p95 / max | Replies |
| --- | ---: | ---: | ---: | ---: |
| Credit off | 1,293,084 | 0.709 Mbps | 2,035 / 2,238 ms | 40/40 |
| Credit on | 1,533,772 | 0.813 Mbps | 2,200 / 2,213 ms | 40/40 |

Both arms used the unchanged 8 s send window and pre-attach
200 ms RTT / 1% in each direction, seeds 47031/147031. Both SHA
receipts verified, netem drained, and original transport identities
held. The control's inner trace was censored by the hub timestamp
bound, while the independent outer join passed. The treatment did
not observe an in-window inner TUN gap. Neither verdict demonstrates
absence of a delivery stall.

The mechanism was exercised. In-gate heartbeat bounds show seven hub
episodes, granting **6,005–11,077 B**, and six client episodes granting
exactly 25 B. Hub episodes were discarded due to new loss or stale
evidence. The throughput change is small and p95 got worse. Do not
promote this treatment or do another parameter sweep. The offline
model also did not sustain target flight under multiple losses per
RTT, and the alternative cohort model was sensitive to the seed and
capacity contraction. The next policy must address those limits before
claiming a high-flight improvement. Raw off/on attribution SHA-256s
`03028c77c444c353fb2d8c26178cb3ec9381c017664f32e3228733ea92f37b8b`
and `d2e85b92ec8da1a3862eb1e881a4ff43e339a9a47929dfaf1c6b4fd8aadfd421`.

## Independent release, offline boundary and model

`wan50-utp-isolated-delivery-lab` commit `55995e4` tests independent
whole-datagram release through the existing AWG bind in memory. A newer
record can arrive before an older one without changing the engine's
authentication and replay checks. The current bind does not pass
trusted inner flow identity to its carrier. Two independently ordered
sockets receiving opaque datagrams are not flow isolation by themselves.

The associated deterministic model gives separate ordering domains a
trusted source label that is **not** available in today's adapter. A
bounded extra attempt let one modeled seed deliver the complete SHA at
59.914 Mbps and 200.533 ms p95. Another seed failed the bulk SHA after
hitting the 2 MB reorder bound despite 200.520 ms interactive p95. A
capacity contraction also failed the bulk receipt and worsened the
interactive tail. This is a counterexample to treating independent
ordering or fast sparse repair alone as a joint fix. It is not a live
throughput result. Next isolate the first unrepaired bulk gap and
enforce bounded bulk recovery under shared congestion before promoting
any policy to a real fixture.

An independent boundary check (`wan50-awg-independent-repair-lab`,
`fd298ba`) verifies why the current interface cannot attach genuine
repair intent to delivery on a sibling lane. The fixture used the exact
Bind and grouped scheduler and held one in-memory lane. A would-be
repair token remained on the held lane while the sibling delivered
unrelated data. The pinned AWG send path compacts sealed buffers and
can evict and recycle an outbound element before Bind is called. TUN
array positions, buffer addresses, and ciphertext characteristics do
not safely identify intent. The test did not reconstruct genuine parity.
The next lab step requires explicit local metadata carried with the
engine-owned outbound element and checked against the live peer and
generation at admission, without changing bytes on the wire.

Two separate offline components now exercise this boundary. In
`8189ec5`, exact selected engine code preserves the local tag through
sealed-batch compaction, clears it on reuse and keeps the original Bind
API for untagged traffic. A separate cached, offline build compiled
the full patched device package and passed the four tag-carriage
tests three times under the race detector. They do not prove genuine
parity reconstruction. In `5ff3c00`, the real grouped scheduler admits a
scoped, one-use tagged record to the sibling of a held lane in memory,
under shared packet and byte limits, and rejects stale or over-capacity
admissions. Its lane I/O is a test double. A real parity producer and
full integration still need verification. The producer cannot know
the exact sealed length or automatically infer the original's lane.

Two follow-up components remove the local handoff gaps. The exact
stock `awgrepair` archive overlay in `cf81bca` assigns a one-use tag
only when an existing encoder-produced parity record is drained into
its actual TUN read slot. Tagged and plain reads produce identical
packet bytes. The local claim rechecks the expected peer, recovery
generation and expiry. Ten focused race repetitions and the stock
package race suite passed. The admission revision `6d71aec` accepts a
trusted size ceiling instead of requiring a pre-seal exact size,
verifies the sealed length, refunds unused reserved capacity, and
charges the actual bytes atomically under the same queue limits.

The origin token and the group reservation token are distinct. In
`wan50-awg-parity-integration-lab` revision `5426caf`, the exact Bind
claims the origin outside its locks, rechecks the publication, then
translates and charges the group reservation. A failed mixed batch
does not retry the normal send path or retain unused reservations.
Four focused tests passed under the race detector, including publication
replacement during the origin claim. They use a stand-in origin callback
and do not establish this behavior for the actual producer and receiver
together. The first held-original fixture knows the original's lane
from its trusted schedule. Dynamic placement attribution remains open.

## Full in-memory protected recovery

`wan50-awg-parity-integration-lab` revision `ea17ad3` stages the exact
patched AWG engine `8189ec5`, parity origin `cf81bca` and bounded
admission `6d71aec`. An independent hash-fenced run compiled and tested
the full assembly under the race detector. Both actual AWG devices
ran over bounded memory lanes, with stock authenticated repair and
the existing coded profile selected by the fixture. The test delivered
seven genuine originals, held the eighth on lane 0 and reconstructed
its exact bytes from one genuine parity row received on lane 1. The
second repair row remained held. The original processed after release
was not delivered again. A separate exact ciphertext replay did not
reach the post-AWG receiver. The fixture did not infer timing or class
from ciphertext and fixes the original lane in trusted setup.

Reproduce in the lab worktree with the committed `check.py --check`
and the populated pinned module cache. The verified source digests are
`f4c977498fb707f9afd199fe94bfe24939264e3d715df2fbe17ec69f21df7102`
for the checker and
`7d77eeb4a79014fa6c175d2256f804fe28115bdd82618c1de6db998c0ffef1f7`
for `recovery_test.go`. The runner staged from pinned local Git inputs,
used the existing module cache as an offline file proxy, and exited 0.

This verifies a single explicit loss-isolation mechanism. It does not
test real TCP/uTP, real TUN/SOCKS, automatic coding activation, repeated
or whole-lane loss, or any speed or p95 target. Require a real-carrier
fixture and an exercised, matched A/B before making a performance claim.

Revision `823d2b2` in `wan50-awg-parity-proof-review-lab` tightened the
positive proof and added a negative case. Before releasing the held
record, the ordinary lane had exactly eight admitted, seven completed
and seven received records after its authenticated marker. Release of
only the captured ciphertext produced one additional receiver record
and the exact original at the post-AWG witness. With the sibling row
held too, recovery stayed at zero and the original was only delivered
after release. Separate FIFO markers fence the late-original and replay
checks. All four Bind and both recovery tests passed five times with
the race detector. This does not establish automatic coding activation,
dynamic placement or real-carrier capacity/latency.

Separately, `wan50-awg-codeword-affinity-lab` revision `a745f06` tags
an original only when the real coder accepts it into a codeword. It
tags genuine parity from the same word with matching local membership.
An abandoned partial block can reuse the same wire group number, so
the lab uses a distinct local word ID without changing the wire.
Focused race tests and the stock repair package suite passed. This
proves membership, not lane placement.

Revision `07443d5` in `wan50-awg-codeword-placement-lab` stages that
next mapping. It records the final lane at atomic queue admission,
separately from write start and completion. A held-write test resolved
a sibling lane while one original's writer was held, a second original
was still queued and no writes had completed. Expired, conflicting or
retired assignments cannot provide a hint. Ten focused race runs and
both staged package race suites passed. This is placement evidence for
explicitly known members, not evidence that an original reached the
wire or was lost. Selecting a dynamic repair target still needs an
independently trusted target mask and joint admission of mixed batches.

The newer isolated-release model `ba7766a` did not advance an
ordered-credit/oldest-gap guard. For loss seed 47031 it avoided the
receiver reorder overflow, but the third attempt arrived 35.860 ms
after the fixed packet deadline. The guarded transfer failed SHA on
both earlier seeds and holdout 47033, with only 1.028, 9.443 and 4.216
Mbit/s of contiguous bulk progress in the model's measurement window.
Modeled interactive p95 stayed near 201 ms. This sharpens the repair
requirement: protecting short traffic and bounding queued data are
not enough if a doubly lost bulk record cannot be repaired before
expiry. Do not treat the partial modeled progress as a verified run.

## Ext/TCP role assembly, compile-only

`18a6690` in `wan50-awg-parity-integration-lab` stages the guarded
hub repair activation on the actual grouped Ext/TCP role sources.
It requires the already authenticated and published group, the active
lane-0 pin, the established stock repair session and a coded-group
boundary. It promotes exactly the current Bind attachment without
replacing its receive pump. The tested retirement path fences repair
before detach. The full in-memory role race checks and compile-only
fixture build passed independently with the pinned local module cache.
This verifies the splice and build, not a role launch, coding activation,
or actual recovery through real Ext/TCP sockets.

The separately staged barrier `e93cca7` requires complete TUN/NAT
readiness, two live authenticated tuples and the existing lane-0 pin
before it accepts one same-scope arm request for original slot 0. No
SOCKS CONNECT is released until the hub's exact acknowledgment and a
fresh live-pair check. The mocked Linux race suite ran eight times at
each of 1, 2 and 4 CPUs. An arm acknowledgment is not coding evidence.
That standalone revision did not join the barrier to the actual roles.

Revision `168287d` joins the hub role to that exact barrier. It starts
the arm watchdog after the real hub policy ACK and uses the existing
authenticated pair. The thin app gate passed the staged race tests with
supplied witnesses. It still needs the real client witness and launcher
binding. This revision's first full fixture build stopped before source
compilation because the worker's offline dependency cache was incomplete.
The independent build with the populated offline cache then passed the
staged role and fixture checks. The archived fixture SHA-256 is
`46d7e7bcb6d501e5568cf42e647e4ed50d3aa30b7dccf8f234438863845e442d`,
with compile-proof manifest SHA-256
`a68c2f98c6e4903a511a76ae8eea511b30a02ae0ffb59db9499e84a5176bf49a`.
The manifest reports `runnable: false`. Neither fixture role was
started and no repair or performance result is implied.

## First live AWG Ext/TCP parity attempt

Launcher `e71da72` used the above exact fixture and a pinned local
helper, SHA-256 `6616306844ef9fd1425bc5ae8d626b35135b5f42833cf344a11b8e85ba20f87e`.
It ran two arms serially in fresh private namespaces, with 100 ms / 1%
each direction installed before attach, seeds 47031/147031, and the same
original SOCKS5/TUN/NAT download path. The arms start with two real
protected TCP sockets and switch to the same pinned lane after readiness.

- Stock pin verified 6,116,668 bytes in the original 8-second send
  window plus drain, at **4.789 Mbps**, loaded p95/max **531/673 ms**,
  40/40 replies, stable sockets, and drained netem.
- Parity pin passed the real TUN/NAT readiness probe and both outer pin
  ACKs, but never opened SOCKS CONNECT. The hub's inner repair-path
  guard rejected the arm. The local helper subsequently timed out
  waiting for an arm ACK. There is no parity receipt, throughput or
  loaded latency to compare. Raw pair-results SHA-256 is
  `1a612edfcd542f36efbf26787daef2a030eb0689baf1733c72e7c8b91c6695eb`.

The guard also checks the configured profile and live path, so this
error does not uniquely identify an incomplete handshake. A successful
outer pin and routed ICMP probe do not themselves prove the independent
inner recovery handshake is ready. Split the failed predicate before
retrying. If normal negotiation is merely pending, preserve the cold
application path and use a bounded, authenticated deferred arm tied to
the existing generation rather than bypassing readiness or forcing code.

## First schema-2 AWG Ext/TCP parity pair

The independent offline build of `bc47d18` passed after fixing a
negative-test fixture that accidentally fed its restarted client an
earlier challenge. The production/overlay implementation was not
relaxed. Fixture SHA-256
`2402e90d58fb7b873c76752de117201f58c45a54f3d5669ddfccd9d5f93b4bec`.
The matching launcher `259a657` used helper SHA-256
`2c5da3f2d94f6ce2247ceda7f2392f17b097706ad564443ed24df4c556ecd209`.

| Arm, real cold SOCKS down at 200 ms/1% | Verified goodput | Loaded p95 / max | Replies |
| --- | ---: | ---: | ---: |
| Stock pin | 4.768 Mbps | 528 / 569 ms | 40/40 |
| Schema-2 parity pin | 5.705 Mbps | 530 / 693 ms | 40/40 |

Both SHA receipts verified, original carrier identities held, and
netem drained. The parity hub's exact readback was `ready true` and
its real registration response was `armed`. It did not take the
`registered_pending` path on this run. No qualifying in-gate repair
delivery was observed. Do not attribute the goodput difference to
parity, infer that no parity was generated, or count this as live proof
of deferred completion. The next discriminator is where the existing
stock policy stops between coding, tagged send, sibling admission and
peer delivery, so an actual repair can be observed before evaluating
performance. Raw pair SHA-256
`c0a61566b44622293e850d18cca37f98cd0eb07a3ac034f0f5b7af9ecb5f7b80`.

Revision `9a8f4e1` stages bounded observations for that chain. The
stock cold proactive path is restricted to native AWG/UDP. On Ext/TCP,
adaptive coding instead needs a live wide lease and a fresh receiver
grant from inner loss evidence. Outer TCP can delay an entire burst
while hiding its segment losses at that interface. This is a plausible
reason for an armed but unexercised repair, not a diagnosis of the old
run's exact predicate. The staged trace separates encoder inputs and
queued pieces, genuine tags and scope checks, sibling admission, and
decoder receipt/reconstruction on the other endpoint. Admission is
not write completion or release, and unmatched aggregate counters do
not join a specific piece. Archive staging and focused offline Bind
and reporter tests passed. A separate live held-codeword positive
control would establish a mechanism, not a score for stock adaptive
activation or the 200 ms/1% workload.
