# WAN quality evidence and offline qualification

**Full matrix not qualified.** The [latest native AWG reference cohort](native-stock-repeat-8s.tsv)
passed all three matched seed pairs at 62.469–64.806 Mbps down,
64.350–67.503 Mbps up and 201–203 ms loaded p95. This is a separate
cohort. Earlier native tail failures remain in the record. None of the
eight SOCKS modes has passed the full directional gate.

The exact `de769cf082b5be5c19f4d1a0c6c404a75205870f`
run used a single real transfer per trial, Linux TUN and an isolated NAT
origin, with 100 ms delay and 1% loss independently in each direction for
the combined profile. Impairment was installed before attach. Native AWG
was direct only in its own reference row. All eight other modes kept SOCKS.

## Observed results

The [Ext/TCP priority cohort](main-ext-tcp-priority.tsv) used the exact
runtime `d69c204ee2298910d6d28784bae9c7835e70fb23`
with runner `d948ef6aa40f80976f78f00e02eef9eacedfac5d`.
The full Linux SOCKS5 path used AWG 3.1, the authenticated hub relay and a
private origin. The tests used 30-second send windows at 200 ms RTT and
1% loss per direction across three seed pairs. Verified goodput reached
52.756–56.489 Mbps down and 60.510–63.894 Mbps up.
All six trials exceeded 50 Mbps. Loaded ICMP p95 was
201–202 ms (900/900 replies).
Short TCP request and reply probes through a separate SOCKS5 connection
during each bulk transfer had p95 of 202.025–203.037 ms
(900/900 replies).

The [integrated Ext/TCP WAN relay cohort](main-ext-tcp-relay.tsv) used
`5650a0616aa97756feb5c0ff16d12c3c94f6ebee` and lab runner `a5b03b9`.
All 14 transfers used the real SOCKS5 listener, one Ext/TCP carrier over
the impaired link, the authenticated hub TCP relay, and a private
origin. The port, congestion control, socket counts, receipt digests and
link impairment were checked against raw logs. Loaded ICMP used the
same private origin namespace during the transfer.

At 200 ms RTT and 1% loss per direction, the 8-second run measured
39.668 Mbps down and 55.241 Mbps up, with loaded ICMP p95 of 927 and
882 ms. The three 30-second pairs reached 46.861–60.143 Mbps down and
69.839–81.291 Mbps up, with 1,060–1,875 and 932–1,099 ms p95,
respectively. Every probe in those pairs was answered. The full
directional throughput and latency gate is still unmet.

The initial 72-cell matrix had one seed per cell. For the combined profile,
only the two native AWG rows met both directional thresholds. AWG Ext/TCP
upload reached 50.206 verified Mbps but had 695 ms loaded ping p95. Four
uTP uploads had no valid receipt. The two added native seeds verified in
both directions with the same exact fixture binary and 8-second send window.

| Seed | Native down Mbps / p95 ms / missed | Native up Mbps / p95 ms / missed | Both directions pass |
|---:|---:|---:|:---:|
| 47031 | 59.466 / 201 / 0 of 40 | 66.867 / 207 / 1 of 40 | Yes |
| 47032 | 63.200 / 220 / 2 of 40 | 58.877 / 248 / 0 of 40 | No |
| 47033 | 54.096 / 238 / 2 of 40 | 53.302 / 288 / 0 of 40 | No |

Origin-only BBR improved download goodput on all three paired AWG Ext/TCP
8-second seeds. In the 30-second pair it improved 17.854 to 37.572 Mbps and
reduced loaded p95 from 846 to 690 ms, still below qualification. Hub WAN fq
alone did not improve goodput in its single screen. In the traced 8-second
stock case, the slowest fully joined ICMP round trip spent 503.126 ms from
hub TUN to client TUN and only 0.062 ms in the full origin leg. Matched
outer TCP data transit stayed near 100 ms one-way. The captures cannot
divide the excess between hub queue dwell, retransmission and ordered
carrier delivery. ICMP coverage was 37 of 40, with no WAN capture drops.

- [Exact one-seed matrix](exact-matrix.tsv)
- [Additional native matched seeds](native-reference-additions.tsv)
- [Ext/TCP attribution only](ext-tcp-attribution.tsv)
- [Same-binary Ext/TCP scheduling control](grouped-ext-policy-pair.md)
- [Same-flow uTP loss-transition diagnostic](utp-continuous-flight.md)
- [First Req/TCP accepted-socket LOWAT attempt](req-tcp-lowat-first-attempt.md)
- [TLS Ext/TCP bounded-write comparison](tls-ext-tcp-bounded-write.md)
- [Follow-up diagnostics and native repeat cohort](follow-up.md)
- [Structured findings and exact source references](findings.json)

## Offline gate

From this directory, run:

```sh
python3 -m unittest -v
python3 matrix_qualify.py exact-matrix.tsv native-reference-additions.tsv
```

The gate consumes combined-profile rows only. For each of the nine modes
it needs at least three distinct matched seed pairs and no failed pairs.
Every row must declare an 8-second send window, record at least 8 seconds
of elapsed receipt time and show exactly 40 loaded ping attempts. Every
pair requires a SHA-verified, single-stream transfer of at least 50 Mbps
with loaded ping p95 at most 220 ms in each direction. Goodput is decimal
megabits from verified bytes divided by actual receipt elapsed seconds,
including drain. The consistency check allows the fixture's six-decimal
seconds and three-decimal Mbps rounding, but a rounded 50.000 alone does
not pass the throughput threshold. Missed ping counts and percentages
remain visible. Missing directions, duplicate attempts, mixed fixture
digests, revisions or arms, partial receipts and direct substitutions
cannot qualify.

For a raw TSV without a `fixture_sha256` column, keep its adjacent
`matrix-config.json`. The gate checks the fixture digest, source revision,
the manifest's 8-second window and its exact combined profile, `[100, 1]`
for 100 ms / 1% in each direction. The row still needs its own 8-second
window. The trusted legacy single-flow runner omitted the `streams`
column. The gate accepts that omission only on raw rows with an attempt
number and an artifact path after sidecar validation. An explicit blank
stream count is not the legacy schema. An explicit blank arm is not stock.

Sanitized TSVs must explicitly attest one stream and supply the fixture
digest. Their combined profile label depends on the trusted extraction.
The raw sidecar likewise describes the runner configuration, not actual
traffic independently seen by this script. Neither format lets the gate
recompute a payload SHA, validate capture timing or qdiscs, or prove that
the raw artifact actually came from the declared build. Keep the runner
and raw evidence for that audit. Do not mix attribution cohorts into a
qualification input. Exit 0 means pass, 1 means fail, and 2 means the input
could not be read or interpreted.

## Reproduce the lab run

The lab runner is `bce1d6f82724743cb16bc204a22a090fcde6dcc4`. Its scripts
are intentionally not vendored here. Use a disposable checkout of that
commit with its offline Go toolchain and dependency cache. From its
`experiments/socks-tun-kit` directory, build from the exact production
archive with no overlays:

```sh
mkdir -p dist
python3 build.py --test --production-revision de769cf082b5be5c19f4d1a0c6c404a75205870f dist/exact
```

With a serial bench slot assigned, set `BENCH_LOCK_DIR` to the existing
shared lock directory. Run the initial matrix or replay the four native
reference additions in a separate output directory:

```sh
unshare -Urn -- dist/exact/matrix.py dist/full-matrix \
  --lock-dir "$BENCH_LOCK_DIR" --seconds 8 --seed 47031
unshare -Urn -- dist/exact/matrix.py dist/native-extra \
  --lock-dir "$BENCH_LOCK_DIR" --mode awg-native --profile both --seconds 8 \
  --direction down --direction up --seed 47032 --seed 47033 --arm stock
```

The published evidence is an allowlist of numeric results, statuses,
receipt digests and logical source labels. Every source manifest listed
the same Linux amd64 fixture SHA-256 recorded in `findings.json`.
No raw logs, capture payloads, machine paths, runtime changes or bundles
are part of this record.

## Optional FIFO pressure qualification

The legacy command above does not require pressure fields and retains its
existing checks. To require the fixed, measured private FIFO-pressure
workload, pass `--require-pressure` and provide each raw summary with its
adjacent `matrix-config.json`:

```sh
python3 matrix_qualify.py --require-pressure pressure-run/summary.tsv
```

This mode pins the manifest profile to 150 Mbps HTB, an 86-packet FIFO, the
20Mbit/850ms + 180Mbit/150ms waveform, 200 ms RTT and independently seeded
1% loss in each direction. It also requires one emitter and one profile for
the whole cohort, the actual eight-second sender monotonic window, ready
competitor/probe, in-window over-line offers, positive sampled FIFO overflow,
drain/readback, matching directional seeds and netem events, and the 43–47
Mbps competitor offer with at least 50 Mbps *gross wire* headroom. The offer
and receive frame counters are the runner's values counted inside the sender
window; the audit does not infer them from process lifetime. Sender misses
are allowed when accepted + missed equals the scheduled frame count. Goodput
still uses the verified application receipt and must reach 50 Mbps.

Pressure p95 uses the runner's full-40 population field, not reply-only p95.
It requires 40 scheduled probes and at least 38 replies; with 38–40 replies
the runner's rank-38 p95 must be at most 220 ms. Fewer replies are marked
timeout-censored and fail. Pressure-mode output labels this value
`ping_40_population_p95_ms` and leaves it blank for a censored row; the
default output retains `ping_p95_ms`. The checked-in `testdata/t252-pressure`
files are byte-for-byte copies of the two t252 raw summaries, configs and
provenance.
Their relative artifact labels and provenance bytes are preserved; the copied
files contain no machine-local absolute paths, and no raw logs are included.
Both emitters pass the pressure-witness checks but remain negative controls:
their verified application goodput is below 50 Mbps, and some rows have
censored p95. They are not qualification results or evidence for transport
candidates.
