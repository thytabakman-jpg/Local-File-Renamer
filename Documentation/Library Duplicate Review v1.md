# Library Duplicate Review

This offline companion to Local File Renamer extends the existing Duplicate Scanner workflow to **native ChatGPT Library metadata**. The application already reviews local Windows folders. Library records are a different authority: never feed their remote identifiers into a Windows Recycle Bin transaction. This companion does not change the Windows application, installer, MCP schema or update version. It requires Python 3.10+ and only the standard library.

## Cost-first workflow

1. In an authorized ChatGPT session, use the official Library connector to list the native Library recursively. Keep complete paginated list responses in a private workspace in order. Do not commit these files, filenames, IDs, receipts or downloaded documents to GitHub. No model needs to read document contents.
2. Run the metadata plan. Files with different exact byte sizes cannot be identical. Only the eligible same-size buckets enter the candidate plan; filenames and dates never exclude a byte-equal copy. Sites, protected research reports, shared items, DIL artifacts, non-native records, unconfirmed sizes and missing identities are excluded. Use `--max-files` and/or `--max-bytes` to limit each batch. A size bucket is selected in full or deferred in full. Start from a complete inventory with the current file IDs. A partial inventory is explicitly marked and is not a full-library result.
3. Materialize selected members through the authorized official Library connector and its documented download helper, not scraped browser endpoints or credentials. Preserve the entire original list response and its selection indexes when using that helper. Pin each selected file by its current library identity and backing file identity. Stage each identity independently in the private workspace; if canonical paths collide, materialize those records into separate private directories. Never overwrite an earlier staged candidate. Record only successful materializations in a private receipt array, carrying the exact verified identity and path. Never fabricate a receipt from a filename, size, URL, or listing alone.
4. Run verification. The tool streams SHA-256 and compares bytes for matching digest groups. It checks pinned identity, file size, stable filesystem stamps, and independent non-link paths inside the private staging root. Missing, aliased, changed, unsafe or stale materializations remain unresolved. Different names may be exact copies. Different hashes do not imply semantic obsolescence.
5. Review the report's groups and select a keeper using current project ownership and references, not simply the latest name. Verify again against live identities, dependencies and recovery; confirm the exact selection before performing any remote Library Trash operation through its official connector. The tool never automatically selects a keeper or deletes files. Deletion of a Library record can remove it from projects using that record even if the bytes are identical elsewhere. A verified match is evidence of bytes, not a dependency or ownership decision.

### Commands

Run from the repository root, with private file paths outside the checkout:

```sh
python tools/library_duplicate_review.py plan --inventory "/private/page1.json" "/private/page2.json" --max-files 100 --max-bytes 104857600 --output "/private/Library Candidate Plan v1.json"

python tools/library_duplicate_review.py verify --plan "/private/Library Candidate Plan v1.json" --receipts "/private/Library Materialization Receipts v1.json" --staging-root "/private/staged" --output "/private/Library Verification Report v1.json"
```

On Windows, substitute normal absolute private paths, for example `C:\\Private\\Library`. The plan accepts a native list response or a wrapper containing its `structuredContent`, and expects pages in pagination order. A capped or unfinished inventory requires `--allow-partial`; missing pagination linkage cannot be independently reconstructed from response objects.

The receipt array has one entry per successfully transferred **selected** record. For example (fictional identifiers, not usable Library references):

```json
[
  {
    "library_file_id": "libfile_example",
    "file_id": "file_example",
    "version_id": null,
    "workspace_path": "/private/staged/example/document.pdf"
  }
]
```

The calling connector integration assembles this normalized receipt from the exact list identity and verified transfer receipt; use a null version only when the native record carries null. A receipt is trusted input from the authorized materialization process, not independent proof of remote provenance. The script cannot independently query Library, prove whether a record has since changed, establish project references, or verify that all pagination was completed beyond the reported cursor. Recheck live state before applying any change.

Outputs retain stable Library and backing file IDs for review; stdout returns only aggregate counts. Outputs must be fresh filenames; the tool does not overwrite prior plans or reports. No network access, AI, GitHub Actions execution, browser extension, or remote mutation is performed. The existing Windows Duplicate Scanner remains the correct route for an explicitly selected local folder.

## Local regression checks

```sh
python -m unittest discover -s tests -p "test_library_duplicate_review.py" -v
```

The tests use disposable synthetic files, distinct identities, metadata conflicts, same-sized different bytes, stale backing versions, out-of-scope paths, symlinks, aliasing, incomplete pages and output collisions. Local fixture success is not a live Library transfer, installed Windows qualification or deletion authorization.
