"""Compare the private SDK flow workload against a reviewed CI log."""
import json
import re
from pathlib import Path
from statistics import median

BASELINE = Path(__file__).with_name("native_flow_baseline.json")
HEIGHTS = list(range(109, 120))
FIELDS = ("height", "rows", "accounts", "samples", "ns_per_op", "bytes_per_op",
          "allocs_per_op", "archive_us")
LINE = re.compile(r"\bFLOW_PERF " + " ".join(k + r"=([0-9]{1,15})" for k in FIELDS) + r"\s*$")
# Shared runners and a single fsync sample per height make timing noisy.
# Report regressions without treating wall time as a release criterion.
LIMITS = {"ns_per_op": 30, "bytes_per_op": 15, "allocs_per_op": 15, "archive_us": 100}


def validate(rows):
    if not isinstance(rows, list) or len(rows) != len(HEIGHTS):
        raise ValueError("incomplete flow measurement series")
    for height, row in zip(HEIGHTS, rows):
        if (not isinstance(row, dict) or set(row) != set(FIELDS)
                or any(type(x) is not int or x <= 0 for x in row.values())
                or row["height"] != height or row["rows"] > 256):
            raise ValueError(f"invalid flow measurement at H{height}")
    return rows


def parse(log):
    rows = []
    for line in log.splitlines():
        if "FLOW_PERF " not in line:
            continue
        match = LINE.search(line)
        if not match:
            raise ValueError("malformed flow measurement")
        rows.append(dict(zip(FIELDS, map(int, match.groups()))))
    return validate(rows)


def compare(log, revision, baseline=None):
    if baseline is None:
        baseline = json.loads(BASELINE.read_text(encoding="utf-8"))
    old = validate(baseline["rows"])
    rows = parse(log)
    if any((a["rows"], a["accounts"]) != (b["rows"], b["accounts"])
           for a, b in zip(old, rows)):
        raise ValueError("flow workload changed; review the baseline before comparing")
    metrics = {}
    warnings = []
    for field, limit in LIMITS.items():
        changes = [100 * (b[field] - a[field]) / a[field] for a, b in zip(old, rows)]
        typical = median(changes)
        worst = max(changes)
        height = HEIGHTS[changes.index(worst)]
        metrics[field] = dict(median_change_pct=round(typical, 2), limit_pct=limit,
                              worst_change_pct=round(worst, 2), worst_height=height,
                              mean=round(sum(r[field] for r in rows) / len(rows), 2))
        if typical > limit:
            warnings.append(f"{field} median +{typical:.1f}% exceeds {limit}%")
        elif field == "archive_us" and worst > limit and rows[changes.index(worst)][field] >= 2000:
            warnings.append(f"archive_us H{height} +{worst:.1f}% exceeds {limit}% and reached 2 ms")
        elif worst > 2 * limit:
            warnings.append(f"{field} H{height} +{worst:.1f}% exceeds {2*limit}%")
    return dict(schema="inpinity.native-flow.performance", revision=revision,
                baseline_revision=baseline["revision"], baseline_job=baseline["job"],
                transfers=sum(r["rows"] for r in rows), metrics=metrics, warnings=warnings,
                rows=rows, production_authorized=False)


def publish(report, summary=None):
    print(json.dumps(report, sort_keys=True), flush=True)
    for warning in report["warnings"]:
        print(f"::warning title=Native flow performance::{warning}", flush=True)
    if summary:
        with open(summary, "a", encoding="utf-8") as out:
            print("### Native flow performance\n", file=out)
            print(f'{len(report["rows"])} blocks, {report["transfers"]} sends. '
                  f'Baseline job {report["baseline_job"]}. Changes compare matched heights.\n', file=out)
            print("| Metric | Mean | Median change | Largest change | Height |", file=out)
            print("|---|---:|---:|---:|---:|", file=out)
            for name, row in report["metrics"].items():
                print(f'| {name} | {row["mean"]} | {row["median_change_pct"]:+.2f}% | '
                      f'{row["worst_change_pct"]:+.2f}% | {row["worst_height"]} |', file=out)
            print("\nArchive time includes reconciliation and durable storage. "
                  "Measurements are diagnostic only.", file=out)
            for warning in report["warnings"]:
                print(f"\n- {warning}", file=out)
