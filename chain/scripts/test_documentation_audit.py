import tempfile
from pathlib import Path
import unittest

import documentation_audit as a


class DocumentationAuditTest(unittest.TestCase):
    def fixtures(self):
        docs = {}
        for path, first, last, pattern, stop in a.CATALOGS:
            if pattern == a.NUMBERED:
                content = f"{first}–{last}. grouped\n"
            elif pattern == a.HEADING:
                content = "".join(f"### {n}. idea\n" for n in range(first, last + 1))
            else:
                content = "".join(f"### {n} – idea\n" for n in range(first, last + 1))
            docs[path] = content + (stop + "\n1. later list\n" if stop else "")
        docs[a.MATRIX] = "".join(f"| {n} | test | scope | layer | path | next | — |\n" for n in range(1, 392))
        docs[a.SUPPLEMENT] += "| 392 | one |\n| 393 | two |\n"
        docs["docs/RESTART_EVIDENCE_V1.md"] += "| 394 | restart |\n"
        docs["docs/PYRAMID_PROOF_ENGINE_V1.md"] += "| 395 | draft proof |\n"
        docs["docs/GENESIS_GUARD_V1.md"] += "| 396 | guard |\n"
        docs["docs/BLOCK_SLOT_STUDY_V1.md"] += "| 397 | study |\n"
        docs["docs/CREATOR_REGISTRY_V1.md"] += "| 398 | creator spec |\n"
        docs["docs/INPI_ECONOMY_ENGINE_V1.md"] += "| 399 | economy |\n"
        docs["docs/NATIVE_TOKENFACTORY_V1.md"] += "| 400 | tokenfactory |\n"
        docs["docs/CREATOR_ASSURANCE_V1.md"] += "| 401 | creator assurance |\n"
        docs["docs/PYRAMID_TRANSPORT_INTEGRATION_V1.md"] += "| 402 | transport |\n| 403 | replay |\n| 404 | Go |\n| 405 | digest |\n| 406 | window |\n"
        docs["docs/APP_RECOVERY_V1.md"] += "".join(f"| {n} | test |\n" for n in range(407, 413))
        docs["docs/CREATOR_REGISTRY_MODEL_V1.md"] += "".join(f"| {n} | test |\n" for n in range(413, 416))
        docs["docs/CITIZEN_VALIDATOR_STUDY_V1.md"] += "".join(f"| {n} | test |\n" for n in range(416, 422))
        docs["docs/VALIDATOR_WINDOW_V1.md"] += "".join(f"| {n} | test |\n" for n in range(422, 425))
        docs["docs/VALIDATOR_PROFILE_V1.md"] += "".join(f"| {n} | test |\n" for n in range(425, 428))
        docs[a.GOVERNANCE] = "".join(f"| GOV-{n:03} | idea |\n" for n in range(1, 61))
        docs[a.SOLIDARITY] = "".join(f"| GOV-{n:03} | idea |\n" for n in range(61, 71))
        docs[a.AI_CITIZEN] = "".join(f"| AIC-{n:03} | idea |\n" for n in range(1, 73))
        docs[a.AI_MASTER] = "".join(f"| {c}{n:02} | idea |\n" for c, count in
                                    (("A", 24), ("B", 12)) for n in range(1, count + 1))
        docs[a.AI_MASTER] += "".join(f"### C{n:02} — idea\n" for n in range(1, 8))
        docs[a.AI_MASTER] += "## 6. INPINITY_META_ARCHITECT\nM01\n"
        docs[a.DECISIONS] = "".join(f"### DEC-{n:03} — draft\n" for n in range(1, 32))
        docs[a.PRODUCTION_MASTER] = "".join(f"- [ ] **{gate} — fixture**\n" for gate in a.PRODUCTION_GATES)
        docs[a.LIQUIDITY_REQUIREMENTS] = "".join(f"| L{n:02} | idea |\n" for n in range(1, 21))
        docs[a.LIQUIDITY_REQUIREMENTS] += "".join(f"- [ ] **LV{n:02} — idea**\n" for n in range(1, 50))
        docs[a.CREATOR_REQUIREMENTS] = "".join(f"| CA{n:02} idea | scope |\n" for n in range(1, 23))
        docs[a.MATRIX] += "".join(f"| CA{n:02} | idea | PROPOSED |\n" for n in range(1, 23))
        docs[a.INDEX] = ""
        docs[a.INDEX] = "".join(f"- [{p}](target)\n" for p in docs)
        return docs

    def test_task_markers(self):
        docs = {"b.md": "- [~] partial", "a.md": """- [x] complete
````sh
- [ ] example
```
- [ ] still example
````
  * [ ] open
1. [X] done
~~~
- [ ] example
~~~"""}
        self.assertEqual([(t["path"], t["line"], t["status"]) for t in a.checklist(docs)],
                         [("a.md", 1, "checked"), ("a.md", 7, "open"),
                          ("a.md", 8, "checked"), ("b.md", 1, "partial")])

    def test_original_evidence(self):
        docs = self.fixtures()
        docs[a.MATRIX] = docs[a.MATRIX].replace("—", "✓ Teilziel", 1).replace("—", "◐ Teilstand", 1)
        self.assertEqual(a.audit(docs)["original_matrix_evidence"],
                         {"milestone": 1, "partial": 1, "unmarked": 389})
        with self.assertRaises(ValueError):
            a.original_backlog(docs[a.MATRIX].replace("—", "LIVE", 1))

    def test_complete(self):
        result = a.audit(self.fixtures())
        self.assertEqual(result["problems"], [])
        self.assertEqual(result["chain_ids"], 427)
        self.assertEqual(result["ai_master_ids"], 43)
        self.assertEqual(result["governance_ids"], 70)

    def test_economic_requirements_complete_and_fenced_examples(self):
        docs = self.fixtures()
        docs[a.LIQUIDITY_REQUIREMENTS] += "\n~~~markdown\n| L99 | example |\n- [x] **LV99 — example**\n~~~\n"
        docs[a.CREATOR_REQUIREMENTS] += "\n" + "\x60"*3 + "\n| CA99 example | scope |\n" + "\x60"*3 + "\n"
        result = a.audit(docs)
        self.assertEqual(result["problems"], [])
        self.assertEqual(result["economic_requirement_inventory"],
                         {"liquidity_ids": 20, "vault_ids": 49, "creator_ids": 22,
                          "creator_matrix_ids": 22})

    def test_economic_requirements_missing_duplicate_extra(self):
        for path, suffix, last, first, extra in (
            (a.LIQUIDITY_REQUIREMENTS, " L", "L20", "L01", "L21"),
            (a.LIQUIDITY_REQUIREMENTS, " LV", "LV49", "LV01", "LV50"),
            (a.CREATOR_REQUIREMENTS, "", "CA22", "CA01", "CA23"),
            (a.MATRIX, " CA", "CA22", "CA01", "CA23"),
        ):
            for replacement, category in ((first, "duplicate"), (extra, "extra")):
                with self.subTest(path=path, suffix=suffix, category=category):
                    docs = self.fixtures()
                    docs[path] = docs[path].replace(last, replacement, 1)
                    problem = next(x for x in a.audit(docs)["problems"]
                                   if x["source"] == path + suffix)
                    self.assertEqual(problem["missing"], [last])
                    self.assertEqual(problem[category], [replacement])

    def test_economic_requirements_missing_source(self):
        docs = self.fixtures()
        del docs[a.CREATOR_REQUIREMENTS]
        problem = next(x for x in a.audit(docs)["problems"]
                       if x["source"] == a.CREATOR_REQUIREMENTS)
        self.assertEqual(len(problem["missing"]), 22)

    def test_production_gate_inventory(self):
        docs=self.fixtures()
        self.assertEqual(a.audit(docs)["production_gate_inventory"],
                         {"fundament":24,"harmonized":70,"document_checked":0,"formal_acceptance_verified":0})
        master=docs[a.PRODUCTION_MASTER]
        marked=master.replace("- [ ] **F1.1","- [x] **F1.1")
        self.assertTrue(a.production_gates(marked)[0]["document_checked"])
        self.assertFalse(a.production_gates(marked)[0]["acceptance_verified"])
        self.assertEqual(a.production_gates(master+"\n```\n- [x] **F1.1 — example**\n```\n"),a.production_gates(master))
        for bad in (master.replace("F1.1","F1.2",1),master.replace("F1.1","F7.1",1),
                    master.replace("- [ ] **F1.1","- [~] **F1.1"),master.replace("- [ ] **F1.1 — fixture**\n","")):
            with self.assertRaises(ValueError):a.production_gates(bad)
            docs[a.PRODUCTION_MASTER]=bad
            self.assertTrue(any(x["source"]==a.PRODUCTION_MASTER for x in a.audit(docs)["problems"]))

    def test_governance_missing_duplicate(self):
        docs = self.fixtures()
        docs[a.GOVERNANCE] = docs[a.GOVERNANCE].replace("GOV-060", "GOV-059")
        problem = next(x for x in a.audit(docs)["problems"] if x["source"] == a.GOVERNANCE)
        self.assertEqual(problem["missing"], ["GOV-060"])
        self.assertEqual(problem["duplicate"], ["GOV-059"])

    def test_solidarity_missing_and_overlap(self):
        docs = self.fixtures()
        docs[a.SOLIDARITY] = docs[a.SOLIDARITY].replace("GOV-070", "GOV-060")
        problem = next(x for x in a.audit(docs)["problems"] if x["source"] == a.SOLIDARITY)
        self.assertEqual(problem["missing"], ["GOV-070"])
        self.assertEqual(problem["extra"], ["GOV-060"])

    def test_unindexed_document(self):
        docs = self.fixtures()
        docs["docs/new.md"] = "# New\n"
        self.assertIn("docs/new.md", a.audit(docs)["problems"][0]["missing"])

    def test_duplicate_and_missing_ids(self):
        docs = self.fixtures()
        docs[a.MATRIX] = docs[a.MATRIX].replace("| 2 |", "| 1 |")
        problem = next(x for x in a.audit(docs)["problems"] if x["source"] == a.MATRIX)
        self.assertEqual(problem["missing"], [2])
        self.assertEqual(problem["duplicate"], [1])

    def test_grouped_ids_and_boundary(self):
        self.assertEqual(a.numeric_ids("1–3. abc\n4. xyz\nSTOP\n1. later",
                                      a.NUMBERED, "STOP"), [1, 2, 3, 4])
        with self.assertRaises(ValueError):
            a.numeric_ids("4–2. bad", a.NUMBERED)

    def test_meta_and_decisions(self):
        docs = self.fixtures()
        docs[a.AI_MASTER] = docs[a.AI_MASTER].replace("M01", "")
        docs[a.DECISIONS] = docs[a.DECISIONS].replace("DEC-031", "DEC-032")
        issues = a.audit(docs)["problems"]
        self.assertEqual(len(issues), 2)
        self.assertIn("DEC-031", issues[1]["missing"])

    def test_dash_variants(self):
        for dash in ("-", "–", "—"):
            with self.subTest(dash=dash):
                docs = self.fixtures()
                for path in (a.AI_MASTER, a.DECISIONS):
                    docs[path] = docs[path].replace("—", dash)
                self.assertEqual(a.audit(docs)["problems"], [])

    def test_manifest(self):
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp)
            (path / "x.md").write_text("# A\n", encoding="utf-8")
            docs, manifest = a.read_markdown(path, ["x.md"])
            self.assertEqual(docs["x.md"], "# A\n")
            self.assertEqual(manifest[0]["headings"], 1)
            self.assertEqual(len(manifest[0]["sha256"]), 64)


if __name__ == "__main__":
    unittest.main()
