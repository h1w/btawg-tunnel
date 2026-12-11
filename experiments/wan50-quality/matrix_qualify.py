#!/usr/bin/env python3
"""Check an exact matrix summary.tsv offline. Exit 1 if it does not qualify."""
import argparse
from collections import defaultdict
import csv
from decimal import Decimal, DecimalException
import json
from pathlib import Path
import re
import sys

# Canonical modes from the bce1d6f lab matrix. Standalone by design.
MODES = ("awg-ext-tcp", "awg-ext-utp", "awg-req-tcp", "awg-req-utp",
         "tls-ext-tcp", "tls-ext-utp", "tls-req-tcp", "tls-req-utp", "awg-native")
DIRECTIONS = ("down", "up")

MIN_SEEDS = 3
SEND_WINDOW_S = 8
LOADED_ATTEMPTS = 40
COMBINED_PROFILE = [100, 1]  # One-way delay in ms and percent loss, independently each way.
HALF_RECEIPT_SECOND_TICK = Decimal("0.0000005")
HALF_RECEIPT_MBPS_TICK = Decimal("0.0005")
PRESSURE_PROFILE = {
    "rate_mbps": 150,
    "fifo_packets": 86,
    "burst": "20Mbit-850ms/180Mbit-150ms",
    "netem": "200ms RTT; independent 1% loss per direction",
    "offer_mbps": [43.0, 47.0],
}
PRESSURE_MAX_SKEW_MS = Decimal("50")
PRESSURE_BOUNDARY_TOLERANCE_MS = Decimal("75")
PRESSURE_MAX_SAMPLE_GAP_MS = Decimal("250")
PRESSURE_MIN_PING_REPLIES = 38
PRESSURE_FRAME_BITS = 1514 * 8
COLUMNS = ("mode", "c2h_seed", "h2c_seed", "direction", "status", "mbps", "ping_p95_ms",
           "ping_sent", "ping_received", "ping_missed_pct", "verdict", "reason")
PRESSURE_COLUMNS = tuple("ping_40_population_p95_ms" if column == "ping_p95_ms" else column
                         for column in COLUMNS)
REQUIRED = set(COLUMNS[:-2]) | {"profile", "revision", "phase", "bytes", "sha256", "seconds", "ingress", "send_window_s"}


def read_tsv(stream):
    reader = csv.DictReader(stream, dialect="excel-tab")
    if missing := REQUIRED.difference(reader.fieldnames or ()):
        raise ValueError(f"missing TSV columns: {', '.join(sorted(missing))}")
    return list(reader)


def read_summary(path, require_pressure=False):
    with path.open(newline="") as stream:
        rows = read_tsv(stream)
    combined = [row for row in rows if row["profile"] == "both"]
    if require_pressure:
        config = json.loads(path.with_name("matrix-config.json").read_text())
        if not isinstance(config, dict):
            raise ValueError(f"{path.name}: invalid matrix-config.json")
        if config.get("pressure_profile") != PRESSURE_PROFILE:
            raise ValueError(f"{path.name}: matrix-config.json does not contain the required pressure profile")
        if config.get("pressure_sender") in (None, ""):
            raise ValueError(f"{path.name}: matrix-config.json is missing pressure_sender")
        matches = re.findall(r"^([a-f0-9]{64})  socks-tun-fixture$", config.get("bundle_sums", ""), re.M)
        if len(matches) != 1:
            raise ValueError(f"{path.name}: missing or ambiguous fixture digest in matrix-config.json")
        window = config.get("send_window_s")
        if type(window) is not int or window != SEND_WINDOW_S:
            raise ValueError(f"{path.name}: matrix-config.json must attest an 8-second send window")
        profiles = config.get("profiles")
        both = profiles.get("both") if isinstance(profiles, dict) else None
        if not isinstance(both, list) or both != COMBINED_PROFILE or any(type(value) is not int for value in both):
            raise ValueError(f"{path.name}: matrix-config.json must attest the combined profile [100, 1]")
        for row in combined:
            if row["revision"] != config.get("revision"):
                raise ValueError(f"{path.name}: summary revision disagrees with matrix-config.json")
            if row.get("fixture_sha256") not in (None, "", matches[0]):
                raise ValueError(f"{path.name}: summary fixture digest disagrees with matrix-config.json")
            row["fixture_sha256"] = matches[0]
            row["_matrix_pressure_profile"] = config["pressure_profile"]
            row["_matrix_pressure_sender"] = config["pressure_sender"]
            row.setdefault("pressure_sender", config["pressure_sender"])
            if ("streams" not in row and re.fullmatch(r"[1-9][0-9]*", row.get("attempt") or "")
                    and (row.get("artifact") or "").strip()):
                row["streams"] = "1"
        return rows
    if not combined or "fixture_sha256" in combined[0]:
        return rows
    # Legacy raw runner summaries bind the binary and profile via this sidecar.
    config = json.loads(path.with_name("matrix-config.json").read_text())
    if not isinstance(config, dict):
        raise ValueError(f"{path.name}: invalid matrix-config.json")
    sums = config.get("bundle_sums")
    matches = re.findall(r"^([a-f0-9]{64})  socks-tun-fixture$", sums, re.M) if isinstance(sums, str) else []
    if len(matches) != 1:
        raise ValueError(f"{path.name}: missing or ambiguous fixture digest in matrix-config.json")
    window = config.get("send_window_s")
    if type(window) is not int or window != SEND_WINDOW_S:
        raise ValueError(f"{path.name}: matrix-config.json must attest an 8-second send window")
    profiles = config.get("profiles")
    both = profiles.get("both") if isinstance(profiles, dict) else None
    if not isinstance(both, list) or both != COMBINED_PROFILE or any(type(value) is not int for value in both):
        raise ValueError(f"{path.name}: matrix-config.json must attest the combined profile [100, 1]")
    for row in combined:
        if row["revision"] != config.get("revision"):
            raise ValueError(f"{path.name}: summary revision disagrees with matrix-config.json")
        row["fixture_sha256"] = matches[0]
        # The trusted raw runner emits a single fixture transfer and omitted
        # the streams column. An explicit blank is not that legacy schema.
        if ("streams" not in row and re.fullmatch(r"[1-9][0-9]*", row.get("attempt") or "")
                and (row.get("artifact") or "").strip()):
            row["streams"] = "1"
    return rows


def number(value):
    n = Decimal(value)
    if not n.is_finite():
        raise ValueError("nonfinite metric")
    return n


def pressure_row_reasons(row):
    reasons = []

    def metric(name, *, integer=False):
        try:
            value = row.get(name, "")
            return int(value) if integer else number(value)
        except (TypeError, ValueError, DecimalException, OverflowError):
            reasons.append(f"missing or invalid pressure evidence: {name}")
            return None

    if row.get("pressure_status") != "verified":
        reasons.append("pressure status is not verified in-transfer queue-pressure")
    if row.get("pressure_profile") != PRESSURE_PROFILE["burst"]:
        reasons.append("pressure profile does not match the fixed pressure workload")
    if row.get("_matrix_pressure_profile") != PRESSURE_PROFILE:
        reasons.append("matrix manifest does not prove the fixed pressure workload")
    if not row.get("pressure_sender"):
        reasons.append("missing pressure emitter identity")

    for field, expected in (("pressure_queue_rate_mbps", 150), ("pressure_fifo_limit_packets", 86)):
        value = metric(field)
        if value is not None and value != expected:
            reasons.append(f"pressure workload {field} is not {expected}")
    window_start = metric("pressure_window_start_ns", integer=True)
    window_end = metric("pressure_window_end_ns", integer=True)
    if window_start is not None and window_end is not None:
        if window_start <= 0 or window_end - window_start != SEND_WINDOW_S * 1_000_000_000:
            reasons.append("pressure counts are not bound to the exact 8-second sender window")

    try:
        c2h, h2c = int(row["c2h_seed"]), int(row["h2c_seed"])
        if int(row.get("pressure_c2h_seed", "")) != c2h or int(row.get("pressure_h2c_seed", "")) != h2c:
            reasons.append("pressure seed/event accounting does not match row seeds")
        active = h2c if row["direction"] == "down" else c2h
        if int(row.get("pressure_seed", "")) != active:
            reasons.append("pressure seed/event accounting does not match transfer direction")
    except (TypeError, ValueError):
        reasons.append("missing or invalid pressure seed/event accounting")

    scheduled = metric("pressure_scheduled_frames", integer=True)
    accepted = metric("pressure_accepted_frames", integer=True)
    missed = metric("pressure_missed_deadline_frames", integer=True)
    offered_count = metric("pressure_offered_frames", integer=True)
    received_count = metric("pressure_received_frames", integer=True)
    if None not in (scheduled, accepted, missed, offered_count, received_count):
        if (scheduled <= 0 or accepted <= 0 or missed < 0 or accepted + missed != scheduled
                or offered_count <= 0 or offered_count > accepted):
            reasons.append("missed pressure frames or inconsistent sender accounting")
        if received_count < 0 or received_count > offered_count:
            reasons.append("invalid pressure receive accounting")

    offer = metric("pressure_offered_mbps")
    headroom = metric("pressure_gross_wire_headroom_mbps")
    if offer is not None and not Decimal(43) <= offer <= Decimal(47):
        reasons.append("pressure offer is outside the fixed 43–47 Mbps envelope")
    if headroom is not None and headroom < 50:
        reasons.append("pressure workload has less than 50 Mbps gross wire headroom")
    if offer is not None and headroom is not None and abs((Decimal(150) - offer) - headroom) > Decimal("0.002"):
        reasons.append("reported gross wire headroom does not match 150 Mbps minus offered wire rate")
    if None not in (offered_count, received_count, window_start, window_end) and window_end > window_start:
        if offered_count <= 0 or received_count <= 0 or received_count > offered_count:
            reasons.append("pressure offers and receives are not both positive in-window counts")
        derived_offer = (Decimal(offered_count * PRESSURE_FRAME_BITS)
                         / Decimal(window_end - window_start) * Decimal(1000))
        if offer is not None and abs(derived_offer - offer) > Decimal("0.02"):
            reasons.append("reported pressure rate disagrees with in-window offered frame count")

    for field in ("pressure_max_burst_offer_mbps", "pressure_min_burst_offer_mbps"):
        value = metric(field)
        if value is not None and value <= 150:
            reasons.append("pressure workload does not prove over-line burst offers")
    for field in ("pressure_burst_windows_over_line", "pressure_probe_burst_events"):
        value = metric(field, integer=True)
        if value is not None and value <= 0:
            reasons.append("pressure workload lacks measured over-line burst overlap")

    for field in ("pressure_sender_ready_lead_ms", "pressure_probe_ready_lead_ms"):
        value = metric(field)
        if value is not None and value < 0:
            reasons.append("pressure competitor or loaded probe was not ready before transfer gate")
    for field in ("pressure_start_skew_ms", "pressure_end_skew_ms"):
        value = metric(field)
        if value is not None and abs(value) > PRESSURE_MAX_SKEW_MS:
            reasons.append("pressure workload does not cover the measured transfer window")
    probe_start = metric("pressure_probe_start_skew_ms")
    probe_end_gap = metric("pressure_probe_end_gap_ms")
    if probe_start is not None and abs(probe_start) > PRESSURE_BOUNDARY_TOLERANCE_MS:
        reasons.append("loaded probe sends do not begin inside the sender-window boundary tolerance")
    if probe_end_gap is not None and abs(probe_end_gap - Decimal(200)) > PRESSURE_BOUNDARY_TOLERANCE_MS:
        reasons.append("loaded probe sends do not end at the scheduled 200 ms sender-window offset")
    for field in ("pressure_sample_max_gap_ms", "pressure_c2h_sample_max_gap_ms",
                  "pressure_h2c_sample_max_gap_ms"):
        value = metric(field)
        if value is not None and value > PRESSURE_MAX_SAMPLE_GAP_MS:
            reasons.append("pressure FIFO sampling gap exceeds 250 ms")

    drops = metric("pressure_fifo_drops_delta", integer=True)
    packets = metric("pressure_fifo_packets_delta", integer=True)
    if drops is not None and packets is not None and (drops <= 0 or packets <= 0 or packets < drops):
        reasons.append("no verified in-window bottleneck FIFO drops")
    if str(row.get("pressure_queues_drained", "")).lower() != "true":
        reasons.append("pressure FIFO queues did not drain")

    if str(row.get("netem_drained", "")).lower() != "true":
        reasons.append("independent seeded netem legs did not drain")
    for direction in ("c2h", "h2c"):
        events = metric(f"pressure_{direction}_netem_events", integer=True)
        random_drops = metric(f"pressure_{direction}_netem_random_drops", integer=True)
        if events is not None and random_drops is not None and (events <= 0 or random_drops <= 0):
            reasons.append(f"independent seeded netem evidence missing for {direction}")

    try:
        sent, received_probes = int(row["ping_sent"]), int(row["ping_received"])
        if received_probes < PRESSURE_MIN_PING_REPLIES:
            reasons.append("loaded ping p95 timeout-censored: fewer than 38 of 40 replies")
        else:
            p95 = number(row["ping_40_population_p95_ms"])
            if p95 <= 0:
                raise ValueError("invalid full-population p95")
            if p95 > 220:
                reasons.append("loaded ping p95 above 220 ms")
    except (KeyError, TypeError, ValueError, DecimalException, OverflowError):
        reasons.append("missing or invalid full-40 loaded ping population p95")
    return reasons


def row_reasons(row, require_pressure=False):
    if row["status"] != "ok" or row["phase"] != "verified":
        return [f"{row['status'] or 'missing status'} ({row['phase'] or 'missing phase'})"]
    reasons = []
    expected = "direct" if row["mode"] == "awg-native" else "socks"
    if row["ingress"] != expected:
        reasons.append(f"expected {'SOCKS' if expected == 'socks' else 'native direct'} ingress")
    if row.get("streams") != "1":
        reasons.append("expected one stream")
    if "lab_arm" in row and not (row["lab_arm"] or "").strip():
        reasons.append("blank lab arm is not a stock declaration")
    if row.get("send_window_s") != str(SEND_WINDOW_S):
        reasons.append("expected an 8-second send window on the row")
    if not re.fullmatch(r"[a-f0-9]{64}", row["sha256"] or ""):
        reasons.append("missing or invalid SHA receipt")
    try:
        count = int(row["bytes"])
        elapsed = number(row["seconds"])
        if count <= 0 or elapsed <= 0:
            raise ValueError("invalid verified payload")
        if elapsed < SEND_WINDOW_S:
            reasons.append("receipt elapsed seconds shorter than the 8-second send window")
        else:
            # Fixture prints seconds to 6 decimals and decimal Mbps to 3.
            megabits = Decimal(count * 8) / 1_000_000
            reported = number(row["mbps"])
            low = megabits / (elapsed + HALF_RECEIPT_SECOND_TICK)
            high = megabits / (elapsed - HALF_RECEIPT_SECOND_TICK)
            if reported + HALF_RECEIPT_MBPS_TICK < low or reported - HALF_RECEIPT_MBPS_TICK > high:
                reasons.append("reported rate does not match verified bytes and elapsed seconds")
            elif megabits / elapsed < 50:
                reasons.append("verified goodput below 50 Mbps")
    except (TypeError, ValueError, DecimalException, OverflowError):
        reasons.append("missing or invalid receipt bytes, elapsed seconds, or throughput")
    try:
        sent, received = int(row["ping_sent"]), int(row["ping_received"])
        misses = number(row["ping_missed_pct"])
        if not (sent >= received > 0 and 0 <= misses <= 100):
            raise ValueError("invalid loaded ping statistics")
        if sent != LOADED_ATTEMPTS:
            reasons.append("expected 40 loaded ping attempts")
        if abs(misses - Decimal(100 * (sent - received)) / sent) > Decimal("0.001"):
            reasons.append("missed-ping percentage does not match counts")
        if not require_pressure:
            p95 = number(row["ping_p95_ms"])
            if p95 <= 0:
                raise ValueError("invalid reply-only loaded ping p95")
            if p95 > 220:
                reasons.append("loaded ping p95 above 220 ms")
    except (TypeError, ValueError, DecimalException, OverflowError):
        reasons.append("missing or invalid loaded ping statistics")
    if require_pressure:
        reasons.extend(pressure_row_reasons(row))
    return reasons


def assess(rows, require_pressure=False):
    results, problems = [], []
    groups = defaultdict(lambda: defaultdict(list))
    revisions, builds, arms = set(), set(), defaultdict(set)
    pressure_senders, pressure_profiles = set(), set()

    def report(row, reasons):
        result = dict(row, verdict="FAIL" if reasons else "PASS", reason="; ".join(reasons))
        if require_pressure:
            try:
                received_probes = int(result.get("ping_received") or 0)
            except (TypeError, ValueError):
                received_probes = 0
            if received_probes < PRESSURE_MIN_PING_REPLIES:
                result["ping_40_population_p95_ms"] = ""
        results.append(result)

    for row in rows:
        if row["profile"] != "both":
            continue
        mode, direction = row["mode"], row["direction"]
        revision, build = row["revision"], row.get("fixture_sha256")
        reasons = []
        if mode not in MODES or direction not in DIRECTIONS:
            reasons.append("unknown mode or direction")
        if not re.fullmatch(r"[a-f0-9]{40}", revision or ""):
            reasons.append("missing or invalid source revision")
        if not re.fullmatch(r"[a-f0-9]{64}", build or ""):
            reasons.append("missing or invalid fixture build digest")
        try:
            seed, reverse = int(row["c2h_seed"]), int(row["h2c_seed"])
            if min(seed, reverse) <= 0 or seed == reverse:
                raise ValueError("invalid seed")
        except (TypeError, ValueError):
            reasons.append("missing or invalid independent directional seeds")
        if reasons:
            report(row, reasons)
            problems.append(f"{mode}/{direction}: {results[-1]['reason']}")
            continue
        revisions.add(revision)
        builds.add(build)
        arms[mode].add(row.get("lab_arm") or "stock")
        if require_pressure:
            pressure_senders.add(row.get("_matrix_pressure_sender") or row.get("pressure_sender") or "")
            pressure_profiles.add(json.dumps(row.get("_matrix_pressure_profile"), sort_keys=True))
        groups[mode][seed].append((direction, reverse, row))

    if len(revisions) > 1:
        problems.append("combined rows mix multiple source revisions")
    if len(builds) > 1:
        problems.append("combined rows mix multiple fixture builds")
    if require_pressure:
        if "" in pressure_senders or len(pressure_senders) != 1:
            problems.append("combined rows mix multiple pressure emitters or omit emitter identity")
        if len(pressure_profiles) != 1 or "null" in pressure_profiles:
            problems.append("combined rows mix multiple pressure profiles or omit manifest profile")
    for mode in MODES:
        passed, failed = 0, 0
        used_reverse = {}
        for seed, pair in sorted(groups[mode].items()):
            for _, reverse, _ in pair:
                used_reverse.setdefault(reverse, set()).add(seed)
        for seed, pair in sorted(groups[mode].items()):
            reasons = []
            reverse = {h for _, h, _ in pair}
            if len(reverse) != 1:
                reasons.append("unmatched h2c seed")
            if any(len(used_reverse[h]) > 1 for h in reverse):
                reasons.append("h2c seed reused across pairs")
            if len({d for d, _, _ in pair}) != len(pair):
                reasons.append("duplicate direction; use summary.tsv, not attempts.tsv")
            pair_ok = not reasons
            for direction in DIRECTIONS:
                matches = [row for d, _, row in pair if d == direction]
                if not matches:
                    report(dict(mode=mode, direction=direction, c2h_seed=seed,
                                h2c_seed=next(iter(reverse)) if len(reverse) == 1 else "", status="missing"),
                           ["missing direction"])
                    pair_ok = False
                for row in matches:
                    why = reasons + row_reasons(row, require_pressure=require_pressure)
                    report(row, why)
                    pair_ok = pair_ok and not why
            passed += pair_ok
            failed += not pair_ok
        if len(arms[mode]) > 1:
            problems.append(f"{mode}: combined rows mix multiple lab arms")
        if failed or passed < MIN_SEEDS:
            problems.append(f"{mode}: {passed} passing matched seed pairs, {failed} failed (need {MIN_SEEDS}+ and no failures)")
    return results, problems


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("summary", type=Path, nargs="+", help="matrix TSVs from one candidate build")
    parser.add_argument("--require-pressure", action="store_true",
                        help="require the fixed measured FIFO-pressure workload in every combined row")
    args = parser.parse_args()
    try:
        results, problems = assess(
            (row for path in args.summary for row in read_summary(path, require_pressure=args.require_pressure)),
            require_pressure=args.require_pressure)
    except (OSError, ValueError) as err:
        parser.error(str(err))
    columns = PRESSURE_COLUMNS if args.require_pressure else COLUMNS
    writer = csv.DictWriter(sys.stdout, columns, dialect="excel-tab", extrasaction="ignore", lineterminator="\n")
    writer.writeheader()
    writer.writerows(results)
    for problem in problems:
        print(f"# {problem}")
    print("# QUALIFICATION " + ("FAIL" if problems else "PASS"))
    return int(bool(problems))


if __name__ == "__main__":
    sys.exit(main())
