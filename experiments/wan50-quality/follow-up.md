# WAN quality follow-up

Diagnostic evidence only. No variant is advanced. The [sanitized TSV](follow-up.tsv)
keeps distinct fixture digests, verified SHA receipts, elapsed goodput and
missed-ping counts. All rows use production base `de769cf`, an 8-second send
window and the combined 200 ms RTT / 1% profile. The TCP and uTP diagnostic
overlays are not qualification inputs.

## Current stock pressure matrix at one seed

Exact `de769cf`, seeds 47031/147031, eight-second sender gate,
200 ms RTT plus nominal 1% independent loss on each leg, and a
deliberately overflowing 150 Mbps / 86-frame queue. All rows except
native AWG use real SOCKS5. These are separate host runs,
not a simultaneous or multi-seed comparison. Numeric transfer
rates are SHA-verified elapsed goodput including drain; p95 is
for the scheduled loaded ICMP population.

| Mode | Download Mbps / p95 | Upload Mbps / p95 | Evidence down / up |
|---|---:|---:|---|
| Native AWG (direct) | 18.765 / 207.589 ms | 30.988 / censored (36/40) | `t23s` / `t23t` |
| AWG Ext/TCP | 4.541 / 584.795 ms | 26.798 / 2,182.195 ms | `t240` stock / `t22x` |
| AWG Req/TCP | 2.223 / 762.764 ms | 13.033 / 995.717 ms | `t231` / `t230` |
| TLS Ext/TCP | 3.576 / 571.830 ms | 16.140 / 846.624 ms | `t23x` |
| TLS Req/TCP | 2.924 / 616.393 ms | 11.836 / 1,171.774 ms | `t23c` |
| AWG Ext/µTP | 0.505 / censored (37/40) | No receipt / censored (19/40) | `t23p` |
| AWG Req/µTP | 0.384 / censored (32/40) | No receipt / censored (20/40) | `t241` |
| TLS Ext/µTP | 0.705 / censored (37/40) | No receipt / censored (20/40) | `t24g` / `t241` |
| TLS Req/µTP | 0.416 / censored (31/40) | No receipt / censored (19/40) | `t241` |

No receipt means a timed-out attempt, not zero Mbps or validated
upload pressure. Censored means the 38th RTT of the 40 scheduled
probes cannot be measured from the returned replies. Neither means
the cell passes. No chain clears both directional speed and p95
requirements. See the [earlier exact matrix](exact-matrix.tsv) for the
clean, delay-only, loss-only and combined conditions **without** the
dedicated queue-pressure waveform.

## Earlier diagnostics

- **Native AWG uplink, client TUN fq.** Both arms in all three pairs
  (47031–33) met the directional targets, at 64.350–67.571 verified Mbps
  and 201–203 ms loaded p95. Stock's earlier tail did not recur. No stable
  benefit was established. Fq missed 3/40 on 47031 and stock missed 1/40 on
  47032. Source `wan50-quality-measure` report `4d780cc`, harness `23b9f7d`,
  run `native-fq-up-pair`.
- **AWG Ext/TCP down, stage trace.** The stock diagnostic verified 3.792
  Mbps at 541 ms p95. With 38 matched frame offsets and zero trace
  drops, router enqueue-to-dequeue p95 was 0.088 ms (28 samples).
  Socket-write p95 was 0.028 ms. P95 bounds were 0–101 ms for outer
  unsent residence and 293–343 ms from first send to complete frame,
  with sender smoothed RTT p95 of 205.6 ms. The crossing bounds come from
  50 ms socket samples and do not join individual pings. A separate
  `9a0c78f` packet trace had first-arrival p95 of 100.084 ms for
  once-observed sequence/length keys and 502.402 ms for the 29 matched
  repeated keys. Sources `wan50-quality-tcp` diagnostic `fd780f4`,
  `ext-stage-8s-down-seed47031`, and the packet-trace reduction in `9d82200`.
- **Hub-only Ext/TCP CUBIC.** In one matched pair at seed 47031, stock
  BBR to CUBIC went from 3.938 Mbps / 629 ms loaded p95 to 1.206 Mbps /
  2,766 ms. Both were SHA-verified with 40/40 replies. Active-window
  unsent-residence p95 bounds rose from 150–250 to 2,499–2,600 ms while
  send-to-frame bounds were 288–339 versus 292–342 ms. Do not advance
  this arm. Source `wan50-quality-tcp` harness `c17e33c` and reduction
  `9d82200`, `ext-stage-hub-cc-ab-seed47031`.
- **AWG Ext/uTP, bounded retransmit and fresh-flight control.** The
  former issued zero extra retries. The latter skipped zero old-flight
  cuts on either endpoint. Fresh-evidence cuts did occur and are
  separately counted. Downlink off/on receipts verified 0.698/0.759 Mbps
  for bounded retransmit and 0.617/0.738 Mbps for fresh-flight. All four
  uplink attempts were invalid at receipt timeout. Blank SHA and goodput
  fields are not zero throughput. The unexercised interventions support
  no efficacy claim and no shipment. Sources `wan50-quality-utp`
  `61447ea` and `3b9b0b0`, respective `sack-repair-awg-ext-utp-47031`
  and `fresh-flight-awg-ext-utp-47031` runs.

The standalone gate and the earlier qualification record are unchanged.

## The committed AWG Ext/TCP WAN profile is already in the exact matrix

For `awg-ext-tcp`, the matrix's `lab_arm=stock` selects the opt-in
production WAN profile, not the legacy TCP listener. The runner sets the
private WAN endpoint on port 16882, client WAN `fq`, and the tuned hub
receive-buffer initial size before attach. The exact combined-profile
rows were 2.789 Mbps down / 549 ms loaded p95 and 50.206 Mbps up /
695 ms loaded p95. The WAN profile is not a missing treatment that
would explain the current download or latency failure.

The earlier `c533800` pinned stock/WAN A/B broadly supports the WAN
profile's upload improvement. It shaped before attach as well, but was
a fixed 64 MiB verified upload instead of an 8-second directional window.
The stock arm measured 22.629–24.805 Mbps and the WAN arm measured
38.607–58.927 Mbps over the three matched seeds. Only two WAN runs
exceeded 50 Mbps. Its inner socket RTT readback cannot stand in for the
loaded ICMP p95, and there is no corresponding historical download.
The `wan50-production-soak` pinned A/B summary SHA-256 is
`787fb966114edc44e5ba043bef64e2203787c93552fca68840c1d209505b7c78`.
Keep both cohorts. Do not retry the already-exercised setting as an
untried performance fix or interpret the old upload as a full pass.

## Exact baseline cohort `native-stock-repeat-8s`

This separate [stock-only cohort](native-stock-repeat-8s.tsv) pairs the
three stock uploads from `native-fq-up-pair` with the three later downloads
from `native-stock-down-controls`. The two sequential blocks used the
same exact `de769cf` fixture, `23b9f7d` runner, 8-second window, combined
profile, observation setting, direct AWG ingress and stock `fq_codel`
client TUN. There are no `fq` treatment rows in this cohort.

| Seed | Down Mbps / p95 / missed | Up Mbps / p95 / missed |
|---:|---|---|
| 47031 | 64.305 / 201 ms / 1 of 40 | 67.503 / 201 ms / 0 of 40 |
| 47032 | 62.469 / 201 ms / 1 of 40 | 67.502 / 203 ms / 1 of 40 |
| 47033 | 64.806 / 203 ms / 1 of 40 | 64.350 / 201 ms / 0 of 40 |

All six SHA-verified rows met the directional thresholds in this cohort.
No loaded tail recurred in the downloads, so no additional trace trial
was run. The separate historical cohort still contains the 248 and 288 ms
upload failures and the 238 ms download failure. Do not replace or pool
those rows with these repeated seeds, or infer universal qualification.

Fixture SHA-256 is `f9100918d81bc9bc7592c8eeaef85e4c33d5013657d25e472f2c9f8243ea2d3d`.
The two bundle manifests list identical checksums. The source summary
SHA-256 values are `1af32ff293a78ff64a979c50fa4d90b6fd672685e174660e5f9f5bffeaef3f3f`
(up A/B, stock rows only) and
`e838c065659e36d98b15f6340e636540f03519bb7979101e4dde7c56d9ea0529`
(down controls). The sanitized TSV SHA-256 is
`c583bc1e252d753b7c1ad0a0b1e9bb4053bdabb1893cd57505cd465a5ffa2789`.

## AWG Ext/uTP stock ACK cohorts and paced diagnostics

The [sanitized receipt and packet-rate table](utp-pacing-diagnostics.tsv)
keeps these distinct, non-qualification cohorts. All use `de769cf`
production ancestry, seed 47031/147031, an 8-second real SOCKS load
window and 200 ms RTT / 1% in each direction. Observed DATA and ACK
packet rates are from the covered stock eight-second interval only.
Normalized netem offered packets/s divide aggregate offered counters
by the logged gate-to-transfer-end duration. The counters also include
postflight drain, so this normalization is not a trace-derived send rate.

- Exact stock observer `64e099f` verified 0.784 Mbit/s at 1,595 ms loaded
  p95, with 40/40 replies and zero reported trace drops. The covered
  eight seconds contained 935 sender DATA and 268 incoming ACK-bearing
  records (116.875 and 33.500 pps). 33/40 cohorts met the next-boundary
  90% cumulative-ACK gate. The first reached 406/6,562 bytes. Causal
  replay `e29b490` found 11 nonoverlapping stock-sized timing pairs,
  the eighth at +5.58–5.60 s. No high-flight timing is inferred.
- Pacing-option screen `5e25d38` compared off against 120 Mbit/s and
  changed the stock paced controller's settings as well as scheduling.
  Download verified 0.774 → 1.884 Mbit/s and p95 2,206 → 915 ms.
  Upload went from receipt timeout to 14.397 verified Mbit/s and p95
  1,382 → 1,234 ms. These are not matched deferral results.
- Same-hash deferred scheduler overlay `26e03f8` with launcher/result
  `aba4b3f`: both endpoints attested 120 Mbit/s, reviewed executable
  and defer 0 vs 1. The down pair verified **3.799 → 2.513 Mbit/s** at
  **585 → 601 ms** loaded p95, with 40/40 replies and no timeouts.
  Aggregate observed loss was 74/7,127 → 34/3,059 offered packets.
  Close the diagnostic. No expansion, retry or shipment.

**Next discriminator, not authorized or run.** Exercise one disposable
AWG Ext/uTP download with an actual, measured high-flight condition.
Ramp on an isolated calibrated clean path first and measure a separate
200 ms / 1% loss epoch. This is a feasibility control, not a cold
eight-second score. Bound all original and repair bytes with a separate
wire-rate ceiling and cap outstanding flight. For example, on a measured
100 Mbit/s path, an 80 Mbit/s lab ceiling and 2.0 MB maximum outstanding
wire flight leave headroom above the 1.25 MB useful-flight requirement.
These are ceilings, not mandatory rates, a window floor, or a proposed
production profile. Retain normal loss cuts, RTO, and abort on sustained
queue growth. Do not continually restore cwnd after losses to force
qualification.

Compare unique accepted DATA (including buffered out-of-order bytes),
ordered bytes released by the same receiver, and SHA-verified SOCKS
bytes under unchanged framing, with synchronized timestamps and actual
repair events. Require sufficient measured flight and ≥50 Mbit/s of
unique useful arrival before interpreting the ordering comparison. If
flight collapses first, the control is the limiting step and the test
cannot decide release. If arrivals qualify but ordered delivery stalls
behind repairs with late loaded RTT, prioritize the ordering/recovery
boundary before tuning scheduling again. If both arrive and release at
target, the existing ordered wire remains viable for that epoch, not
validated for cold start or coexistence. Do not implement independent
release or change the wire in this test.

## AWG Ext/TCP recovery stopped before encoding

Launcher `18365a0` used the pinned `9a8f4e1` trace fixture and the same
helper binary, with the original attach and arm guards. One cold real
SOCKS download pair used 200 ms RTT, 1% loss per direction, seeds
47031/147031 and the eight-second send window. Both receipts verified
and netem drained. Stock measured 4.990 Mbps / 544 ms loaded p95 /
690 ms max. Parity requested and armed measured 4.067 Mbps / 533 ms p95 /
763 ms max. Both answered 40/40 probes.

From the first to last fully bracketed live hub sample, the eligible
counter advanced 4,579 (36 stock samples) and 3,880 (38 parity samples).
The `no_grant` counter advanced by exactly the same amounts. `no_lease`,
adaptive and proactive input, codewords, tag claims, and sibling
admissions did not advance where present. The client saw no accepted
coded piece or reconstruction in its bracketed coverage. This identifies
the observed stop before the encoder. It does not show how an exercised
repair would perform or prove zero events outside the brackets.

Raw `activation-cold-47031-18365a0/pair-results.json` SHA-256
`22d89d4a83c266a5b1c683d3a9995900e318aa6821cb0f50f2a6854cf2a2bda7`.
Fixture SHA-256 `24c3f64e082f1ce129a946836d7df0d79109c0ad6a6da4636cd89a3f2f3e009d`.
No production policy change.

### Forced protected-socket mechanism check

Exact laboratory test `343ddec` used genuine AWG engines over channel
TUNs and two protected Ext/TCP sockets, with private loopback networking
and no conditioned WAN, SOCKS flow or throughput score. The initial
rootless launch failed before opening a carrier socket because the host
PID 1 network namespace link was unreadable. A nested rootless PID,
mount, and network namespace launcher provided a readable, distinct
private PID 1 network namespace without modifying the test or its guard.
Each arm used a fresh network namespace.

With the explicit coded lab profile, after seven originals arrived the
positive arm held the eighth and admitted a genuine scoped repair row on
the second socket. It recorded one authenticated input, one exact
reconstruction before release and one late-original suppression. The
blocked-sibling arm recorded no early coded receipt or reconstruction
and delivered the original only after release. Both arms passed replay
rejection and publication retirement checks. This proves that specific
held-eighth case when the other seven originals already arrived. It does
not establish automatic activation, recovery of arbitrary missing TCP
prefixes, or WAN goodput or loaded latency.

Raw `protected-mechanism-343ddec-nested-loopback/results.json` SHA-256
`c07f163227c8c80217408349ececdd1bb845d9d8e3e40824c709fab033ff1a29`.
Binary SHA-256 `ca1a19ff68170e55b4e94cb315b9da97d53c2f2e11546182755979be41d27482`.
No production changes.

## Req/TCP one-range forwarding positive observation

`f0879cb` ran one stock-fixture real SOCKS download pair at 200 ms RTT
with one deliberately withheld 1,448-byte outer TCP range and **no
random loss**. The private test forwarder used the same qdisc in both
arms. Initially `fca6ec5` stopped before attach on automatically created
loopback routes and generated no measured result. The narrow fix allowed
only kernel loopback routes and passed the isolated preflight.

Normal sender repair → same-qdisc early replay measured 6.702 → 19.218
verified Mbps and 292 → 237 ms loaded p95 (362 → 293 ms max) with 40/40
probes in both arms. Both drained and retained the stock origin policy.
Control captured ordinary retransmission and a 217.213 ms receiver gap.
Treatment logged one matching replay, received 22.180 ms after later data
and 99.999 ms after the replay send. Complete hub WAN capture shows only
the withheld original overlapping that range before this receipt. An
observed advancing client ACK covered 5,792 bytes past the withheld start
and also appears at the hub. These are positive observations only. The
treatment client WAN observer dropped 79 records, so the complete paired
attribution remains unjoinable. No outer-to-inner byte mapping or score
at 1% loss is inferred. The forwarder lost no other frames. This is a
scripted mechanism control, not a deployable treatment.

Raw `req-one-range-awg-47031-lofix/req-one-range-pair.json` SHA-256
`91d05dfe0e1ece12cd8688453a821fcadf9290b4887306e09784c4201a0b4051`.

## Loss recovery is not the only required change

In the existing [exact matrix](exact-matrix.tsv), the separate 200 ms
**zero-loss** profile was also cold and single-flow. At seed
47031/147031, no SOCKS mode met both the directional goodput and the
loaded-latency thresholds in both directions. Each cell below shows
verified Mbit/s / loaded p95 ms. Native direct is a reference, not a
substitute for any row.

| Mode | Download | Upload |
|---|---:|---:|
| AWG native direct | 92.808 / 201 | 91.724 / 201 |
| AWG Ext/TCP | 53.956 / 245 | 172.396 / 295 |
| AWG Req/TCP | 20.386 / 238 | 55.529 / 254 |
| AWG Ext/µTP | 49.670 / 395 | 61.652 / 391 |
| AWG Req/µTP | 58.006 / 394 | 62.552 / 390 |
| TLS Ext/TCP | 20.034 / 226 | 48.814 / 226 |
| TLS Req/TCP | 47.272 / 210 | 48.510 / 214 |
| TLS Ext/µTP | 30.951 / 392 | 54.414 / 394 |
| TLS Req/µTP | 44.681 / 205 | 52.253 / 210 |

This is not a permanent ceiling. It shows why preventing random loss
alone is insufficient as a plan. Diagnose loss-independent cold delivery
and loaded residence separately, especially the downlink asymmetry on
AWG Req/TCP and TLS Ext/TCP. Keep the final 200 ms / 1% gate unchanged.

### Two rejected ordered-lane shortcuts

- **AWG all originals pinned to one TCP lane.** `8c7b6d0` ran the exact
  stock codec race tests five times for all positions with short and
  full-size packets. If the first unavailable record is fifth, the
  remaining four are still behind the same ordered prefix. In general
  one complete repair row can protect only the eighth; two complete rows
  can protect the seventh and eighth. Sixth or earlier exceeds the rank
  even with both rows. At full size, two row heads alone do not form two
  usable equations. The successful socket proof deliberately held only
  the last original. Do not spend a performance slot on this pinned
  layout as a general random-loss repair.
- **TLS sparse copies or small XOR across two ordered sockets.** The
  offline `bae49ce` timing witness kept original placement and modeled
  total wire bytes identical. One lost prefix held 444 of 936 originals
  past the modeled 20 ms release budget. Limited duplication and the
  smaller XOR rescued 59 isolated IDs each, but only two contiguous
  segments at the head. Overlapping lane gaps and a delayed companion
  prevented any early head progress. Three synthetic 1% schedules did
  not improve the covered contiguous prefix over native. The model
  omits real TCP congestion control and is not a WAN score. Raw result
  SHA-256 `58f63b21b206f4bc526093b0cb46bcd65367415395a5c22fd4fff5719d968ee2`.

In `7022263`, even four data lanes plus one independent repair lane
recover at most one fully blocked data lane with the stock 8+2 codec.
Eight data lanes are required to cover arbitrary *two* blocked data
lanes at that rank, with complete repair rows and a healthy repair lane.
Actual-code tests additionally exercised old-original cache eviction and
the inner authenticated control replay horizon. A favorable framing
estimate already requires 68.71 sealed Mbps for 50 useful Mbps, before
outer record and TCP overhead. No larger group was launched. Do not
count a different unordered protocol as Ext/TCP qualification.

### Observed cold pacing of AWG Req/TCP

In the earlier delay-only real download `req-release-awg-47031`, five
2,456-byte inner ranges entered the hub TUN from +101.373 to +101.444 ms
relative to the scoring gate. The matching outer tuple emitted pairs
of 1,448-byte payload segments beginning at +103.655, +117.675, +131.687,
+145.694, +159.694, +173.717 and +187.729 ms. The final pair's second
segment was short. Client WAN received that cadence about 100 ms later.
Approximately 1.65 Mbps for two full segments per 14 ms matches the
early hub BBR socket pacing readback of 1,653,568 bit/s. This associates
the initial delivery spread with outer sender pacing before the shaped
crossing, without inferring an encrypted byte mapping.

The origin had queued data, initial elevated RTT and slower congestion
window growth after 1.67 s. Its recorded receive-window-limited time
stayed at 35 ms from that point, while the client's advertised window
had already grown to about 1 MB. That is not evidence that a bigger
client receive buffer would fix the run. The early pacing association
does not quantify its effect on the full eight seconds. Isolate that
effect with an accountable cold sender A/B before drawing a conclusion.
Do not treat a warm carrier or an origin policy change as a deployable
correction for arbitrary destinations.

Source `awg-req-tcp--delay--down--47031--stock.0001`. Raw `result.json`
SHA-256 is `4b9130d2e5e7eab5b1ccfbf67eb53d59928514fef7b334a652aea99da0aaa0cf`.
Socket-sample file SHA-256 is `39b04cd718767cbeb6e680f9bb9b53974ed6ef68447a47ec14a6b93bf3b768c2`.

### Two cold-window controls, both rejected

Both comparisons used real single-flow SOCKS, the named carrier, the
private TUN/NAT, shape before attach, an eight-second send window and
seed 47031/147031 at **200 ms / no injected random loss**. The cells
show verified Mbit/s / loaded p95 ms. Each arm answered 40/40 pings,
drained netem and recorded zero netem or ordinary qdisc drops.

| Isolated change | Direction | Stock | Treatment |
|---|---|---:|---:|
| AWG Req/TCP, hub outer BBR initial window 10 → 64 | Down | 19.282 / 229 | 18.790 / 235 |
| AWG Req/TCP, hub outer BBR initial window 10 → 64 | Up | 54.384 / 236 | 41.805 / 258 |
| TLS Ext/TCP, private origin CUBIC initial window 10 → 32 | Down | 20.006 / 226 | 9.576 / 289 |

For Req/TCP, launcher `28286c6` used the same `de769cf` fixture in all
arms. Pinned outer hub socket samples confirmed window 10 → 64 and
initial pacing 1.652 → 10.573 Mbps while attaching. At the downlink
gate the windows read 32 → 67. The first 12,280 contiguous bytes spread
over 84.187 → 14.184 ms on the client TUN, and the first advancing TCP
ACK at hub TUN moved from +326.936 to +304.650 ms. This is a separate
positive TUN observation. The stock down WAN capture lost 53 records,
and both up WAN captures lost records, so the complete trace verdict
remains censored. All four SHA receipts are unaffected. A clearly
faster first flight did not improve the eight-second transfer.

For TLS Ext/TCP, observer `746eccc` and launcher `44b444d` verified the
actual origin socket before its response. The default origin reached a
window of 145 by +1.107 s, while the treatment reached 79 by +1.104 s.
Neither origin reported retransmits and neither hub reported engine
queue drops. The larger initial flight did not translate into sustained
delivery. This does not isolate why growth diverged. The diagnostic
route was scoped to the private origin and is not an operator-side fix
for arbitrary SOCKS destinations.

Raw Req `req-delay-floor-47031/summary.tsv` SHA-256
`cc1f272c2c59167ec28dbe6be3152e9727d688e595343e1cac408420c7bc48a6`.
Raw TLS `tls-cold-origin-window-47031-20261211T005454Z/pair-results.json`
SHA-256 `1cf6feefc8011b8bbf3dbd35bfe325033f9d94b69450f1ab706afe5975f1973e`.
Neither treatment is a qualification candidate or a production change.

## Ext/TCP hub admission pressure reproduced without WAN loss

Stager `e183d2e` used the pinned `fd780f4` stage observer on the real,
cold AWG Ext/TCP SOCKS download, seed 47031/147031, eight-second send
window and 200 ms RTT without injected loss. The app verified 58,624,448
bytes at **56.922 Mbit/s**, with **259 ms loaded p95**, 273 ms maximum,
40/40 replies, zero netem drops and a drained link. Hub engine drops
reached **2,779**, reproducing the earlier 2,396-drop result.

Across 379 hub router samples, queue depth p95 was 228 out of 256 and
admitted residence p95 was 2.060 ms (max 6.782 ms). The 504 joined
outer marks had 122.728 ms p95 from local write start to full frame
publication and zero reported trace drops. The 50 ms socket samples
only bound unsent residence p95 to 0–100.050 ms. These are aggregate
stage observations, not a byte map to the slow pings. The trace
reproduces host admission loss, but does not put all 59 ms of loaded
p95 excess in the engine or justify a total Send-Q cap.

Raw `summary.tsv` SHA-256
`7e9469e53eedc0ce9407cd6b6dc00c815feb1495308de72e97e35174506dc980`.
`stage-summary.json` SHA-256
`7fda3badfc543b4cedff1ba21ae36a0c045d3bdbc8bc41783f85ef449a0b6e2f`.

## µTP one-shot UDP repair with genuine ACK accounting

The private 16+2 witness in `359b8e2` failed its final common-budget
check. The real stock `Read` can send a standalone window-opening ACK
before the first manually advanced reverse budget in the fixture, which
denied one write. This is a fixture failure, not a passing repair result.
`82ee054` reproduced it in the archived test and accounted for the native
48-byte IPv4/UDP ACK through the unchanged reverse pool and pacing.

The corrected tagged binary passed once on fresh rootless loopback UDP
sockets. Two explicitly omitted originals were reconstructed and the
real ordered receiver read 20,160 exact bytes. Both the standalone ACK
and later piggyback traveled before authenticated feedback. Neither
released 20,160 bytes of forward flight or trained RTT. Only the valid
repair receipt retired that flight and cut the stock window once, from
65,536 to 32,768 bytes. A reordered older authentic receipt did not cut
again, and the late native original did not redeliver. Both directional
budgets recorded zero denials, including the native control and repair
traffic. The SHA of the exact ordered payload was
`ea4302be37699662bad9df55267dd9883869dc68f0f1b4cfc5b00db066fc96bb`.

Raw witness SHA-256 `62bef7f50be5561decbb4aa615c09c4e6d3b5a75fd5bb3f0632efb4c8cae1449`.
This test used forced omissions in a single block, with no WAN, SOCKS
or throughput score. It does not show that clean ACK feedback stays
live across many protected blocks or that random loss meets the gate.

## Identify two distinct cold download limits

**TLS Ext/TCP, first two seconds.** Pinned observer `e519c85` and
launcher `b8b0c3a` measured one real stock-origin SOCKS download at
200 ms with no injected loss. The eight-second application receipt
verified **19.996 Mbit/s / 227 ms loaded p95**, 248 ms max, 40/40 replies,
and neither netem nor hub engine drops. The bounded observer kept 198
joined hub writes. Maximum measured local router waiting and actual
TLS write were 2.557 ms and 1.164 ms. Of 190 valid protected outer
offset brackets, 39 show **at least 20 ms** from kernel acceptance to
first send and 19 show at least 40 ms. That locates a real sender-side
wait in the sampled first flight, not an attribution of loaded p95.

The sealed overall trace is partial. Origin and hub TUN taps validated,
while one stale client timestamp failed the strict lag guard despite
zero timestamp-capture loss. No full-chain join was accepted by the
original reducer. Any later prefix-only reconstruction must preserve
the sealed verdict, original clock guard and verified observation end.
Candidate queue controls must track both unaccepted upstream work and
kernel-unsent work so moving the wait does not count as improvement.
Raw `first-flight.json` SHA-256
`fad6de32be256ed7f16e9eac70993b3338f2418993cadb65875e626f3a0ae5a5`.

**AWG Req/TCP, late part of the same cold transfer.** The offline
postflight of the zero-loss `28286c6` A/B separated the opening burst
from 2.0–7.5 s. In both arms the origin reported queued, window-filling
flight in 9/9 samples, without additional receive-window-limited time.
Its observed ACK rate (about 19.6 Mbit/s) tracked the sampled congestion
window/RTT rate (about 20.0 Mbit/s). The outer carrier was app-limited
in 9/9 samples, below 38% of measured carrier flight capacity, and
matched forward/reverse TUN excess p95 stayed under 8 ms. This points
to the origin congestion window, not continued Req carrier saturation,
in that measured interval. It does not prove that the carrier can
sustain 50 Mbit/s under loss. Do not prescribe settings on arbitrary
origins. An operator-owned relay comparator must still exercise the
real named AWG/Req path, one SOCKS flow and the destination separately.
Raw `req-delay-floor-postflight-47031.json` SHA-256
`e8580e3a0460f2961a021103305fdbfadf5de1d48a37c7eaaa8df4fc8a7d24fd`.

## The guarded Req/TCP relay removes a throughput limit, not the latency tail

Archive `fb0887f` tested one cold real SOCKS download per arm on the
same encrypted AWG Req/TCP carrier and Linux TUN at 200 ms RTT without
injected loss. Both arms used the same binary, seeds 47031/147031,
eight-second window, ordinary CUBIC at the private origin, same egress
source IP and no direct/native carrier. Off forwarded the origin TCP
connection. On terminated the WAN stream at the authenticated hub
egress and opened a separate private origin TCP socket. That explicit
path difference makes this a diagnostic and not a stock NAT score.

| Arm | SHA-verified Mbps | Loaded ping p95 / max (ms) | Origin TCP median RTT (ms) |
|---|---:|---:|---:|
| Relay off | 30.240 | 238 / 284 | 201.243 |
| Relay on, hub-owned BBR stream | 103.969 | 442 / 455 | 18.339 |

Both receipts verified, answered 40/40 pings, drained netem and
reported zero netem, qdisc or hub engine drops. The uncapped relay
showed 334.308 ms median RTT on the new hub-to-client stream. At
+3.385 s the outer hub had 1,190,920 unsent bytes and 200.334 ms
smoothed RTT. At +3.999 s the relay reported 392.8 ms smoothed RTT
and its origin-facing socket had 2,741,448 unread bytes. These samples
locate pressure at more than one boundary, not the exact path of an
individual late ping. The split removes the particular remote TCP
flight ceiling in this run. It does not keep latency bounded at that
rate or prove throughput under 1% loss. A paced comparison must keep
50 Mbps useful throughput and check both queue boundaries, rather
than merely moving the wait between sockets.

Raw `summary.tsv` SHA-256
`37f4f8ae6ec0fdf063bd427dfba36a5aa430962c165279dc854fa744ec8e03cb`.
Raw `req-relay-pair.json` SHA-256
`df195b09a16fadf004919623c39d37ddbec0c67645172e2d1dc1acdafff3c654`.
No production option was changed.

### µTP feedback across overlapping repair blocks

The socket-free exact-stock archive proof `1d08f13` continued one
connection across overlapping repair blocks, sequence wrap, parity
expiry and checkpoint rollover. A single authenticated envelope carries
the stock ACK with its recovery provenance. Clean-only first-send ACKs
train stock timing and growth from actual arrival; mixed ACKs retire
flight without either. Repaired loss was not counted a second time
after a genuine stock SACK/RTO cut. A later clean block still trained
stock growth. Lost, stale, reordered and duplicate envelopes, fallback
and the 1,402-byte IPv4/UDP proof MTU passed ten race-test repetitions.

This solves one-shot ACK starvation in the proof, not the WAN target.
At 200 ms the 128-slot ledger is limited to about 6.45 Mbps even with
instant reclamation at one RTT. About 993 useful slots are needed for
50 Mbps before checkpoint or reorder headroom. The next prototype also
has to admit native data safely when it beats the block manifest.

## The Ext/TCP tail wait cuts engine drops but loses throughput

One matched, cold eight-second AWG Ext/TCP SOCKS download pair used
seeds 47031/147031 at 200 ms RTT without injected loss. Both arms used
the same sealed, `3234b43`-derived lab binary. The packaging-only
`e0d75cc` allowed the hashed reducers without changing the binary.
The treatment waited up to 1 ms for a dequeue at the last slot of a
TUN batch when the 256-packet engine queue would otherwise reject it.

| Arm | SHA-verified Mbps | Loaded ping p95 / max (ms) | Hub engine drops |
|---|---:|---:|---:|
| Stock | 61.458 | 226 / 271 | 1,985 |
| Tail wait | 48.242 | 229 / 271 | 424 |

The stock recovery wait never activated, so the treatment ran. Of
55 tail attempts, 14 blocked, 49 admitted the packet, and 10 admissions
followed a dequeue wake. The maximum measured wait was 1.211 ms,
including scheduling. Both receipts verified with 40/40 replies,
drained netem and zero netem, endpoint qdisc or link drops. The lower
drop count accompanied lower delivery and is not evidence that the
wait improved the bottleneck. Initial ready RTT also differed (201 vs
252 ms). The treatment missed the follow-up gate. Keep it out of
production and do not count this delay-only diagnostic as qualification.

Fixture binary SHA-256
`c0ec37c269c7b0042cb19ff81841147b69fa41fd2bb5c160760914027d8b6af6`.
Raw `summary.tsv` SHA-256
`d960ead3d73cc6b99b3ee6543a22068a6dc0c052b74f49c2369956501d751b59`.
Raw `tail-readback.json` SHA-256
`8de5aaffd98300409c1e90263b8a639ffbd9cdc9139360f69aa35bb830c81149`.

## Req/TCP relay pacing preserves 50 Mbps but relocates backlog

The sealed `90dd6b6` pair compared the existing private authenticated
hub relay uncapped against a kernel `SO_MAX_PACING_RATE` of 8,750,000
bytes/s on its inner hub-to-client BBR socket. Both arms used the same
binary and 8 MiB effective relay send buffer. Scope was real single-flow
AWG Req/TCP SOCKS download with an eight-second send window, seed
47031/147031, 200 ms RTT without injected loss and original CUBIC at the
private origin. The rate was read back from the actual socket and its
sampled ACK progress was consistent with the cap (69.125 Mbps).

| Arm | SHA-verified Mbps | Loaded ping p95 / max (ms) | Relay sender unsent p95 | Outer hub sender unsent p95 |
|---|---:|---:|---:|---:|
| Uncapped | 105.188 | 425 / 429 | 2,247,240 B | 2,803,860 B |
| 70 Mbps pacing ceiling | 57.361 | 240 / 300 | 6,155,080 B | 0 B |

Both receipts verified with 40/40 replies, drained netem and zero netem,
qdisc or hub engine drops. Median inner relay RTT fell from 343.469 to
205.074 ms. Its unsent backlog grew, however. From 2–7 s the estimated
queue service time also rose at the hub origin-facing receive socket
and at origin send as arrival or delivery rates changed. These are
per-leg estimates from 9/7 samples, not additive ping delays. The cap
alone fails the 220 ms loaded gate even without loss. It does support
isolating a bound on *unsent* bytes at the inner sender without shrinking
its congestion window or testing an unrelated outer socket. No default
changed and this pair is not qualification evidence.

Raw `summary.tsv` SHA-256
`49a69caa411c86f1f8e89c7d3eaea5123fe24cf8b1d9d1ac941e3996c81baa23`.
Raw `req-relay-pacing-pair.json` SHA-256
`f3703c879d087d222cede83ce6324b4f2bb7fd3bfdcbde088fae3d87683b47fb`.

## The guarded TLS Ext/TCP relay passes the delay-only download screen

The sealed `9bfeaf0` pair compared stock routed NAT against a hub TCP
relay on the selected, authenticated TLS Ext/TCP carrier. With relay on,
the hub terminates the client TCP flow, dials the same private origin
and uses an 80 Mbps pacing ceiling on the inner BBR stream. Both arms
used the same binary and CUBIC origin, real SOCKS and Linux TUN, seed
47031/147031, an eight-second download window and cold 200 ms RTT with
no injected loss. The relay receipt matched the actual admitted TLS
tuple and the hub read back the 10,000,000 bytes/s kernel setting.

| Arm | SHA-verified Mbps | Loaded ping p95 / max (ms) | Origin TCP median RTT (ms) |
|---|---:|---:|---:|
| Relay off | 20.058 | 224 / 249 | 200.808 |
| Relay on with 80 Mbps ceiling | 66.443 | 205 / 248 | 0.029 |

Both receipts verified with 40/40 replies, ready RTT around 201 ms,
drained netem and zero netem, qdisc or hub engine drops. Median inner
relay RTT was 200.554 ms. The two arms do not separate the effect of
relay termination from pacing. This is a candidate for the exact
200 ms / 1% test, not a result under loss or an upload result. No
production option changed.

Manifest SHA-256 `fb11e98660b06e7d729f3f55d6bbc19b5bae7ee308f4c454c41580614b18f1d2`.
Fixture binary SHA-256 `a150c4ecf5299575daecb9e91b3378c05b2db7f7d2bf60e7505f6f67039e8dc3`.
Raw `summary.tsv` SHA-256 `d8a97d8e1fb44ac0a45f987f3fc1458acc2320d1b51364003f83b783d207119a`.
Raw `tls-relay-pair.json` SHA-256 `b4c0f14be4d53a7e59fd6e2f5624cdab9427f02fc736174f37e8a840bba88e54`.

## The µTP ACK ledger reaches target flight in a capacity control

Archive proof `7fccb8a` extended the exact stock socket-free harness to
1,280 slots for outstanding and unreclaimed records. With 1,024 slots
in the initial stock congestion window, the event-clock test emitted
1,290,240 useful µTP bytes in 192 ms, charging 1,596,928 IPv4/UDP bytes
to the forward budget. That is about 61.9 Mbps of forward wire capacity
per 50 Mbps of µTP payload before retries, reverse traffic or upper
framing. Twelve repaired slots used 13 bytes of sparse ACK provenance.

The test lost an ACK, checkpoint and floor echo. It exercised the cap
with 1,024 retired and 256 still outstanding slots and only reopened
admission after an authenticated echo. A separate case expired all 64
held pre-manifest records without holding an unrelated stock flow or
granting ACK credit. The next witness needs actual socket startup and
authenticated parsing across many blocks. Initializing the test window
at 1,024 slots proves capacity, not that µTP grows that window on a
cold, lossy path or delivers 50 Mbps through SOCKS.

## TLS Ext/TCP relay under 200 ms RTT and 1% loss

The sealed `f6ae0d4` runner used the **same fixture binary** as the
delay-only TLS Ext/TCP pair. Both arms kept a real cold single-flow
SOCKS download, eight-second send window, original CUBIC origin and
the independently seeded 100 ms / 1% qdisc in each WAN direction
before attach. The relay-on arm again verified the selected TLS tuple
and actual 10,000,000 bytes/s inner BBR cap.

| Arm | SHA-verified Mbps | Loaded ping p95 / max (ms) | Realized loss c2h / h2c |
|---|---:|---:|---:|
| Relay off | 3.369 | 583 / 607 | 1.2306% / 1.0423% |
| Relay on with 80 Mbps ceiling | 35.147 | 603 / 765 | 1.1833% / 1.1452% |

Both receipts verified with 40/40 replies, ready RTT around 201 ms,
drained netem and zero endpoint qdisc or hub engine drops. Median
origin TCP RTT fell from 264.258 to 5.598 ms. Median inner WAN relay
RTT was 277.503 ms, versus 200.554 ms in its delay-only control.
The split removes much of the origin-side throughput limit even with
loss, but does not prevent the WAN-side loaded latency tail. This is
one matched download pair, below both thresholds in the relay-on arm.
The receipts and TCP samples do not locate the first missing byte or
join it to a particular delayed probe. No production option changed.

Manifest SHA-256 `464d4a948a48864e1ab09b658500d02075f99ebae969fd96a1b817bd720bc1bd`.
Raw `summary.tsv` SHA-256 `107a0fdbf564692de65ed1055a309201f51d77606a730a37f14f18548af8e9b5`.
Raw `tls-relay-pair.json` SHA-256 `dd9433f716d6983fac535c2485dc01f80113765f45034d2329cff8f5e7308588`.

## Req/TCP caps the inner unsent queue but leaves the cold latency tail

The private `2a272db` fixture used an unchanged 70 Mbps BBR pacing
ceiling in both arms. Only the authenticated inner hub-to-client socket
gained 128 KiB `TCP_NOTSENT_LOWAT` in the treatment. Its 8 MiB effective
send buffer remained fixed. The same-binary pair was a cold eight-second
AWG Req/TCP SOCKS download at 200 ms RTT without injected loss, seeds
47031/147031. The accepted option readbacks were 4,294,967,295 and
131,072 B, respectively. Both arms verified SHA, answered 40/40 pings
and drained netem with zero netem, endpoint qdisc or hub engine drops.

| Arm | SHA-verified Mbps | Loaded ping p95 / max (ms) | Relay sender unsent p95 | Origin sender unsent p95 |
|---|---:|---:|---:|---:|
| 70 Mbps ceiling only | 57.050 | 246 / 325 | 6,264,328 B | 1,996,488 B |
| Same ceiling and inner low-water limit | 55.960 | 248 / 297 | 187,884 B | 2,871,064 B |

In the sampled +2–7 s window, relay ACK progress remained close to the
cap (68.923 / 68.861 Mbps). The relay's unsent backlog shrank, but the
origin's grew by 874,576 B. Loaded p95 did not improve. All 8 control
and 11 treatment replies above 220 ms occurred in probe sequences 1–15.
The maxima for sequences 16–40 were 206 and 216 ms. This localizes an
arrival-time pattern without locating a particular queue or loss.
The initial readiness RTT also differed (496 vs 352 ms). Keep the
cold gate unchanged and trace the first three seconds rather than
tuning another steady-state cap. This pair fails the latency gate even
without loss. No production option changed.

Fixture binary SHA-256 `863d20065b1494760b35843b74672489dc7359be660f4f8acced68fade1049ce`.
Manifest SHA-256 `c6e5507ead2bd54f10c6f075c5183705af5d6e27d1c7d0297cbf2592c567d208`.
Raw `summary.tsv` SHA-256 `7c6661a8b15e28cd77e62b07e8620d06cb24838cc9cdbbf8334c892b3e48aae1`.
Raw `req-relay-lowat-pair.json` SHA-256 `6ba97c818486ff9a0c8ebfed7bf7e5e85371ce55a51b727416a924fd4a9b8e41`.

## Ext/TCP cannot safely borrow eight more dequeue slots as-is

The recorded AWG Ext/TCP FIFO could fill and drain within milliseconds.
That suggested testing a nonblocking increase from 16 to 24 queued
packet reads under pressure. The exact AWG caller has 32 slots, but
the stock repair wrapper uses the remainder to drain ready controls
after processing the originals. The `c535404` archive unit test used
the stock control FIFO and drain. With 16 ready controls, 16 originals
left room for all controls, while 24 originals left eight queued.
Checking ready controls before the read is insufficient because more
can arrive during the read or be generated by the originals.

No wider dequeue was built or run. The same source pin stages only
observation of exact post-policy offers, admission, read and retirement,
and ready controls before and after the stock drain. The 256-entry FIFO,
16-packet read cap and wire behavior are unchanged. Offline race tests
covered the stock and native egress, stale owners, accounting and FIFO
order. The sealed source is not a runnable fixture or a benchmark result.

Source assembly SHA-256 `6c6f4bb99986f7256ea7599131c0f3b7581a5549f9304f9eaaf79d81d4953b96`.

## The multiblock µTP repair prototype cannot start with a full block

The sealed `3b93a48` test ran once on real UDP sockets in an isolated
loopback namespace, with no WAN, TUN or SOCKS traffic. The normal case
used the stock handshake and 1,382 B initial congestion window. Only one
of 16 native records fit. The incomplete block could not produce a
manifest, and the held receiver record could not earn clean ACK credit.
The unrelated unnegotiated flow on the same receiver completed its
exact receipt. The test passed by reproducing the stall in the repair
prototype, not by delivering protected cold traffic.

The separate capacity control explicitly initialized a fresh connection
with 1,290,240 B of congestion credit. It verified that many useful
bytes across 64 overlapping blocks, charged both directional budgets
with zero denials, and handled a lost manifest and lost floor echo.
After parity expiry, the real stock SACK retry delivered another
20,160 exact bytes without training fresh RTT or cutting the window a
second time. This control does not measure a WAN rate or show natural
growth. To remove the startup dependency, a candidate needs to verify
and release a native prefix as it arrives, before the final repair
block is complete, while keeping missing or repaired ACK provenance
distinct from clean credit. No production behavior changed.

Fixture binary SHA-256 `3d737b974efc8236a0a45d8804c679647e778acc687a323b60bc42fc0edc541c`.
Raw `witness-race.log` SHA-256 `040d4655ad31ae9658166d6963cecc13d71ebd6c089c47e53c4022a587a8c775`.

## The passive Req/TCP identity capture is censored at clean-line rate

Source `3ea10f2` ran an eight-second AWG Req/TCP clean stock SOCKS
download with a separate 250 ms, receive-only digest observation window.
It verified 542,283,572 application bytes at 540.334 Mbps, with 40/40
replies and 8.47 ms loaded p95. This independent transfer receipt does
not establish whole-packet identity between the WAN hooks.

Both hooks reached the 2,048-event cap, saw partially checksummed
packets with stock offloads, and dropped capture records (1,944 at
hub WAN and 2,768 at client WAN). The exact reducer therefore censored
both directions and found zero valid digest pairs. No absent record is
evidence of an erasure. A positive control needs an attested checksum
boundary and a much narrower bounded capture or lower observation
overhead. A checksum-offload change, if used in the test, makes that
control a separate regime. No traffic was replayed or repaired.

Observer seal SHA-256 `cad172f6b7c019b9dc29c8ca5e3c1b845e252360c47f8d9106d9797f4541c674`.
Raw `result.json` SHA-256 `abeec57273879b3fe07de0055111ee3893bfc865453b81f30257b0bd016247c7`.
Raw `native-identity.json` SHA-256 `02690ab2575c44fcd5a483ad18a842cc6be0414806f02d91e1787fed27049983`.

## Req/TCP cold trace kept the receipt but lost the client TUN tap

The observer used the same `863d2006` cap-only binary as the inner
LOWAT pair. On one cold AWG Req/TCP SOCKS download at 200 ms RTT with
no injected loss, the application verified 66,824,720 B at 56.574
Mbps, with loaded p95/max 233/298 ms, 40/40 replies, zero netem or
hub engine drops and a drained link. It still missed the latency gate.

The early client TUN bind succeeded, but its `recvmsg` then failed with
`ENETDOWN` before a packet was captured. Six other captures passed
their checks and reported zero drops. The readiness echo was observed
at hub TUN, hub egress and origin in both directions. The hub TUN
request-to-reply interval was about 0.155 ms out of the measured
303.097 ms echo. The remaining time cannot be split between the client
and either WAN direction without the client tap. No full loaded probe
join was verified. Fix the observer's pre-link-up lifecycle without
changing attach, traffic or probe timing. The valid application receipt
does not validate the incomplete trace, and neither qualifies a mode.

Manifest SHA-256 `0d17c5e7389514305d21f7ae39050582e5987e5e977db6e13d6fc90ab0888e1e`.
Raw `summary.tsv` SHA-256 `10e4b66bd92eec609662bc1d4d47a2fe07043c916261f0d67a45c62c0e958124`.
Raw `req-relay-cold-trace.json` SHA-256 `d13c9fdaf5f8fff01f22579203043c4bcc75c26439e7be4b3845da7f9d119c53`.

## Ext/TCP pressure ledger attributes all 889 hub drops to multisegment reads

The stock-only `3ddad9c` observer kept the original GSO/TUN path,
256-entry FIFO, 16-packet read cap and wire behavior. One cold AWG
Ext/TCP SOCKS download at 200 ms RTT without injected loss verified
60,165,784 B at 56.100 Mbps. Loaded p95/max were 230/271 ms, with 40/40
replies, 200.810 ms ready RTT and a drained link.

In active complete bins the observer counted 47,441 eligible offers,
46,552 admissions and 889 full-queue drops (1.874%). All 889 occurred
across 95 multisegment pressure batches, with peak depth 256 and up to
35 segments in an observed pressure batch. Lifetime totals reconcile
at 50,030 offers, 49,141 taken, 889 full and no unavailable, retired,
injected or read-rejected packets. The 114 sampled ready-control events
left no ready control queued. This last result is not a guarantee of
control headroom if the reader takes more than 16 originals.

The queue dropped real packets despite zero configured WAN loss. A
candidate should smooth the burst before admission and measure whether
it reduces loss per eligible offer without moving drops or delay to
another queue. The counts do not distinguish a sub-millisecond sender
pacing stall from another service limit or explain a particular late
probe. This was an observer-only download, not a qualification run.

Fixture binary SHA-256 `5ce579a51a11434aa453960e682c86ebf01a1c357a08d4e4fc8435d1c3264fcc`.
Raw `summary.tsv` SHA-256 `e03e227b18025519d5307d59b34fe19d3d265ba159163b0cc6a162b47b35da58`.
Raw `pressure-readback.json` SHA-256 `8d1eefb36b7550083e83a2fbb242e8a0f09ae30f9f50da114fa8c0e7ea236469`.

## The µTP retirement ledger has a separate steady-state ceiling

Read-only review of the `7fccb8a` ledger found a second constraint
besides the 16-record cold-start dependency. A slot stays charged
until the sender sees the authenticated floor echo. The record must
reach the receiver, its ACK must reach the sender, the checkpoint
must reach the receiver, and its echo must return. Even with no
processing or loss this is two RTTs. At 200 ms RTT, 1,280 slots and
1,260 useful bytes per slot bound sustained µTP payload to 32.256 Mbps.
50 Mbps requires at least 1,985 such slots before framing, missed
echoes, reorder margin or retries. The one-flight seeded test never
demonstrated faster reuse.

The append-only prefix can remove the initial circular wait only if
genuine clean ACK credit progresses when an early prefix is lost or
reordered. A lost predecessor and one packet in flight leave no later
SACK evidence before the 40 ms hold expires. A singleton prefix also
adds about 7.8 Mbps of forward metadata at 50 Mbps of µTP payload.
Keep the cold-start mechanism, steady credit lifecycle and wire budget
as separate proof obligations. Do not select a larger congestion-window
floor to bypass any of them.

## TLS Ext/TCP full-window observation hit a mixed-direction order guard

The sealed `953e277` observer ran one cold relay-on TLS Ext/TCP SOCKS
download with the existing 80 Mbps inner cap, 200 ms RTT and 1% loss
independently in each WAN direction. The application verified 21,861,008
B at 14.143 Mbps, with 40/40 replies, loaded p95/max 588/604 ms,
201.274 ms ready RTT and a drained link. Realized loss was 1.2166% and
1.1179%. This independently valid receipt is below target. Its difference
from the earlier 35.147 Mbps scoped relay run is not an estimate of
observer overhead without a matched comparison.

The originally sealed reducer censored the timing attribution at the
hub WAN hook. Inspection of the immutable 40,862 header records found
one correct outer port throughout, monotonic dequeue time, and no
backward timestamps within a direction on either tap. Interleaving
directions produced three backwards timestamp steps on client WAN
(largest 1.885 µs) and thirteen on hub WAN (largest 26.121 µs).
Neither capture reported socket drops, omissions or missing timestamps.
An offline reducer can check each direction separately while retaining
per-record clock brackets and treating overlapping cross-direction
times as ambiguous. The original censor stands. It proves neither an
ordered-delay bound nor an improvement under loss.

Manifest SHA-256 `b054b205d3641b23436ed111f4ce8200c15871327b6edfc1ae2430232df0652a`.
Raw `summary.tsv` SHA-256 `7be0a97c48e085f07a8bf2c458fa35052f3ca1ef47da08eb9737c5b8bfa348dd`.
Raw `ordered-release.json` SHA-256 `f47b1fa1a963c6ac86dea28f2cd724f8dba1071862d5512f99adfb3d9d47c412`.

## The repaired Req/TCP trace separates WAN and local echo time

The successor changed only the bounded observer lifecycle so it waits
for the exact TUN to be up. The workload and fixture binary stayed the
same. In a separate cold AWG Req/TCP cap-only SOCKS run at 200 ms RTT
and no injected loss, the application verified 56.447 Mbps with loaded
p95/max 259/300 ms. All seven capture devices reported zero drops and
the observer verified readiness plus all first 15 loaded echo stages.

| Probe | Client TUN to hub TUN | Hub TUN to client TUN | Hub and origin in between |
|---|---:|---:|---:|
| Readiness, before SOCKS | 262.748 ms | 100.450 ms | 0.195 ms |
| Loaded 1 | 107.910 ms | 191.671 ms | 0.093 ms |
| Loaded 8 | 181.318 ms | 108.941 ms | 0.126 ms |

The hub-to-origin part was at most 0.179 ms for the 15 joined loaded
probes. Of 14 loaded replies above 220 ms, six were after probe 15,
including a 259 ms reply. They were outside the stage trace window.
The previous LOWAT pair had all excess confined to the first 15.
Do not treat that timing pattern as universal or join an individual
echo to an opaque carrier TCP record without an identity proof.
The location is now bounded to one or both TUN-to-TUN legs, including
endpoint wait, not to a particular sender queue. The mode still misses
the latency gate without injected loss.

Manifest SHA-256 `008391ac00a717f07b1c604254b0a35bb4c99724fa8a63e2d5b76300b7e02879`.
Raw `summary.tsv` SHA-256 `b2ca03a167c993c1cad0b57fe06e8c9495e176f2034b4069972a3c8fa86c6ebc`.
Raw `req-relay-cold-trace.json` SHA-256 `35173a82e2a0ad2624a697a7fb7fd410a2583d04266ad9d5fb05686c611b7b05`.

## µTP prototype earns early ACK credit in a socket-free cold proof

`56bae93` allowed the receiver to verify the exact native first-send
prefix before the full 16-record manifest was complete. With 100 ms
simulated propagation each way, no window seed, and one deliberately
lost and resent prefix, the archived stock code grew the congestion
window from 1,382 to 4,117 to 63,337 B. It delivered 60,480 exact useful
bytes across three codewords in 1.431 s of event time. The first RTT
sample was 220 ms, including prefix retry delay. A separate expired
hold could only settle by genuine stock RTO and authenticated native
retry, without clean growth. These are startup mechanism assertions,
not an actual throughput or fairness test. The multiple-RTT retirement
limit and forward wire budget still need their own sustained proof.

## TLS wire-only reprocessing finds repairs but cannot join protected release

Offline successor `6d96202` validated the same 40,862 sealed WAN headers
with the mixed-direction order issue resolved. In the covered first
nine seconds it found 8 client-to-hub and 6 hub-to-client positive
overlap repairs joined to matching original byte ranges. One of the
six also had a strict first return ACK join and a receiver gap bracket
of 199.904–200.225 ms. These are validated subsets, not the total number
of losses or a measure of p95 across probes.

Protected release remained censored. All 17,848 client RX markers were
invalid because the observer expected a packet count of one from a
pinned Linux TUN method that returns bytes written. The archived flag
does not preserve the underlying return count and error separately.
It cannot be retroactively changed to success. The original censor
remains in place and the reprocessing establishes no removable p95
bound. A successor must attest the adapter's byte-count contract before
joining the unmodified probe path to a particular repair. No replay or
new traffic was used in this reduction.

Raw `postflight-demux.json` SHA-256 `43117215cd9f9db49dd3feae35e5a4ae76f6383d2586a554181823c8c16daa55`.

## The Ext/TCP burst capture does not support a blind TUN rate cap

Reanalysis of the sealed `3ddad9c` pressure run found that the 95
drop-bearing GSO reads began at median depth 254 out of 256. The median
gap between pressure-batch returns was 48 µs. Across 486 matched
in-window marks, the local writer syscall p95 was 38 µs, while
write-to-frame p95 was 114.035 ms and sampled router residence p95 was
1.083 ms. The hub TUN qdisc showed no drops or backlog at its ten
snapshots. Those snapshots do not resolve sub-millisecond bursts.

The busiest recorded 20 ms offer bin carried 2.19 MB. Feeding the
same offered bytes to an ideal 100 Mbps pacer would leave at least
2.16 MB at one bin boundary, about 173 ms of service. This does not
predict the response of TCP to pacing, but it rules out treating mere
queue relocation as a gain. A GSO skb may still be a single qdisc
release unit. Before selecting a treatment, reconcile its actual
segment-release burst with router admission and downstream service,
and verify that pacing does not introduce another standing queue.

## Req/TCP pre-SOCKS delay preceded departure at the client WAN tap

Reanalysis `2a60b8d` used the repaired, sealed cap-only trace. Exact,
unique outer TCP range matches in the readiness and first 15 probe
brackets numbered 1,986 client-to-hub and 7,123 hub-to-client. Maximum
tap transit was 100.289/100.434 ms, respectively. Neither receive tap
showed later bytes waiting above a sequence gap in those windows.

At readiness no new client payload left the WAN tap for 138.257 ms
after the TUN request. The next payload departed 2.692 ms after an
incoming segment acknowledged the previous exact prefix and carried
17 data bytes. This is a timing coincidence at a confirmed stream
boundary, not proof of congestion-window exhaustion, a credit receipt
or the echo's wire identity. Under load the same explanation did not
fit every probe. During delayed request 8, outbound data resumed
within 1.828 ms of the TUN request and 272 exact arrivals advanced
the receiver's in-order prefix. The observer did not match individual
echoes to the encrypted bytes or cover the later six violations.

These observations make the local Req service boundary the next
useful discriminator. Measure usable credit, writer-lock and actual
socket acceptance separately before changing either the congestion
setting or credit budget. The 12,288 request-window constant is a
maximum, not a readback of how many requests were initially sent.

## TLS Ext/TCP v2 verifies protected writes but not every probe bracket

The `c280793` observer sealed with the Linux NativeTun byte-count
contract ran one new cold TLS Ext/TCP SOCKS download with the same
80 Mbps relay cap and independently shaped 100 ms / 1% in each WAN
direction. It verified 37,078,376 B at **32.206 Mbps** and loaded p95/max
**599/624 ms**, with 40/40 replies, zero hub-engine drops and drained
netem. Realized loss was 1.1824% / 1.1471%.

All 30,240 client receive markers passed the native TUN byte-return
contract (including 10-byte virtio header), and all 10,445 hub receive
markers passed the separate router packet-count contract. The original
v2 reducer still censored the full result at probe 11, whose causal
ordering or RTT stage bracket did not satisfy the exact join. Preserve
that verdict. Individual validated probes can be useful, but a rejected
probe cannot be replaced with a successful timing or assumed to have
no removable delay. This case is neither a qualifying rate nor a
verified full-probe latency bound.

Manifest SHA-256 `ec048f287110023176b09a1dda211f9f7975effb18f6ddd60eeb3685a0be216a`.
Raw `summary.tsv` SHA-256 `2a6821cc2d256bc06ff6b490936acca9987d91e016003397ff5cbec7f892c43e`.
Raw `ordered-release.json` SHA-256 `758663e3b78e9e66b7dea92bf93548e748a12c9b73166d35c83f0e52713ffda7`.

## TLS Ext/TCP observed repairs alone do not reach the 220 ms gate

Independent per-probe reprocessing of the same v2 capture joined 36
of 40 probes. Four still failed strict causal or RTT checks. The
original global censor was not rewritten. In a counterfactual that
accelerates the observed eligible gaps to 20 ms, preserves measured
non-gap work and gives every rejected probe an unrealistically
favorable zero RTT, the p95 still bottoms out at **243.467 ms**.
That result bounds an observed-gap-only fix. Unknown gaps, changed
segmentation, unresolved tails or a reduction in sender/backpressure
delay could change the result. It is not a global impossibility bound.

The local hub turnaround upper p95 was 1.372 ms and both protected
TLS write-call p95 values were below 0.188 ms. Four joined probes
still exceeded 220 ms in that optimistic calculation. Probe 1 had no
modeled gap and remained at 249 ms, with about 148 ms between the hub
protected write start and complete receipt of its own outer span.
Separate the span's sender-side departure time from direct transport
and prefix release before treating the remaining delay as another
loss-repair target. No new traffic was used for this calculation.

Raw `postflight-v2-all-probes.json` SHA-256 `37d032d248b73628a89792ba44e4ea4830bafdf19b2660ce1157cb00fdc3d511`.

## TLS Ext/TCP selected byte ranges separate three sources of latency

The immutable v2 trace includes protected write offsets and WAN taps
before and after netem. Readback of four residual probes located
different delays. Probe 1's hub reply span took **47.881–48.042 ms**
from protected write to complete departure before netem. The matching
wire copy then crossed in about 100 ms. For probe 7, the first client
request copy did not arrive in the checked trace. The exact matched
repair departed about 369.5 ms after it and also crossed in about
100 ms. Probe 24's reply span arrived at the client on time, but
took **25.848–25.990 ms** from span receipt to the protected release
bracket. Probe 38 had about 22.3 ms of client-side and 33.6 ms of
hub-side pre-netem departure delay, plus a hub-to-client prefix wait.

These are different boundaries. Neither the local origin RTT, a
single standing queue, nor only one class of retransmission accounts
for them all. The older delay-only relay also had a late first probe
(248 ms), but no matching protected extent trace. Do not equate its
queueing stages with this combined run or change congestion settings
based on an unexplained pre-departure interval.

Raw `postflight-v2-selected-extents.json` SHA-256 `09a1aea0bd3eb65b40d51a598272853953cb184159d1c464ea699da326068f18`.

## The µTP proof reuses slots without a second RTT, but the loss cut remains

Socket-free archive `278b31f` ties retirement to the next authenticated
opening using an exact ACK the receiver issued and the sender accepted.
It no longer waits for a separate floor echo to reuse credit. Ten clean
stock ACK waves at simulated 200 ms RTT grew the unseeded native window
from 1,382 B to 1,935,697 B before an authenticated drained cutover.
Two successive windows delivered 1,290,240 exact bytes each. A lost
opening, an unsupported signed anchor and a replay gave no ownership
or credit. The charged retry exercised actual reuse. A capped old
anchor failed closed and a fresh authentic STATE restored progress in
a separate anchor-pressure test. The 512 anchors are sampled at most
once per 1.25 ms without limiting ordinary ACK processing.

There were 12 controlled original losses in the second window. The
repair receipt did not count those as clean feedback. Stock congestion
control cut the window from 2,097,152 B to 1,048,576 B. At 200 ms that
is only 41.94 Mbps of ideal flight capacity before overhead. The test
showed a short next block, not sustained target-rate recovery. The
clean lead-in is not a WAN cold test. Keep the retirement, congestion
and actual paced wire validation separate before promoting any change.

## TLS Req/TCP stalls under loss without exhausting request credits

The stock-only `8d79698` observer ran one cold real SOCKS/TUN case per
direction at 200 ms RTT and 1% independently seeded loss per WAN
direction. Both single transfers retained the authenticated TLS Req
carrier, used an eight-second send window, verified the SHA receipt,
answered 40/40 pings and drained netem. Local qdisc and hub-engine
drop deltas were zero.

| Direction | SHA-verified Mbps | Loaded ping p95 / max (ms) | Loaded ACK plateau time | Overlap with recovery samples | Observed empty-credit time |
|---|---:|---:|---:|---:|---:|
| Down | 3.038 | 612 / 760 | 3,482 ms | 2,397 ms | 0 ms |
| Up | 15.153 | 849 / 958 | 2,156 ms | 1,955 ms | 0 ms |

Most loaded ACK plateau time coincided with queued or in-flight outer
data. Neither endpoint recorded a demanded empty-credit wait above
the observer's 1 ms threshold in either case. Only small writer stalls
appeared. This favors investigating ordered outer loss recovery over
enlarging the fixed Req credit window. These are sample overlaps, not
causal assignments to individual late pings. Both directions remain
well below qualification. No relay or production option changed.

Fixture binary SHA-256 `e2b84141db8fc37f25ecd2fc9c79c0fe1b49ffed2aef1951e7ba36b12166ed07`.
Raw `summary.tsv` SHA-256 `9732ed9008ab0198bf59bdda6b4935f8fc3bd400f2a060f09b3bf1d6220fbdaa`.
Raw down/up readbacks SHA-256
`0501a73baad68dc5dc1733c37f070207d34f82829d8e035cba6d7191b1b32ff9` and
`59c207ad41c8a0234a6e1943b316155e40895f7ac4bfadca9dccfdc031303fd9`.

## Ext/TCP outgoing-TUN observation stopped at scoped endpoint parsing

The `748cd70` observer reused the exact original stock pressure binary
and did not change offloads or qdiscs. Its independent cold SOCKS
download receipt at 200 ms RTT without injected loss verified
39,989,844 B at 36.367 Mbps. Loaded p95/max were 244/267 ms, all 40
probes replied, netem drained and the hub engine rejected 302 packets.
That rate cannot be attributed to the outgoing tap, which never armed.

The preflight rejected the real socket endpoint `10.77.0.2%ctun:51003`
when it tried to convert the unstripped endpoint string into a port.
No outgoing-TUN metadata was captured. The independent stock pressure
ledger and qdisc samples do not substitute for it. The next observer
must validate the interface scope and exact tuple before accepting the
port. A late capture start must be reported without delaying the cold
body gate to obtain a complete trace. No live retry, treatment or
qualification follows from this artifact.

Observer seal SHA-256 `02c329e1da9074dacb2480f48bd7d2276ab92288a7608cc842230619fa827b8f`.
Raw `result.json` SHA-256 `e23a299d8a2afbe6b1234b974335664732513ede8404dc9a63b758b33ab966fd`.
Raw `htun-evidence.json` SHA-256 `af30767b36bd87a7c9f0b5cfcb0d64229a9258e285958d23f25e2e0538fa6716`.

## AWG Req/TCP writer trace confirms a demanded startup credit wait

The bounded `fcc98a58` observer traced both exact carrier sockets in a
single cold cap-only SOCKS download at 200 ms RTT without injected loss.
It verified 64,463,600 B at 57.055 Mbps with loaded p95/max 248/298 ms,
40/40 replies, zero hub-engine drops and drained netem. Readiness was
540.325 ms. The same-binary 70 Mbps offered-load localhost control
delivered 69.957–69.995 Mbps with the revised observer off or on. That
only calibrates local instrumentation overhead, not WAN equivalence.

Both endpoints initially advertised a 32-credit active window and
primed 32 credits out of the possible 12,288. The client had a demanded
usable-grant wait of 197.045 ms before SOCKS, overlapping readiness by
83.461 ms. While it was active, exact TCP_INFO showed 9 unacknowledged
segments vs cwnd 11, zero unsent bytes and zero retransmits. The grant
queue started empty. This labels a real Req wait, not the identity of
the protected readiness echo or the sole cause of the 540 ms RTT.
The hub logged three such waits totaling 62.566 ms in the first three
seconds under load. This trace showed no ≥20 ms waits in the scored
tail. It does not explain the separate earlier trace's late spikes.

The next candidate measures whether a modestly larger initial credit
budget removes that wait without increasing standing queue, changing
the wire format or limiting steady-state service. No treatment or
combined-loss qualification was run in this artifact.

Fixture binary SHA-256 `a5355c321ecab3da886b0c9417dd4c2a90428b8300d3c350dce714afc36d1c99`.
Raw `summary.tsv` SHA-256 `d4601b74435c06f6b3fe818b0c2432ccc1e5af02a788011d04f68f2aff2793c7`.
Raw `req-relay-writer-trace.json` SHA-256 `2e3c2298054b85876a73d3fea7461b56404bd42dae3783f230be1d233549b16f`.

## TLS Ext/TCP hub fq does not advance under combined loss

The paired `0ffdcbb` lab used the same authenticated relay-on binary,
80 Mbps inner pacing cap and full cold SOCKS workload in both arms.
Only the private hub WAN root changed from `noqueue` to stock paced
`fq`, before SYN. Both arms kept independent 100 ms / 1% in each WAN
direction, 8 s and 40 loaded probes. The real application receipts
verified, netem drained and the hub engine and changed qdisc recorded
zero drops.

| Hub WAN qdisc | SHA-verified Mbps | Loaded ping p95 / max (ms) | Realized loss c2h / h2c |
|---|---:|---:|---:|
| noqueue | 30.961 | 597 / 623 | 1.1125% / 1.1484% |
| fq | 24.913 | 619 / 764 | 1.1251% / 1.1276% |

The control's generic protected-span startup departure p95 bracket
was 5.771–6.060 ms, below the 20 ms predeclared activation guard. The
`fq` arm's extended timing observer was independently censored at a
stale or inconsistent kernel timestamp. The pair does not establish a
mechanism effect. The valid receipts do not justify promoting the
change. Do not retry by weakening the clock threshold or substituting
socket backlog for actual departure.

Manifest SHA-256 `2f371201fe96ed3ddfe9957bcad6d5164413617ca9dd5786474e626295b18fc9`.
Raw `hwan-pair.json` SHA-256 `62e5f310ee5222e1d5ea98c618bde4c271d3f6ac700066a1ddd85e69fb59f2e5`.

## The µTP atomic-opening loopback witness stopped at its final guard

The single private `23ff84e0` UDP run used real sockets, stock native
startup and no WAN, TUN or introduced DATA loss. It read two exact
20,160-byte blocks with SHA. One authentic opening was withheld after
its real charged receipt. The old anchor survived 400 ms wall time and
was refused at 720.470 ms. Only 448 selected anchors were recorded,
so this exercised age-out, not ring overwrite. A fresh genuine STATE's
opening reclaimed the old floor and admitted the next block before
another confirming ACK. Both wire meters recorded zero denials.

The run nevertheless **failed** its compound final receipt/accounting
guard. The log does not identify which individual predicate failed.
Keep the positive sub-observations separate from the failed overall
test. The successor needs an exact end-of-test field readback and must
distinguish live decoder storage from outstanding data or incorrect ACK
credit. Neither this run nor its charged STATE pressure is a sustained
flow, WAN rate or qualification result.

Fixture binary SHA-256 `0a40f0a8fd4034096a8811cefaca02d995ce590e035739e80bfc82b75b195dd0`.
Raw `witness-race.log` SHA-256 `0b9d3ae434d9db58df936782ad36625be93a18159de07d2e031c2e084d11a71c`.

## AWG Ext/TCP outgoing TUN bursts reach the engine's full queue

The repaired `f372eb5` observer's cold stock download at 200 ms RTT
and no injected WAN loss verified 63,594,616 B at 60.846 Mbps, with
loaded p95 242 ms and 39/40 pings. The hub engine admitted 49,126 of
51,200 in-window offers and recorded 2,074 full-queue drops. Meanwhile
the interface's sampled qdisc backlog and cumulative drops were zero.

The tap missed the start of the body gate, so the complete timing
trace is censored. Two later covered pressure bins had exact aggregate
tap/engine population agreement: 181 outgoing objects for 1,947
estimated segments and 517 full-queue drops, and 103 objects for 1,101
estimated segments and 508 drops. The tap recorded up to 50 segments
per object, but the maxima in these two bins were 11 and 12. This
supports checking sustained producer burst and consumer service
together. It does not identify which individual segment dropped or
prove that a smaller GSO batch alone would solve the queue.

Observer seal SHA-256 `2d775b4f6104d9f5d1e399a6969f6dc415c0c1d708fa9ed1c96c143cffc97146`.
Raw `htun-evidence.json` SHA-256 `108beb75092a22773f8688477f90c89f8c7e210ecb65d2fd08d312b48acc976d`.
Raw `result.json` SHA-256 `8dda17e1960465c55d549ee0ec5a8f553983ccf5004a9c0410cc8a017a16b1d1`.

## Bounded µTP debit fails repeated-loss replay

Offline-only `c6d1681` reproduced the stock repair-pressure cut
from 2,097,152 to 1,048,576 B after 12 authenticated repairs among
1,024 originals. Grading the debit using independent low-queue RTT
evidence protected one window, but not sustained service. Cold 1%
replays stayed below 1.11 Mbps offered useful payload and warm
replays below 0.85 Mbps in their final eight seconds. During the
modeled capacity contraction, the second flow got 22.4% of its
isolated service over the first 400 ms in both arms. These are replay
bounds, not WAN measurements. The candidate stays out of live builds.

## AWG Req/TCP 64 initial credits did not meet the latency target

The sealed 32→64 pair ran one cold eight-second SOCKS download per
arm, seed 47031 at 200 ms RTT without injected loss. Both endpoints
used the assigned initial window. Both SHA receipts verified, all
40 loaded probes replied, there were no reported local or netem
drops, and netem drained.

| Initial grant window | Verified Mbps | Loaded ping p95 / max (ms) |
|---|---:|---:|
| 32 | 57.269 | 243 / 312 |
| 64 | 57.528 | 229 / 299 |

Neither arm reproduced the earlier hub grant wait, so the pair
did not exercise its primary mechanism. Client grant wait during
readiness was 16.592 ms worse and the origin-side hub receive queue's
p95 service-time estimate grew 45.715 ms. The throughput change was
0.259 Mbps and p95 stayed above 220 ms even without loss. No promotion
or combined-loss trial follows.

Seal SHA-256 `dc723635f5dabf724dd0b4439f9cdc56add962e0443ffff8282e1af41073c0eb`.
Raw `req-relay-initial-credit-pair.json` SHA-256 `2d21cab8887022864c359e5d39fbdd37ec6a08904f54320f34ade02d5aede12d`.

## The µTP atomic-opening v2 witness passes on private UDP

The `160add9` successor configured the independently reviewed
1,572,864 B codec cap and logged every final predicate. Both 20,160 B
reads verified by SHA. The old opening was refused at 721.046 ms
after surviving 400 ms. It had not been overwritten by the ring
(496 selected anchors). A genuine fresh STATE allowed native
progress. Final readback showed a 32-record prefix, two clean ACKs,
zero flight, zero codec and pending bytes, no repairs or repair
cuts, and zero wire-budget denials in either direction.

This closes the short loopback correctness check only. It exercised
delayed opening and expiry, not DATA loss or sustained WAN rate.
The preceding v1 remains a recorded failed run.

Fixture SHA-256 `4299086905b38879f3203e94c5658f543bf9f2c77b49b40d7faa365d15d5a89e`.
Raw `witness-race.log` SHA-256 `c0c7a42e7f4c67a72f3cdad8ac7777fe1aa2dd1eed376258ca3365cf673128bc`.

## TLS Req/TCP combined-loss piece-to-TUN witness is censored

The independently compiled `0900f7a` fixture observed stock TLS
Req/TCP without a treatment. One cold eight-second real SOCKS/TUN
run in each direction used 100 ms / 1% configured before attach
in both WAN directions, seed 47031/147031. Both transfers verified
SHA, returned 40/40 probes and drained netem; neither recorded
hub-engine queue drops.

| Direction | Verified Mbps | Loaded ping p95 / max (ms) | Realized loss c2h / h2c |
|---|---:|---:|---:|
| Download | 4.766 | 799 / 869 | 1.1593% / 1.0549% |
| Upload | 14.409 | 781 / 858 | 0.9556% / 1.0552% |

Both sealed timing reductions stopped at a stale or inconsistent
kernel timestamp. Saved headers and Req/TUN metadata do not make
the end-to-end attribution valid on their own. Keep the two
independently verified receipts and the observer censor separate.
No new recovery mechanism is attributed or qualified by this run.

Assembly SHA-256 `529e6f123714bf30148276d1491f5d34934ceb1b31efa70f3251fc741c58bce1`.
Raw `summary.tsv` SHA-256 `c169cacdfc33e2f0c6803cd44eda9e9949f4cc0e5dde446747719152fec7c5eb`.
Down/up reducer SHA-256 values `5c57c84cfd91dcda9b5fefb1e675dd0316d0ae1513e56a42b2dcceef5b892222`
and `945310bd08500b540f0a8beb4b08db3047a90508fe0e5bd1176ce8de98166dc3`.

The postflight clock audit retained the original threshold. The
body-window failures were capture dequeue age, not differing time
namespaces or within-direction clock reversal. The valid common
header prefix extends 6.866 s for download and 2.792 s for upload.
In the download prefix, seven c2h and fourteen h2c TCP byte-range
gaps closed; the longest lower bounds were 408.702 and 403.410 ms.
In the upload prefix, four each way closed; the longest lower
bounds were 202.498 and 205.124 ms. These are receiver byte-range
gaps, not a count of physical WAN drops and not join evidence for
particular TLS pieces, native TUN writes or loaded p95.

Raw `postflight-header-clock-audit.json` SHA-256 `c7a690531b356d8b573debb51127231f1ae83170ac575f1d49e900c4a6f8d749`.

The strict-prefix piece audit located real ordered release without
establishing the full recovery criterion. On the download, the
403.410 ms hole closed via two subranges rather than one full-range
resend. A following verified piece reached the receiver before
closure, then returned from native TUN 1.908–2.119 ms after closure.
On the upload, a following verified piece waited at least 202.447 ms
from its own arrival until prefix closure, then returned from
native TUN in 4.178–4.384 ms. The first covering ACK brackets did
not strictly separate on this upload case. Neither individual mark
is a loaded ping, a full unambiguous recovery join, or a treatment
comparison.

Raw `postflight-prefix-joins.json` SHA-256 `9c355b6f6287924f954a7d57c48c846d2bf0477412b8b28e86d17259c859c6c6`.

## µTP repair delivers bytes but does not restore post-cut flight

The socket-free event-clock proof at `2806534` used real archived
stock µTP accounting, one controlled 12-loss cohort, a shared 72 Mbps
serializer and 200 ms RTT. It is not a WAN benchmark. In the pinned
arm, the sender rejected a fresh receipt when later openings had moved
its live end past the old receipt window. The receipt-relative test
arm reproduced a different blocker: a stock congestion cut left a
partially written codeword waiting 40.686 ms and four held originals
expired under the unchanged 40 ms limit.

The whole-codeword test arm separated that submission dependency from
post-cut capacity. It verified 5,705,280 ordered bytes including
lead-in and drain and delivered all competing peer bytes, with no
serializer drops. After the genuine 2,097,152 → 1,048,576 B window
cut, the three 200 ms intervals delivered 342,720, 1,028,160 and
1,028,160 newly admitted and verified bytes, short of the required
1,250,000 in each. Previously admitted flight and later drain were
excluded. This rules out the tested submission/repair combination as
a sustained-rate solution at stock response, not every µTP strategy.

Raw `offline-race.log` SHA-256 `0ea8e6a4d9ea4a51c45a11da93b57bcf0a4a1a4dcbf27c0399e9a2115cca9914`.

## AWG Ext/TCP engine overflow is absent in the slow loss control

The `e103951` origin pacing experiment used the same private
CUBIC-origin binary in both planned arms, without changing the
tunnel or the fixture's load gate. In the 200 ms / 1% cold
download control, 2,547 engine offers were all admitted. The transfer
verified at 3.217 Mbps with loaded p95 491 ms, 40/40 replies and
drained netem. As predeclared, no paced arm was run: there was no
engine overflow to relieve in this target-condition control.

The separate 200 ms / zero-loss control verified 81.185 Mbps at
p95 237 ms, with 1,948 engine-full drops. Two independent late
taps each saw a 513-segment peak within 550 µs on the selected
origin TCP flow. This is post-qdisc GSO-derived burst evidence,
not per-packet queue residence. The paced arm stopped in setup
with a pre-existing fixture tmpfs directory, before an origin
process or transfer started. No paced-arm performance exists.

Seal SHA-256 `02f25f879b98ad84c790351bc918decdec0fb94496e0ad5452c3cfbcfcb5b401`.
Combined and delay-only `pair-readback.json` SHA-256 values
`dfc322bd5d4777157f2d3bf1e7aea575f3c0e78207209048f5e427d94c191c0e` and
`c7e21899825ccd0238750c6bcb4f32afa06fe2dd45c6b2fc35117c95bfcf1acf`.

The `a38da2c` launcher-only correction added distinct scratch roots
and empty-only cleanup, leaving binaries and scoring unchanged. The
new 200 ms / zero-loss pair verified both cold SOCKS downloads with
40/40 probes and drained netem. Origin pacing changed 48.291 to
19.709 Mbps, loaded p95 262 to 220 ms and internal engine-full drops
709 to zero. The origin and hub TUN peak counts in the 550 µs window
went from 271/271 to 4/8 estimated segments. No sampled WAN or endpoint
queue displaced the drops. The paced writer made 4,145 attempts and
skipped 648 slots due to unsent data. This intervention relieved the
observed bursts by delivering much less data, not while sustaining the
required rate. Reject it, including as a fix for the combined profile
where the unpaced engine never filled.

Corrected launcher seal SHA-256 `bd435e9996cd55e2a5b01b5ee902b22279874813212e896e899d85a0a4dcbc88`.
Raw `pair-readback.json` SHA-256 `d31bd886a1373a3e67bba737dc13740ab5de883d6d682f737faa0cafc8196615`.

## Synthetic TLS Req split-prefix repair on one finite service

The `72e305e` offline model uses the observed gap size and split,
but schedules the other 15 originals early. It is not a replay of
the recorded traffic. With the same 100 Mbps FIFO in each direction,
the native retries released the synthetic following piece at
504.221 ms. A complete authenticated repair row released it at
104.052 ms, before modeled gap feedback at 200.380 ms. The row
charged 2,238 B on the forward FIFO and delayed the following
ordinary departure by 0.179 ms. A lost repair fragment and a stale
generation both gave no early release, while still charging service.
Late originals delivered no duplicate bytes.

This proves only a favorable bounded in-order reconstruction case.
It does not establish achievable scheduling under 1% random loss,
congestion-control behavior, a native receive boundary or WAN
qualification. The measured following piece arrived much later in
the real run, so the synthetic 400 ms gain is not a real gain claim.

Reproduced model report SHA-256 `5d64f7e73c11d78359f2cabf3ec81c883bac02d90801568c041bc82b9284d187`.

The `1a3d5cd` extension runs eight-second synthetic cohorts with
independently seeded 1% erasures per direction, the same finite
service in both arms, fixed 864-record admission credit and a
250 ms modeled retry timer. It is not Linux TCP or a general upper
bound. The same seeds do not imply the same lost original packets
when the repair arm changes the physical send order.

One row increased modeled ordered rate from 8.018 to 24.746 Mbps
in the first direction and from 5.727 to 20.100 Mbps in the other.
Largest progress gaps remained about 251 and 451 ms. A repaired
later block could not advance the prefix over two missing records
in an earlier block. With the shared FIFO saturated by peer load,
all 301 attempted repair groups were refused and both arms
delivered 6.714 modeled Mbps. Delayed members and decoder expiry
were separately exercised. Do not advance this row policy to a
WAN implementation on these results.

Reproduced cohort report SHA-256 `ea46ca4786ab90a0203a73e1689e812f18bd980934228b27f5351e6532378bc6`.

## Native µTP recovers late in a clean-forward control

The `ed3c727` offline stock sender/receiver test passes with the
race detector. It keeps a 72 Mbps shared serializer, 100 ms
propagation each way and a competing offered stream. One charged
forward erasure takes the actual native 2 MiB to 1 MiB cut and
native retransmission. Both arms still miss the first three 200 ms
bins. At 20 s after the cut, the three 200 ms bins each verify at
least 1,258,740 newly admitted bytes, equivalent to at least
50.350 Mbps of native payload. This is additive growth on a clean
forward path, not a cold eight-second or steady-loss pass.

The arm with periodic reverse erasures covered 168/168 dropped STATE
edges with later genuine cumulative ACKs. Both arms delivered all
23,241,400 peer bytes. There were no serializer drops and forward
queue dwell peaked at 155 µs. Maximum late native per-original
credit hold was 201.307/202.198 ms, not an authenticated whole-block
settlement measurement.

For the separate whole-block sizing test, atomically released
blocks at 3.2 ms can yield only 1,249,920 B in the worst-aligned
200 ms bin. At 3.170 ms with a bounded 207.170 ms verified
settlement time, the sufficient reservation is 1,330,560 B and
1,056 reusable slots at every admission. This gives the next
protected-path test a falsifiable requirement. Lowering parity
overhead cannot by itself make 1 MiB of retained credit sufficient.

Raw `host-race.log` SHA-256 `e487aeae83d4118c2b6ff40f9d89f0b2bbeb6bbfa7e1c64475702b8a3360970e`.

## TLS Ext/TCP repair alone fails on two archived send schedules

The archive replay holds first-departure service and non-wire work
fixed for the primary relay-on capture and an independent noqueue
capture. Counting all recorded h2c attempts, retries and even
maximum possible headers as useful gives only 35.868 and 31.904
Mbps in the respective eight-second windows. Counting a further
second of recorded bytes toward the same eight seconds still
gives only 44.356 and 40.996 Mbps. This bounds the fixed send tapes,
not the capacity of the link or a sender with a different schedule.

Even free perfect arrival at first departure, with rejected probes
optimistically counted as zero, leaves modeled p95 at 277.324 and
247.620 ms. On these two tapes, charged early copies and one/two-row
replay do not approach the gate either. The model does not recompute
TCP feedback, offered rate, segmentation or kernel timing. Therefore
fixing just missing ranges while preserving the original sending
schedule is not the next live candidate. This is not a new WAN run
or a general limit for TLS Ext/TCP.

Raw `result-v1.json` SHA-256 `faba631b5c5edfce3bf66374f7153b54e930e096e42dad452befb143528384ca`.

## Linux can establish two TCP subflows on the same lab link

A connectivity-only rootless check used two private network
namespaces, one unshaped veth pair and TEST-NET addresses. A plain
TCP dial to the MPTCP-capable listener exchanged test bytes but did
not expose MPTCP connection info on either endpoint. With both
endpoints using the MPTCP socket, an additional client address on
the same veth and completed application handshake, both endpoints
reported MPTCP flags 2 (remote key, no fallback), one extra
subflow and two total subflows.

This proves establishment without a second physical path, not
parallel bulk service, ordered delivery latency or goodput under
loss. A production-carrier comparison must keep all subflows on the
same impaired interface in each direction and verify actual bytes
on both subflows, unchanged framing and real SOCKS/TUN receipts.
No route, sysctl or application setting changed outside the test
namespaces. No WAN qualification follows from the preflight.

## TLS Req/TCP dedicated application relay did not clear the local guard

A test-only SOCKS comparator keeps the selected Req/TCP carrier and
standard pinned TLS. Its control uses actual TUN and a hub inner TCP
relay. The alternative consumes application bytes from one dedicated
TLS session without inner WAN TCP. It is a different internal data
path and may not be reported as a stock TUN/NAT score. The origin and
both traffic paths are fenced to private rootless namespaces.

In the first independently archived race-enabled run, the TUN
control verified both payload hashes and both EOFs. Its sampled
`TIOCOUTQ` nevertheless exceeded the proposed guard
(1,301,376 B observed versus 1,279,488 B reported send buffer).
The direct-byte arm returned early with a non-nil origin I/O error
before the held-reader witness completed. Its current log does not
give the error string. The wrong peer, wrong TLS pin and both
private-destination controls all rejected as expected. Keep the
overall local comparator failed. Neither arm is a WAN score and
there was no shaped link or product change.

Raw `first-race.log` SHA-256 `0b15c4100ea30b5e5d65c7fca0a031c070bfc02f275cba3d1e9d4a3d4f3dedf1`.

The detached diagnostic reproduced the origin's broken pipe after
the verified upload. A logging-only repeat then saw TLS
`CloseWrite` install an expired write deadline on the raw TCP
socket, immediately followed by an I/O timeout writing the next
17-byte Req REQUEST credit. This is a carrier-control write in the
still-needed direction, not extra application data after FIN.

The test-only `d6ea307` control suppressed just that terminal
expired stamp for the dedicated direct-byte arm, kept the finite TLS
alert deadline and required TLS itself to reject subsequent app
writes. Both SHA payloads and both EOFs verified in both arms of
the control run. All four policy negatives still passed. The direct
arm reached 2,048 of 2,048 Req receive slots while the app reader
was paused. Preserve that saturation when designing the bounded
production-facing contract. This isolates the half-close failure
in the local diagnostic, not the general WAN slowdown. The wrapper
is not a deployable deadline fix and the link was unshaped.

Raw `deadline-race.log` SHA-256 `88dd65e13d8e0ee9208227226c055a7079f4c0e513d95f8b5bcaf28f3a3b2d32`.
Raw `deadline-control-race.log` SHA-256 `167e9ae89c14426631f6f12ac1466cc0c99bdd44d3b80b3b6e02ffcefe838dc1`.

The private shaped `1214baa` A/B applies the fixed 100 ms / 1%
qdisc independently in both directions before the TLS Req/TCP
attach, seeds 47031/147031. It uses a fixed 16 MiB download and
256 KiB upload, not the qualification send window or loaded p95.
The TUN arm verified both SHA receipts and EOFs. Its download body
took 63.135 s (2.126 Mbps), with total cold time 67.370 s. The direct
arm read 15,297,800 of 16,777,216 B before early EOF and produced no
download SHA receipt. Its six-second failed case duration is not a
verified throughput measurement. The final qdisc samples in both
arms still contained packets, so do not claim a drained benchmark.

Raw `shaped-file-pair.log` SHA-256 `0aea9d504e58797b5afad0b63444a1707bbcae6cf6a36bd2ba6c289c721bdcb2`.

The follow-up rejected a TLS receive-buffer drain as the primary
fix: the client had zero buffered Req slots when the carrier
closed. `63ea29c` disabled and verified TSO/GSO/GRO on both private
veth endpoints, but later counters did not prove the sampling unit.
The hub closed with 7,699,003 B in the TCP output queue. The client
reported a peer reset and EOF after only 14,169,720 of 16,777,216
B, again without a download receipt. Both netem qdiscs drained.
This identifies the hub's early raw socket close and pending
TCP output, not a local TLS read queue that only needs draining.
No application RTT or qualifying rate was measured.

Raw `shaped-tail-observe.log` SHA-256 `9c7e157746e7eb8cd5f94599a370984eb3f35e9a7bd781d6552dd3ae541e8b22`.
Raw `shaped-packet-tail.log` SHA-256 `970c43c76b54b8dcc5c3afba82b3aba13564a08720900603391d29452a4fc448`.

The bounded raw-close control at `43d1028` produced verified
16 MiB and 256 KiB SHA receipts with both EOFs. The download body
took 2.766 s (**48.522 Mbps**) and the cold time took 5.658 s
(**23.722 Mbps** for the same download). The cleanup had entered
with 6,273,886 B in raw output. The reader finished before that
entire raw queue drained, which is why the test-only barrier is
not an authenticated delivery protocol or release policy.

The overall arm still failed: sampled origin output was 1,541,160 B
against the nominal 1,523,200 B send-buffer value, and netem had
backlog at cleanup. It did not measure loaded application p95.
The earlier TUN receipt used stock veth offloads, so it is not a
matched control for this offloads-off result. Keep the receipt
and measured timing without scoring either as a qualifying pass.

Raw `shaped-close-control.log` SHA-256 `2e7ee1d8704e150bb850948bd7b2ddcc488bf31cd138c686d049d54cb70855f1`.

The `336a349` same-binary pair then verified the same offload controls
in both arms. Both downloads were 16 MiB and both
256 KiB uploads completed. The two SHA receipts and both EOFs
verified in each arm. The two netem qdiscs drained after each
receipt, without adding their drain time to the download or cold
timers.

| TLS Req/TCP file pilot | Download body Mbps | Download Mbps including cold setup | Stock queue guard |
|---|---:|---:|---|
| Guarded TUN inner TCP | 2.013 | 1.901 | Pass |
| Exclusive byte relay with bounded test close | 38.974 | 21.201 | Fail |

Both use one Req/TCP/TLS carrier connection. The direct arm does
not use an inner TUN or inner TCP connection, and it still exceeded
the nominal origin send-buffer comparison (1,535,096 vs 1,523,200
B). No loaded p95 or eight-second send window was measured. This
shows a throughput effect on a matched private file workload, but
not an accepted improvement to the stock mode or a qualifying
result. The remaining work is a legitimate bounded app close and
backpressure contract plus a real loaded RTT measurement.

Raw `shaped-packet-pair.log` SHA-256 `9d9e7515ea3dca4930b58fe4ade6fe384d156cf64d06c70132bcf4d9f9df5d97`.

### TLS Req/TCP owner-only close control

The reviewed test-only owner state machine `f6f490a` passed the clean
fixture with race detection. Both application directions reached SHA
and EOF. Cases with an unenrolled peer, wrong TLS pin, or disallowed
private destination still failed closed. Scoped TLS write deadlines do
not reach the shared raw Req control writer after TLS half-close. The
exclusive laboratory owner retires the sessions only after both app
receipts and both endpoint drains, with in-process coordination. It adds
no on-wire receipt or production completion guarantee.

The `da842f5` integration took that exact state machine through the
same isolated offloads-off path as `336a349` (pre-attach 100 ms and
1% per leg, seeds 47031/147031, no TSO/GSO/GRO). It ran B only, so it
is not another paired comparison. Both fixed receipts verified (16 MiB
down, 256 KiB up), both TLS ends drained, both netem backlogs cleared,
and the app did not hit the earlier premature reset/EOF. There was no
poll or wait on raw outq to authorize close.

The download took 2.863 s from its first byte (**46.881 Mbps**) and
5.819 s cold (**23.065 Mbps**). The prior pre-pin owner snapshot
`10df1ae` also verified both receipts and drained, at 42.879 body and
22.226 cold Mbps. Both shaped tests retained the nominal origin queue
comparison and exited 1 on that comparison (reviewed owner
1,297,176 B vs 1,279,488 B). This check is not evidence that an actual
packet was dropped because the origin queue overflowed. Neither test
measured loaded p95 or a directional eight-second qualification window.
This is a demonstrated lab mechanism for orderly completion of the
exclusive byte path, not a production fix or a passed WAN50 row.

Reviewed owner raw `owner-shaped-pinned-proof.log` SHA-256
`b77a381085ddceeced8ae697930384356167872e0dfc2d231a04faf1ea940c2f`.
The shaped input digest manifest SHA-256 is
`172f2573df94cde2e50aaf2f76b3bde2ab0a57c3b54ee81c00ef220b60c03327`.

#### The nominal origin comparison is not an overflow check

The clean rootless loopback control `t1wh` stalled reads until the
nonblocking writer hit backpressure, then drained and verified SHA
and EOF. With requested `SO_SNDBUF=262144`, the paired readback had
`SIOCOUTQ=544795` bytes and `SO_SNDBUF=524288`. All 577,536 accepted
bytes arrived intact. Three other cases (default twice and a 64 KiB
request) also verified the full body. Thus comparing those two
numbers alone can falsely label a plain TCP queue as overflowed.
It is not a demonstration that queuing delay is harmless.

The follow-up `62d0678` reclassifies just that comparison as telemetry
in the test-only shaped TLS Req harness. No socket setting, carrier,
origin, file data, qdisc or existing absolute outq (8 MiB), notsent
(4 MiB), Req ring (2,048 slots), receipt and drain check changed.
In `t1wj` the same shaped B-only seed passed these lab checks with
verified EOF and SHA in both directions. The paired origin readings
were 1,299,528/1,279,488 bytes. Both netem backlogs cleared. Download
was **42.426 Mbps** after the first byte and **22.109 Mbps** cold;
this remains below 50 and still has no loaded latency or eight-second
directional receipts. Historical exit statuses above are unchanged.
There was no additional performance or production change in this control.

Raw control SHA-256
`e3a17644429c3242a9e4a8327aa9bdfc9ee2067e4eb11ebcddf5b4e92b940719`.
Raw `owner-shaped-valid-queue.log` SHA-256
`1155bb93f966a9b971aebb71b4a3e93587d7bff247b2660d0a2179a1577a7e3e`.

## Same-link MPTCP transport-only A/B

`b0d8858`, `t1ws` compared plain BBR TCP with BBR MPTCP on a single
private WAN veth pair. Both endpoints remained in disposable rootless
namespaces. A second client address on the same veth supplied the
second MPTCP subflow. The two arms used the same listener configuration,
pre-SYN netem settings (100 ms and nominal 1% in each direction,
47031/147031), eight-second body send gate and content check. Rates
include drain until the receiver completed the body. Neither arm
contains SOCKS, TUN, AWG, TLS or carrier framing, and no loaded p95
was collected.

| Transport | Verified body bytes | Elapsed | Goodput | Received payload delta per subflow at loaded sample |
|---|---:|---:|---:|---:|
| TCP | 65,404,928 | 8.347 s | 62.683 Mbps | 43,658,256 B |
| MPTCP | 96,305,152 | 8.804 s | 87.506 Mbps | 31,332,896 B / 33,838,459 B |

Both MPTCP endpoints reported two established subflows with flags 2
and no fallback, consistent mirrored tuples and stable BBR socket
cookies before, during and after load. The isolated veth route and
the two qdiscs held in both arms and both qdiscs drained. Earlier
`t1wq` caught a private fixture bug: the second client subflow closed
with `ECONNREFUSED` when the listener was closed after accepting the
main MPTCP socket. `8223a0a` kept the listener open for both arms;
both peers subsequently reported `SF_ESTABLISHED` on the second tuple.
Do not treat the early aborts as transport throughput results.

**Impairment granularity remains unproven for this A/B.** The hub's
`delayed`/`dropped` netem events were 3,707/36 for TCP and 8,937/97 for
MPTCP, but qdisc sent packet counters were 45,194 and 69,312. Both
veths had verified TSO/GSO/GRO off before and after the traffic.
The event incidence was 0.962% and 1.074%; that does not prove
independent 1% loss per on-wire segment. This also applies to the
previous TLS Req file pilot with offloads off:
feature readback confirms the settings, not the sampling unit. For
example, `t1wj` on the hub recorded 3,131 delayed events and 20,170
sent packets. Use this A/B to prioritize a real SOCKS control, not
as a qualified target result or a guarantee of matching loss draws.

Seal SHA-256 `f3e80ee726b84af9a8ae1363d09d43dafecec8d0eab1895378799f1bff73b9ee`.
Raw TCP/MPTCP summary SHA-256 respectively
`62afadde0392d4656ae913a062906ba1b96bc453b7d275a8c2b0221cf7a36631` and
`d0c122b1e823db0015659c26dd653057b0b3142b862f70d0b196d9825a82af22`.
DNS, routing and service configuration outside the test namespaces
were untouched. No production transport code was promoted.

### Calibrated transport replay reverses the MPTCP recommendation

The direct-veth preflight accepted `gso_max_segs=1`, `gso_max_size=1500`
and `gso_ipv4_max_size=1500`. The `3020720` pair then required those
limits before and after each trial in addition to the prior offload
readbacks. With them installed, the post-drain deltas of `delayed`
and `packets` matched exactly, as did `dropped` and `drops`, for both
legs in both arms. With the fixture's original automatic buffers,
TCP measured **34.111 Mbps** and MPTCP **36.514 Mbps**. In the loaded
snapshot the higher-volume MPTCP subflow reported 3,490 ms of 6,040 ms
busy sender time as send-buffer-limited. This was a useful reason to
control the setting, not proof it caused the full rate difference.

The `bd50cdd` and `e636748` pairs applied the production `TCPControl`
socket buffer requests (4 MiB each, 8 MiB read back) and BBR to both
arms. The segmentation witness and both qdisc drains stayed strict.
Each MPTCP trial had exactly two independently attested payload
subflows on the same link. The table shows goodput from verified
content/byte count through receiver completion, not sender pacing rate.

| Client / reverse seed | TCP Mbps | MPTCP Mbps | MPTCP result |
|---|---:|---:|---|
| 47031 / 147031 | 54.268 | 37.436 | Slower |
| 47032 / 147032 | 56.778 | 62.783 | Faster |
| 47033 / 147033 | 54.363 | 42.760 | Slower |

Across these six tests, observed loss ranged from 0.736% to 1.158% on
the return leg and 0.978% to 1.139% on the data leg. Send gates were
at least eight seconds and actual elapsed receipts included drain.
These are transport-only, down-only results without load p95. MPTCP
should not be advanced as a general fix on this evidence. TCP's three
results show that the standalone transport with the current carrier
buffer policy can clear 50 Mbps in this tested direction. This does
not isolate one cause of the gap in the full SOCKS path. The earlier
87.506 Mbps observation remains valid for its distinct configuration
but is not a prediction for these calibrated conditions.

Automatic-buffer seal `93b45eb0d853f7ccb259fd2d49951281c2083a6bde8c8185582a77e2410746fd`.
The three fixed-buffer seals in seed order are
`c6ce1afb7d7a7e95aff66af19e8481052dca7d2acac69e8017b5d246e50c9168`,
`1f853df0dbacbe505c70574bb74a23406bd5aa5da98b4bae0015f862aaf91d7a`, and
`9e04f05a26df489a1f134d25cfecdf62f71cb7891fc3dc8f7f374be535901b18`.

The earlier **full matrix** used different placement, with both
netem qdiscs on the forwarding side of the private bridge. Independent
readback of all 18 combined-profile direction logs found 14 paired
post-transfer samples. In all 14, `delayed == packets + qlen` and
`dropped == drops` on both qdiscs. Thirteen were drained in the final
sample; TLS Ext/TCP down had one final queued packet after an earlier
zero-backlog readback. The four invalid uTP uploads had no paired
post-transfer sample. All six latest native-reference direction logs
had matching accounting with both qdiscs drained. The discrepancy in
the direct-veth pilot above was not found in these matrix/reference
samples. This archive audit changes no pass or fail judgment.

SHA-256 of raw `qdisc.jsonl` files concatenated by path sort, separately
for the full combined matrix, native stock uploads and native stock
downloads is `180408bc16ae619515282887da491f7b88ec359a83b3916acac5f257ba3f0b5e`,
`6f25528172043d57caaf2915364bc2fc5672a8d46ba1623edff55651fb9ab358`, and
`21609cde463c65dec972e5d35cd21abfe21fb38643fd93d47bb81e6dabf45970`.

### TLS Req/TCP file pair with calibrated packet accounting

The `ada6baa` fixture and `t1wz` run repeated the matched private
file comparison with the reviewed close owner and the direct-veth
segmentation limits established above. Both arms used the same
binary, one real SOCKS connection, the same pinned Req/TCP/TLS
session policy, and pre-attach 100 ms / 1% in each direction with
seeds 47031/147031. Both verified the fixed 16 MiB download and
256 KiB upload by SHA and EOF. B independently verified symmetric TLS
drain and did not poll raw outq before retiring the owned session.

| Lab payload path | SOCKS CONNECT | First byte from start | Download body Mbps | Download cold Mbps |
|---|---:|---:|---:|---:|
| A, real TUN and inner TCP relay | 2.599 s | 4.442 s | 1.937 | 1.821 |
| B, exclusive direct byte relay | 2.183 s | 2.884 s | 34.987 | 19.972 |

All four netem qdiscs returned zero backlog and had equality for
sent/delayed and drops/dropped. Actual incidence c2h/h2c was
0.964%/1.139% in A and 1.187%/1.157% in B. Inner TUN bytes and one
accepted inner connection were attested in A and absent in B. The
first-byte timers include the fixed upload and intentional lab
100 ms read hold; they do not measure carrier setup alone. This is
one seed, fixed-size A/B and not a production or qualification run.
It confirms that B's effect survives the calibrated packet condition,
but the verified cold goodput is under 20 Mbps and no loaded p95 or
independent directional eight-second transfer has been recorded.

Raw `owner-shaped-calibrated-pair.log` SHA-256
`4146e199a758a3c19921a849722847d795cdcdd062aada68c2dc237c6ab9a7f3`.

### TLS Req/TCP ordered application p95 under load

The race-enabled `a4c95b2` binary and `t1x5` matched diagnostic kept
both calibrated private WAN directions at pre-SYN 100 ms / 1%, seeds
47031/147031. Both arms used actual SOCKS and the same authenticated
TLS Req/TCP policy. A kept the TUN and an inner TCP connection, B
exclusively owned the direct byte stream and had neither. The origin
had an eight-second body send gate and **no read hold**. Ordinary echo
replies and 16 KiB body chunks used one stream, one writer and one
bounded FIFO. There was no separate probe lane or priority. The
monotonic origin clock set all 40 probe due times, and all 40 sends
in each arm completed during the window. All replies, including late
ones, counted toward shared-stream application p95. This is not ICMP.

| Lab payload path | SHA-verified bytes (received by gate end) | In-window Mbps | Cold Mbps incl. drain | Shared-stream app p95 | Replies after gate |
|---|---:|---:|---:|---:|---:|
| A, real TUN and inner TCP relay | 7,733,248 (2,277,376) | 2.277 | 1.739 | 28.873 s | 35/40 |
| B, exclusive direct byte relay | 42,123,264 (36,847,616) | 36.848 | 27.983 | 1.597 s | 4/40 |

Both full byte counts and SHA receipts matched, terminal echo receipt
was confirmed and EOF verified, 40/40 replies arrived in each arm, and
no probe timing was censored. Origin outq/notsent peaks were 3,533,584 B
in A and 1,959,744 B in B, under the lab's absolute bounds. The carrier
receive high-water mark was 68/2,048 in each. Both B owners drained;
A's distinct teardown is not credited as B's symmetric TLS drain. All
four netem qdiscs drained and had `sent=delayed` and `drops=dropped`.
Observed losses c2h/h2c were 1.131%/1.136% in A and 0.977%/1.097% in B.

The large improvement does not clear either target. B did not sustain
50 Mbps, and ordinary same-stream p95 was still far above baseline RTT.
This A/B changes both inner transport and owner architecture and does
not assign the residual 1.597 s to a specific queue or recovery stage.
One seed, down only, separate diagnostic metric. Keep out of the
qualification matrix and do not change production defaults from it.

Fixture SHA-256 `70d0366b2ab4e812cb2f70fcfb21ba97f9250e443d46892e7d6bfa0ef274b782`.
Raw `loaded-shaped-a4c95b2.log` SHA-256
`0588bc76ccf1dfaa45b0ea9db7de583c3c4e88d340b8f6cfaf4b391e0b280222`.

### Loss toggle and causal echo intervals in TLS Req/TCP

The `2d2f07e` race-enabled build ran both payload paths at 200 ms RTT
with loss off and again at 1% in `t1x8`. Binary, seeds, app workload,
origin clock, TUN/direct identities, queue limits and prior ownership
logic were unchanged. The shaped qdisc recorded exact packet/delay
and drop accounting after drain, with zero drops in both delay-only
arms. All four SHA/EOF receipts and 40/40 in-window sends/replies were
verified. These are one-seed downlink results and same-stream app p95.

| Loss | Path | In-window Mbps | Cold Mbps | Shared-stream app p95 | Late replies |
|---|---|---:|---:|---:|---:|
| 0% | TUN / inner TCP | 64.799 | 51.327 | 1,145.890 ms | 4/40 |
| 0% | Direct byte relay | 70.664 | 55.403 | 787.683 ms | 2/40 |
| 1% | TUN / inner TCP | 2.228 | 1.814 | 24,002.852 ms | 33/40 |
| 1% | Direct byte relay | 41.124 | 31.423 | 1,605.822 ms | 4/40 |

The 0% TUN arm exceeded the absolute origin notsent bound by 2,296 B
(4,196,600 B vs 4,194,304 B), so its app receipt and timing remain
observable but the arm exited nonzero. This is a lab bound, not a
claim the kernel dropped data. The B-only effect is already enough to
show that loss is not necessary for a substantial application tail.
The 1% run exited zero on validity, not on the target of 50 Mbps and
low p95. Neither model changes production or qualifies a mode.

The separate `febadc3` B-only `t1xc` loss trace used the unmodified
workload and stored eight bounded monotonic timestamps per probe. It
joined all 40 causal rows and reproduced a verified p95 of 1,705.171
ms. Artifact exit was nonzero due to a 2,712 B origin notsent-bound
excess, but app receipt, timing, B owner drain and both qdiscs passed.
It verified 39,419,904 body bytes, 34,717,696 read in the 8-second gate.

| Probe | App RTT | Origin read → echo write start | Echo write return → app read, lower bound |
|---|---:|---:|---:|
| 0, slowest | 2,004.822 ms | 1,076.756 ms | 826.779 ms |
| 1, second | 1,804.056 ms | 0.094 ms | 826.792 ms |
| 31, p95 | 1,705.171 ms | 380.604 ms | 1,118.743 ms |

Probe 1 also took 976.743–977.164 ms from the client probe write to
origin read, so its tail cannot come from the origin FIFO. All 40
post-echo-write lower bounds exceeded 200 ms on a leg with 100 ms
configured one-way delay. This proves an additional delivery or
residence cost downstream, not one particular retransmission or
socket queue. The client outer connect call took 401.364 ms, Req
attach took 202.546 ms, the client TLS handshake call took 1,475.193
ms, and SOCKS readiness arrived at 2,386.005 ms. These are bracketing
observations, not a packet-level attribution of TLS time.

Loss-toggle fixture SHA-256 `085affe417c958c75518967811c23f4882b87cd4a299d4cff0feef8c7b5e3786`.
Raw 0% / 1% logs respectively
`d5aa931aa1d313a13a454871c313af60d95f9f1b86711f13e2a4df6faece3263` and
`67a7b363449377c767bbbaca8788e3647fb8a6be88d8a496fe94187d2331f6f1`.
Phase fixture and raw log SHA-256 respectively
`69d2205f9d45841a4ac76af5caf9e7710f8a0127b6243655fc3ddd8ad17ecf05` and
`81fbe04967507c774299a453f5fe34d65367129ff6b7f2082d4d7c56fe9616c3`.

#### Matched phase trace with and without injected loss

The `21f9bd7` / `t1xh` B-only comparison used one sealed race-enabled
binary and identical authenticated direct-byte TLS Req workload at
200 ms RTT, 0% then 1% independently seeded loss. Both runs passed
both receipt and absolute queue guards, 40/40 in-window probe sends
and replies, full phase consistency, symmetric owner drain, and
packet-granularity accounting and drain. No configured loss and no
recorded drops in the first run. Actual loss c2h/h2c in the second
was 1.061%/1.116%. As above, these are one-seed downlink results and
shared-stream app p95, not ICMP or matrix qualification.

| Injected loss | In-window Mbps | Cold Mbps | Shared-stream app p95 | Post-echo-write lower bound, min / p95 |
|---|---:|---:|---:|---:|
| 0% | 72.516 | 57.219 | 789.259 ms | 223.356 / 332.320 ms |
| 1% | 33.096 | 25.642 | 1,797.038 ms | 594.763 / 1,157.401 ms |

Probe 2 was the p95 probe in both profiles. The measured origin
read→echo-start phase was 0.092 ms at 0% and 0.155 ms at 1%. Its
client-write-start→origin-read was 472.768 / 808.532 ms and its
post-echo-write lower bound was 316.394 / 988.344 ms. The local
origin wait did matter for the slowest sample, probe 0 (771.950 /
1,114.970 ms). Subtracting the measured origin-read→echo-start
interval separately from every observed RTT and recomputing p95
still leaves 591.491 / 1,604.024 ms. This arithmetic isolates the
residual on those schedules. It is not a prediction of what a FIFO
change will do to the schedule. The remaining intervals can contain
backpressure, ordered stream delivery, and receive processing, not
just propagation or a particular retransmission.

The client TLS call took 1,050.970 / 1,691.869 ms and SOCKS readiness
was 1,956.872 / 2,598.410 ms. The outer connect call was about 401 ms
in both profiles. These are endpoint bracket times, with no wire
request-to-packet attribution. No cold setup or default changed.

Fixture SHA-256 `c855c7375a5112b149acdb7750a81bcaa91875dbd56f87846d89ebfbe4564276`.
Raw 0% / 1% phase logs respectively
`ae1d0c7ad0b3034fafa4a51b92311964312d1d6262a8ba1f2fba54073be74fa0` and
`bc63cf9c2c81e60e43506a1b59d27a92ac026c2ba02122fff0da5bf0b594d901`.

### Hub outer write-readiness screen on exclusive TLS Req bytes

`2d24bd6` ran both arms from one sealed binary, serially at 200 ms RTT
with 0% and 1% loss (`t1xm`, `t1xn`). On the authenticated accepted
hub outer TCP socket only, control set unlimited and treatment
set `TCP_NOTSENT_LOWAT=131072`. Both actual endpoints retained BBR,
8 MiB effective send/receive buffers, mirrored TCP tuples and stable
socket cookies. The app, Req policy, 40 same-stream ordered echoes,
eight-second work gate and calibrated private packet accounting
were unchanged. All four arms verified SHA, all in-window sends and
replies, both owner drains and both netem drains. No measured zero-loss
qdisc dropped data. Test exit zero means these validity checks passed,
not that the requested throughput and p95 targets passed.

| Loss | Hub LOWAT | In-window Mbps | Cold Mbps | Shared-stream app p95 | Hub notsent p95 0–2 s / after 2 s |
|---|---|---:|---:|---:|---:|
| 0% | Unlimited | 70.533 | 55.407 | 833.690 ms | 4,721,928 / 101 B |
| 0% | 128 KiB | 69.681 | 54.416 | 669.904 ms | 130,320 / 101 B |
| 1% | Unlimited | 39.338 | 30.994 | 1,582.304 ms | 4,824,736 / 3,056,263 B |
| 1% | 128 KiB | 37.011 | 27.593 | 1,381.583 ms | 130,676 / 132,060 B |

Both endpoints got all 80 scheduled option/queue samples per arm.
Without loss, only startup pressure was exercised: 11 of the first
20 control samples exceeded 128 KiB, versus none of 60 later samples.
With loss, 50 of 60 later control samples exceeded 128 KiB. Treatment
reduced the later outer notsent p95 about 23 times. Its sampled max of
132,096 B is not an option failure; LOWAT controls socket write
readiness and is not a hard backlog cap. In this one-seed screen the
same-stream p95 improved by 201 ms with loss, but active throughput
fell by 2.327 Mbps and cold throughput by 3.401 Mbps. Do not advance
as a default or claim the remaining delay came from this queue.
These are downlink-only application measurements, not ICMP and not
qualification. No production transport changed.

Sealed fixture SHA-256 `0c64fc0a5ce8ff1b1df555df0d169d3b8b3dff0feeb9a1a44db67baa3af6f220`.
Raw 0% / 1% logs respectively
`77c0ea8e82f873bd997eda71bea08156f47c9bbdabbbcfbcd9ba826495eebc37` and
`1a16a00572643baecca66bf038ab40e019ca97fe49b5145a9226ff5232bd93ce`.

The next throughput hypothesis is narrower than coalescing TLS records.
Stock `iptunnel.Stream.Write` splits the opaque TLS bytes at the global
2,046 B chunk, while the fixed compact Req transport carries 1,534 B
of useful stream bytes per piece. A full 2,046 B chunk then requires a
partially filled second piece. For an illustrative 16,406 B write,
stock arithmetic uses 17 pieces (26,333 outer Piece bytes excluding
reverse credits), versus 11 pieces (17,039 bytes) with aligned chunks.
This is a fixed-mode calculation only. Check actual negotiated sizing,
wire-size counts and SHA on the same loaded private path before
ascribing a throughput gain, and keep the existing frame formats and
AWG datagram boundaries unchanged. The varied-size path is not covered.

### Loaded TLS Req/TCP download and upload on one build

`5ae7d61` ran the same sealed race-enabled fixture for the B-direct and
A-real-TUN/inner-TCP paths in both directions. `t1xt` uploaded from
one actual SOCKS client to the private origin, `t1xv` downloaded on
the same build. Both used the pre-SYN 200 ms RTT / 1% independently
seeded path, 47031/147031, checked packet accounting, an eight-second
send gate, and 40 ordinary probes scheduled on the sender's clock and
echoed through the same stream and FIFO as the body. The setup and lab
app direction change do not alter production behavior. Both roles
exchanged a SHA confirmation and reciprocal EOF. B's two session
owners drained. All four arms completed successfully with balanced
and empty netem queues and actual loss 0.967–1.151% across the legs.

| Lab payload path | Direction | In-window Mbps | Cold Mbps | Shared-stream app p95 | Replies after gate |
|---|---|---:|---:|---:|---:|
| A, real TUN and inner TCP relay | Down | 2.408 | 1.882 | 40,571.842 ms | 38/40 |
| A, real TUN and inner TCP relay | Up | 3.555 | 2.058 | 29,055.876 ms | 40/40 |
| B, exclusive direct byte relay | Down | 38.650 | 29.078 | 1,612.648 ms | 4/40 |
| B, exclusive direct byte relay | Up | 35.897 | 25.449 | 2,379.397 ms | 5/40 |

All 40 replies in each arm were verified, including replies received
after the data gate. The large improvement from removing the inner
stream occurs in both directions, and so does the shortfall against
50 Mbps and low loaded delay. Measured p95 is same-stream application
response time, not ICMP. This is one seed and a diagnostic comparator,
not qualification, and does not replace the stock matrix path. No
production or other mode changed.

Fixture SHA-256 `d6b494301aa9e7b3ff716bb11cb7d7e780a59a80d9723fe0588bc41463c3bf63`.
Raw download / upload logs respectively
`61cdef85bedbf72c7897700b9278b11c74ece4514283398e0211723fb7304303` and
`c9ca1878b528af0d36d419952401597019ec0848844e9e63240564e5b76bbab5`.

### Negotiated compact TLS Req byte chunks clear 50 Mbps in the active window

`c7cf1f6` / `t1xy` ran a same-binary B-direct A/B on the calibrated
200 ms RTT / 1% private link (47031/147031). Each endpoint attested the
fixed compact 1,536 B transport block before TLS. The sole treatment
changed opaque TLS stream fragmentation from the global 2,046 B to
the negotiated useful 1,534 B. No Req frame format, credit threshold,
AWG datagram, socket option, TLS policy, app load or owner changed.
Pure tests reconstructed all of the exact 16,406 B specimen with
17 actual Piece frames before treatment and 11 afterward, and rejected
truncated Piece accounting and unsupported experimental transports.

| Fixed compact byte path | In-window Mbps | Cold Mbps | Shared-stream app p95 | Hub outgoing serialized Piece bytes per ciphertext byte |
|---|---:|---:|---:|---:|
| Stock 2,046 B split | 39.911 | 30.449 | 1,787.191 ms | 1.605868 |
| Negotiated 1,534 B split | 60.342 | 45.162 | 1,564.835 ms | 1.039000 |

Both SHA confirmations and EOFs, all 40 in-window app probes/replies,
existing queue bounds and symmetric B-owner drain passed. Both WAN
qdiscs drained and had packet/event/drop accounting consistency in
both arms. Actual c2h/h2c loss was 0.997%/1.097% stock and
1.018%/1.101% fitted. Piece accounting measured 45,172 completed hub
frames and 21,241 continuations on 43,572,332 ciphertext bytes in
stock; 45,716 completed frames and zero continuations on 68,156,032
ciphertext bytes in fitted. Actual complete frame counts matched the
per-write prediction. The normalized ratio excludes reverse credit
messages and TCP/IP headers; it is not overall wire utilization.

The 51% active-window gain is a useful candidate and was not achieved
by raising a queue or adding probe priority. Cold goodput was still
below 50 and loaded app p95 was still well above 200 ms. One seed,
download only, B-direct lab path only, app RTT rather than loaded
ICMP. The stock packet-mode TUN pump calls TLS Write per IP packet
(at most 1,420 B before TLS in the stock source), so the inefficient
large-write split may not be exercised there. Do not infer the same
gain for stock routed TUN, other carriers, upload, or production.
No runtime code in `main` or default changed.

Fixture SHA-256 `3b851aa76c1bec6d80f3f224fd9d3eef583c9b92aa05936d29746ce197cce8fe`.
Raw `chunk-fit-v2-shaped-47031.log` SHA-256
`77b37c7463e31200f9b1911ee23ce6039a6f8e58d260fc831c622471133b7ed6`.

#### Chunk-fit confirms three download seeds and one upload seed

`c6edc21` / `t1y0` added two calibrated download pairs, with the
fitted arm first at seed 47033. Each pair kept one binary, one
actual SOCKS/TLS Req compact session in the B direct-byte path,
the eight-second gate, packet accounting and the existing guards.
The confirmation binary differed from `c7cf1f6` only in the lab
seed/order selector and related tests/readback. It is not a pooled
single-binary qualification cohort. A separate local no-shape
control in this build exceeded the absolute origin notsent bound
by 680 B, with complete SHA/probes. That failed local guard is not
relabelled as a pass. Both shaped pairs passed their own receipts,
queue guards, owner drain, and 40/40 replies per arm.

`54914e4` / `t1y3` used the same A/B change on explicit upload from
the actual SOCKS client to the origin at the original seed. It used
one sealed binary for both upload arms and first passed the private
unshaped A/B. The origin verified all bytes, a matching SHA and both
EOF/confirmation paths. Both endpoints attested fixed compact mode
before TLS and both owners drained. All 40 probes in each run were
ordinary interleaved echoes; no latency-priority flow was installed.
The upload sender's client-side Piece count matched prediction. Its
serialized Piece bytes per ciphertext byte fell 1.604972 → 1.038775,
with 21,067 continuation frames → 0. Netem was drained with
packet/event accounting in both directions in every shaped arm.

| Direction / c2h seed | In-window Mbps stock → fit | Cold Mbps stock → fit | Shared-stream app p95 stock → fit |
|---|---:|---:|---:|
| Down 47031 (original) | 39.911 → 60.342 | 30.449 → 45.162 | 1,787.191 → 1,564.835 ms |
| Down 47032 | 36.438 → 59.769 | 28.020 → 46.589 | 1,569.686 → 1,528.146 ms |
| Down 47033 (reversed order) | 40.763 → 59.605 | 29.408 → 43.129 | 1,492.272 → 1,485.799 ms |
| Up 47031 | 37.601 → 56.246 | 28.151 → 40.549 | 2,015.167 → 1,777.082 ms |

This confirms the byte-packing throughput effect in both directions
of the direct B prototype, including three distinct download seeds.
It does not meet the cold or application p95 targets, and app RTT
is not loaded TUN ICMP. Upload has only one seed so far. The matrix
stock modes, default and product source remain unchanged. No
qualification or cross-carrier gain is implied.

Confirmation fixture SHA-256 `a9e944564e14b5c0f8133eff81f05a226ec9436882a31164ad631ce8953bab0a`.
Raw download confirmation logs 47032 / 47033 SHA-256 respectively
`54c2be93218366fc3451af0a968819201944359061b0059d768be6fec1e688e4` and
`ddd6f0ce68f2e87002e1fc6d194d696f35d323a26a0e93ff50260d7c3be0c557`.
Upload fixture SHA-256 `0da28b29ad998a36c6feaae9677176ebf2bc8dde7e233f2229b147f6c1942936`.
Raw shaped upload SHA-256
`88c9b554731ee93ee0d53287a87dd3fc2833c9c71f6cb479673ea7843b526fb4`.

#### All three upload seeds pass 50 Mbps during active load, not cold

`57d4293` / `t1y9` repeated the validated upload A/B at 47032/147032
and 47033/147033. This build changes only the test seed/order selector
and corresponding readback relative to `54914e4`; each pair compares
the two actual B-direct arms from one pinned binary in separate private
namespaces. Seed 47033 ran fit first. Both pure tests, owner-side
unshaped smoke (`t1y8`), and both shaped pairs passed. Both sender
and origin verified each app receipt, all 40 probe sends and replies,
both TLS owners drained, and every qdisc had exact drained packet/drop
accounting. Actual losses across these two pairs were 0.954–1.012%.

| Upload c2h seed | In-window Mbps stock → fit | Cold Mbps stock → fit | Shared-stream app p95 stock → fit |
|---|---:|---:|---:|
| 47031 (original) | 37.601 → 56.246 | 28.151 → 40.549 | 2,015.167 → 1,777.082 ms |
| 47032 | 39.453 → 52.265 | 31.996 → 40.573 | 2,058.461 → 1,932.716 ms |
| 47033 (reversed order) | 40.124 → 55.886 | 28.994 → 40.742 | 2,044.077 → 1,852.593 ms |

Client serialized Piece bytes per ciphertext byte were 1.604948 →
1.038757 at 47032 and 1.602778 → 1.038810 at 47033, with zero
fitted continuation frames on the measured upload legs. Both
throughput directions now clear 50 Mbps in the active eight-second
window in these B-direct lab cohorts. Neither cold nor p95 target
passes, and app RTT is not loaded ICMP. This does not qualify routed
tunnel modes or promote the candidate to production.

Confirmation fixture SHA-256 `ffe114fa858626eb5a051edccd51d9dc66a90599ff7b6ce6495346574450e10f`.
Raw 47032 / 47033 logs respectively
`51436eeb5ca7d775a4ac1fb619255672f00730f9f59c0e7ccf17ac9a1f1c3196` and
`dd03cc49f98b8f925f42b8216e09660f8b76b33b54bdecd6ca665835d39ccf00`.

#### Fit-only phase trace under load

`55478ca` / `t1yb` ran the proved fitted B-direct path at 47031/147031
with the existing monotonic echo and setup marks. It passed, with
57.573 in-window / 42.283 cold Mbps and 1,723.375 ms same-stream p95.
All 40 causal rows and setup brackets were valid. The two qdiscs
balanced and drained; sampled loss was 1.133%/1.101% c2h/h2c.

The p95 probe (ID 2) took 898.533 ms from app write start to origin
probe read, 0.056 ms from origin read to echo-write start, and at least
824.776 ms after the echo write. Do not equate the first interval with
wire transit: the origin app reads one probe, then admits its echo to
the same bounded FIFO before reading the next. ID 0 spent 1,195.349 ms
in that enqueue call. The origin next read IDs 1–5 just 0.017–0.137 ms
after the ID 0 enqueue returned, although the client sent them 200 ms
apart. Their echoes then reached the app in another cluster. Individual
near-zero origin processing time for IDs 1–5 therefore does not rule
out origin backpressure from the previous probe. This is measured
same-stream application behavior, not an attribution of pure network RTT.

Even after the origin write, all 40 lower bounds were above 200 ms
(minimum 508.112 ms, p95 824.772 ms) on a leg with 100 ms configured
one-way delay. Removing the observed per-probe origin read→echo-start
interval arithmetically leaves p95 1,523.163 ms, but cannot undo the
prior-probe backpressure or predict a changed sender schedule. There
is no identified TCP retransmission, single socket backlog, or carrier
credit wait for that residual from these app marks alone.

Client outer connect call was 402.043 ms, Req attach 202.790 ms, TLS
call 1,395.531 ms, metadata round trip 849.955 ms, and SOCKS ready at
2,956.769 ms. These are endpoint bracket measurements across one run,
not a claim that the TLS implementation or a particular setup packet
caused the delay. They motivate a controlled fixed-credit-window
mechanism test, while retaining the existing 8-second load and probes.

Phase fixture and raw log SHA-256 respectively
`855ff71042cd25aef6cb8f2e9044fdfcd9c7db151a9b849eb8479becf3f44653` and
`4dcdf985838e76c0a7482764e9d42d47026d2258ddfdc868eec9203994c7ec36`.

#### Independent owners cannot use TLS shutdown as an application receipt

Pinned lab-only `aa42ae15f350a74994eae4d5cdcfbc40e50c10c8`,
independently replayed in `t1yf` (10 race-enabled in-memory runs and
5 race-enabled private-loopback runs). In the loopback counterexample,
the hub had identical orderly TLS observations both when the app read
and verified all 3,072 final bytes plus EOF and when it abandoned those
bytes unread. The app read was deliberately after its TCP write-half
close and both owners had exited. The observation establishes an
application receipt boundary, not a byte loss in that TCP run.

The in-memory tests verified a 256 KiB response after the client's TLS
write-half close with replacement Req controls still being written.
Cancellation before the first alert and after only the first alert
left the other owner with `net.ErrClosed`, not orderly EOF. These are
two schedules, not a general claim that abort is distinguishable after
an orderly alert has already been sent. Req credit activity is not a
TLS acknowledgment and says nothing about app consumption.

Keep application verification in the external test observer. A generic
SOCKS relay can report only local transport outcomes. The next local-
owner comparator must finish or fail closed without waiting for any
shared app result. This check is unshaped and makes no performance or
production claim. Independent raw logs, pure then loopback, SHA-256
`052d6f859f1a11a181486a7df7a22efc2c4398b757759deab4e29643b36a6c9b`
and `e6d9cf339c9a91fe1be8cc8282bac2eeebe02964e5a710829e34b5e1b55d4a45`.

#### Reducing fixed Req credits quickens startup but starves the sender

`9fba2b6` / `t1yh` compared local fixed receiver windows 12,288 and
2,048 on both endpoints of the fitted direct TLS byte path, with the
same advertised ceiling of 12,288. Unshaped smoke and the matched
shaped 47031/147031 pair passed the app SHA/EOF, all 40 echoes and
setup brackets, exact credit readback, and packet/drop/drain guards.

| Fixed local credits per receiver | In-window down | Cold down | Same-stream app p95 | SOCKS ready | Client TLS call | Hub empty-credit waits after pre-app snapshot |
|---:|---:|---:|---:|---:|---:|---:|
| 12,288 | 56.328 Mbps | 42.742 Mbps | 1,576.068 ms | 2,385.442 ms | 1,478.937 ms | 0 |
| 2,048 | 34.832 Mbps | 28.401 Mbps | 1,741.204 ms | 1,620.678 ms | 709.514 ms | 244 |

The small fixed window shortened client startup by 765 ms in this
pair but lost 21.496 active Mbps and worsened p95 by 165 ms. Hub waits
sum to 7.910 s from the pre-app snapshot through retirement, not
necessarily within the eight-second measurement window. Both roles
had written their complete initial window before app traffic. The
observed wait supports credit starvation in the small-window arm,
not an attribution of all delay in the reference arm. It occurred
despite the candidate's ideal 3.14 MB of useful payload credits being
above the simple 1.50 MB bandwidth-delay product at 60 Mbps. Pipeline
and replacement-credit timing matter. Do not select fixed 2,048.

Next compare the fitted reference with a small initial window which
can promote locally to the same 12,288 ceiling after existing TLS
authentication, with no wire, timeout, or workload change. Keep
start-up gains separate from bulk and p95 measurements. These are
one matched download pair and a hypothesis, not a row qualification.
Fixture and raw log SHA-256 respectively
`088e8adae8466cee13f395293b1829239e086283e4b68b4ed11ae33c9cd05dcc`
and `bed2225dcdee493a3c723d84b0211c29781a808dcda6db1b2680d71b69a09751`.

#### TCP FIN can strand already-admitted Req data behind carrier shutdown

Pinned lab `0ef05079990cefb662181ab39b045aa5de200e69`, independently
replayed with the race detector in `t1yq`. This used one private
loopback SOCKS CONNECT, real pinned TLS and Req/TCP, and two independent
transport owners. The first app sent a small request and half-closed.
The other app then wrote 2 MiB and half-closed. The slow receiver did
not read until the sender had finished writing. The observer verified
SHA and EOF but did not grant either owner permission to retire.

Sending raw TCP FIN after both local TLS copy halves ended broke
both orders in all three independent repetitions. With the SOCKS
client closing first, at raw EOF the receiver had 837 Req datagrams
already admitted and not yet consumed by TLS. The app got only
851,968 of 2,097,152 bytes. With the origin closing first, 1,312
datagrams were still queued and the app got only 147,456 bytes. The
relay recorded failure even when the app read an ordinary TCP EOF.
The hold arm delivered all bytes with matching SHA and EOF in both
orders, but owners timed out or saw an untyped peer end. Holding the
carrier open is therefore not a completion fix. Timeout and owner
cancellation controls also failed closed.

Test a typed receive terminal at the Req/stream boundary next. Only
clean TCP EOF at a complete-frame boundary may seal the producer and
allow the existing bounded queue to drain. Without the peer's TLS
close alert, exhaustion must still return an error to TLS, never
bare EOF. Partial frames and local abort must not look orderly. This
is a reproducible shutdown issue in an unshaped lab, not a diagnosis
of long-running production disconnects and not a throughput result.

Independent raw log SHA-256
`bdeab41555d9baf468ff45c9603fe9857f6fc4bc2ab8e64cb8e05a35bffa719e`.

#### Post-authentication Req credit ramp improves bulk, not loaded p95

Sealed `02557de` with stock fitted 12,288 from attach versus 2,048
and a one-time local authenticated expansion to 12,288. No wire
changes or shared ready event. The existing REQUEST writer fully
submitted all 10,240 additional credits per role before app traffic
in both treatment runs; local auth-ready through submission took
19.7–24.4 ms. This is socket submission, not remote credit arrival.

Both cold down pairs (`t1yt` and `t1yw`, order reversed at 47033)
passed SHA/EOF, all 40 shared-stream probes, all phase/credit checks
and both netem drain guards at 200 ms RTT and 1% in each direction.

| Seed | Active down, stock → ramp | Cold down, stock → ramp | Same-stream p95, stock → ramp | SOCKS ready, stock → ramp |
|---|---:|---:|---:|---:|
| 47031/147031 | 54.182 → 59.834 Mbps | 41.330 → 44.353 Mbps | 1,555.261 → 1,599.954 ms | 2,415.328 → 2,580.748 ms |
| 47033/147033 | 51.921 → 60.113 Mbps | 39.087 → 46.662 Mbps | 1,474.421 → 1,331.562 ms | 3,110.117 → 2,033.358 ms |

Zero hub waits for an empty credit queue in either ramp run. The
client TLS call fell from 1,500 to 687 ms and from 1,163 to 617 ms,
but its metadata call rose from 204 to 1,188 ms and 203 to 711 ms.
That suggests testing the same asynchronous grant at the local
metadata-ready edge, not claiming the extra REQUESTs caused the
whole delay. Setup brackets alone cannot exclude changed losses or
sender scheduling. The p95 gain did not repeat, cold throughput
remained below 50 Mbps, and upload was not run on this change. Not
a qualification or production candidate.

Fixture SHA-256 `633319815e3bb194a9b09ab0e27eae73bbc75b31186b7184606da5adc710888e`.
Raw 47031 and 47033 logs respectively
`0d690a9e9e2770dbfb57f352ea5170cbdadd63c3904ef006c536cced6a47c009`
and `79b3d1888d3960bac6a5c51ebd1454c025b6fe891510acc696b60ffa2aa0fc0d`.

### A direct Ext TLS byte lab reached unshaped application wiring

Sealed `e448c44b1304e0501ffd264b90628db0ef372d09` uses baseline Ext
and pinned TLS with the same SOCKS app. A uses real TUN and an inner
TCP connection; B uses the same Ext transport without either. This
is lab-selected after auth, not stock daemon dispatch. The offline
and private denial/ownership controls passed. All four private
loopback eight-second arms verified SHA/EOF and 40 app probes.
The pair deliberately failed qualification when B download sampled
origin notsent at 4,197,664 B, 3,360 B over the unchanged 4 MiB limit.
Neither the loopback goodput nor same-stream app p95 qualifies a WAN
row. Preserve the guard in the next shaped direction-by-direction
comparison. No shaper or deployed mode changed in this revision.

Fixture SHA-256 `0694df092d78be55507243b0c84f0943cc7b23fbcb0aa5da558e446889ab0370`.
Raw private pair SHA-256
`37b8de1ef1c311bf04c2481a310deeee3e3f7c8124e410ea858f758025ca1b5d`.

#### Direct Ext/TCP under 200 ms RTT and 1% in each direction

`f426b28a2371d9d29af9098b2f1a0bfcd9790c9d` / `t1zd` ran down and
up serially, each with A then B in fresh private paths, using a
sealed build. Both independent netem legs read back 100 ms / 1%,
seeds 47031/147031, before connection establishment and on cleanup.
All eight qdiscs had drained with matching packet/event counters.
The egress leg retained noqueue and no impairment. This test had
no deliberate competing flow or documented queue-overflow phase.

| Direction | A, TUN + inner TCP | B, direct active / cold Mbps | B, same-stream app p95 |
|---|---|---:|---:|
| Down | Timed out, no SHA receipt, 7/40 echo replies | 48.923 / 45.184 | 2,746.719 ms |
| Up | 7.881 / 4.288 Mbps active/cold, 13,851.194 ms app p95 | 54.739 / 45.598 | 2,795.680 ms |

Both B runs verified SHA, EOF and all 40 echoes with unchanged
absolute queue guards. B measured receive FIFO peaks of 940 of 2,048
Ext slots at the client on down and 635 at the hub on up. The full
down pair exits 1 because A did not verify; the up pair exits 0 on
integrity checks, not performance. The download timeout prevents an
A/B rate ratio for that direction. This is lab-selected egress with
shared-stream application p95, not a deployed SOCKS config or a
classic loaded ICMP result. Neither B direction reaches 50 Mbps cold
and both miss even 400 ms. Do not select or ship it as is.

Fixture SHA-256 `24b3b379640269e3b748ecc8858a5d67a988e3149b937110208336816b23699e`.
Raw down and up logs respectively
`3bc6430aabaa0e3bb1e9b0d223352fe46afca9b79d6fda83529d43e0e714f7c3`
and `9450b539355eaa3d22cab746fdaab8ab8400c41d5d1248f7b59440b9d8ee174d`.

#### Deferring the Req credit ramp until metadata speeds setup, not p95

`94b4636a4772ddb430f759acbd9281cd0374a85a` compared the same fitted
direct TLS/Req path with the same one-time +10,240 credits triggered
at local authenticated TLS readiness vs local metadata readiness.
The focused race tests and private unshaped pair passed. Runs `t1zq`
and `t1zt` used 100 ms / 1% in each direction and 47031/147031 then
47033/147033, reversing arm order. Both pairs verified app SHA/EOF,
40 directional echoes, causal marks and the final qdisc accounting.

| Seed | Down active, auth → metadata | Down cold, auth → metadata | Shared-stream p95, auth → metadata | SOCKS ready, auth → metadata |
|---|---:|---:|---:|---:|
| 47031 | 48.464 → 60.670 Mbps | 37.638 → 49.644 Mbps | 1,814.309 → 1,642.888 ms | 1,991.296 → 1,599.954 ms |
| 47033 (reversed) | 56.181 → 62.030 Mbps | 41.779 → 49.795 Mbps | 1,544.888 → 1,862.928 ms | 3,057.138 → 1,524.703 ms |

The 47031 treatment's sampled origin TCP notsent was 4,197,424 B,
3,120 B over the unchanged 4 MiB guard. That makes the first pair
invalid for A/B acceptance despite complete SHA and echo receipts.
This estimate is not an observed packet drop or a forced queue
overflow test. Both 47033 arms passed the integrity and queue guards.

The client metadata call fell from 642/706 ms to about 206 ms in
both treatments. The hub recorded no empty-credit waits through
retirement. The client had not completed the extra REQUEST writes
at the app snapshot in either treatment, but completed them about
8–10 ms after the app gate. That is local socket submission, not
peer receipt. The p95 change went in opposite directions between
the two matched pairs. No cold result reached 50 Mbps, even on
download only, and neither p95 cleared 400 ms. No upload, explicit
queue-pressure phase, or production verdict follows from this test.

Fixture SHA-256 `524095adf92ec4940344af6bea8463f0ed9da83c96fcf6863ca5560eca5f41e7`.
Raw 47031 and 47033 logs respectively
`9b8f9ded3f02f4d89ff1ec8416fc70a6c516af619973aa4141444d99fc4f80c8`
and `3b4a037600cdf64df990f48e04e1517e94c0123a943a6b0a922c83e33b089feb`.

### Queue-pressure evidence is separate from the random-loss matrix

Rechecked all 18 combined-profile direction rows in `exact-matrix.tsv`.
Only one records a nonzero hub engine queue-drop delta (TLS Req/TCP
down, six drops). The other 17 do not have a recorded engine drop.
Four of those rows failed at the receive receipt. Neither zero hub
engine drops nor netem drain proves no other queue backed up. The
matrix has no separately verified overlapping competitor or rate-
limited overflow phase, so it cannot certify performance under overflow.

Replayed `b370154` standalone SOCKS AQM raw scores byte-for-byte with
its archived reducer. Under 200 ms RTT and 1% in each direction the
fixture attests a separate 100 Mbps HTB bottleneck, 86-frame leaf and
43–47 Mbps matched bursty UDP offer. In the six matched arms there
were 19,253–25,432 actual congestion-leaf drops and 0.963–1.008%
forward netem losses. These are counts at different stages, not an
additive loss percentage. The governing HTB overlimit counter is not
a drop counter. The link still carried 65.04–85.30 Mbps over the
loaded interval, so single bursts can overflow without continuous
saturation.

The two matched fixed-buffer FIFO uploads did 49.19–49.88 Mbps,
compared with 46.52–46.72 for FQ-CoDel. ICMP p99 was 210–211 → 200 ms.
That is evidence of a latency/throughput tradeoff in standalone
SOCKS, not a loaded p95 or tunnel qualification. The comparison
needs no relaxed gate. The portable piece is the disjoint bottleneck
and netem accounting plus a separately measured overlap workload.
A tunnel trial must keep its actual SOCKS/carrier path and verified
receipts, prove congestion in the scored window, and ensure the
chosen capacity and competitor do not mechanically cap the tested
flow below target. Do not copy the historical scores into the matrix.

Matrix SHA-256 `2b179fdc2468fb19fc342454a66e7623a64d0ec56314ddb861085789ce43d560`.
Reproduced standalone scores SHA-256
`db3fa4d14675bdce5f4aef7be8c2525a1407b034ca9bbe980f20ac4728285842`.

### Five-minute AWG Ext/TCP upload sustains 75 Mbps but inner RTT remains high

`t202` / `socks-tun-soak-bxfqolx0` rebuilt the exact production
`de769cf082b5be5c19f4d1a0c6c404a75205870f` binary with the existing
`322f5fb` private soak runner. One SOCKS5 upload used the existing
opt-in AWG Ext/TCP WAN profile, 100 ms / 1% in each direction pre-
attach, seeds 47031/147031, no competing flow, 301 seconds active
and a planned 10-second same-stream idle. This is a long, already
attached upload, not an eight-second cold matrix case.

The origin verified 2,926,182,400 bytes and SHA. End-to-end goodput
including idle was **74.864 Mbps** over 312.692 s. All 55 complete
active or resumed sample windows made progress and delivered above
50 Mbps (56.137–91.627, median 79.414); phase transitions and the
planned idle are not counted. A deliberate outer carrier reset
after stream EOF produced new socket identities on both endpoints
in 3.529 s. Both daemons stayed up and the two post-reset SOCKS
probes verified. This is not hitless recovery of an active upload
and does not prove a long-lived production interruption is fixed.

From the socket trace, use the time span covered by `inner-stream`
and only snapshots whose `bytes_acked` advanced over the preceding
snapshot on the same socket. Nearest-rank p95 of sampled smoothed
RTT was **201.185 ms** on the outer client TCP (912 samples) and
**884.413 ms** on the app's inner TCP (913 samples; max 2,374.950 ms).
Median inner send queue was 6,463,488 B. Send queue includes
unacknowledged bytes and cannot be equated to an overflow or an
unsent FIFO. These socket samples show a large delay difference
despite sustained verified goodput, not an application ping p95
or causal assignment to one queue. The pre-transfer WAN ping
averaged 200.130 ms; no in-transfer ICMP p95 was collected.

Hub engine reported zero drops. Both qdiscs drained and ended
with `delayed == packets` and `dropped == drops`; realized loss was
1.0058%/1.0307% c2h/h2c. There was no deliberate queue-pressure
phase or download. No current gate or production default changed.

Fixture SHA-256 `fc98f568bab570afaaf4cdf71aa4bb765873cadb2513c07ef5fc11073f61eeaf`.
Result, progress, socket, lifecycle and qdisc SHA-256 respectively
`2e2e9ac5e7b7c9682f45e78a9620d0aaee8c14d4627ebe2c563e898d73a92763`,
`99d62c8c8d78d15844b96b875d3e660f37ace85c7618483842a621b1ad58a5a5`,
`af9fb4d9112661e4b84a23f098ca66c424d2018055e8676b1863e1b0712976cb`,
`f72000ae7028ea40cca08ff14309da38801995635b25d82a1ebd2bc770d64ac5`,
`0d86ce31c03a28f2a2c7ef6478ae2887d2c5a46df53e2440d14f226e848770e6`.

#### At the inner RTT peaks the paired outer estimator stays near 200 ms

Postprocessed the same `t202` socket trace without a new traffic run.
Join each ACK-advancing inner sender snapshot to the nearest ACK-
advancing outer client snapshot, with a 125 ms cutoff. Joined 905
of 913 inner observations. Median separation was 51 ms, nearest-
rank p95 68 ms and max 107 ms. These are associations between sampled
smoothed RTT estimators, not a per-packet path or ACK timing match.

| Inner sender sampled sRTT | Matched observations | Paired outer sRTT p95 / max | Inner `Send-Q` median | Inner `unacked` segments median |
|---|---:|---:|---:|---:|
| Below 400 ms | 54 | 201.241 / 202.277 ms | 6.572 MB | 5,357 |
| At least 400 ms | 851 | 201.182 / 206.113 ms | 6.463 MB | 5,505 |
| At least 800 ms (subset) | 85 | 201.135 / 201.195 ms | 6.333 MB | 5,414 |

At the largest inner sample, 2,374.950 ms, the paired outer estimate
was 201.085 ms. `ss` printed no explicit inner `notsent` for any of the
85 >=800 ms observations. Treat the absent field as missing here, not
as a fresh measurement of zero. Large inner send queues also occurred
below 400 ms, so the aggregate queue size alone does not classify big
delay samples. Neither stable outer sRTT nor similar inner Send-Q rules
out queueing or prefix release between the two TCP layers.

This favors a controlled A/B which actually changes the inner
outstanding flight or rate and observes its effect on verified goodput
and ordinary loaded p95. A smaller application write buffer alone
does not identify the bottleneck, and the sample join does not justify
hard limits in production. Keep the workload, inner and outer sockets,
and the distinction between loaded ping and socket sRTT explicit.

#### Subsecond ACK progress did not reproduce a recurring full stop

The five-second throughput bins could conceal shorter stalls.
A separate read-only reduction of `t202` used the stable
socket cookies and `ss` byte-ACK counters, restricted to the
complete active/resumed progress windows (about 288 seconds).
It excluded startup, planned idle, transition and post-EOF
reset. Within that sample coverage:

| Upload socket | ACK observations | Longest observed equal-counter span | Largest sample gap |
|---|---:|---:|---:|
| Client outer TCP | 874 | 0.330 s | 0.404 s |
| Client inner TCP | 873 | 0.327 s | 0.402 s |

Neither sampled counter stayed flat for an observed second.
Allowing for hidden motion between samples, the largest fully
bracketed constant-counter interval was at most 0.991 s on
the outer socket and 1.027 s on the inner socket. No change
of these socket identities was observed before the planned
reset. This single five-minute Ext/TCP upload does not
reproduce the recurring connection failure. It does not
rule out shorter stalls, user-visible latency, longer-session
failure or behavior under deliberate queue overflow. The
run did not exercise the latter.

### Offline µTP rate-growth recovery improves only the middle of one trace

Sealed `f96e0b786b85361401409bbd60876927bfa0bcad` and independently
replayed the race-enabled offline suite in `t20x`. Both arms use the
same actual vendored µTP sender and receiver under a simulated
72 Mbps shared wire, fixed foreground and peer offer times, cold
stock growth followed by one isolated native erasure, and the same
24.340952 s event horizon. Both preserve the native 2 MiB to 1 MiB
loss cut and drain. The extra growth is test-only and gated on an
increase in ordered receiver reads, low simulated queue dwell, and
absence of a native loss signal in the measured interval.

| Metric | Stock | Bounded growth |
|---|---:|---:|
| First 600 ms after loss, ordered receiver bytes | 2,497,320 | 2,497,320 |
| All ordered receiver bytes over the run | 127,474,200 | 133,461,720 |
| Charged forward wire bytes | 155,573,068 | 161,788,684 |
| Competing peer bytes, transmitted and received | 23,241,400 | 23,241,400 |

Both delivered 33.298 Mbps in the first 600 ms. Both reached
50.35–50.40 Mbps in the late 200 ms bins. The 4.70% total useful
gain, at 4.00% more charged forward bytes, comes from the first
three intervening windows. This replay recorded no queue drops
and at most 155 µs forward FIFO dwell. It does not show a gain
under sustained pressure or random 1% in both directions. The
queue and burst negatives are unit controls; older independent-
loss replay values are offered bytes, not receiver goodput for the
new treatment.

The model sees true FIFO dwell and actual app reads. Stock sender
feedback does not provide either measurement exactly. Test the
same bounded rule against native cold and stressed repeated-loss
cohorts first; do not make a sender or product claim from the
oracle alone. Independent replay log SHA-256
`fe1eb5112ff5c17f0ddf65e965a4eddfb3da3c146f10819fd0d1754cb91f7a63`.

### Halving the AWG Ext/TCP inner send buffer cuts flight, not delay

`f4ebe5f281fca729e14228c783b1964741d7aa66` builds the exact `de769cf`
fixture with one client-inner `SO_SNDBUF` overlay. Effective buffer
8 MiB stock vs 4 MiB treatment, Reno unchanged. The real SOCKS input,
opt-in AWG Ext/TCP WAN profile, outer BBR and private TUN/NAT remain
fixed. Both paired 64 MiB uploads verified exact SHA/EOF under the
configured 100 ms / 1% in each direction before attach; `t20y`
47031/147031 stock first, `t20z` 47032/147032 treatment first. The
first seal and the committed second seal used identical binaries;
the runner differed only in `--seed` help text. No external load or
separate queue-overflow stage. The first pair used a fixed-size
verified upload, not an eight-second cold acceptance case.

| Seed | Verified Mbps stock → bounded | Inner sender sRTT p95 stock → bounded | Max sampled inner unacked segments stock → bounded | Outer client sRTT p95 stock → bounded |
|---|---:|---:|---:|---:|
| 47031 | 56.755 → 33.732 | 622.030 → 647.222 ms | 6,747 → 3,365 | 203.706 → 202.268 ms |
| 47032 (reversed) | 51.066 → 26.789 | 678.128 → 1,204.990 ms | 6,727 → 3,341 | 204.182 → 201.304 ms |

The candidate was exercised: maximum sampled outstanding inner
segments roughly halved in both seeds. Goodput fell below 50 Mbps
and the inner delay tail grew. All eight final netem readbacks
drained with packet/event equality, and the hub engine had zero
drops. Reject the smaller buffer as an improvement. These p95s
are quantiles of TCP smoothed RTT samples, not ordinary loaded
ping or application p95. Next isolate pacing or trace delivery/ACK
delay with the original 8 MiB buffer; do not infer a production
default from this negative screen.

Binary SHA-256 `056486be4c55c325494e2ef6ab720c184bed6db715f68a2a7361e2a7622352d6`.
Summary TSV SHA-256 47031 and 47032 respectively
`1116bed9add5de9ba5ffb33523adbb4ea07868057880ee1d5ffd8ed5c74b0758`
and `69a059fa9272ac2a9b74be85c35507fd39ffc33991e62aae57d04eb951f44bd3`.

### µTP rate-growth intervention stalls under cold independent loss

Independently replayed sealed `7647b47f52cc11a003ec486eae77ca846e60e5c6`
in `t210`. Both arms start with the actual vendored sender's 1,382 B
cold window, the same native loss handling, same eight-second DATA
offer, 72 Mbps finite serializers, and independent seeded 1% forward
and reverse erasures (47031/147031). Peer traffic is separately
charged. Changed send order means the seeded random indices need not
erase the same DATA sequence in both arms. Growth uses the previous
test-only oracle inputs, not stock sender observations.

With an 8 Mbps peer and no queue drops, the receiver read 1,193,220 B
stock vs 1,299,060 B treatment, or 1.193 vs 1.299 Mbps. Despite the
8.9% total increase, the treatment has seven consecutive 200 ms bins
without an ordered read from 3.6 to 5.0 s, and one additional later
zero bin. The stock run has no zero bins under this seed. This is a
receiver progress gap at that sampling resolution, not measured
application RTT p95 and not proof of one particular lost packet.
The recorded ACK RTT shadow was 201 vs 207 ms. The candidate must not
be selected on total bytes while this tail worsens.

A separate deliberately oversized peer offer (100 Mbps into the
72 Mbps serializer) provides an overflow mechanism control only.
Both arms show 29,908,500 B of FIFO drops, 11.999 ms maximum dwell,
and only 1,260 ordered bytes during the 8 s window. Growth added zero
bytes of window. This control does not provision headroom for 50 Mbps,
does not represent a scored stress profile, and is not a fairness win.
The next diagnostic should attribute the first long read gap to the
oldest unmet DATA sequence, its repair and later release, under
matched event controls rather than treating shifted random ordinal
positions as causation. No production code or shaped fixture changed.

Independent replay SHA-256
`25f0d452ff0bdaf904bbc4ff490a5089d838c14a7e6f2e7f3105c5b676a22176`.

#### The cold µTP stall was a lost prefix and a lost first retry

Independently replayed the diagnostic-only `2ea2f31e8262a589962b891ee0fb410818db7920`
in `t211`. On seed 47031 the oldest missing useful DATA ID 440
(native sequence 441) was erased at 3.430200 s. Its first native
retry was also erased at 3.631152 s. Cumulative ACK remained at
440 while SACK feedback continued and the sender's window rose
from 25,121 to 39,622 B between the 3.8 s and 4.8 s bin ends.
Receiver ordered progress stayed blocked on the same prefix.

At 5.000000 s, with 195 packets in flight, the stock RTO cut
42,404 to 1,260 B and emitted the third attempt. It arrived at
5.100146 s and ordered release advanced from 440 to 635. This
localizes that stall to two erased attempts and time waiting for
the stock retry, not a window that stayed small or a FIFO drop.
On independent seed pair 47077/147077, the candidate had only one
zero-read 200 ms bin. Seeded packet ordinals may shift between arms;
this evidence does not establish that the growth adjustment caused
the double erasure or that the long stall is universal.

The next offline test should separate an explicitly controlled
double-erasure case from random loss. Check whether a tightly
bounded earlier retry using actual sender-visible ACK/SACK evidence
can reduce the hole duration while preserving native cuts and
service budgets. No cwnd tuning or production claim from this
trace. Independent log SHA-256
`275d0ed0b31858f200aa4cd387336941de2ed1db1556928b19600df090c2d1dc`.

#### One extra µTP retry repairs the forced hole but duplicates under random loss

The test-only branch `6f24b659bbb0fc3760598339b70f503569c1ad3e`
uses new SACK evidence and one measured RTT after the native retry to
authorize one additional attempt for the oldest outstanding sequence.
With a forced double erasure and an 8 Mbps peer, the first ordered
release is in the 1.8–2.0 s bin instead of 3.0–3.2 s, and ordered
goodput rises from 10.148 to 11.215 Mbps. Both arms charge the packet
service and deliver identical peer bytes. The true wire cost of the
extra attempt is 1,308 B.

With separately seeded 1% forward/reverse loss, the extra attempt was
a receiver-confirmed duplicate in both 47031/147031 and 47077/147077.
Ordered goodput was 1.193 → 1.191 Mbps and 1.319 → 1.370 Mbps,
respectively. In the clean control neither arm sends an extra attempt,
and in the oversized-peer overflow control neither improves progress.
Under the seeded random controls, later foreground erasure ordinals can
shift, so the aggregate deltas do not show a causal benefit. Do not select
this retry as a product fix. The next comparison needs to account for the
general low delivery rate outside the one double-erasure interval.
Independent source/result checksum and race replay `t219`, log SHA-256
`2b9d8db30d39c28a943548854f2a982a467860d50f5427341f6f5f6b8a5d1133`.

#### AWG Ext/TCP inner pacing limit is effective in the private clean control

`5a8a29e51ef061c24372f031a910816cb573f197` builds the exact `de769cf`
archive with one disposable client-inner socket overlay. The corrected
socket option is 8,750,000 bytes/s, with an independent 70,000,000 bits/s
maximum read from `ss`. The previous 70,000,000-byte/s trial did not test
this limit. Same real SOCKS/AWG Ext/TCP upload, SHA-verified 64 MiB payload,
Reno, 8 MiB effective send buffer and client TUN `fq_codel` in both arms.
The pinned clean rerun moved 651.140 → 69.858 Mbps with the cap, consistent
with the earlier corrected 622.172 → 69.923 Mbps measurement.

This establishes effective rate limiting with the original buffer.
It establishes neither combined-loss benefit nor loaded p95 or
overflow qualification. Pinned fixture and summary SHA-256 respectively
`a23beaaf1dc6b86d741a8818b3436e679825d4b228e6004c7e02f3fccf22b929`
and `7cf48e42bfa88711aecbeca99bba6b02a5cb8937cd3955af5fe0df4c09b32811`.

### Scoped TLS Ext/TCP misses speed and latency targets with observed overflow

Sealed `29c22c8b9e8d10f786405357f519b675775e4363` adds a separate
100 Mbit/s HTB bottleneck and 86-frame FIFO to the private TLS Ext/TCP
A/B fixture, without changing either seeded 100 ms / 1% netem leg.
The host ran download (`t21c`) and upload (`t21f`) sequentially with
the same sealed binary. The no-competitor fixture control had zero
drops. The pressure control passed with 46.996 Mbit/s accepted
competitor traffic, distinct FIFO and random losses, and drained queues.

| Direction | A, SOCKS and real TUN / inner TCP | B, SOCKS and direct bytes, active / cold Mbps | B same-stream app p95 | B in-window FIFO drop increment |
|---|---|---:|---:|---:|
| Download | Body timed out, no SHA, 19/40 echoes | 37.372 / 28.306 | 2,736.014 ms | 14,451 |
| Upload | Timed out waiting for origin confirmation before the window, no SHA | 33.751 / 29.215 | 3,461.871 ms | 14,031 |

B received 40/40 echoes in each direction and passed the byte, pressure,
and isolated drop-accounting guards. Its 8-second windows had 46.966
and 46.999 Mbit/s accepted competitor offer. The two A failures leave
no matched A/B application score. Final FIFO drops from a censored A
run are not valid in-window counts. B's app p95 is also not ICMP p95.
The roughly 53 Mbps arithmetic difference between offered competitor
wire rate and the 100 Mbps limiter is gross wire headroom, not a
guarantee of spare application Mbps. This diagnostic is not qualification
of a production row and does not replace the roomier all-mode stress test.

Sealed binary SHA-256 `04d7997df802a1406c71b851361c4a0070c3da26493ead888cdc2be87a90a009`.
Download and upload log SHA-256 respectively
`30c12385a83cc297ceff1dc66a9d18d048437902214af9f428f7786f46b5455d`
and `7864e9bffe52ec17e1d3bbddad6ef9904b1f07df0dfc6a46661abbd46c18f38c`.

### The effective 70 Mbps inner pacing cap fails the AWG Ext/TCP loss pair

The explicit shaped runner `28c31b6b99ea854ecdab47ecdd87ce0181b1f8c4`
ran one 64 MiB verified upload A/B through real SOCKS and AWG Ext/TCP
in `t21j`. Both sides used the original Reno inner sender, 8 MiB
effective send buffer and outer profile. Netem was applied before
attach, with 100 ms / 1% in each direction and 47031/147031. The
candidate alone read back 8,750,000 B/s at the socket and 70 Mbps
live cap. Both arms received exactly the same payload and SHA.

| Arm | Verified Mbps | Loaded client TUN ICMP p95 / replies | Inner / outer socket sRTT p95 | Maximum sampled inner unacked |
|---|---:|---|---|---:|
| Stock | 47.447 | 817 ms / 56 of 57 | 422.113 / 200.866 ms | 6,420 |
| 70 Mbps cap | 39.185 | 744 ms / 68 of 69 | 395.218 / 200.875 ms | 5,148 |

Nearest-rank ICMP p95 was recomputed from both raw reply logs.
All four final netem records drained with packet/event equality,
and no hub engine drops were recorded. There was no competing
traffic or deliberate overflow. The effective cap reduced sampled
flight and the ICMP quantile, but cost 17.4% of verified throughput
and still missed both thresholds. Reject this fixed cap on this
cohort. It is not evidence against every pacing strategy. The
ordinary TUN ICMP quantile, unlike the outer near-201 ms socket
estimator, includes the delayed overlay path. The current trace
does not identify the particular stage holding those replies.

Fixture and summary SHA-256 respectively
`a23beaaf1dc6b86d741a8818b3436e679825d4b228e6004c7e02f3fccf22b929`
and `75397a324c440f6895c02bb361cf62521279059c6a02fbc90dd1cde52a034b25`.

### µTP cold loss repeatedly cuts flight before any local overflow

Independently replayed the pinned offline `3abbe5f17558ff5b17cd588eb8d3d42d61b0452d`
in `t21t`. This ledger uses ordered bytes in the exact eight-second
window, not the larger bytes-after-drain total, and a separate competitor
loss ordinal. It must not be pooled with the earlier `7647b47` or
`6f24b65` cohorts. Real vendored µTP sender and receiver share 72 Mbps
finite serializers with an 8 Mbps peer and a 50.4 Mbps offered DATA cadence.

| Independent forward/reverse seed | Stock ordered Mbps | Existing test-only growth arm ordered Mbps | Stock SACK / RTO cuts | Stock FIFO maximum |
|---|---:|---:|---:|---:|
| No random loss | 39.027 | 39.157 | 0 / 0 | 145 µs |
| 47031 / 147031 | 1.176 | 1.299 | 7 / 0 | 249 µs |
| 47077 / 147077 | 1.319 | 1.593 | 8 / 0 | 157 µs |

No DATA was rejected by the FIFO in any of these rows. Both seeded
stock arms took a SACK cut in the bin following the first DATA
erasure, then repeatedly cut flight before it could fill. On seed
47031 the window ended successive cut bins at 58,886, 35,324, and
19,360 bytes.
Stock no-fault delivered the full offered cadence in the settled
200 ms bins. The bad seeded rate is consistent with recurrent native
window cuts and RTT-spaced refills, not a local FIFO bottleneck or a
single prefix-retry stall. This is a causal lead in the offline
transport fixture, not a proof about all production carriers.

Use the raw `TestRCColdLowRateDiagnostic` rows for the growth values:
the 47077 growth arm read 1,592,640 B in the active window and
1,624,140 B after drain. The separate extra-retry test read 1,369,620 B.
The growth arm still misses 50 Mbps by a wide margin and depends on
fixture oracles. A recovery candidate must use sender-observable
signals and preserve service to the competing flow under real queue
pressure before any product integration. Independent replay log SHA-256
`d25350a7abbea56a65bbdc7e9741e94dd16389189eeeeb5aa045648816549622`.

### The primary 150 Mbps pressure emitter passes isolated calibration

Independent private-veth check `t21x` tested only the generic matrix
burst emitter, without any tunnel application or netem. The 150 Mbps
HTB class and 86-frame PFIFO saw 29,061 accepted UDP frames over eight
seconds at 43.9976 Mbps gross. All eight 150 ms bursts measured
179.82–179.98 Mbps and the FIFO reported 2,237 drops, then an empty
queue. The receiver was shut down at sender completion, so its
26,801 events are not a full-drain accounting result. This checks that
the chosen competitor can overflow the FIFO by itself without consuming
more than about 44 Mbps of the 150 Mbps gross average capacity.

The transmitter snapshot SHA-256 was
`cf5ca074bec07a38643da61f22849fb1f4179ab9dfedbf15c86285de162d526d`.
The combined matrix still needs the true sender window and loaded
probe witness, the real path's SHA receipt, and independent seeded
netem accounting. This standalone calibration is none of those.

The first routed preflight failed before any tunnel ran. Its hub-side
WAN transit reused the NAT/origin subnet, leaving the wire next-hop
neighbor unresolved even without netem. Moving only the transit
subnet restored client-initiated echo. Pinning the hub route's
preferred source to its WAN endpoint restored hub-initiated echo
without changing the original NAT or origin identity. Scratch
preflight `t226` independently confirmed both directions 4/4,
steady underlay RTT 200.15–200.20 ms after neighbor warm-up, and
1,976 additional FIFO drops between in-window samples, separate
from 262 forward netem losses. Both netem stages drained. This is
private topology evidence without a tunnel app or its loaded probes,
not a combined-matrix result. Scratch runner SHA-256
`103fe7073da56aa92ef87de93c9b8ba1ac4c8786b7347ca91e94c483c63c41a8`.

### TLS Req/TCP echo trace finds delay on both sides of the origin write

The locked private run `t229` used the `93a3b578c313e64200fbdf4fd683fbf095e324fe`
fit-only TLS Req lab, verified origin SHA/EOF, and finished with all
40 causal endpoint joins and drained netem. At 200 ms RTT and 1%
in each direction (47031/147031), it delivered 58.900 Mbps down in
the active window and 41.606 Mbps cold, with 1,799.496 ms same-stream
application p95. This is the direct TLS byte path behind SOCKS, not
the production TUN path, and it had no deliberate queue pressure.

The rank-38 application probe (ID 2) spent **769.214 ms** between
app write return and origin read, only 0.121 ms from origin read
to echo write start, and another **1,030.097 ms** after that echo
write returned. At the return the hub outer socket had 2,483,338
unsent bytes. ID 38 instead spent **1,305.462 ms** after echo write
with zero sampled hub unsent bytes and 2,973 unacked segments.
A single unsent-buffer explanation does not cover both delays.

IDs 0–2 were read by the application within half a millisecond
of each other. ID 0 had spent 1,068.639 ms inside origin FIFO
enqueue before the later probes were read at the origin. This
timing warrants tracing whether the common FIFO couples origin
reads to writer backpressure as well as tracing ordered release
after the write. Sampled socket counts do not identify which
specific TCP segment held any given echo.

Fixture SHA-256 `410ad63db5a3ad156ce68dff55b64fd440724f0d86f3de18c29097d359a0bdc3`.
Raw shaped log SHA-256 `fd4cbe2cef3eab54f93ee585c1f83fb0d15d7034fa670405d83c5d58981f6087`.

### Real underlay probes work while the 150 Mbps test bottleneck overflows

Independent routed preflight `t22d` verified the stable helper
hashes below. Uses the private client ping group permission and six
permanent WAN adjacencies, not an external network or host setting.
Both idle routes replied 4/4 at 200.16–200.39 ms. Under concurrent
competitor and both seeded netem legs, the timed client-side underlay
probe sent 40 pings and received 39, with reply-only p95 206.670 ms.
There were 1,486 in-window FIFO drops between the first and last
snapshots; netem separately counted 270/1 drops up/down and both
legs drained. No TUN, SOCKS or bulk application ran.

This proves the probe, queue and shaper can run concurrently in
the test topology. It does not show the tunnel can carry 50 Mbps or
preserve that p95. A 200 ms probe train can align with the same quiet
part of each 1-second competitor cycle, so the final pressure
qualification must record actual probe coverage across bursts.
Matrix/helper SHA-256 respectively
`2d1c92310d09a4d7a9cdc385fe417dbf9cf818a48f0d16b7daa55c9955234ad9`
and `3abc0cc1a0fcaa239b32a46a0de89565f8d2b9319adbf6ea0f22ef12ec6d27ac`.

### Sender-only µTP post-cut growth does not close the rate gap

Independent archived race replay `t22g` verified
`79de16744791d1ebe7b6b6f42646ef9b8334bf38`. The test-only rule uses
new cumulative DATA acknowledgements and RTT after a stock SACK
cut, without changing native repair, timeout or wire format.
The eight-second receiver-ordered rates rose from 1.176 to
2.220 Mbps and 1.319 to 2.075 Mbps on the two seeded 1% loss pairs,
with identical peer delivery and no local queue drops in either
pair. Different foreground send counts can shift the seeded erasures.

The no-fault control stayed at 39.027 Mbps. In the oversized-peer
queue blackout and the forced double-erasure prefix control, the
rule added no window and changed neither useful nor peer bytes.
Do not treat the blackout as proof of fairness with continuing
ACK progress and capacity for 50 Mbps. This rejects the candidate
as a rate fix, not all recovery strategies. Next isolate congestion
feedback versus repeated stock cuts under a capacity-provisioned
pressure control while retaining native repair correctness.
Independent replay log SHA-256
`07cb08c9e2872518456d96bb795c75975e8b9e68950d7ffbbd2081ceb9261697`.

### First exact native AWG cells miss 50 Mbps under observed overflow

The `8f199d9` diagnostic matrix used exact unmodified `de769cf`
production source and the 150 Mbps / 86-frame bottleneck. Host
runs `t22s` and `t22t` executed serially with seed 47031/147031,
the independent 100 ms / 1% netem legs installed before attach,
and SHA-verified direct AWG downloads and uploads. The pressure
sender and probe were ready before the eight-second actual sender
gate. Both cells recorded five probe sends in burst intervals.

| Direction | SHA-verified Mbps | Probes received | Reply-only ICMP p95 | In-window FIFO drops | Independently counted netem losses c2h/h2c |
|---|---:|---:|---:|---:|---:|
| Download | 28.771 | 36 / 40 | 221.829 ms | 10,418 | 118 / 721 |
| Upload | 20.317 | 36 / 40 | 207.834 ms | 8,218 | 458 / 80 |

Both cells verified the pressure overlap and drained queues.
The competitor accepted 43.897/43.877 Mbps during the active
windows. With four of 40 probe replies missing, neither cell
observes the 38th RTT of the scheduled population. The successful
replies' p95 alone is not a latency pass. The current row collector
overwrites pressure ping metrics with an empty legacy ping log.
The table therefore takes those metrics from the raw probe JSON,
not the blank TSV columns. This reporting defect does not change
either verified goodput or the scored failure.

These are native-reference diagnostics at one seed, not tunneled
SOCKS results and not a three-seed qualification. The added FIFO
drops are distinct from the seeded random losses. The native
reference passed other non-pressure cohorts but did not meet
50+/50+ in this tested pressure profile.

Bundle manifest SHA-256 `2b7f0b83f30434c2c80ae95e51539ed32438117d27a5d7525d51467a689d55f4`.
Raw down/up probe JSON SHA-256 respectively
`99586478c50c17bc121e09c9eeddfdd6e07546180e26f8e02e57bb3be7e1ddf5`
and `0c3fa930119b0eef86bbbb518cb8626a3f3155d99ee52126d3e965c0f7da6140`.

### Exact SOCKS5/AWG Ext/TCP pressure upload misses both targets

The next two locked trials used the same `8f199d9` matrix,
exact `de769cf` production binary, 150 Mbps / 86-frame bottleneck
and 47031/147031. Both payload receipts verified. Ping results
below came from the raw JSON because this bundle's legacy
collector cleared pressure ping columns in its TSV.

| Direction | Verified Mbps | Loaded probes | Scheduled-population ICMP p95 | Pressure verdict |
|---|---:|---:|---:|---|
| Download `t22w` | 2.533 | 40 / 40 | 493.409 ms | Invalid: no complete in-window competitor burst over 150 Mbps |
| Upload `t22x` | 26.798 | 38 / 40 | 2,182.195 ms | Verified overlap and drain, target failure |

Upload verified 32,943,885 bytes in 9.834724 s with 43.762 Mbps
of accepted competitor offers, six probes inside burst intervals,
9,630 in-window FIFO drops, separate directional netem losses
430/74 and zero hub engine drops. The successful-replies-only
p95 was 2,021.673 ms. Live client-inner Reno snapshots had
median sRTT 853.1 ms and median notsent 6.98 MB. Client outer
BBR snapshots had median sRTT 202.9 ms and median notsent
0.92 MB, with 6,004 total retransmissions in the last sampled
socket state. These aggregates do not identify which layer
held any particular probe.

Download verified the body receipt, not the pressure case.
The competitor accepted 29,021 frames in total, but the
scheduled high-rate slots in cycles 1–7 only reached 83.0–135.7
Mbps. Cycle 8 reached 177.0 Mbps but its tail was outside the
sender gate. Reconstructing schedule deadlines from frame IDs
showed as much as 179 ms of burst-slot p95 lateness and
40 ms between sends. One or more counters increasing by
themselves does not establish a matched over-line burst. Fix
the emitter timing under concurrent load before repeating
this case, without relaxing the rate or overlap gate.

Raw down/up `result.json` SHA-256 respectively
`b7dc0287746410da42cc3cf1aea2ffa0cfc3096f62a27a879b5aef02338888b9`
and `5e787ba5cf6d1354ca298b8a2c5ed28c7ea30299e7c899a14847fbc1cd982d1b`.

### Exact SOCKS5/AWG Req/TCP pressure cells miss speed and p95

The reporting-only matrix revision `d64ea04` preserves loaded
probe evidence and the active sender's observed congestion control.
It did not change the waveform, FIFO or netem impairment. Both
stock production `de769cf` cells used 47031/147031, an exact
eight-second sender gate and the same 150 Mbps / 86-frame
bottleneck. Verified application throughput includes receipt
and drain time.

| Direction | SHA-verified Mbps | Probes | Scheduled-population ICMP p95 | In-window FIFO drops | Separate netem drops c2h/h2c |
|---|---:|---:|---:|---:|---:|
| Download `t231` | 2.223 | 40 / 40 | 762.764 ms | 2,163 | 31 / 338 |
| Upload `t230` | 13.033 | 40 / 40 | 995.717 ms | 7,998 | 357 / 77 |

Both cells verified concurrent pressure and postflight drains,
with 43.876/43.821 Mbps accepted competitor offer, five/six
probes in burst intervals and zero hub engine drops. The
observed application senders were CUBIC at the origin on
download and Reno at the client on upload. The upload worker
also recorded median client-inner sRTT 526.4 ms versus
201.2 ms on the client outer TCP, separate from the ICMP p95.
The gaps in these socket estimators do not localize a
specific held packet.

Bundle manifest SHA-256 `642b275ce6aca42f8166cc6fae25018af787efcaec34839ad4e0ce7b757edd77`.
Down/up summary SHA-256 respectively
`0aa0f15dedea2bd15ad7091bdd081d3a1496948b0264476daf38bcd7c80f723c`
and `472ba26a234c250bcf38966e4314bac0a0a25f296dc349d3995ef636c77a7439`.

### TLS Ext/TCP download trace separates inner backlog from an outer send queue

Sealed diagnostic `8d58978`, host run `t234`, used the historical
100 Mbps / 86-frame bottleneck with 47031/147031 (100 ms and 1%
per leg). It is not the 150 Mbps production-matrix profile.
Both arms retained the actual SOCKS app. A used the real TUN
and inner TCP. B relayed bytes directly through TLS Ext/TCP.

| Arm | Application receipt | Loaded same-stream application p95 |
|---|---|---|
| A, real TUN | Timed out, 5,865,472 raw bytes read, no verified goodput | Censored, 20 of 40 replies |
| B, direct byte relay | SHA verified, 30.899 Mbps cold / 35.373 Mbps active | 3,399.235 ms, 40 of 40 replies |

Neither arm passed. B exceeded the existing origin notsent
limit by 1,912 B and had 15,446 in-window router FIFO drops
according to the full gate counters, separate from final netem
drops 90/839. A's final netem drops were 48/1,084 and its trace
observed 4,371 router FIFO drops across the sampled subset of
the send window, without a completed application receipt.

Each arm had 32 samples inside its actual eight-second sender
gate. In A, the first and last samples were 109 ms after start
and 138 ms before end. Over those samples, hub inner TCP ACKed
2.276 MB, with 1.808 MB median notsent. Hub outer TCP ACKed
2.444 MB with median notsent zero, and the receiving app
recorded 2.357 MB of socket progress. Median sRTT was 241.7 ms
at the hub inner TCP socket and 201.4 ms at the hub outer
socket. These are smoothed socket estimates, not app p95.
The origin spent 7.754 s receive-window-limited in A versus
7.749 s in B, despite 5.182 versus 34.282 MB of origin ACK
progress. That counter alone does not explain the gap.

In the timed-out arm the backlog was visible on inner TCP
while the outer send queue often had nothing unsent. This
narrows the next test to the edge that releases inner packets
into the carrier, with ordered accounting across that edge
and outer ACK progress. It does not show whether stalls begin
in inner loss recovery, pacing, or carrier consumption, and
the failed pair is not an estimate of the causal benefit of
removing TUN.

Bundle manifest SHA-256 `1b4e1dfc08a66d404a067846ada6f77fdec2c9065ef031b8799aa1617a35c9a8`.
Raw shaped log SHA-256 `f4867e43737ab557f66e23806139d68a0596fcc4db299579e2494989afe24f4e`.

### Exact stock TLS Req/TCP also misses both targets under measured pressure

The locked `t23c` run used the same `d64ea04` reporting bundle,
exact production `de769cf`, real SOCKS/TUN path, an eight-second
actual-sender gate and 150 Mbps / 86-frame queue as the stock
AWG Req/TCP cells. Independent netem seeds were 47031/147031,
100 ms and nominal 1% in each direction.

| Direction | SHA-verified Mbps | Probes | Scheduled-population ICMP p95 | Gate FIFO drops | Separate gate netem drops c2h/h2c |
|---|---:|---:|---:|---:|---:|
| Download | 2.924 | 40 / 40 | 616.393 ms | 2,347 | 30 / 342 |
| Upload | 11.836 | 40 / 40 | 1,171.774 ms | 5,480 | 355 / 83 |

Both cells verified concurrent overflow and drained. Accepted
competitor offers were 43.906/43.553 Mbps, with five probes
covering bursts in each direction. The actual TCP sender used
CUBIC for download and Reno for upload. This resembles the
AWG Req/TCP directional gap on this seed, so replacing AWG
encryption with TLS in the stock TUN path does not by itself
remove the slowdown. The two independent runs do not establish
which common layer limits each direction.

Summary SHA-256 `e704fac12bb569e5fb3de8df1aeba0b1a6dfb3dfa0657b943b5e93db9bdd5eeb`.
Raw down/up `result.json` SHA-256 respectively
`e3e2432d29d8fdac2e5e41d1d63be5e49b17cbb66024482b097e99396363aa3d`
and `d592ffc5d9f63ad72ec724ba7a124d5d542496ba93c643d2c3995727e196d659`.

#### Two rejected runs exposed collector failure modes

Native observer-only replay `t23b` had a valid body receipt in
both directions but no valid pressure result. The live client
UDP collector unpacked all rows from an unfiltered socket table
as one socket. Download has no UDP queue samples, and upload
has just two per endpoint, both after the sender gate. A zero
socket-drop delta in those samples says nothing about drops
under load. Independently, the last in-window netem read was
346/296 ms before the download/upload window end, outside the
existing 250 ms boundary rule. Only 18/14 netem snapshots fell
inside the gate. Pin the already identified carrier cookie and
keep pressure sampling independent of optional socket polling.
Rejected pair summary SHA-256
`4f59f2599dc6d1ef08a38245ff421fecf0813017cff6a04500de51f7ec4a6242`.

The next stock TLS Ext/TCP run `t23d` logged a body receipt
(4.178 Mbps) on download, but the pressure sender and probe
JSON files were empty and the matrix reporter aborted. No
pressure result is scoreable and upload did not run. The
reporter must preserve the invalid reason and continue serial
cells without treating missing telemetry as zero loss.
Raw invalid `result.json` and body-only `app.log` SHA-256
`38a4477f4101de59d570a0c269cae63f7055fdcd7cc6489e33bf05af34d3fabb`
and `5a1bdc4979f58cdb70085880f1383bbea7088ff648b9dc5bde81f921a934a860`.

### µTP: a gentler SACK cut with pacing is not a viable rate fix

Independent offline race replay `t23j` reproduced the
`9f4cddb` archive against pinned native µTP source
`278b31f`. It started with 1.25 MB of useful flight, paced
DATA at 53 Mbps wire rate, and measured ordered receiver
bytes at the end of the eight-second send window. The
treatment changes a native SACK congestion cut from one-half
to seven-eighths of the current window only with newly ACKed
DATA and fresh stable RTT samples. Native fast repair and RTO
behavior remain unchanged.

| Offline profile | Stock ordered Mbps | Candidate ordered Mbps |
|---|---:|---:|
| No loss, no competing flow | 48.809 | 48.809 |
| Independent 1% in both directions, 47031/147031 | 2.729 | 8.555 |
| Independent 1% in both directions, 47077/147077 | 2.738 | 6.675 |
| Competing burst flow with real simulated FIFO drops | 15.221 | 15.221 |

The burst control retained 99.97% of the competing flow's
solo delivery in both arms. The random-loss cases changed
send ordinals, so they show the outcome of each seeded replay
but do not isolate the effect of the cut size on identical
erasures. The stock sender could not sustain target flight
even starting with sufficient flight for 50 Mbps at 200 ms.
This rejects the cut adjustment as a solution, not a result
for any complete tunnel. The clean offer itself was limited
below target, and the 72 Mbps simulated path is not the 150
Mbps production-matrix profile. Before another policy test,
calibrate that model above 60 useful Mbps loss-free, then
separate rate-control flight deficit from the time ordered
receiver delivery is stalled behind an unrepaired hole.

Independent replay log SHA-256
`1d3339d60c6038f6e4d8b4240cea32a300b8dbbdba052f94310ef3f900963288`.

### Exact SOCKS5/AWG Ext/µTP stalls under pressure on both transfers

Serial host run `t23p` used the `d64ea04` reporting bundle
with exact production `de769cf`, real SOCKS/TUN, 150 Mbps /
86-frame queue, and independent 100 ms / 1% legs with seeds
47031/147031. Each direction was a separate invocation, so
an invalid row could not prevent execution of the other one.

| Direction | Result | Loaded ICMP | Verified overflow |
|---|---|---|---|
| Download | 885,388 SHA-verified bytes in 14.024315 s, 0.505 Mbps | 37/40 replies, scheduled p95 censored | 1,996 FIFO drops, separate from 7/309 directional netem drops |
| Upload | No verified receipt, origin timed out after 3,580,796 raw bytes | 19/40 replies, scheduled p95 censored | Not qualified |

Download verified the eight-second overlap, with 43.605 Mbps
of accepted competitor offers, five probes in burst
intervals, drained queues and zero hub engine-drop delta.
The reply-only p95 was 1,773.392 ms, not the scheduled
population p95. Upload began and ended its sender window,
but the origin did not receive EOF and the app timed out
waiting for its receipt. Do not turn the partial upload
count into throughput. The same unfiltered, singleton UDP
socket-read error as `t23b` prevented live carrier socket
observations (28 down, 16 up). It does not erase the valid
download receipt, FIFO, or netem evidence, and it cannot
localize a drop to a particular UDP socket.

Raw down/up `result.json` SHA-256
`454ab83f30507146f2116a04244cb7e3d97558c3992e30af502ba8c9cec4b18f`
and `b9f90f46f1bef8e0c29cb6100833291d941cd3886d18b01dea11ebd5609f5380`.

### Native AWG under pressure can meet the p95 bound and still fail goodput

The locked `t23s` stock native download repeated the exact
`de769cf` fixture, `d64ea04` observer, 150 Mbps / 86-frame
FIFO, 47031/147031 profile and eight-second sender gate.
It verified 21,346,324 bytes at **18.765 Mbps**, with **207.589 ms
scheduled-population ICMP p95** and 39/40 replies. The 38th
scheduled order statistic is observable with one missing
reply. Pressure and drain verified: 43.892 Mbps accepted
competitor offer, five probes in bursts, 5,205 overlapped
FIFO drops and separate 77/548 directional netem drops.
This shows one seed can be close to the RTT floor while
still losing most of the required useful throughput.

The optional `origin-bbr` arm did not execute: the CLI
permits that one-factor arm only on AWG Ext/TCP down. It
would not be a new native treatment anyway. The native
origin socket shows CUBIC at accept, then the fixture's
direct-download branch sets BBR before the actual sender
gate. All 16 live origin samples attest BBR in this repeat.
Do not treat the default or at-connect CC fields as the
actual algorithm used during the body. Raw stock
`result.json` SHA-256
`c49f1a2f7240235da82a076b8993d50bff310538d9ff286e16e680737cafd386`.

### Native AWG overload is not explained by a full kernel UDP socket

The corrected read-only observer (`13a0a0b`, serial host
run `t23t`) pinned each live endpoint to its attach-time
socket cookie and separated qdisc sampling from TCP and UDP
observations. The exact stock binary remained `de769cf`.

Upload verified **30.988 Mbps** with 9,968 in-window FIFO
drops, distinct from 580/69 c2h/h2c random netem drops.
Only 36/40 loaded ICMP probes returned, so the scheduled
p95 is censored (reply-only p95 was 214.250 ms). The hub
receiving UDP socket peaked at 44,909 B of sampled receive
memory out of 8,388,608 B, with zero cumulative socket drops
between attach and teardown. Both cookies stayed stable,
with 16 in-window samples per socket and no missing carrier
polls. The observed loss was outside that socket; the result
does not identify the effect of WAN repeats on user-space
or TCP recovery. No case passed the throughput requirement.

Download verified the body at 20.178 Mbps, but its 41.496
Mbps competitor offer fell below the existing 43–47 Mbps
validity band. Its pinned client socket showed zero cumulative
drops and 115,970 B maximum sampled receive allocation in 12
in-window observations. Use that only as socket evidence in a
rejected load trial. Each direction produced 40 paired midpoint
netem snapshots with no sampler errors. Do not mix the older
reporter's blank ping columns with the raw `loaded-ping.json`
values. Dwell and loss inside the overflow path still need to
be addressed. Bigger UDP buffers are not supported by this run.

Bundle manifest SHA-256 `bc7e0fc07f354c962b9a1e80a830721be5cc647721dc64c7532c25e53a29e005`.
Raw down/up `udp-queue-live.jsonl` SHA-256
`9bf5240936673d1f1855fd020df52044830a4b13777566ebc76c0443878366c2`
and `46a5be165bbdf99136c19e307688d19e07e0dbeb6e0fd34e580e5b0f441597fe`.

### TLS Req/TCP measured write-release treatment did not run

Sealed `641a086`, serial host run `t23v`, tested the
lab's authenticated direct TLS byte relay after SOCKS.
The profile kept 100 ms / 1% in each direction and the
47031/147031 seeds without deliberate FIFO overflow. The
control body verified 55,705,600 bytes with **32.999 Mbps
cold**, **47.038 Mbps active** and **1,958.586 ms same-stream
app p95** with 40/40 replies. Both directional netem queues
drained, and sampled origin unsent bytes reached 4,194,392,
88 B above the unchanged 4 MiB notsent guard. The control
failed its guard, so the treatment arm never ran. There is
no speed or delay delta and no production-path claim.

For a second diagnostic, keep the same queue guard and
calibrate a bounded origin sender identically in both arms
before comparing the new release behavior. A prewrite
threshold is not a hard backlog cap: one additional write
chunk may enter, which the sealed fixture checks separately.
Do not treat the slower short unshaped smoke as an impaired
WAN score or waive production overflow qualification.

Bundle manifest SHA-256 `c87d4182daa824b7a4c57b456feab095fb6a306a7bad0214dd1f2091eefc045c`.
Raw shaped log SHA-256 `a74ca4e71e3c2e7c015841171c69df5e187d5838dd54ae9669a998eeafefba1c`.

### Hardened load replay validates both production TLS Ext/TCP directions

The `e83d7b8` test bundle retains exact stock `de769cf`
and the 150 Mbps / 86-frame bottleneck. It replaces the lab
competitor with a 1 ms absolute-slot sender at the unchanged
20 Mbps for 850 ms / 180 Mbps for 150 ms waveform. It records
missed slots, brackets each directional netem read separately,
and keeps raw failures from aborting the report. None of these
harness changes modifies the tunnel.

The locked `t23x` reran the exact SOCKS5 + TLS Ext/TCP row
using 200 ms RTT, 47031/147031 seeded nominal 1% in each
direction, and the real sender's eight-second window.

| Direction | SHA-verified Mbps | Probes | ICMP p95 | Gate FIFO drops | Separate gate netem c2h/h2c |
|---|---:|---:|---:|---:|---:|
| Download | 3.576 | 40 / 40 | 571.830 ms | 2,107 | 21 / 333 |
| Upload | 16.140 | 40 / 40 | 846.624 ms | 5,372 | 344 / 43 |

Both cells had seven fully contained bursts over 150 Mbps,
five probes in bursts, 43.762/43.886 Mbps average accepted
competitor offers, drained queues and zero hub engine-drop
delta. Download missed 82 of 29,062 scheduled pressure frames
(0.28%) but its lowest complete burst still reached 176.674
Mbps. Upload missed none and its lowest complete burst
reached 178.935 Mbps. Neither worst netem observation gap
(211.736/202.592 ms) approached the rejected historical
798/1,245 ms gaps. This validates the production-path
pressure evidence for TLS Ext/TCP at one seed. Neither
direction approaches the requested joint target.

Bundle manifest SHA-256 `410e58860eb99a5e56f986b248aa7477bc73cdd68036a6d3b3afdad652e3d4ab`.
Raw pair summary SHA-256 `a133bbd8990632683757a68d0c99dc27fe7d18aa0672ded847407135da26fd13`.

### Origin BBR helps AWG Ext/TCP downlink but leaves latency near 590 ms

The `t240` `e83d7b8` one-factor pair ran real stock
SOCKS5/AWG Ext/TCP download with the 150 Mbps / 86-frame
pressure profile and seeds 47031/147031. It changed only
the private origin's TCP congestion control, attested on
the actual sender in each arm, without changing either
outer socket or the production WAN profile.

| Private origin CC | SHA-verified Mbps | Probes | ICMP p95 | Gate FIFO drops | Separate gate netem c2h/h2c |
|---|---:|---:|---:|---:|---:|
| CUBIC | 4.541 | 40 / 40 | 584.795 ms | 2,338 | 31 / 346 |
| BBR | 8.863 | 40 / 40 | 589.086 ms | 2,594 | 36 / 385 |

Both verified overlap and drain and had zero hub engine
queue drops. Under BBR the measured throughput nearly
doubled while p95 was 4.291 ms higher. Origin median
TCP sRTT fell from 355.8 to 305.5 ms, while outer hub sRTT
was about 201 ms in both. Those socket snapshots are not
ICMP probe timings. This supports an end-to-end sender
effect but does not locate the residual latency. The
origin is arbitrary in deployment, so changing a private
origin is a mechanism test, not a tunnel fix. Do not mix
the prior invalid-burst download with this matched pair.

Raw pair summary SHA-256
`2edd7f03e302e16e9cca6d92d88fcdae87701754cb090fa536e760d020a51bd8`.

### A calibrated cold µTP model isolates a sender refill limit

The sealed stock-source race replay for `b081ef3` supplies
126 Mbps of application data, a 120 Mbps virtual wire pacer,
and 150 Mbps service at 200 ms RTT, with an 86-frame-equivalent
FIFO and the native 1,382 B cold window. Unlike the prior
48.809 Mbps clean control, this fixture has measured headroom
above the requested useful rate. It isolates the seeded-loss
condition with no burst competitor, not Linux wire or full
SOCKS qualification.

| Model arm | Ordered goodput through 8 s | SACK cuts | Observed RTOs |
|---|---:|---:|---:|
| 150 Mbps, no fault | 63.407 Mbps | 0 | 0 |
| 150 Mbps, 1% in each direction, 47031/147031 | 0.966 Mbps | 17 | 0 |
| 150 Mbps, 1% in each direction, 47077/147077 | 0.818 Mbps | 16 | 0 |
| 10 Mbps capacity control, no random loss | 7.896 Mbps | 1 | 0 |

Both loss arms had zero simulated FIFO drops and 201.073 ms
fresh ACK RTT p95, and neither fully drained within the
additional 10-second drain. Receiver reorder bytes peaked
at 59,220 / 36,540 B, while the sender accepted only about
2 MB and repeatedly cut flight. This points to ACK-driven
refill after SACK cuts as the leading model limit, rather
than RTO waits or the source's configured offered rate.
The model's fresh ACK RTT is not tunnel loaded ICMP p95.
Test bounded refill on sender-observable repaired DATA ACK
progress and stable RTT while leaving the native cuts and
repair rules intact. Require terminal drain and live burst
coexistence evidence before any promotion.

Raw replay SHA-256
`772b2d9b1c1ae25025f8457296531636a23ce1eab4df51ef1b285bbc21a5992d`.

### The remaining three stock µTP chains share a pressure failure

The `t241` serial exact `de769cf` matrix used the same
sealed `e83d7b8`, 150 Mbps / 86-frame queue, full SOCKS
path, 8-second sender gate and 47031/147031 seeds. All six
attempts were retained, including the timed-out uploads.

| Chain after SOCKS5 | Download SHA goodput and probes | Upload result and probes |
|---|---|---|
| AWG Req/µTP | 0.384 Mbps, 32/40, validated pressure | Receipt timeout, 20/40 |
| TLS Ext/µTP | 0.743 Mbps body-only, 39/40, pressure below the minimum | Receipt timeout, 20/40 |
| TLS Req/µTP | 0.416 Mbps, 31/40, validated pressure | Receipt timeout, 19/40 |

The qualified downlink cells recorded 1,916/1,869 FIFO
drops for AWG/TLS Req, separately from 6/309 and 5/308
directional random netem drops. Both p95 values are censored
for the scheduled 40-probe population. The TLS Ext download
verified its content, but 42.919 Mbps of competitor offer
was below the required 43 Mbps floor. The three uploads
ended before the origin received EOF and cannot be scored
from their partial byte counts. Together with the AWG
Ext/µTP timeout in `t23p`, this spans the four current
µTP carriers and prioritizes common recovery work. It does
not prove that all lines share a single loss mechanism.

Raw summary SHA-256
`4040a9f8360e6447a722ca5a31f121a0f1fbd43e1463a3a671160b3b54839505`.

### Reject TLS Req/TCP's fixed release threshold

The `t246` private shaped A/B used sealed `b7d251a`.
Both direct TLS byte-relay arms after SOCKS used the same
3,145,728 B effective origin send buffer and passed SHA,
EOF, unchanged absolute queue guards, and netem drains.
The profile was 200 ms RTT and 1% in each direction without
the deliberate 150 Mbps bottleneck or inner TCP/TUN.

| Arm | Active Mbps | Cold Mbps | Application RTT median / p95 |
|---|---:|---:|---:|
| Control | 51.167 | 18.268 | 970 / 9,228 ms |
| Measured release threshold | 18.055 | 13.191 | 1,637 / 2,017 ms |

Both captured 40/40 app echoes. The 985,344 B threshold
was trained from the delayed control's ACK rate and
implied an ideal 40.069 Mbps envelope including one chunk.
The treatment blocked 136 writes for 6.252 s in aggregate.
The longest tail improved, but typical echo RTT worsened
and cold goodput fell. The ranked p95 echoes were different
IDs. Their minimum post-write intervals were 9,119.625 ms
and 1,545.123 ms respectively. Median post-write delay
worsened from 693.433 to 1,210.990 ms, despite a lower median
time inside origin FIFO enqueue (51.065 to 0.247 ms).
Do not promote the threshold or call the test's successful
execution a quality pass. Next avoid deriving the whole
release budget from an already starved control.

Raw log SHA-256 `fb6a1ece772d9f8cac93bb220514a6dae671b8c0415a1d3f669a08a77b226300`.

### Two detailed traces narrow the next diagnostic without qualifying a row

For TLS Ext/TCP `t248`, sealed `da66631`, the download
relay read/write edge retained 1,144 and 4,540 events in A
and B with zero trace drops or unfinished relay calls.
In the eight-second actual sender gate, A spent 38.166 ms in
origin reads and 7,945.113 ms in writes towards inner TCP,
completing 4.805 MB of writes. B spent 136.691 ms in origin
reads and 7,793.063 ms in writes towards Ext, completing
32.007 MB. A's longest clipped write was 3,648.536 ms
versus 1,740.940 ms in B. This localizes where the copy loop
waited, not the kernel or wire reason for a write stall.
Trace wrappers also change the copy fast path. A lacked a
valid body receipt. B verified 25.133 Mbps cold with
2,724.779 ms app p95, but exceeded the historical 100 Mbps
fixture's competitor ceiling (47.005 Mbps), so the paired
pressure result remains invalid. Correlate the slow A write
against inner ACK and TUN progress before changing buffering.
Raw log SHA-256 `42cb6c313e046f91649e89bb7477d0fc616860ba525775dd8becddf1c6fed8f0`.

For AWG Ext/TCP `t247`, the sealed e83 cross-point upload
ran both the traffic and capture, but never passed the
pressure gate (31.905 Mbps competitor offer) or attribution
gate. The body receipt was 27.093 Mbps, diagnostic only.
Only 29 of 40 probe sequences joined all boundaries and
no inner data or cumulative ACK ranges joined. Packet-socket
drops were recorded on every captured interface. They are
observer loss, not network loss. Do not select a causal
packet-path change using these incomplete joins.
Raw trace summary SHA-256
`b89ce8face1527baeaae3de6bf51a6c00d16f54f3294b6c2c67c6f38828be5df`.

The 29 complete ICMP sequences still contain positive
per-packet evidence. For 27 of them, including all five
slowest observed, the longest observed interval was from
client TUN to hub TUN. Sequence 25 spent 1,647.947 ms on
that forward interval, 127.502 ms on the reverse tunnel
interval and 0.037 ms in the local origin legs plus
turnaround. The forward interval includes local admission,
outer carriage, and receiver delivery. It is not possible
to split those stages with the failed inner TCP joins,
and selective capture coverage precludes extrapolating
to all 40 probes. This evidence prioritizes a smaller
uplink trace with verified flow identity and no capture loss.
Raw joined-probe log SHA-256
`53c6e0af0d03eebd1d15725eb5593f04d7cd418baf60ef338be5b77764d8a7fa`.

### Independent stock replays establish the next loss-recovery controls

The immutable `b081ef3` archive was replayed independently
under the race detector in `t24c`. Both source and result
manifests passed, and the complete suite reproduced
63.407 Mbps clean, 0.966/0.818 Mbps on the two cold 1%
seeds, and 7.896 Mbps on the 10 Mbps capacity control.
This confirms the modeled rate collapse without waiting
for an RTO and provides frozen controls for ACK-paced
sender refill. It is not a newer transport result.
Independent replay SHA-256
`0875289a63b1af16879baef8dd67952956b02c0f83363c1a0955cfc7ee3ec47f`.

The independent `t24d` race replay of `e9caa04` ran each
native AWG clustered-erasure test five times. With both
parity rows intact, the existing decoder recovered two
adjacent originals in a group and did not report duplicate
recoveries when the originals arrived late. A group with
three erased originals did not decode until one original
arrived, reducing the unresolved set to two. The proof
uses short originals and deliberate erasures. It does not
show that sampled missing IDs are adjacent, that parity
survives the same burst, or that a faster activation rule
will improve goodput. The candidate must preserve the
forward-queue veto, reject normal reordering, account for
repair bytes and activation, and then pass the real
bidirectional pressure gate before any promotion.
Independent replay SHA-256
`9962c6e09a88559848aa79c4b20abe83702585aaf7e40be69cee7e5e3a68eead`.

### The nested BBR relay was capped near 2 Mbps during its longest write

The `t248` relay trace's slow A-path send socket was capped
at **262,144 B/s (2.097 Mbps)** in 20 of its 32 in-window
TCP_INFO samples, and its actual pacing rate reached the cap
in all 20. The outer TLS Ext TCP sender had no explicit
cap in those snapshots. The specific 32 KiB write that
waited from +3.993 to +7.642 s had that inner cap in all
14 overlapping snapshots. From the first to last of those
snapshots, the inner TCP acknowledged 762,588 B in about
3.249 s (1.88 Mbps). Inner unsent bytes only fell from
2.612 MB to 1.767 MB, while outer TCP unsent bytes stayed
at or below 4,882 B.

The cap matches the stock relay pacing floor in
`tunsetup/tcp_pacing_linux.go`. The hub relay tunes WAN BBR
via `handleTCPEgress`. Its policy can repeatedly cut toward
its own measured ACK delivery, but requires sustained low
queue delay to increase the cap. Test the causal effect
with a real-TUN relay A/B that disables only the extra cap,
retaining BBR, buffer sizes, workload, qdiscs and queue
limits. Do not mix this opt-in relay lab with the routed
production matrix, which need not use that relay, or infer
that a cap removal will meet the p95 target.

### Combined pressure harness verifies stable µTP socket identities

The `t24g` TLS Ext/µTP download reran only the previously
under-offered stock cell, using exact `de769cf` with
combined bracketed pressure and pinned UDP observation
(`5a03605`). It verified **0.705 Mbps** at 200 ms, 1%
per direction and real 150 Mbps / 86-frame queue pressure,
with 1,861 FIFO drops distinct from 7/309 random netem
drops. Only 37 of 40 probes returned, so the scheduled
p95 is censored (reply-only p95 2,068.239 ms).
The competitor offer was 43.689 Mbps; all seven full
bursts exceeded 150 Mbps, the minimum was 174.090 Mbps,
and queues drained. All 25 UDP identity records kept the
same socket cookies, with no missing polls. This validates
the observer correction on this workload, not a tunnel
speed improvement.

Raw `result.json` SHA-256
`a8ca08dd4fcccbaa7a2a236228341a8cf0fc7e961a0a271ca66c347e6ba1f265`.

### Earlier AWG Ext/TCP cap removal is a useful negative control

The archived `bf5537d` guarded relay pair used AWG
Ext/TCP download, a 30-second source window, seed
47031/147031, 200 ms RTT and 1% in each direction without
the current dedicated burst-competitor profile. It kept the
hub relay path, its BBR, its effective 8 MiB send buffer and
the CUBIC origin identical. Only the lab treatment omitted
the relay pacing sampler. The stock socket sat at the
262,144 B/s limit in 49 of 61 samples, whereas the
treatment's limit stayed unlimited in all 43 samples.

The capped relay timed out without a verified receipt
and had 498 ms loaded ICMP p95. The uncapped relay
completed SHA at **6.485 Mbps** and **560 ms p95**.
Both returned 150/150 probes and had no hub engine drops.
This proves the explicit cap impeded that AWG relay, but
removing it did not solve either the throughput or latency
target. The separate routed-NAT control in that lab
verified 19.196 Mbps, so do not adopt uncapped guarded
relay as a replacement. Keep the pending TLS Ext real-TUN
cap A/B as a separate narrow test and use the readout to
choose a recovery policy, not to justify a global bypass.

Raw capped/uncapped summary SHA-256
`c42c0f02ac1fa83d90051b4a69fc6bd1b2edb36d281fc658bdec13000139cbc4`
and `ca437a2580b5eb925ea3fcd5cd16f0ecd5f2a6d8f96d16d90ff2a26a9f8c86f5`.

### Reject combined µTP ACK re-entry and slow-start pacing

The sealed `b40faa0` offline cohort measures ordered
receiver bytes at exactly eight seconds. It combines
ACK-backed resumption of slow start after native repair
with a new pacer beginning at 10 Mbps. The stock pacer
retains its 120 Mbps cap. Source review found a third
difference: setting the historical fixture's `candidate`
flag also enables `rcRateRecovery`, which reads receiver-
ordered deltas and simulated FIFO state to increase sender
window. Those are simulator-only inputs, not available to
the production sender. The helper applied 24,731/27,926 B
of growth across the two loss runs, and 204,465 B in the
clean run. Do not attribute the measured improvement to
ACK-driven recovery or pacing alone.

| Cold model arm | Stock / candidate Mbps | Candidate re-entries | Candidate 50 Mbps bins after 2 seconds |
|---|---:|---:|---:|
| Clean | 63.407 / 12.092 | 0 | 0/30 |
| 1% in both directions, 47031/147031 | 0.966 / 4.339 | 19 | 0/30 |
| 1% in both directions, 47077/147077 | 0.818 / 4.893 | 22 | 0/30 |

Neither random-loss arm fully drained within this cohort's
two-second drain. The combined sender ended both random runs
at 5 Mbps pacing despite zero simulated FIFO drops or
observed RTOs. Fresh ACK RTT p95 was 201.075 ms, not
loaded application p95. The test did not attribute each
pacing cut to fresh RTT versus smoothed RTT. The preserved
low-capacity row inadvertently kept the 150 Mbps queue-work
budget and is not an honest 10 Mbps / 86-frame control.
Do not promote this mixed candidate. An isolated ACK
re-entry arm with the frozen 120 Mbps pacer, a pacing-only
arm, and a combined sender-only arm must all exclude
the legacy helper. Match drain and queue controls. Keep the
old mixed arm only as a historical comparison.

Raw replay SHA-256
`6845164203f7f4027b173a9d7eb589f553164b8ba4f373029a30eff1dbdd972c`.
The independent immutable-source race replay `t24m`
reproduced the exact active byte counts in all six rows.
Independent log SHA-256
`902887d217c25b747dd941543072bb9c04b5f9f94e00b023a4db1083bb77c6a5`.

### Reject native matched-stock calibration when the load misses its deadline

The `t24k` exact-stock native control used combined
`5a03605` so qdisc read brackets and pinned UDP identities
were available together. It verified both body receipts, with
19/16 identity records and no missing/replaced cookies.
However, the pressure sender missed
1,396/3,311 of 29,062 scheduled pressure frames in download/
upload. The witness marked all of them late at dispatch,
not rejected by a socket-write error. The longest lateness
was 14.443/36.739 ms. Its actual offers were 41.706/38.649 Mbps versus the
unchanged 43–47 Mbps acceptance band. The two nominal rates
(20.341/24.833 Mbps) are therefore not qualification
results and should not be used as the control for a recovery
candidate. Before a live A/B, verify that both arms witness
the same pressure waveform and gate, not just the same config.

Raw pair summary SHA-256
`fd7cbb3a433dd435fefcc1d992f33091da113edd430f84db0c19fae57426c882`.

### Isolated µTP re-entry sustains 57.238 Mbps in the burst-only model

Independent offline race run `t24s` replayed the factorial
source snapshot on top of `b40faa0`. Both changed Go files
match the subsequently sealed `9b64e94` byte for byte, and
the sealed source and result manifests pass. It keeps the old
oracle-assisted arm only as a historical comparator. The
four stock and sender-only arms never read receiver bytes
or simulated FIFO state to change the sender window.
Both clean and fault scenarios use the same eight-second
ordered-receive measure and two-second drain.

| Model scenario | Stock | Re-entry only | New pacer only | Both, sender-only |
|---|---:|---:|---:|---:|
| Clean | 63.407 | 63.407 | 12.572 | 12.572 |
| 1% in each direction, 47031/147031 | 0.966 | 4.288 | 0.989 | 3.980 |
| 1% in each direction, 47077/147077 | 0.818 | 2.341 | 0.820 | 2.294 |
| Bursty peer, no random loss | 5.877 | 57.238 | 12.574 | 12.574 |
| 10 Mbps capacity control | 7.896 | 7.896 | 5.322 | 5.322 |

Rates are ordered active Mbps. Re-entry alone retains the
stock 120 Mbps virtual pacer and only re-arms on a native
retransmission covered by a cumulative ACK, with fresh
quiet RTT evidence. In the 150 Mbps burst-only model it
produced 26 of 30 post-startup bins at or above 50 Mbps
and drained, versus no qualifying bins and incomplete
drain in stock. Both arms recorded the same 82,668 B of
FIFO drops and the same 14,931,168 B of competing peer
delivery. Fresh ACK RTT p95 was 204.025→201.073 ms, not
loaded application p95. This result isolates the clean
regression to the new pacer and makes re-entry alone the
better hypothesis for the next combined-loss-and-overflow
model. Isolated random loss still keeps it below 5 Mbps,
neither seeded re-entry run fully drained, and none of
these rows qualifies a real SOCKS tunnel.

Archived base plus replay patch SHA-256
`ced96c0b1d42ecc543b55bf540d91e69bbd6de13b2f65c9f78dbfbfa4b611801`.
Independent log SHA-256
`8f5c4ec85db19886587966bc681e06ea250bf6c9ae0ac148f24ff0c3be362052`.
Sealed companion log SHA-256
`2e4dd8d1e62c4132771c11169a993ad660163d61db8714f76a11770714efbcba`.

### Removing the TLS Ext/TCP inner pacing limit does not pass

The locked diagnostic `t24w` used the same binary from `945e760`
for both arms. The download went through SOCKS, TLS Ext/TCP and
the real TUN in arm A, with 200 ms RTT, 1% in each direction
(47031/147031) and the historical 100 Mbps/86-frame pressure
fixture. The intervention disabled the pacing ceiling only on
the nested hub TCP sender. Both run manifests passed.

| A (real TUN) | Verified body / cold Mbps | Bytes received in 8 s | App p95 |
|---|---:|---:|---:|
| Stock | No receipt (body read timeout) | 2,408,448 | Censored (16/40) |
| No inner ceiling | 13,434,880 / 5.410 | 6,307,840 | 9,707.509 ms (40/40) |

The candidate read back the unlimited ceiling throughout
all 32 in-window snapshots. Inner effective pacing median
rose from 262,144 to 1,280,920 B/s while peak inner
`TCP_INFO.notsent` grew from 2,570,204 to 3,918,548 B.
The paired outer hub smoothed RTT medians were 202.740 and
201.159 ms. These observations locate a large delay beyond
what the outer RTT represents. They do not prove a causal
improvement: the arms' gate transit differed
(102.483 vs 961.952 ms) and the candidate's pressure witness
rejected a 47.011 Mbps offer against the existing 47.000 Mbps
ceiling, despite observing 4,455 FIFO drops in-window.
The direct-byte arm B was not the pacing intervention.
No production change or matrix replacement is warranted.

Raw stock SHA-256
`f067a137acb2efef6427ffdd3b59ae6703b721d8294434ed0fa299716ab6fc26`.
Raw candidate SHA-256
`b08f6e0f9040ca42dafeb559175d9e9ade859a756a22900eb8d55de3011139d3`.

### TLS Req/TCP ACK-byte credit is an unshaped mechanics check

The `a8a6000` direct-byte lab accepts an unshaped private
namespace only and explicitly rejects the shaped gate. It
keeps the same effective 3 MiB origin buffer in both arms
and replenishes at most 2 MiB of write credit from same-socket
ACK progress. The worker's final unshaped pair verified both
receipts and all 40 echoes per arm. Cold goodput was
103.787/82.070 Mbps (stock/candidate), with p95
159.852/218.150 ms. This validates accounting, not an
improvement under loss. Do not run that artifact as an RTT
and pressure candidate or count it in the production matrix.

### µTP re-entry fails when random loss and FIFO overflow coincide

The independent race replay `t250` of sealed `876911b` matched
all eight stock and fixed-pacer re-entry rows exactly. This is
the vendored sender/receiver under a simulated 150 Mbps service,
200 ms RTT and independently seeded 1% loss each way, not a
SOCKS benchmark.

| Peer profile | 47031 stock → re-entry | 47077 stock → re-entry |
|---|---:|---:|
| 15 Mbps average, bursty | 1.397 → 1.397 Mbps | 2.000 → 2.754 Mbps |
| 44 Mbps average, bursty | 0.599 → 0.830 Mbps | 0.745 → 1.439 Mbps |

Flight stayed below the 1.25 MB useful BDP throughout every
8 s window. Under the stronger peer load the re-entry receiver
was held behind a sequence hole for 42.6–45.2% of the window.
Both candidate runs under that load increased FIFO drops and
retried more packets without fully draining. The earlier
57.238 Mbps was real within the burst-only model, but it does
not carry over to random loss plus overflow. Retain the loss
trace, not the policy, for any production candidate.

Worker raw SHA-256
`6250d2bc0b0259c52d4b0674c067b1d26aa0192e9ffb0d0af9cde07e5ac911e0`.
Independent log SHA-256
`175231cd5e2e2ec4ccc38b326a2317924e55e909ea3cea38f3cf7c824573105f`.
Exact matched rows SHA-256
`70f0ddc1f43a5dd21e21a3de6beddd3a048732b432d2ccc343f093c3ef3c0eb0`.

### AWG Ext/TCP uplink: pressure valid, inner TCP attribution absent

Stock trace `t251`, observer `4c249d6`, saw a 43.886 Mbps
pressure offer, zero missed scheduled frames and 7,869 FIFO
drops in-window. It recorded 40 complete ICMP paths, but
zero qualifying TCP data/ACK joins. In particular the
SYN-selected flow could not be tied to the live application
at all boundaries. The body and ICMP readouts of 37.593 Mbps
and 1,074.661 ms cannot replace the accepted matrix cell or
support packet-level TCP localization. The next attribution
step must use the existing raw captures to locate the missing
join, without relaxing the acceptance checks.

Raw summary SHA-256
`5e2c47dfd8b0992b7b1ce1a3ae0e1b605a3d84cab86fd5d39c12f27ab27ec004`.

### Native AWG pressure calibration recovers an exact stock control

`t252` ran two stock directions per emitter in one serial slot.
The same sealed `5648d5e` harness and exact `de769cf` fixture
used seed pair 47031/147031. The only A/B switch was how
the **competing pressure traffic** was sent, not how the
tunnel sent its own packets.

| Pressure emitter | Direction | Measured offer (Mbps) | In-window FIFO drops | Verified tunnel Mbps | Loaded population p95 |
|---|---|---:|---:|---:|---:|
| Legacy | Download | 43.886 | 11,925 | 33.176 | 207.500 ms (38/40) |
| Legacy | Upload | 43.886 | 10,825 | 38.082 | Censored (37/40) |
| Sendmmsg | Download | 43.909 | 9,571 | 32.862 | Censored (35/40) |
| Sendmmsg | Upload | 43.886 | 9,462 | 32.481 | 207.391 ms (38/40) |

All four trials accepted all 29,062 pressure frames with
zero missed deadline frames, matched the 43–47 Mbps offer
band and drained the queues. Both arms restore the valid
pressure control missing in `t24k`; both miss 50 Mbps.
Observed maximum lateness was 3.335/3.518 ms (legacy) and
2.859/3.254 ms (sendmmsg), too little evidence to change
the emitter default. Keep the same emitter in both arms
of the next native recovery comparison. These one-seed
controls are not a rollout verdict or an across-seed claim.

Summary SHA-256 legacy
`5cfffdc11267cc1430fccc12ebfeeede5c05d951dbb2ce05051fded73801f8c0`.
Summary SHA-256 sendmmsg
`baa150d9d9ab843e2ccfa9b1ec9da199c3e35dd2fcda025c137d72f008600524`.

### Frozen TLS Ext/TCP send service cannot be repaired into 50 Mbps

Independent offline replay `t253` verified the `5fb9006`
build manifest, passed all seven replay unit tests and
reproduced the sealed result byte for byte. It uses two
different recorded 200 ms / 1%-each cold downloads of the
guarded TCP relay, not the deliberate 150 Mbps pressure profile.
The second trace is a different loss trajectory, not a
different seed. Observed application receipts were
32.206/30.961 Mbps, with p95 599/597 ms.

Even treating every recorded outbound wire byte as application
payload and crediting nine seconds of departures to an
eight-second score, the two captures offer at most
44.356/40.996 MB, less than the 50 MB required. With costless
first departures and no repair overhead, modeled p95 remains
277.324/247.620 ms. Charging copies or parity against those
same departure slots cannot hit the requested pair of goals.
This rejects only repair added to a **fixed send schedule**.
It is not a bound on physical link capacity or proof about a
candidate that changes sender flight or packet release times.

Verified reproduction JSON SHA-256
`faba631b5c5edfce3bf66374f7153b54e930e096e42dad452befb143528384ca`.

### Exact cause of missing inner TCP headers in the uplink observer

The postcapture-selection observer in `9f9afde` let us identify
a parser bug in `t254`. The library reported clean capture with
6,701/7,641/7,641 packets on client TUN, hub TUN and origin
boundaries, yet saved only the reverse SYN-ACK as a TCP
candidate on each. It had 40 complete ICMP paths. Actual
pressure was valid (43.864 Mbps, 12,963 in-window FIFO drops
and no missed pressure slots).

Both observer TCP decoders read two consecutive 16-bit fields
starting at IPv4 byte 2. That interpreted the identification
at byte 4 as the fragment flags, which are actually at byte 6.
Independent replay against the exact sealed decoders accepted
ID 0 with no fragment bits, rejected ID `0x1234` on an
unfragmented TCP packet, and accepted ID 0 with MF set.
The common ICMP and outer-TCP capture parser already reads the
two fields at the correct offsets and is not implicated by
this bug. The failed trace cannot locate inner TCP queue or
repair residence, and its body/p95 values are not candidate
scores. The fix is observer-only and preserves the existing
three-boundary join gate.

Raw summary SHA-256
`c6eea7802df2c7298d146ce74c09aa0f6dba50120b0b90d7dae57bb5351dc539`.
Raw trace JSON SHA-256
`55b086f941cf6d485915671249320f1eccd9c80cd9afca514770e58363415aa0`.

### Uplink delay is between the TUNs, not the hub-to-origin leg

The corrected sealed observer `1e1c193` captured the same
TCP SYN at all three boundaries in `t255`, with zero kernel
capture drops and 2,515/2,516 cumulative ACK joins.
The stock run's pressure was verified (43.376 Mbps,
8,628 in-window FIFO drops, 337 of 29,062 pressure frames
missed). It still rejected the overall trace: the intentionally
exact segment gate joined only 2,544 of 4,823 data ranges.
Leave that gate unchanged and do not treat this as a matrix
score.

An independent read-only interval intersection explains why
the segment gate failed. Each boundary individually covers
the same continuous, disjoint forward TCP byte range
`[0, 33468802)`. Client TUN saw 3,324 data ranges, hub TUN
and origin saw 4,043 each. Intersecting the half-open ranges
joins every captured byte with no overlapping or reversed
ranges. The 46-byte difference from the application receipt
is transfer framing, not credited as useful goodput.

| Forward boundary span | Byte-weighted median | Byte-weighted p95 |
|---|---:|---:|
| Client TUN → hub TUN | 893.481 ms | 1,702.713 ms |
| Hub TUN → origin | 0.006635 ms | 0.045886 ms |

These are full captured-transfer boundary timestamps, not
loaded ping p95 or physical one-way transmit time. In 16
in-window samples, client outer BBR's smoothed RTT was
201.462 ms median, 209.698 ms max. The sampler emitted
an unsent field for 10/16 samples on each client socket.
The reported values' nearest-rank p50/max were
179,812/1,684,476 B on the outer socket and
6,133,000/8,141,640 B on the inner Reno socket.
These p50s are conditional on the field being present.
The hub WAN receive queue read back zero in 16/16 samples.
These
concurrent observations rule out the short hub-to-origin
leg as the dominant delay for those byte ranges. They do
not identify how much of the TUN-to-TUN span was local
admission, outer retransmission or ordered delivery.

Segment-joins JSONL SHA-256
`0a881ffbcdb59d5957ec8bd35c405f0a10ab8ed68886db83a507192019667864`.
Socket telemetry SHA-256
`be57bb5261f3411b5e7d9e860fe127acf213ad0bc59555300e6683085a8db7f3`.
Raw summary SHA-256
`1c430a4829d399fc18b27120de1924a635a9a70c0d1712f837289852aa0f91c9`.

The standalone reducer in `cb2298b` reconstructs this
byte-interval witness from the immutable capture. Independent
review passed the 12 interval/join tests and reproduced the
private witness JSON and interval JSONL byte for byte.
Their SHA-256 values are
`805ffc95ff6b9717f069c4b6eea00ad6f88f6295ff31d8b8d947484c5f620d1a`
and `5fad32f5d18d00a76164e30c2492f91ee8b1e0d1ee8457792e14305d3424cb3d`.
The carrier join contract is tested offline only. No
live matched carrier events yet separate enqueue, socket
write and receiver release.

#### Outstanding bytes persist through the active sender window

The six bracketing clock markers share a monotonic time namespace.
Their wall-minus-monotonic offsets span 25.8 µs; their median maps
the exact sender window onto the packet timestamps. The client
TUN emitted 29,010,404 forward TCP bytes in those eight seconds.
The hub TUN and origin each observed 22,375,352. At +6.557 s,
7,971,942 bytes had crossed the client TUN but not the hub TUN.
At cutoff, 6,635,058 remained outstanding. This counts all
buffered and in-flight bytes between the boundaries, not the
occupancy of any one queue. In particular it is distinct from
the bytes still unsent by the inner TCP socket.

The separate emulated bottleneck FIFO reached a sampled
85 frames / 128,690 B. At 150 Mbps that is about 6.9 ms of
serialization, not enough to directly account for the observed
delay. Loss at the FIFO can still cause delayed later recovery.
The 40 complete ICMP capture paths show 1,687.615 ms forward
TUN-to-TUN p95, versus 339.479 ms in reverse. This is diagnostic
path timing, not the qualification population p95. The next
useful measurement is stable byte identity across client
carrier enqueue/write and hub ordered release. A smaller
socket buffer alone cannot establish what those bytes waited on.

### µTP longest stalls start with one erased original and one dropped retry

Independent offline race replay `t256` of `6bc2055` verified both
manifests and reproduced all 25 generation-ledger rows exactly.
This is the unchanged stock sender and receiver in the finite
service model, not an end-to-end tunnel trial. The no-fault stock
control retained 63.407 Mbps. In the 44 Mbps competing burst
profile with 200 ms RTT and 1% in each direction, the two stock
seeds retained 0.599/0.745 Mbps.

For the oldest blocking generation in each seed (405/398),
the original was erased and the first native quick repair
was then rejected by the overloaded FIFO. The next native
timeout attempt succeeded and released the blocked prefix
after 1.661/1.671 s. Later SACK cuts carried fresh received
generations even while the cumulative ACK was pinned. A
policy that coalesced cuts just because that ACK value did
not move would ignore new evidence. Queue admission outcome
is a fixture label, not a signal exposed to the real sender.
The next paired test will use fresh sender RTT evidence to
change the offered pacing under pressure, leaving first
congestion response and native timers intact.

Independent replay SHA-256
`52a6bce06d032b7e71d35e449d4e9fbad1db888839edaca01972c1085afae906`.
Exact matched rows SHA-256
`fc13b244942640e8f764dfa0569af430f8cea56acdf8722f1dcabcd31059a1bf`.

### µTP fresh-RTT pacing fails the receiver-ordered rate gate

The test-only paced A/B on the stock generation ledger
used the same finite 150 Mbps service, 200 ms RTT and
eight-second window. It started with the stock 120 Mbps
pacer. Two fresh first-transmission RTT samples in one
epoch more than 4 ms above minimum caused it to reduce
pace to 95% of observed ACK delivery, bounded by 5 Mbps.
Native SACK and timeout recovery were unchanged. The
worker's raw race log reports:

| Model scenario | Stock | Fresh-RTT pacer |
|---|---:|---:|
| No fault | 63.407 Mbps | 63.407 Mbps |
| 1% in each direction and 44 Mbps burst peer, 47031/147031 | 0.599 Mbps | 0.571 Mbps |
| 1% in each direction and 44 Mbps burst peer, 47077/147077 | 0.745 Mbps | 0.960 Mbps |
| 1% in each direction, no peer, 47031/147031 | 0.966 Mbps | 0.966 Mbps |
| 1% in each direction, no peer, 47077/147077 | 0.818 Mbps | 0.818 Mbps |

Both pressure arms retreated to 5 Mbps at about 1.409 s,
when ACK delivery measured only 2 Mbps. In one seed a
first quick repair passed the FIFO, but the arm changed
packet ordinals, including the fate of the original.
That is not a causal repair A/B. The unchanged loss-only
cases also make a pacing-only intervention insufficient.
Do not promote this arm or change the matrix based on it.
The next offline control will separate a failing flight
controller from an ordered-delivery limit at useful BDP
without treating fixed flight as a deployable policy.

Independent race replay `t257` of archive `1d85179` verified
both source/result manifests and reproduced all nine selected
control, A/B and rate-transition rows exactly.

Worker race log SHA-256
`b821d1c7c33cd09601111634ce3e3dd4f6b6ff1f9fa81c08bf865dc98ff2c3a4`.
Independent log SHA-256
`77945a061c7c33f9d9c8697dd2cb188d7f0916e819072faad1131a5aaece7711`.
Matched rows SHA-256
`783de035d3a7d86802d6febd8d2c72c6127dc15a6ff7722e5c970a5373d63a34`.

### Keeping a useful-BDP window available exposes a second µTP limit

Independent offline race replay `t25d` of `580a440` reproduced
all five fixed-flight model rows exactly. The diagnostic sets
the native window to 1,250,000 B and restores it after
native ACK and timeout processing. All retries still pay for
the same finite wire/queue service. The override is a fixture
control, not a deployable congestion policy.

| Model scenario | Stock ordered Mbps | Fixed-capacity ordered Mbps |
|---|---:|---:|
| Clean | 63.407 | 48.695 |
| 1% in each direction and 44 Mbps burst peer, 47031/147031 | 0.599 | 13.953 |
| 1% in each direction and 44 Mbps burst peer, 47077/147077 | 0.745 | 12.316 |
| 1% in each direction, no peer, 47031/147031 | 0.966 | 18.305 |
| 1% in each direction, no peer, 47077/147077 | 0.818 | 26.178 |

An ordered prefix hole was active for 6.17–6.83 seconds
of each eight-second loss window. Under the burst peer the
fixed-capacity arm also dropped 5.21–6.25 MB at the FIFO.
The capacity override establishes that native window
collapse is a major rate limiter, but the improvement does
not remove the long in-order stalls. The one tested capacity
misses 50 Mbps even clean, so the recorded rates are not
a hard upper bound for native µTP or for other window sizes.
Keep the next control separate from any product candidate:
first calibrate a clean capacity above 50, then test whether
repair timing, charged to the same wire, removes enough of
the ordered service deficit.

Worker race log SHA-256
`c7f566e19f498eae428e716699753137ce0e361a040b4a82f1b6a987897ced6e`.
Independent log SHA-256
`71afae2de63aba89084337a6feea80537a7a387c84ea8d549a20e229b6276add`.
Exact matched rows SHA-256
`c86bc1806cda36a3ffaceaae99f6322fa66521d91812eae5bab564a80e94d613`.

#### Earlier µTP timeout exposes full-flight retransmission cost

`t25k` independently replayed sealed `24f6ae2`. Both
manifests verified and all five selected scenario rows
matched exactly. A 1.3 MB diagnostic congestion-capacity
override reached 50.563 Mbps ordered in the clean model,
calibrating this control above the requested rate. Both
arms held that same overridden capacity.

| Model scenario | Fixed capacity | Fixed capacity and earlier RTO |
|---|---:|---:|
| Clean | 50.563 Mbps | 50.563 Mbps |
| 1% in each direction and 44 Mbps burst peer, 47031/147031 | 12.744 Mbps | 11.340 Mbps |
| 1% in each direction and 44 Mbps burst peer, 47077/147077 | 13.351 Mbps | 14.404 Mbps |
| 1% in each direction, no peer, 47031/147031 | 17.640 Mbps | 24.826 Mbps |
| 1% in each direction, no peer, 47077/147077 | 26.174 Mbps | 29.726 Mbps |

Moving one armed RTO used the native timeout path rather
than sending a free retry. That path writes off the
outstanding flight and requeues it, not just the missing
prefix. It bought higher loss-only ordered rates at a
large retry cost. Under actual overflow it increased FIFO
drops in both seeds and reduced competing peer delivery.
Do not promote whole-flight timeout retiming. Keep this
model-only control separate from a sender-visible,
selective repair candidate. A fixed capacity oracle or a
retimed timer is not an achievable tunnel rate.

Worker race-log SHA-256
`1acb352565501c73d6422e9ce8a8dbea84255e2e0037b051b972718857211ade`.
Independent log SHA-256
`00d6d3b64a1c3cf8e9f3714e5206a804c18202017e5de93bc1cfae489903d833`.
Exact matched rows SHA-256
`7e607ef156a064f66eb6c241c84ac3c465ebc6d147aebb7f38417aeca18915ad`.

### Native AWG activates the settled-loss candidate in both live directions

The locked `t25f` pair used sealed overlay `3e42d46` over exact
base `de769cf`, the same legacy pressure emitter and
seed pair 47031/147031. The earlier `t25c` run stopped at the
bundle preflight before traffic; `t25f` ran all four transfers.
All four bodies verified and all competing offers were
43.886 Mbps with zero missed pressure frames.

| Direction | Stock body Mbps | Candidate body Mbps | Stock / candidate loaded p95 |
|---|---:|---:|---:|
| Download | 29.559 | 38.214 | 206.766 / 207.185 ms |
| Upload | 28.902 | 36.057 | Both censored (37/40) |

The local candidate Rx promotion is present in the raw
client-side download snapshot and hub-side upload snapshot.
Their receiver recovered-packet totals were 417 and 346,
versus 307 and 268 in stock. They are counts on different
delivered workloads, not packet-identical repair comparisons.
The candidate increased body-rate in this pair, but did not
hit the speed gate or supply a measurable uplink p95.

All rows are nevertheless marked invalid by the reporter.
It requires a decoder group timeline on both ends, but the
transmitting-only telemetry omits that JSON field when its
decoder counters are zero. The recovery records exist and
their activation fields are present. Preserve the rejected
raw summary, fix the optional-empty-field parser, and
replay reporting before using any row as a paired acceptance
result. Do not equate this apparent gain on one seed with an
accepted result.

Manifest SHA-256
`50b0d7e6a6f9aa001c81b10bf4d4787995b0903916ce3bb4b930d433ff569c21`.
Raw summary SHA-256
`b48a928120f8f47f967f8b7c4375aa984eb0ede21e53b22687da3e438aa8e921`.

The `7e9ea52` postflight reducer now accepts an omitted
group timeline only when decoder outcome and pending counts
are all integer zero. It rejects missing sidecars and explicit
null or malformed timelines. The separate postflight output
preserved the raw rejected summary and kept each receipt
digest, byte count, elapsed time, loaded p95 and pressure
counters unchanged. Independently checking its rows with the
main pressure qualifier now rejects both arms on speed,
and both uploads on censored p95. The pressure and receipt
witnesses themselves passed. This confirms the observed
within-pair rates, not qualification or reproducibility on
another seed.

Postflight summary SHA-256
`9efbe1571bf99dc39795b9fd319fa0e43453fa6918afa13fa9c732f4734bdd8e`.

#### The gain does not repeat across three native seed pairs

The `t25j` run used the report fix, but its transport binary
and legacy pressure sender were byte-identical to `t25f`.
It alternated arm order across the two fresh seed pairs.
All eight fresh rows verified independent loss, overlapping
FIFO pressure, drain and receipts. Including the recovered
`t25f` report, all twelve rows have valid pressure evidence,
and none reaches 50 Mbps.

| Client/reverse seed | Stock → candidate down Mbps | Stock → candidate up Mbps | Candidate down / up population p95 |
|---|---:|---:|---:|
| 47031/147031 | 29.559 → 38.214 | 28.902 → 36.057 | 207.185 ms / censored (37/40) |
| 47032/147032 | 31.072 → 38.127 | 40.622 → 37.257 | 207.596 / 208.452 ms |
| 47033/147033 | 30.958 → 23.602 | 38.259 → 33.092 | censored (36/40) / 207.370 ms |

Candidate Rx promotion occurred in every candidate row.
The switch improved three directional comparisons and
worsened three, including both directions at seed 47033.
The main pressure qualifier independently rejects every
row on goodput and rejects the censored p95 rows as well.
The candidate is not a robust replacement for stock.
Carry forward the observable activation and repair telemetry,
not the policy as a production change.

`t25j` manifest SHA-256
`7aaee54bee7bc3522c68250155843266dbd6cc0bc31d98a61229006651be9c77`.
Raw summary SHA-256
`56cc2c529a46fbd585f99b3b7ec98f1ea3483a4e33b6a79d7a7efd20652dfe7d`.

#### The late native download samples clear 50 Mbps, not the cold score

The provisional `t25f` receiver socket counters give a
separate diagnostic. Subtract the first in-window sample
at or after +3 s from the final in-window sample, without
interpolation or dropping the tail from the actual score:

| Direction | Stock sample interval / TCP Mbps | Candidate sample interval / TCP Mbps |
|---|---:|---:|
| Download | 3.084–7.596 s / 40.283 | 3.087–7.587 s / 51.505 |
| Upload | 3.120–7.610 s / 36.722 | 3.119–7.637 s / 48.330 |

These are slopes of TCP received-byte counters, not SHA-verified
application goodput over the scoring interval. They show that
the candidate can deliver more in the later sampled phase,
but do not justify a warm test or excluding startup/drain.
The local candidate Rx promotion actually happened later
relative to the harness transfer-start mark, about +2.10/+2.26 s
down/up versus +1.73/+1.64 s in stock. Do not attribute the
gain to earlier activation. Keep the original eight-second
send window and elapsed receipt score in future pairs.

The same receiver-counter reduction on the fresh seed pairs
also rejects a startup-only explanation:

| Client/reverse seed | Stock → candidate late down Mbps | Stock → candidate late up Mbps |
|---|---:|---:|
| 47032/147032 | 39.400 → 53.609 | 53.733 → 53.825 |
| 47033/147033 | 41.463 → 31.658 | 49.990 → 42.282 |

Seed 47033 already had fewer candidate bytes at the first
sample after +3 s in both directions (4.942→2.632 MB down
and 7.121→5.155 MB up), and both late slopes also fell.
Its candidate downlink receiver promoted later than stock,
at +2.329 s versus +1.696 s. Its candidate uplink receiver
promoted earlier, at +1.592 s versus +1.753 s. This rules
out treating promotion time or a boost to cold flight alone
as sufficient. A replacement needs to maintain service in
the later pressure interval too. All twelve raw snapshots
have one local receive activation and one peer-requested
transmit activation, with zero corresponding deactivations
in every arm. None of the observed late regressions can be
attributed to repair switching off. These are receiver TCP
counters at observed sample times and recovery event counts,
not an additional set of qualifying transfer rates.

### Req/TCP loopback control separates a missing credit from a held writer

`t25g` independently replayed sealed `975a2ef` five times
with Go's race detector. With no credit the test's sender
made no socket write before one credit was supplied. With
one credit and a deliberately held writer mutex, the sender
consumed the credit and still could not reach the socket.
Both pieces verified, no replacement credits leaked from
the two controlled sends, and the peer read EOF only after
the accepted bytes drained. This is a private loopback
instrumentation control. It does not show which boundary
limits the real WAN path or justify changing the credit
window in production.

### TLS Ext/TCP backlog hold fired only at the existing pacing floor

The locked `t25h` pair used sealed overlay `fa79527` and the
historical 100 Mbps/86-frame lab profile, not the primary
150 Mbps pressure matrix. Both trace manifests verified.
Both real-TUN arms timed out without a body receipt. Their
eight-second read counts were 2,506,752 B (stock) and
2,195,456 B (hold), with 22/40 and 10/40 application
echoes, respectively. Neither p95 is measurable.

An independent trace reduction found exactly one in-window
`backlog_decay_deferred` event at +3.298895 s. At that event
the current pacing cap was already the 262,144 B/s floor,
with 1,379,044 B queued but unsent. Adjacent sampled
maximum and effective pacing rates were at that same
floor. The logged hold therefore did not prevent any
strictly lower applied rate. The treatment entered the
floor between the +2.897 and +3.146 s samples, before the
defer event. In stock the first observed finite cap was
1,023,325 B/s at +3.699 s. The sampler snapshots bound
when the difference appeared, not exactly which ACK epoch
calculated the initial cap. Do not treat the timeout pair
as evidence against a real non-floor hold, or repeat it
without requiring a counterfactual decay first. The next
check is the first-cap estimator and its recovery condition,
not more send buffering.

Stock/hold shaped-log SHA-256 respectively
`fe56c197fa6a6da53446cb1765df09456b0ddea4a885768e07293df11af729bb`
and `797055e6f8676e1bd724dbf94ab1405d59ae5cb45e00d8d432fc187435b3af65`.

#### First-cap trace separates the initial clamp from subsequent decays

The `t25n` traced stock control used seal `17a8946` and the
same historical lab profile. The real-TUN arm timed out
again (3,047,424 bytes read in the eight-second window,
8/40 application echoes). This is a failed transfer with
valid sampler observations, not a pressure-matrix score.

At +2.497730 s the cap initialized to 905,653 B/s from
217,356 ACKed bytes over 299.998 ms (724,523 B/s).
The simultaneously observed BBR pacing rate was 1,906,248 B/s,
the excess inner RTT estimate was 4.918 ms, and local not-sent
was 1,014,328 B. That first cap did not start at the floor,
but it did immediately cut the pacing proposal by more than
half. At +2.797733 s excess inner RTT rose to 169.409 ms
and the cap fell to 659,430 B/s. By +4.297727 s a real
337,628→262,144 B/s decay reached the floor. A further
series of decisions kept it there. The event label at the
first floor transition said `decay_noop_floor` even though
the old and applied values differ, so use those values in
the reduction. A future hold trace must also separate the
computed counterfactual cap from the value it applied.

This supports testing a first-cap-only intervention against
that measured low-queue initialization signature. It does
not show that the initial clamp caused all the subsequent
delay, or that removing/defering a cap would be safe under
pressure. Keep later decay and the cold score unchanged in
the isolating comparison.

Manifest SHA-256
`82337b60d831298ef6fa16c363fba02ff63f856644b903164e5e28a3de310b63`.
Raw shaped-log SHA-256
`b0715194ef16a47e5778d0b48381f1fc47f55c095476a167a55159708565209a`.
