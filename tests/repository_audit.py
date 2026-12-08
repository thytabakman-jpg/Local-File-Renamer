#!/usr/bin/env python3
"""Run the canonical Personal-Tools analyzers over an exact tracked inventory.

Structural declarations and static references are not proof of runtime behavior.
Unreviewed files remain OPEN; no generated report authorizes filesystem changes.
"""
import argparse
import collections
import dataclasses
import json
from pathlib import Path, PurePosixPath
import subprocess
import sys

parser = argparse.ArgumentParser()
parser.add_argument("--tools", required=True, type=Path)
parser.add_argument("--output", required=True, type=Path)
args = parser.parse_args()
sys.path.insert(0, str(args.tools.resolve() / "Tools"))
import architect
import show_me_the_math as smtm

def git(*command):
    return subprocess.check_output(["git", *command], text=True).strip()

basis = git("rev-parse", "HEAD")
files = git("ls-files", "-z").rstrip("\0").split("\0")
parents = {".": None}
for path in files:
    p = PurePosixPath(path)
    for part in (p, *p.parents):
        key = str(part)
        if key != ".":
            parents[key] = str(part.parent)

# Explicit source-level judgments; other files are inventoried, not certified.
reviewed = {
    ".": ("Repository boundary", "RETAIN", "Tracked Go desktop product, UI, installer and internal packages."),
    "app": ("Application orchestration", "INVESTIGATE", "Single main package shares state across many feature modules; dependency and mutation boundaries need runtime review."),
    "internal": ("Reusable pure and platform-independent packages", "RETAIN", "Go internal package boundary limits imports from outside this module."),
    "internal/semantic": ("Pure semantic ranking and review", "RETAIN", "No application state or filesystem access in ranking and review policy."),
    "internal/semantic/profile.go": ("Rank admitted vectors", "RETAIN", "Unit norm admission and bounded dot products; duplicate file identity excluded."),
    "internal/semantic/review.go": ("Abstain or propose from ranked evidence", "RETAIN", "Reject invalid policies, score ranges and folder aliases before review."),
    "app/sorting.go": ("Lexical folder evidence and candidate generation", "RETAIN", "Profile sample membership now controls query subtraction; lexical ranking remains a heuristic."),
    "app/folder_arbitration.go": ("Bridge lexical and semantic evidence", "RETAIN", "Delegates review to internal semantic package."),
    "app/filesystem_guards.go": ("Path containment and guarded file reads", "INVESTIGATE", "Containment and link checks present; concurrent filesystem changes need native integration tests."),
    "app/semantic_sort.go": ("Bounded semantic proposal orchestration", "INVESTIGATE", "Reference challenge and current evidence checks present; calibration not established."),
    "app/embedding.go": ("Embedding transport and normalization", "RETAIN", "Pinned checksum, finite vectors and 384 dimensions."),
    "app/embedding_store.go": ("Run-scoped embedding persistence", "RETAIN", "Protocol/model/input identity and normalization on read/write."),
    "app/semantic_evidence.go": ("Evidence admission and representative sampling", "RETAIN", "Current run fingerprint and explicit sample identity."),
    "Documentation": ("Product documentation", "RETAIN", "Documentation folder exists; assess individual placement and links."),
    "GitHub Migration Integration v1.md": ("Migration integration design", "INVESTIGATE", "Root-level design document may belong in Documentation; compatibility and references need review."),
    "README.md": ("Product entry and navigation", "RETAIN", "Repository root is appropriate for the public entry point."),
    "app/ui": ("Embedded interface assets", "RETAIN", "UI resources remain with the application that embeds them."),
    "installer": ("Installation executable", "RETAIN", "Separate executable package."),
    "launcher": ("Launch executable", "RETAIN", "Separate executable package."),
    "packaging": ("Bundled distribution components", "RETAIN", "Migration archive is an input to release packaging."),
    "tests": ("External UI checks", "RETAIN", "UI tests are separate from Go package tests."),
}
reviews = {}
for path, (job, disposition, evidence) in reviewed.items():
    if path in parents:
        reviews[path] = architect.HierarchyReview(
            basis, job, disposition, evidence, None if path == "." else
            (True if disposition == "RETAIN" else None))
hierarchy = architect.audit_hierarchy(basis=basis, parents=parents,
    reviews=reviews, inventory_complete=True)

sources = {}
for path in files:
    if Path(path).suffix.lower() in {".py", ".md", ".go", ".js", ".cjs", ".html", ".css", ".sh", ".yml", ".mod"}:
        sources[path] = Path(path).read_text(encoding="utf-8")
relationships = architect.static_source_relationships(sources)

# Explicit operational obligations per major surface. The actual tool reports
# structural declarations only. Runtime evidence is deliberately not inferred.
domains = {
    "hierarchy": ["inventory", "parent_alignment", "link_integrity"],
    "placement": ["lexical_evidence", "semantic_evidence", "abstention", "calibration"],
    "naming": ["evidence", "versioning", "conflicts", "extension_preservation"],
    "filesystem": ["containment", "identity", "approval", "atomicity", "undo"],
    "model": ["normalization", "resource_limits", "cache_identity", "privacy"],
    "application": ["scan", "review", "apply", "recovery", "concurrency"],
    "interface": ["operation_state", "user_confirmation", "errors", "accessibility"],
    "integration": ["migration", "bridge", "installer", "updates", "release"],
}
math = {}
for domain, symbols in domains.items():
    package = {
        "object_id": "Local-File-Renamer:" + domain,
        "kind": smtm.TOOL,
        "signature": domain + ": admitted inputs -> reviewed outcome or explicit failure",
        "definitions": {domain: {"dependencies": symbols}},
        "load_bearing_symbols": [domain],
        "runtime_primitives": {},
        "obligations": {k: {"status": "OPEN"} for k in smtm.KIND_REQUIREMENTS[smtm.TOOL]},
        "protected_behavior": ["no unapproved destructive operation", "preserve source data"],
        "equivalence_tests": ["runtime and regression evidence required"],
        "realizer": {"kind": "GO_APPLICATION"},
        "environment_contract": {"target": "native Windows and Go toolchain"},
    }
    math[domain] = smtm.show_me_the_math(package, {"providers": {}, "self_file_present": False})

report = {
    "basis": basis,
    "tracked_files": len(files),
    "hierarchy_nodes": len(parents),
    "file_types": dict(collections.Counter(Path(p).suffix or "(none)" for p in files)),
    "text_source_lines": sum(len(s.splitlines()) for s in sources.values()),
    "hierarchy": hierarchy,
    "static_relationships": relationships,
    "mathematics": math,
    "limitations": ["Architect static source relationship extraction supports Python imports and Markdown links, not Go or JavaScript call graphs.",
        "Unreviewed units, native Windows behavior and real model calibration remain open.",
        "This report is structural evidence, not a certification."],
}
args.output.write_text(json.dumps(report, indent=2, default=lambda obj: dataclasses.asdict(obj) if dataclasses.is_dataclass(obj) else str(obj)), encoding="utf-8")
print(json.dumps({"basis": basis, "tracked_files": len(files), "hierarchy": hierarchy["coverage"], "architect_status": hierarchy["status"], "math": {k:v["status"] for k,v in math.items()}}, indent=2))
