# Same-binary AWG Ext/TCP scheduling control

One diagnostic SOCKS download pair. The peers attached two sockets in
both arms, started on round robin, and attested the selected policy after
the same TUN/NAT readiness check and before SOCKS CONNECT. Both arms used
one application flow, an 8-second send window and independent loss seeds
47031/147031. Netem was applied before attach with 100 ms delay and 1%
loss each way. Both retained the same origin and stock application fixture.

| Policy after readiness | SHA-verified bytes | Elapsed s | Goodput Mbps | Loaded p95 / max ms | Loaded replies | Ready RTT ms |
|---|---:|---:|---:|---:|:---:|---:|
| Round robin across both lanes | 4,243,968 | 9.134144 | 3.717 | 440 / 504 | 40/40 | 1523.314 |
| Pin new admissions to lane 0 | 6,722,072 | 9.245879 | 5.816 | 582 / 794 | 40/40 | 1521.102 |

Both arms retained both sampled sockets, with no identity changes or
missing carrier samples. The cumulative TX admission counters were
hub `[2,1] → [2408,2408]`, client `[5,4] → [1530,1529]` on round robin,
and hub `[2,1] → [5594,1]`, client `[5,4] → [1219,4]` when pinned.
Those counters bracket the transfer and confirm no new admissions to
lane 1 in the pinned arm. They do not identify per-lane application bytes.
The observed c2h/h2c drop percentages were 1.0591/1.0033 and 1.2268/0.9686.
The same netem seed does not mean the same packets were lost.

In the sampled eight-second send window, round robin reported up to
1,380 `rcv_ooopack` at the inner receiver and up to 800 `reord_seen` and
41 `dsack_dups` at the origin sender. None of those fields was reported
for the corresponding pinned sockets. This is separate TCP socket
telemetry, not an inference from the incomplete passive capture. The
pinned `ctun` capture dropped 134 records, so this pair does not support a
complete trace-based comparison across the inner boundary. The round
robin capture reported no drops. It places 1,422.586 ms of its first
1,523.231 ms readiness ICMP round trip between the client and hub TUNs
in the forward direction. The probe happened before either arm's policy
switch. Do not assign that delay to one specific socket or to the
post-readiness pin. The pinned app ping measured a similar readiness RTT.

Both WAN captures were complete over the readiness probe. On client
lane 1, each arm sent a TCP range three times. RR sent 579 bytes at
+0.761, +682.265 and +1322.261 ms from the inner request. Pin sent 521
bytes at +0.367, +679.362 and +1319.349 ms. In both arms only the third
copy appeared in the hub WAN capture, after 100.089 and 100.460 ms of
transit respectively. The inner request appeared at the hub TUN within
0.327 ms of that arrival. First socket samples independently reported two
retransmissions on lane 1, totaling 1,158 and 1,042 bytes respectively.
That locates a forward retransmission stall, but the outer bytes are
encrypted and the captures began after attach. They cannot identify
which ciphertext contained the inner request or which timer fired.

**Do not advance either policy.** Pinning coincided with fewer reported
reordering events and higher goodput, but worse loaded latency. A
single seed cannot establish the contribution of the loss pattern or a
repeatable gain. Neither arm is close to the throughput and latency gate.
Treat the pre-policy 1.42-second forward readiness leg as a separate
question from bulk processing after the application gate.

Source `wan50-grouped-policy-trace-lab`, launcher `92431be`, controlled
pair `grouped-policy-trace-seed47031`, runtime `c8265fb`, production
ancestry `de769cf`. Reviewed lab binary SHA-256
`60f39043cebc815d9e8f3eb5720b6232572798836e11c1b76dffa24aec74aa76`.
Exact stock manifest SHA-256
`8bbd6db36bf17662bae8cff0e66bd25643f2f3e6b3d367152486cf3e1317a81e`.
Source pair-results SHA-256
`088116014ac9920b0b5f4aae78788846ddb2ae45352dc415d8a0a8255afbe2e3`.
