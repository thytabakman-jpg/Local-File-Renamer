import unittest
from github_link_audit import audit, check_destination, check_source, references

def fixture():
    content = {"a": b"[B](b.md#heading)\n", "b": b"# Heading\n", "keep": b"[A](folder/a.md)\n"}
    source = {"folder/a.md": ("100644", "blob", "a"),
              "folder/b.md": ("100644", "blob", "b"),
              "keep.md": ("100644", "blob", "keep")}
    mapping = {"folder/a.md": "Is-Ought/a.md", "folder/b.md": "Is-Ought/b.md"}
    dest = {new: source[old] for old, new in mapping.items()}
    return content, source, mapping, dest

class LinkAuditTests(unittest.TestCase):
    def test_preserves_target_and_reports_inbound(self):
        blobs, source, mapping, dest = fixture()
        report = audit(source, dest, mapping, blobs.__getitem__, "delete")
        self.assertEqual(report["preserved"], 1)
        self.assertEqual(report["destination_issues"], [])
        self.assertEqual(report["source_issues"][0]["path"], "keep.md")
        check_destination(report)
        with self.assertRaises(ValueError):
            check_source(report)

    def test_changed_target_and_repair_preview(self):
        blobs, source, mapping, dest = fixture()
        mapping["folder/b.md"] = "Is-Ought/sub/b.md"
        dest[mapping["folder/b.md"]] = dest.pop("Is-Ought/b.md")
        report = audit(source, dest, mapping, blobs.__getitem__, "retain")
        self.assertEqual(report["destination_issues"][0]["replacement"], "sub/b.md#heading")
        with self.assertRaises(ValueError):
            check_destination(report)

    def test_unselected_dependency_is_not_a_same_named_destination(self):
        blobs, source, mapping, dest = fixture()
        del mapping["folder/b.md"]
        report = audit(source, dest, mapping, blobs.__getitem__, "retain")
        self.assertEqual(len(report["destination_issues"]), 1)
        self.assertEqual(report["source_issues"], [])

    def test_parser_and_baseline_unresolved(self):
        lines = '[a](<space name.md>)\n[ref]: b.md\n<a href="c.md">C</a>\n' + chr(96)*3 + '\n[a](ignored.md)\n' + chr(96)*3
        self.assertEqual([raw for _, raw in references(lines)], ["space name.md", "b.md", "c.md"])
        blobs, source, mapping, dest = fixture()
        blobs["a"] = b"[broken](missing.md)"
        report = audit(source, dest, mapping, blobs.__getitem__, "retain")
        self.assertEqual(len(report["baseline_unresolved"]), 1)
        check_destination(report)

    def test_exact_97_file_selection(self):
        blobs, source, mapping, dest = fixture()
        for n in range(95):
            old, new = f"folder/{n}.md", f"Is-Ought/{n}.md"
            key = f"blob{n}"
            blobs[key] = b"[B](b.md#heading)"
            source[old] = dest[new] = ("100644", "blob", key)
            mapping[old] = new
        self.assertEqual(len(mapping), 97)
        report = audit(source, dest, mapping, blobs.__getitem__, "retain")
        self.assertEqual(report["preserved"], 96)
        check_destination(report)

if __name__ == "__main__":
    unittest.main()
