import importlib.util
import json
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location("audit", Path(__file__).with_name("audit-modules.py"))
audit = importlib.util.module_from_spec(spec)
spec.loader.exec_module(audit)


class AuditTests(unittest.TestCase):
    def test_replacements_and_local_patches(self):
        graph = [{"Path": "root", "Main": True},
                 {"Path": "original", "Version": "v1.0.0", "Replace": {"Path": "fixed", "Version": "v1.1.0"}},
                 {"Path": "patched", "Version": "v2.0.0", "Replace": {"Path": "./local"}}]
        queries = audit.module_queries("\n".join(map(json.dumps, graph)))
        self.assertEqual([(q["package"]["name"], q["version"]) for q in queries],
                         [("fixed", "v1.1.0"), ("patched", "v2.0.0")])

    def test_pagination_cannot_hide_a_finding(self):
        query = {"package": {"name": "module", "ecosystem": "Go"}, "version": "v1.0.0"}
        def request(queries):
            if "page_token" not in queries[0]:
                return {"results": [{"next_page_token": "second"}]}
            return {"results": [{"vulns": [{"id": "GO-example"}]}]}
        self.assertEqual(audit.audit([query], request), [("module", "v1.0.0", "GO-example")])

    def test_incomplete_response_and_empty_graph_fail(self):
        with self.assertRaises(ValueError):
            audit.audit([{}], lambda _: {"results": []})
        with self.assertRaises(ValueError):
            audit.module_queries("")


if __name__ == "__main__":
    unittest.main()
