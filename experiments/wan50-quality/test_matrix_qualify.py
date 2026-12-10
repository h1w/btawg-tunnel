import csv
from io import StringIO
import json
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

import matrix_qualify as gate


def trial(mode="awg-ext-tcp", direction="up", seed=47031, **fields):
    return dict(dict(mode=mode, direction=direction, profile="both", revision="a" * 40,
                     fixture_sha256="c" * 64, status="ok", phase="verified", ingress="direct" if mode == "awg-native" else "socks",
                     c2h_seed=str(seed), h2c_seed=str(seed + 100000), bytes="6250000", seconds="1.000000",
                     mbps="50.000", sha256="b" * 64, ping_p95_ms="220", ping_sent="40",
                     ping_received="39", ping_missed_pct="2.500"), **fields)


def matrix_rows(seeds=(47031, 47032, 47033)):
    return [trial(mode, direction, seed) for mode in gate.MODES for seed in seeds for direction in gate.DIRECTIONS]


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
            (dict(bytes="6249999"), "50 Mbps"),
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

    def test_raw_runner_summary_reads_the_fixture_digest_from_its_manifest(self):
        with TemporaryDirectory() as output:
            path = Path(output) / "summary.tsv"
            row = trial()
            row.pop("fixture_sha256")
            with path.open("w") as stream:
                writer = csv.DictWriter(stream, row, dialect="excel-tab")
                writer.writeheader()
                writer.writerow(row)
            manifest = path.with_name("matrix-config.json")
            manifest.write_text(json.dumps(dict(revision="a" * 40, bundle_sums="c" * 64 + "  socks-tun-fixture\n")))
            self.assertEqual(gate.read_summary(path)[0]["fixture_sha256"], "c" * 64)
            manifest.write_text(json.dumps(dict(revision="e" * 40, bundle_sums="c" * 64 + "  socks-tun-fixture\n")))
            with self.assertRaisesRegex(ValueError, "revision"):
                gate.read_summary(path)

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
