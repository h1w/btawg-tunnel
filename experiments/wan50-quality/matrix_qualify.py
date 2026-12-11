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
COLUMNS = ("mode", "c2h_seed", "h2c_seed", "direction", "status", "mbps", "ping_p95_ms",
           "ping_sent", "ping_received", "ping_missed_pct", "verdict", "reason")
REQUIRED = set(COLUMNS[:-2]) | {"profile", "revision", "phase", "bytes", "sha256", "seconds", "ingress", "send_window_s"}


def read_tsv(stream):
    reader = csv.DictReader(stream, dialect="excel-tab")
    if missing := REQUIRED.difference(reader.fieldnames or ()):
        raise ValueError(f"missing TSV columns: {', '.join(sorted(missing))}")
    return list(reader)


def read_summary(path):
    with path.open(newline="") as stream:
        rows = read_tsv(stream)
    combined = [row for row in rows if row["profile"] == "both"]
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


def row_reasons(row):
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
        p95 = number(row["ping_p95_ms"])
        misses = number(row["ping_missed_pct"])
        if not (sent >= received > 0 and p95 > 0 and 0 <= misses <= 100):
            raise ValueError("invalid loaded ping statistics")
        if sent != LOADED_ATTEMPTS:
            reasons.append("expected 40 loaded ping attempts")
        if abs(misses - Decimal(100 * (sent - received)) / sent) > Decimal("0.001"):
            reasons.append("missed-ping percentage does not match counts")
        if p95 > 220:
            reasons.append("loaded ping p95 above 220 ms")
    except (TypeError, ValueError, DecimalException, OverflowError):
        reasons.append("missing or invalid loaded ping statistics")
    return reasons


def assess(rows):
    results, problems = [], []
    groups = defaultdict(lambda: defaultdict(list))
    revisions, builds, arms = set(), set(), defaultdict(set)

    def report(row, reasons):
        results.append(dict(row, verdict="FAIL" if reasons else "PASS", reason="; ".join(reasons)))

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
        groups[mode][seed].append((direction, reverse, row))

    if len(revisions) > 1:
        problems.append("combined rows mix multiple source revisions")
    if len(builds) > 1:
        problems.append("combined rows mix multiple fixture builds")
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
                    why = reasons + row_reasons(row)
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
    args = parser.parse_args()
    try:
        results, problems = assess(row for path in args.summary for row in read_summary(path))
    except (OSError, ValueError) as err:
        parser.error(str(err))
    writer = csv.DictWriter(sys.stdout, COLUMNS, dialect="excel-tab", extrasaction="ignore", lineterminator="\n")
    writer.writeheader()
    writer.writerows(results)
    for problem in problems:
        print(f"# {problem}")
    print("# QUALIFICATION " + ("FAIL" if problems else "PASS"))
    return int(bool(problems))


if __name__ == "__main__":
    sys.exit(main())
