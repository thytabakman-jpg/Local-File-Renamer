"""Read-only relocation audit. No Git writes, no implicit link rewrites.

Admitted references: simple Markdown inline links/images, reference definitions,
and quoted HTML href/src. Targets are repository-relative files. Exact unchanged
target bytes preserve any existing anchor semantics; anchor existence itself
and arbitrary Markdown/HTML syntax are not certified.
"""
import posixpath
import re
from urllib.parse import unquote, urlsplit, quote

INLINE = re.compile(r'!?\[[^\]\n]*\]\(\s*(?:<([^>\n]+)>|([^\s()]+))(?:\s+["\x27][^"\x27\n]*["\x27])?\s*\)')
DEFINITION = re.compile(r'^\s{0,3}\[[^\]\n]+\]:\s*(?:<([^>\n]+)>|([^\s]+))', re.M)
HTML = re.compile(r'\b(?:href|src)\s*=\s*(["\x27])([^"\x27]+)\1', re.I)
FENCE = re.compile(r'^\s{0,3}(\x60{3,}|~{3,})')
CODE = re.compile(r'(\x60+)[^\n]*?\1')
MD = (".md", ".markdown", ".mdown")

def references(body):
    fence = None
    for number, line in enumerate(body.splitlines(), 1):
        marker = FENCE.match(line)
        if marker:
            token = marker.group(1)
            if fence is None:
                fence = token
            elif token[0] == fence[0] and len(token) >= len(fence):
                fence = None
            continue
        if fence or line.startswith(("    ", "\t")):
            continue
        line = CODE.sub("", line)
        found = []
        for pattern in (INLINE, DEFINITION):
            for match in pattern.finditer(line):
                found.append((match.start(), match.group(1) or match.group(2)))
        for match in HTML.finditer(line):
            found.append((match.start(), match.group(2)))
        for _, target in sorted(set(found)):
            yield number, target

def relative_target(path, raw):
    try:
        url = urlsplit(raw)
        if url.scheme or url.netloc or raw.startswith("/"):
            return "external", None
        rel = unquote(url.path, errors="strict")
        if "\\" in rel or "\x00" in rel:
            return "unsupported", None
        target = posixpath.normpath(posixpath.join(posixpath.dirname(path), rel)) if rel else path
        if target in ("", ".", "..") or target.startswith("../"):
            return "outside", None
        return "relative", target
    except (ValueError, UnicodeError):
        return "unsupported", None

def audit(source, candidate, mapping, source_blob, disposition):
    """Compare known source-relative file identities with the candidate tree.

    source/candidate are complete pinned Git trees (mode, type, object id).
    Source dispositions that retire originals are checked independently.
    An external URL or unresolved baseline link is not silently certified.
    """
    result = {"coverage": "simple relative file references; anchors not independently validated; external, directory and complex links not certified",
              "documents": 0, "references": 0, "preserved": 0,
              "destination_issues": [], "source_issues": [],
              "baseline_unresolved": [], "uncovered": []}
    for path, entry in sorted(source.items()):
        if not path.lower().endswith(MD):
            continue
        if entry[0] not in ("100644", "100755") or entry[1] != "blob":
            result["uncovered"].append({"path": path, "reason": "not a regular Markdown file"})
            continue
        try:
            body = source_blob(entry[2]).decode("utf-8-sig", errors="strict")
        except UnicodeError:
            result["uncovered"].append({"path": path, "reason": "non-UTF-8 Markdown"})
            continue
        result["documents"] += 1
        moved = path in mapping
        for line, raw in references(body):
            result["references"] += 1
            kind, target = relative_target(path, raw)
            row = {"path": path, "line": line, "reference": raw}
            if kind != "relative":
                if moved and kind != "external":
                    result["uncovered"].append(dict(row, reason=kind))
                continue
            if target not in source:
                if moved:
                    result["baseline_unresolved"].append(dict(row, target=target))
                continue
            if moved:
                expected = mapping.get(target)
                actual_kind, actual = relative_target(mapping[path], raw)
                if expected is None:
                    result["destination_issues"].append(dict(row, target=target, reason="target remains in source repository"))
                elif actual_kind != "relative" or actual != expected or candidate.get(expected) != source[target]:
                    replacement = quote(posixpath.relpath(expected, posixpath.dirname(mapping[path]) or "."), safe="/")
                    url = urlsplit(raw)
                    if url.query:
                        replacement += "?" + url.query
                    if url.fragment:
                        replacement += "#" + url.fragment
                    result["destination_issues"].append(dict(row, target=target, expected=expected, actual=actual, replacement=replacement, reason="relocated target identity not preserved"))
                else:
                    result["preserved"] += 1
            elif target in mapping and disposition != "retain":
                result["source_issues"].append(dict(row, target=target, destination=mapping[target], reason="remaining source document references a retired or replaced file"))
    return result

def check_destination(report):
    if report["destination_issues"]:
        raise ValueError("Relocation changes known relative links. Inspect link_audit.destination_issues; repair or revise the selection before publication.")

def check_source(report):
    if report["source_issues"]:
        raise ValueError("Source cutover would retire referenced files. Inspect link_audit.source_issues; repair inbound references before source disposition.")
