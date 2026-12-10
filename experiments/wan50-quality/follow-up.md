# WAN quality follow-up

Diagnostic evidence only. No variant is advanced. The [sanitized TSV](follow-up.tsv)
keeps distinct fixture digests, verified SHA receipts, elapsed goodput and
missed-ping counts. All rows use production base `de769cf`, an 8-second send
window and the combined 200 ms RTT / 1% profile. The TCP and uTP diagnostic
overlays are not qualification inputs.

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
