#!/usr/bin/env python3
"""Read-only, offline ChatGPT Library duplicate review for Local File Renamer.

No network access, account credentials, model invocations, or file deletion.
Inputs are private connector metadata and authorized materialization receipts.
"""
from __future__ import annotations

import argparse
from collections import defaultdict
import hashlib
import json
import os
from pathlib import Path
import stat
import sys

SCHEMA = "local-file-renamer/library-duplicate-review/v1"
PROTECTED = {"deep_research_report", "site", "dil"}
CHUNK = 1024 * 1024


def load_json(path):
    with open(path, encoding="utf-8") as source:
        return json.load(source)


def save_json(path, obj):
    # Never overwrite a source file, an existing receipt, or an earlier plan.
    with open(path, "x", encoding="utf-8") as target:
        json.dump(obj, target, ensure_ascii=False, indent=2, sort_keys=True)
        target.write("\n")


def nonempty(value):
    return isinstance(value, str) and bool(value.strip())


def eligible(item):
    if item.get("kind") != "file":
        return "not_file"
    if item.get("is_shared") or item.get("shared_with_me"):
        return "shared"
    if item.get("library_artifact_type") in PROTECTED:
        return "protected"
    provider = item.get("file_provider")
    if provider not in (None, "native") or item.get("surface") not in (None, "library"):
        return "provider"
    if not nonempty(item.get("library_file_id")) or not item["library_file_id"].startswith(("libfile_", "libfile-")):
        return "no_native_identity"
    if not all(nonempty(item.get(k)) for k in ("file_id", "name", "path")):
        return "incomplete_identity"
    size = item.get("size_bytes")
    if type(size) is not int or size < 0:
        return "unknown_size"
    if item.get("state") not in (None, "active", "ready", "available"):
        return "nonactive"
    return None


def identity(item):
    return {k: item.get(k) for k in ("library_file_id", "file_id", "version_id", "name", "path", "size_bytes")}


def build_plan(pages, max_files=None, max_bytes=None, allow_partial=False):
    if not pages:
        raise ValueError("Supply at least one native Library list response")
    if max_files is not None and max_files < 0 or max_bytes is not None and max_bytes < 0:
        raise ValueError("Budgets must be nonnegative")
    inventory, excluded = {}, defaultdict(int)
    seen_native = {}
    for i, page in enumerate(pages):
        if not isinstance(page, dict):
            raise ValueError("Expected native connector response object")
        page = page.get("structuredContent", page)
        if page.get("surface") != "library" or not isinstance(page.get("items"), list):
            raise ValueError("Expected native Library list metadata")
        if i < len(pages) - 1 and not page.get("next_cursor"):
            raise ValueError("Pagination ended before the last supplied page")
        if i == len(pages) - 1 and page.get("next_cursor") and not allow_partial:
            raise ValueError("Inventory incomplete; supply all pages or use --allow-partial")
        for item in page["items"]:
            if not isinstance(item, dict):
                raise ValueError("Inventory item is not an object")
            lid = item.get("library_file_id")
            if nonempty(lid):
                if lid in seen_native and seen_native[lid] != item:
                    raise ValueError("Conflicting state for the same Library identity; refresh inventory")
                if lid in seen_native:
                    continue
                seen_native[lid] = item
            reason = eligible(item)
            if reason:
                excluded[reason] += 1
                continue
            inventory[lid] = identity(item)

    by_size = defaultdict(list)
    for item in inventory.values():
        by_size[item["size_bytes"]].append(item)
    groups = []
    candidate_count = candidate_bytes = selected_count = selected_bytes = 0
    for size, members in sorted(by_size.items()):
        if len(members) < 2:
            continue
        members.sort(key=lambda item: item["library_file_id"])
        count, total = len(members), size * len(members)
        candidate_count += count
        candidate_bytes += total
        selected = ((max_files is None or selected_count + count <= max_files)
                    and (max_bytes is None or selected_bytes + total <= max_bytes))
        if selected:
            selected_count += count
            selected_bytes += total
        groups.append({"size_bytes": size, "selected": selected, "members": members})

    return {
        "schema": SCHEMA, "kind": "candidate_plan", "partial_inventory": bool(page.get("next_cursor")),
        "summary": {"eligible_files": len(inventory), "excluded": dict(excluded),
                    "unique_size_files": len(inventory) - candidate_count,
                    "same_size_groups": len(groups), "candidate_files": candidate_count,
                    "candidate_bytes": candidate_bytes, "selected_files": selected_count,
                    "selected_bytes": selected_bytes, "deferred_files": candidate_count - selected_count},
        "groups": groups,
    }


def stamp(info):
    return (info.st_dev, info.st_ino, info.st_size, info.st_mtime_ns, info.st_ctime_ns)


def safe_file(root, raw):
    path = Path(raw)
    if not path.is_absolute():
        path = root / path
    # Reject path traversal and every symlink or Windows reparse component.
    if ".." in path.parts:
        raise ValueError("Parent traversal is not allowed")
    path = Path(os.path.abspath(path))
    try:
        relative = path.relative_to(root)
    except ValueError:
        raise ValueError("Materialization must be inside the private staging root") from None
    p = root
    for part in relative.parts:
        p /= part
        info = p.lstat()
        if stat.S_ISLNK(info.st_mode) or getattr(info, "st_file_attributes", 0) & 0x400:
            raise ValueError("Link or reparse point is not an admitted materialization")
    info = path.lstat()
    if not stat.S_ISREG(info.st_mode):
        raise ValueError("Expected a regular materialized file")
    return path, info


def open_checked(path, before):
    flags = os.O_RDONLY | getattr(os, "O_BINARY", 0) | getattr(os, "O_NOFOLLOW", 0)
    fd = os.open(path, flags)
    stream = os.fdopen(fd, "rb")
    try:
        info = os.fstat(stream.fileno())
        if not stat.S_ISREG(info.st_mode) or stamp(info) != stamp(before):
            raise ValueError("File changed before read")
        return stream
    except BaseException:
        stream.close()
        raise


def unchanged(path, stream, before):
    if stamp(os.fstat(stream.fileno())) != stamp(before) or stamp(path.lstat()) != stamp(before):
        raise ValueError("File changed during read")


def digest_file(path, before):
    digest = hashlib.sha256()
    count = 0
    with open_checked(path, before) as stream:
        while chunk := stream.read(CHUNK):
            count += len(chunk)
            if count > before.st_size:
                raise ValueError("File grew during read")
            digest.update(chunk)
        unchanged(path, stream, before)
    if count != before.st_size:
        raise ValueError("File changed size during read")
    return digest.hexdigest()


def byte_equal(left, right):
    lp, ls = left
    rp, rs = right
    equal = True
    with open_checked(lp, ls) as a, open_checked(rp, rs) as b:
        while True:
            x, y = a.read(CHUNK), b.read(CHUNK)
            if x != y:
                equal = False
                break
            if not x:
                break
        unchanged(lp, a, ls)
        unchanged(rp, b, rs)
    return equal


def verify_plan(plan, receipts, staging_root):
    if plan.get("schema") != SCHEMA or plan.get("kind") != "candidate_plan":
        raise ValueError("Expected a Library candidate plan")
    if not isinstance(receipts, list):
        raise ValueError("Expected a private array of authorized transfer receipts")
    root = Path(staging_root).absolute()
    if root.resolve(strict=True) != root or not root.is_dir():
        raise ValueError("Choose an existing private staging directory without links")
    # One receipt per pinned Library identity. Local paths must not alias.
    by_id = {}
    for receipt in receipts:
        lid = receipt.get("library_file_id")
        if not nonempty(lid) or lid in by_id:
            raise ValueError("Missing or repeated receipt identity")
        by_id[lid] = receipt
    selected = {}
    for group in plan["groups"]:
        if not group["selected"]:
            continue
        for item in group["members"]:
            lid = item["library_file_id"]
            if lid in selected or item["size_bytes"] != group["size_bytes"]:
                raise ValueError("Inconsistent candidate plan")
            selected[lid] = item
    if set(by_id) - set(selected):
        raise ValueError("Receipt references an unselected identity")

    matched, failures, seen_paths, seen_objects = defaultdict(list), [], {}, {}
    aliases = set()
    for lid, item in selected.items():
        receipt = by_id.get(lid)
        if receipt is None:
            failures.append({"library_file_id": lid, "reason": "not_materialized"})
            continue
        try:
            if receipt.get("file_id") != item["file_id"] or receipt.get("version_id") != item["version_id"]:
                raise ValueError("Backing file or version does not match pinned inventory")
            if not nonempty(receipt.get("workspace_path")):
                raise ValueError("Missing verified materialized path")
            path, before = safe_file(root, receipt["workspace_path"])
            if before.st_size != item["size_bytes"]:
                raise ValueError("File size does not match pinned inventory")
            key = os.path.normcase(str(path))
            object_key = (before.st_dev, before.st_ino)
            if key in seen_paths or object_key in seen_objects:
                aliases.update(x for x in (lid, seen_paths.get(key), seen_objects.get(object_key)) if x)
                raise ValueError("Two Library records reference the same staged filesystem object")
            seen_paths[key] = lid
            seen_objects[object_key] = lid
            digest = digest_file(path, before)
            matched[(before.st_size, digest)].append((item, path, before))
        except (OSError, ValueError) as exc:
            failures.append({"library_file_id": lid, "reason": str(exc)})

    # Exclude both sides of any alias: neither identity has independent staged evidence.
    for key, rows in matched.items():
        matched[key] = [row for row in rows if row[0]["library_file_id"] not in aliases]
    already_failed = {f["library_file_id"] for f in failures}
    failures.extend({"library_file_id": lid, "reason": "aliased materialization"}
                    for lid in sorted(aliases - already_failed))
    verified, compare_failures = [], []
    for (size, sha), rows in sorted(matched.items()):
        if len(rows) < 2:
            continue
        first = rows[0]
        try:
            if not all(byte_equal(first[1:], other[1:]) for other in rows[1:]):
                raise ValueError("Byte comparison disagreed with SHA-256")
        except (OSError, ValueError) as exc:
            compare_failures.append({"library_file_ids": [r[0]["library_file_id"] for r in rows], "reason": str(exc)})
            continue
        verified.append({"size_bytes": size, "sha256": sha, "members": [r[0] for r in rows],
                         "disposition": "review_only", "keeper": None,
                         "required_before_trash": ["confirm_current_identity_and_version", "choose_keeper",
                                                   "check_project_and_reference_dependencies", "confirm_recovery",
                                                   "explicit_approval_of_exact_selection"]})
    return {"schema": SCHEMA, "kind": "verification_report", "partial_inventory": plan["partial_inventory"],
            "summary": {"selected_files": len(selected), "hashed_files": sum(map(len, matched.values())),
                        "verified_groups": len(verified), "possible_redundant_files": sum(len(g["members"])-1 for g in verified),
                        "possible_redundant_bytes": sum(g["size_bytes"]*(len(g["members"])-1) for g in verified),
                        "failed_or_missing": len(failures), "comparison_failures": len(compare_failures),
                        "complete_selected_scope": not failures and not compare_failures,
                        "deletions": 0},
            "groups": verified, "failures": failures, "comparison_failures": compare_failures,
            "authorization": "none; report is evidence, not a deletion plan"}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    subs = parser.add_subparsers(dest="command", required=True)
    p = subs.add_parser("plan", help="Group native Library metadata by exact size")
    p.add_argument("--inventory", nargs="+", required=True, type=Path)
    p.add_argument("--output", required=True, type=Path)
    p.add_argument("--max-files", type=int)
    p.add_argument("--max-bytes", type=int)
    p.add_argument("--allow-partial", action="store_true")
    v = subs.add_parser("verify", help="Hash and byte-compare authorized staged copies")
    v.add_argument("--plan", required=True, type=Path)
    v.add_argument("--receipts", required=True, type=Path)
    v.add_argument("--staging-root", required=True, type=Path)
    v.add_argument("--output", required=True, type=Path)
    args = parser.parse_args(argv)
    try:
        if args.command == "plan":
            result = build_plan([load_json(p) for p in args.inventory], args.max_files, args.max_bytes, args.allow_partial)
        else:
            result = verify_plan(load_json(args.plan), load_json(args.receipts), args.staging_root)
        save_json(args.output, result)
    except (OSError, ValueError, KeyError, TypeError) as exc:
        print(f"Stopped: {exc}", file=sys.stderr)
        return 1
    # Only a compact summary on stdout; private IDs, paths and hashes remain in the output file.
    print(json.dumps(result["summary"], sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
