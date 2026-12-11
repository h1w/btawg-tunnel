import csv
from io import StringIO
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest

import matrix_qualify as gate


def trial(mode="awg-ext-tcp", direction="up", seed=47031, **fields):
    return dict(dict(mode=mode, direction=direction, profile="both", revision="a" * 40,
                     fixture_sha256="c" * 64, status="ok", phase="verified", ingress="direct" if mode == "awg-native" else "socks",
                     c2h_seed=str(seed), h2c_seed=str(seed + 100000), streams="1", send_window_s="8",
                     bytes="50000000", seconds="8.000000",
                     mbps="50.000", sha256="b" * 64, ping_p95_ms="220", ping_sent="40",
                     ping_received="39", ping_missed_pct="2.500"), **fields)


def matrix_rows(seeds=(47031, 47032, 47033)):
    return [trial(mode, direction, seed) for mode in gate.MODES for seed in seeds for direction in gate.DIRECTIONS]


def pressure_config():
    return dict(rate_mbps=150, fifo_packets=86, burst="20Mbit-850ms/180Mbit-150ms",
                netem="200ms RTT; independent 1% loss per direction", offer_mbps=[43.0, 47.0])


def pressure_rows(seeds=(47031, 47032, 47033), emitter="legacy-write"):
    rows = matrix_rows(seeds)
    for row in rows:
        active_seed = row["h2c_seed"] if row["direction"] == "down" else row["c2h_seed"]
        row.update(pressure_status="verified", pressure_profile="20Mbit-850ms/180Mbit-150ms",
                   pressure_sender=emitter, _matrix_pressure_profile=pressure_config(),
                   pressure_seed=active_seed, pressure_c2h_seed=row["c2h_seed"],
                   pressure_h2c_seed=row["h2c_seed"], pressure_queue_rate_mbps="150",
                   pressure_fifo_limit_packets="86", pressure_scheduled_frames="29062",
                   pressure_accepted_frames="29062", pressure_missed_deadline_frames="0",
                   pressure_offered_frames="28987", pressure_received_frames="20895",
                   pressure_offered_mbps="43.886", pressure_gross_wire_headroom_mbps="106.114",
                   pressure_max_burst_offer_mbps="180.1", pressure_min_burst_offer_mbps="179.8",
                   pressure_burst_windows_over_line="7", pressure_probe_burst_events="5",
                   pressure_sender_ready_lead_ms="100", pressure_probe_ready_lead_ms="90",
                   pressure_start_skew_ms="4.8", pressure_end_skew_ms="4.9",
                   pressure_probe_start_skew_ms="4.8", pressure_probe_end_gap_ms="195.1",
                   pressure_window_start_ns="1000000000", pressure_window_end_ns="9000000000",
                   pressure_fifo_packets_delta="58000", pressure_fifo_drops_delta="1000",
                   pressure_queues_drained="True", pressure_sample_max_gap_ms="210",
                   pressure_c2h_sample_max_gap_ms="205", pressure_h2c_sample_max_gap_ms="210",
                   pressure_c2h_events="60000", pressure_h2c_events="12000",
                   pressure_c2h_netem_events="60000", pressure_c2h_netem_random_drops="600",
                   pressure_h2c_netem_events="12000", pressure_h2c_netem_random_drops="120",
                   netem_drained="True", ping_40_population_p95_ms="210.0")
    return rows


class MatrixQualificationTests(unittest.TestCase):
    def test_exact_boundaries_and_misses(self):
        results, problems = gate.assess(matrix_rows())
        self.assertFalse(problems)
        self.assertTrue(all(row["verdict"] == "PASS" for row in results))
        self.assertTrue(all(row["ping_missed_pct"] == "2.500" and row["ping_received"] == "39" for row in results))

    def test_one_seed_screen_exposes_rows_without_qualifying(self):
        results, problems = gate.assess(matrix_rows([47031]))
        self.assertEqual(len(results), 18)
        self.assertTrue(all(row["verdict"] == "PASS" for row in results))
        self.assertEqual(len(problems), 9)

    def test_missing_direction_or_mismatched_reverse_seed_fails(self):
        for rows in (matrix_rows()[1:], [trial(h2c_seed="147032"), trial(direction="down")]):
            results, problems = gate.assess(rows)
            self.assertTrue(problems)
            self.assertTrue(any("missing direction" in row["reason"] or "unmatched" in row["reason"]
                                for row in results))

    def test_timeout_direct_substitute_inconsistent_rate_and_under_threshold(self):
        for fields, reason in [
            (dict(status="timeout"), "timeout"),
            (dict(phase="transfer", bytes="10000"), "transfer"),
            (dict(sha256=""), "receipt"),
            (dict(ingress="direct"), "SOCKS"),
            (dict(bytes="49999999"), "50 Mbps"),
            (dict(mbps="55"), "elapsed"),
            (dict(ping_p95_ms="220.001"), "220 ms"),
            (dict(ping_p95_ms="nan"), "ping"),
            (dict(streams="2"), "one stream"),
        ]:
            with self.subTest(fields=fields):
                rows = matrix_rows()
                rows[0].update(fields)
                results, problems = gate.assess(rows)
                self.assertTrue(problems)
                self.assertIn(reason, next(row for row in results if row["verdict"] == "FAIL")["reason"])

    def test_does_not_replace_a_failed_pair_or_count_duplicate_attempts(self):
        rows = matrix_rows()
        results, problems = gate.assess(rows + [dict(rows[0], status="timeout")])
        self.assertTrue(problems)
        self.assertTrue(any("duplicate" in row["reason"] and "timeout" in row["reason"] for row in results))
        results, problems = gate.assess(rows + [trial(seed=47034, status="timeout"), trial(direction="down", seed=47034)])
        self.assertTrue(problems)

    def test_rejects_mixed_binaries_even_with_same_source_revision(self):
        rows = matrix_rows()
        rows[0]["fixture_sha256"] = "d" * 64
        _, problems = gate.assess(rows)
        self.assertIn("combined rows mix multiple fixture builds", problems)

    def test_rejects_missing_build_identity(self):
        rows = matrix_rows()
        rows[0]["fixture_sha256"] = ""
        results, problems = gate.assess(rows)
        self.assertTrue(problems)
        self.assertTrue(any("missing or invalid fixture" in row["reason"] for row in results))

    def test_requires_full_eight_second_window_and_all_forty_attempts(self):
        for fields, reason in [
            (dict(send_window_s=""), "send window"),
            (dict(send_window_s="1"), "send window"),
            (dict(bytes="6250000", seconds="1.000000"), "elapsed"),
            (dict(ping_sent="39", ping_received="39", ping_missed_pct="0"), "40"),
            (dict(ping_sent="41", ping_received="41", ping_missed_pct="0"), "40"),
            (dict(streams=""), "one stream"),
            (dict(lab_arm=""), "lab arm"),
        ]:
            with self.subTest(fields=fields):
                self.assertIn(reason, " ".join(gate.row_reasons(trial(**fields))))
        row = trial()
        del row["send_window_s"]
        self.assertIn("send window", " ".join(gate.row_reasons(row)))
        del row["streams"]
        self.assertIn("one stream", " ".join(gate.row_reasons(row)))

    def test_receipt_rate_uses_actual_drain_elapsed_and_runner_rounding(self):
        self.assertEqual(gate.row_reasons(trial(bytes="53125000", seconds="8.500000")), [])
        self.assertIn("match verified", " ".join(gate.row_reasons(
            trial(bytes="53125000", seconds="8.500000", mbps="53.125"))))
        # A printed 50.000 does not move unrounded goodput above the gate.
        self.assertIn("below 50", " ".join(gate.row_reasons(trial(bytes="49999999"))))
        self.assertTrue(gate.row_reasons(trial(mbps="50.001")))

    def test_raw_runner_summary_reads_the_fixture_digest_from_its_manifest(self):
        with TemporaryDirectory() as output:
            path = Path(output) / "summary.tsv"
            row = trial(attempt="1", artifact="raw/matrix-case.0001")
            row.pop("fixture_sha256")
            row.pop("streams")

            def write(raw):
                with path.open("w") as stream:
                    writer = csv.DictWriter(stream, raw, dialect="excel-tab")
                    writer.writeheader()
                    writer.writerow(raw)

            manifest = path.with_name("matrix-config.json")
            config = dict(revision="a" * 40, bundle_sums="c" * 64 + "  socks-tun-fixture\n",
                          send_window_s=8, profiles={"both": [100, 1]})
            manifest.write_text(json.dumps(config))
            write(row)
            read, = gate.read_summary(path)
            self.assertEqual(read["fixture_sha256"], "c" * 64)
            self.assertFalse(gate.row_reasons(read))
            for overrides, reason in [
                (dict(revision="e" * 40), "revision"), (dict(send_window_s=1), "send window"),
                (dict(send_window_s=None), "send window"), (dict(profiles={"both": [100, 0]}), "profile"),
                (dict(profiles={"both": [100, True]}), "profile"), (dict(profiles={}), "profile"),
                (dict(bundle_sums=config["bundle_sums"] * 2), "ambiguous fixture digest"),
            ]:
                manifest.write_text(json.dumps(config | overrides))
                with self.subTest(overrides=overrides), self.assertRaisesRegex(ValueError, reason):
                    gate.read_summary(path)
            manifest.write_text(json.dumps(config))
            for overrides, reason in [
                (dict(streams=""), "one stream"), (dict(artifact=""), "one stream"),
                (dict(send_window_s=""), "send window"), (dict(send_window_s="1"), "send window"),
            ]:
                write(row | overrides)
                self.assertIn(reason, " ".join(gate.row_reasons(gate.read_summary(path)[0])))
            row.pop("send_window_s")
            write(row)
            with self.assertRaisesRegex(ValueError, "send_window_s"):
                gate.read_summary(path)

    def test_checked_in_native_repeat_cohort_passes_only_its_three_pairs(self):
        rows = gate.read_summary(Path(__file__).parent / "native-stock-repeat-8s.tsv")
        results, problems = gate.assess(rows)
        self.assertEqual(len(results), 6)
        self.assertTrue(all(row["verdict"] == "PASS" for row in results))
        self.assertEqual(len(problems), 8)
        self.assertFalse(any("awg-native" in issue for issue in problems))

    def test_mixed_arms_still_fail(self):
        rows = matrix_rows()
        rows[0]["lab_arm"] = "origin-bbr"
        _, problems = gate.assess(rows)
        self.assertIn("awg-ext-tcp: combined rows mix multiple lab arms", problems)

    def test_checked_in_reference_preserves_the_native_latency_failures(self):
        here = Path(__file__).parent
        baseline = gate.read_summary(here / "exact-matrix.tsv")
        extra = gate.read_summary(here / "native-reference-additions.tsv")
        self.assertEqual((len(baseline), len(extra)), (72, 4))
        results, problems = gate.assess(baseline + extra)
        native = [row for row in results if row["mode"] == "awg-native"]
        self.assertEqual(len(native), 6)
        self.assertEqual({(row["c2h_seed"], row["direction"]) for row in native if row["verdict"] == "PASS"},
                         {("47031", "down"), ("47031", "up"), ("47032", "down")})
        self.assertTrue(any("awg-native: 1 passing matched seed pairs, 2 failed" in issue for issue in problems))

    def test_only_combined_profile_is_consumed_from_tsv(self):
        rows = matrix_rows()
        out = StringIO()
        writer = csv.DictWriter(out, list(rows[0]), delimiter="\t")
        writer.writeheader()
        writer.writerows(rows + [trial(profile="loss", status="timeout")])
        out.seek(0)
        joined, problems = gate.assess(gate.read_tsv(out))
        self.assertFalse(problems)
        self.assertEqual(len(joined), len(rows))

    def test_require_pressure_accepts_a_synthetic_three_seed_cohort(self):
        results, problems = gate.assess(pressure_rows(), require_pressure=True)
        self.assertFalse(problems)
        self.assertEqual(len(results), 54)
        self.assertTrue(all(row["verdict"] == "PASS" for row in results))

    def test_require_pressure_uses_population_p95_and_rejects_mixed_emitters(self):
        rows = pressure_rows()
        rows[0]["ping_p95_ms"] = "100"
        rows[0]["ping_40_population_p95_ms"] = "221"
        results, problems = gate.assess(rows, require_pressure=True)
        self.assertTrue(problems)
        self.assertIn("loaded ping p95 above 220 ms", results[0]["reason"])
        rows = pressure_rows()
        rows[0]["pressure_sender"] = "linux-sendmmsg-msg-dontwait"
        _, problems = gate.assess(rows, require_pressure=True)
        self.assertTrue(any("mix multiple pressure emitters" in issue for issue in problems))

    def test_require_pressure_accepts_38_reply_rank_38_population_p95(self):
        rows = pressure_rows()
        rows[0].update(ping_received="38", ping_missed_pct="5.000", ping_40_population_p95_ms="220")
        rows[0]["ping_p95_ms"] = ""
        results, problems = gate.assess(rows, require_pressure=True)
        self.assertFalse(problems)
        self.assertEqual(results[0]["verdict"], "PASS")
        rows[0]["ping_40_population_p95_ms"] = "220.001"
        results, problems = gate.assess(rows, require_pressure=True)
        self.assertTrue(problems)
        self.assertIn("loaded ping p95 above 220 ms", results[0]["reason"])

    def test_require_pressure_allows_coherent_nonzero_sender_misses(self):
        rows = pressure_rows()
        rows[0].update(pressure_accepted_frames="28725", pressure_missed_deadline_frames="337",
                       pressure_offered_frames="28650", pressure_received_frames="20800",
                       pressure_offered_mbps="43.376", pressure_gross_wire_headroom_mbps="106.624")
        results, problems = gate.assess(rows, require_pressure=True)
        self.assertFalse(problems)
        self.assertEqual(results[0]["verdict"], "PASS")

    def test_require_pressure_rejects_missing_overlap_shaping_and_bad_seed_evidence(self):
        mutations = [
            ({"pressure_status": "not-requested"}, "verified in-transfer queue-pressure"),
            ({"pressure_fifo_drops_delta": "0"}, "in-window bottleneck FIFO drops"),
            ({"pressure_window_end_ns": "8999999999"}, "exact 8-second sender window"),
            ({"pressure_profile": "20Mbit/20Mbit"}, "pressure profile"),
            ({"pressure_missed_deadline_frames": "1", "pressure_scheduled_frames": "29062",
              "pressure_accepted_frames": "29062"}, "missed pressure frames"),
            ({"pressure_h2c_seed": "999"}, "seed/event accounting"),
            ({"pressure_h2c_netem_events": "0"}, "independent seeded netem"),
            ({"pressure_queues_drained": "False"}, "drain"),
        ]
        for update, expected in mutations:
            with self.subTest(update=update):
                rows = pressure_rows()
                rows[0].update(update)
                results, problems = gate.assess(rows, require_pressure=True)
                self.assertTrue(problems)
                self.assertIn(expected, results[0]["reason"])

    def test_t252_is_a_real_pressure_pass_but_speed_and_full_population_negative_control(self):
        root = Path(__file__).parent / "testdata" / "t252-pressure"
        for emitter in ("legacy", "sendmmsg"):
            with self.subTest(emitter=emitter):
                path = root / emitter / "summary.tsv"
                provenance = (root / emitter / "PROVENANCE").read_text()
                self.assertIn("matrix_source_revision=5648d5e8735d3f7dcf9d74a74d21d555821a5430", provenance)
                self.assertIn("production_revision=de769cf082b5be5c19f4d1a0c6c404a75205870f", provenance)
                rows = gate.read_summary(path, require_pressure=True)
                self.assertEqual({row["_matrix_pressure_sender"] for row in rows},
                                 {"legacy-write" if emitter == "legacy" else "linux-sendmmsg-msg-dontwait"})
                results, problems = gate.assess(rows, require_pressure=True)
                self.assertTrue(problems)
                self.assertTrue(all("verified goodput below 50 Mbps" in row["reason"] for row in results))
                self.assertTrue(all("pressure workload" not in row["reason"] for row in results))
                self.assertTrue(all(row["pressure_missed_deadline_frames"] == "0" for row in results))
                self.assertTrue(any("timeout-censored" in row["reason"] for row in results))

    def test_require_pressure_loads_and_pins_manifest_emitter_and_profile(self):
        root = Path(__file__).parent / "testdata" / "t252-pressure" / "legacy"
        rows = gate.read_summary(root / "summary.tsv", require_pressure=True)
        self.assertEqual({row["_matrix_pressure_sender"] for row in rows}, {"legacy-write"})
        self.assertTrue(all(row["_matrix_pressure_profile"] == gate.PRESSURE_PROFILE for row in rows))
        with TemporaryDirectory() as output:
            path = Path(output) / "summary.tsv"
            with (root / "summary.tsv").open(newline="") as source:
                raw_rows = list(csv.DictReader(source, delimiter="\t"))
            for row in raw_rows:
                row["fixture_sha256"] = "ac5c6d1463587bbb3872043b1d436c5f99379eaa3c86715105d4ee791665513f"
            with path.open("w", newline="") as destination:
                writer = csv.DictWriter(destination, list(raw_rows[0]), delimiter="\t")
                writer.writeheader()
                writer.writerows(raw_rows)
            with self.assertRaisesRegex(FileNotFoundError, "matrix-config.json"):
                gate.read_summary(path, require_pressure=True)
            config = json.loads((root / "matrix-config.json").read_text())
            config["bundle_sums"] = config["bundle_sums"].replace(
                "ac5c6d1463587bbb3872043b1d436c5f99379eaa3c86715105d4ee791665513f", "0" * 64)
            path.with_name("matrix-config.json").write_text(json.dumps(config))
            with self.assertRaisesRegex(ValueError, "fixture digest"):
                gate.read_summary(path, require_pressure=True)

    def test_pressure_cli_reports_full_population_p95_without_changing_legacy_columns(self):
        summary = Path(__file__).parent / "testdata" / "t252-pressure" / "legacy" / "summary.tsv"
        script = Path(__file__).with_name("matrix_qualify.py")

        def invoke(*args):
            completed = subprocess.run([sys.executable, str(script), *args, str(summary)],
                                       capture_output=True, text=True, check=False)
            data_lines = [line for line in completed.stdout.splitlines() if not line.startswith("#")]
            rows = list(csv.DictReader(StringIO("\n".join(data_lines)), delimiter="\t"))
            return completed, data_lines[0].split("\t"), rows

        strict, strict_header, strict_rows = invoke("--require-pressure")
        self.assertEqual(strict.returncode, 1)
        self.assertEqual(tuple(strict_header), gate.PRESSURE_COLUMNS)
        self.assertNotIn("ping_p95_ms", strict_header)
        down = next(row for row in strict_rows if row["direction"] == "down")
        up = next(row for row in strict_rows if row["direction"] == "up")
        self.assertEqual(down["ping_40_population_p95_ms"], "207.500266")
        self.assertEqual(up["ping_40_population_p95_ms"], "")
        self.assertIn("timeout-censored", up["reason"])

        legacy, legacy_header, legacy_rows = invoke()
        self.assertEqual(legacy.returncode, 1)
        self.assertEqual(tuple(legacy_header), gate.COLUMNS)
        self.assertNotIn("ping_40_population_p95_ms", legacy_header)
        legacy_up = next(row for row in legacy_rows if row["direction"] == "up")
        self.assertEqual(legacy_up["ping_p95_ms"], "206.871964")
