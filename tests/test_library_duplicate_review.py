import importlib.util
import os
from pathlib import Path
import tempfile
import unittest

MODULE = Path(__file__).resolve().parents[1] / "tools" / "library_duplicate_review.py"
spec = importlib.util.spec_from_file_location("library_duplicate_review", MODULE)
review = importlib.util.module_from_spec(spec)
spec.loader.exec_module(review)


def item(n, size, name=None, **fields):
    return dict(kind="file", library_file_id=f"libfile_{n}", file_id=f"file_{n}", version_id=None,
                name=name or f"{n}.txt", path=f"/{name or f'{n}.txt'}", size_bytes=size) | fields


def page(*items, cursor=None):
    return {"surface": "library", "items": list(items), "next_cursor": cursor}


class LibraryReviewTests(unittest.TestCase):
    def test_metadata_excludes_protected_and_unique_and_ignores_name(self):
        plan = review.build_plan([page(item(1, 3, "a.txt"), item(2, 3, "totally different.md"),
                                      item(3, 8), item(4, 3, library_artifact_type="site"),
                                      item(5, 3, is_shared=True), item(6, None))])
        self.assertEqual(plan["summary"]["candidate_files"], 2)
        self.assertEqual(plan["summary"]["unique_size_files"], 1)
        self.assertEqual(plan["summary"]["selected_bytes"], 6)
        self.assertEqual(plan["summary"]["excluded"], {"protected": 1, "shared": 1, "unknown_size": 1})

    def test_whole_groups_budget_and_pagination(self):
        rows = [item(1, 3), item(2, 3), item(3, 10), item(4, 10)]
        plan = review.build_plan([page(*rows[:2], cursor="opaque"), page(*rows[2:])], max_files=2)
        self.assertEqual(plan["summary"]["deferred_files"], 2)
        self.assertEqual([g["selected"] for g in plan["groups"]], [True, False])
        with self.assertRaises(ValueError):
            review.build_plan([page(*rows, cursor="next")])
        self.assertTrue(review.build_plan([page(*rows, cursor="next")], allow_partial=True)["partial_inventory"])

    def test_identity_conflict_fails_closed(self):
        with self.assertRaises(ValueError):
            review.build_plan([page(item(1, 2), item(1, 3))])
        with self.assertRaises(ValueError):
            review.build_plan([page(item(1, 2))], max_bytes=-1)

    def fixture(self, directory, blobs):
        rows, receipts = [], []
        for n, blob in enumerate(blobs):
            row = item(n, len(blob), version_id=f"v{n}")
            rows.append(row)
            path = directory / f"{n}.txt"
            path.write_bytes(blob)
            receipts.append({"library_file_id": row["library_file_id"], "file_id": row["file_id"],
                             "version_id": row["version_id"], "workspace_path": str(path)})
        return review.build_plan([page(*rows)]), receipts

    def test_hash_and_byte_comparison_read_only(self):
        with tempfile.TemporaryDirectory() as root:
            directory = Path(root).resolve()
            blobs = [b"abc", b"abc", b"xyz", b"unique"]
            plan, receipts = self.fixture(directory, blobs)
            report = review.verify_plan(plan, receipts[:3], directory)
            self.assertEqual(report["summary"]["verified_groups"], 1)
            self.assertEqual(report["summary"]["possible_redundant_files"], 1)
            self.assertTrue(report["summary"]["complete_selected_scope"])
            self.assertIsNone(report["groups"][0]["keeper"])
            self.assertEqual(report["summary"]["deletions"], 0)
            self.assertEqual([p.read_bytes() for p in sorted(directory.iterdir())], blobs)

    def test_missing_stale_and_changed_receipts(self):
        with tempfile.TemporaryDirectory() as root:
            directory = Path(root).resolve()
            plan, receipts = self.fixture(directory, [b"abc", b"abc", b"abc"])
            receipts[0]["version_id"] = "stale"
            (directory / "1.txt").write_bytes(b"longer")
            report = review.verify_plan(plan, receipts[:2], directory)
            self.assertEqual(report["summary"]["failed_or_missing"], 3)
            self.assertFalse(report["groups"])
            self.assertFalse(report["summary"]["complete_selected_scope"])

    def test_alias_excludes_both_records(self):
        with tempfile.TemporaryDirectory() as root:
            directory = Path(root).resolve()
            plan, receipts = self.fixture(directory, [b"abc", b"abc", b"abc"])
            receipts[1]["workspace_path"] = receipts[0]["workspace_path"]
            report = review.verify_plan(plan, receipts, directory)
            self.assertEqual(report["summary"]["failed_or_missing"], 2)
            self.assertFalse(report["groups"])

    def test_outside_root_rejected(self):
        with tempfile.TemporaryDirectory() as root, tempfile.TemporaryDirectory() as outside:
            directory = Path(root).resolve()
            plan, receipts = self.fixture(directory, [b"x", b"x"])
            foreign = Path(outside) / "other.txt"
            foreign.write_bytes(b"x")
            receipts[1]["workspace_path"] = str(foreign)
            report = review.verify_plan(plan, receipts, directory)
            self.assertEqual(report["summary"]["failed_or_missing"], 1)
            self.assertFalse(report["groups"])

    def test_symlink_rejected(self):
        with tempfile.TemporaryDirectory() as root:
            directory = Path(root).resolve()
            plan, receipts = self.fixture(directory, [b"x", b"x"])
            alias = directory / "alias.txt"
            try:
                alias.symlink_to(directory / "0.txt")
            except OSError:
                self.skipTest("Symlinks not available")
            receipts[1]["workspace_path"] = str(alias)
            report = review.verify_plan(plan, receipts, directory)
            self.assertEqual(report["summary"]["failed_or_missing"], 1)
            self.assertFalse(report["groups"])

    def test_save_does_not_overwrite(self):
        with tempfile.TemporaryDirectory() as root:
            path = Path(root) / "plan.json"
            review.save_json(path, {"first": True})
            with self.assertRaises(FileExistsError):
                review.save_json(path, {"second": True})
            self.assertEqual(review.load_json(path), {"first": True})


if __name__ == "__main__":
    unittest.main()
