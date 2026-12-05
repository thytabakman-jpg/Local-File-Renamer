"""Narrow File Sorter adapter for the pinned GitHub Migrator v3.2 engine.

The application supplies paths to private workspaces and a structured command.
There is no shell command argument, local-repository mode, or credential export.
The migrator's own journal, verification and publication gates remain authoritative.
"""
import json, os, re, sys, tempfile, shutil, subprocess
from pathlib import Path

payload = json.load(sys.stdin)
command = payload["command"]
workspace = Path(payload["workspace"]).resolve()
root = Path(payload["jobs"]).resolve()
sys.path.insert(0, os.path.join(str(Path(payload["archive"]).resolve()), "GitHub Migrator"))
job = None
sys.path.insert(0, str(workspace))
from github_link_audit import audit, check_destination, check_source

def atomic(name, value):
    fd, tmp = tempfile.mkstemp(dir=workspace, prefix=".event-")
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as out:
            json.dump(value, out, ensure_ascii=True)
            out.flush()
            os.fsync(out.fileno())
        os.replace(tmp, workspace / name)
    finally:
        if os.path.exists(tmp):
            os.unlink(tmp)

def note(message):
    atomic("progress.json", {"job": job.name if job else "", "message": str(message)})
    if command["action"] in ("prepare", "resume", "resolve") and (workspace / "pause").exists():
        from migrator.domain import Cancelled
        raise Cancelled("Preparation paused at a safe checkpoint")

def created(path):
    global job
    job = Path(path)
    atomic("progress.json", {"job": job.name, "message": "Saved preparation job created"})

def saved_job():
    key = command.get("job", "")
    if not re.fullmatch(r"[0-9a-f]{32}", key):
        raise ValueError("Invalid saved job ID")
    p = root / key
    if not p.is_dir() or p.is_symlink() or p.resolve().parent != root:
        raise ValueError("Saved job is unavailable")
    return p

def link_report(job):
    from migrator import journal
    from migrator.git_io import Reader
    plan, token = journal.read_plan(job)
    source = Reader(job / "source.git")
    destination = Reader(job / "destination.git")
    try:
        report = audit(source.tree(plan["source_tip"]), destination.tree(plan["candidate"]),
                       plan["mapping"], source.blob, plan["request"]["disposition"])
        report["approval"] = token
        return report
    finally:
        source.close()
        destination.close()

def backup_copies(job, approval):
    """Retain verified copies outside the job without replacing unrelated files."""
    from migrator import journal, repository
    plan, token = journal.read_plan(job)
    if token != approval:
        raise ValueError("Backup copies require the approved plan digest")
    parent = root.parent.parent / "Migration Backups"
    parent.mkdir(mode=0o700, exist_ok=True)
    if parent.is_symlink() or parent.resolve().parent != root.parent.parent.resolve():
        raise ValueError("Backup directory is not in the application data directory")
    target = parent / job.name
    target.mkdir(mode=0o700, exist_ok=True)
    if target.is_symlink() or target.resolve().parent != parent.resolve():
        raise ValueError("Invalid backup job directory")
    records = {}
    for role in ("source", "destination"):
        evidence = repository.verify_archive(job, plan["archives"][role], plan[role+"_snapshot"], role)
        name = repository.archive_name(role)
        output = target / name
        if not output.exists():
            fd, temporary = tempfile.mkstemp(dir=target, prefix=".backup-")
            try:
                with os.fdopen(fd, "wb") as out, (job / name).open("rb") as src:
                    shutil.copyfileobj(src, out, 1024*1024)
                    out.flush()
                    os.fsync(out.fileno())
                if repository._sha256(temporary) != evidence["sha256"]:
                    raise ValueError("Backup copy verification failed")
                try:
                    os.link(temporary, output)
                except FileExistsError:
                    pass
            finally:
                Path(temporary).unlink(missing_ok=True)
        if output.is_symlink() or not output.is_file() or output.stat().st_size != evidence["bytes"] or repository._sha256(output) != evidence["sha256"]:
            raise ValueError("Saved backup differs from the approved archive; leave it untouched and inspect backup location")
        records[role] = {"file": name, "bytes": evidence["bytes"], "sha256": evidence["sha256"]}
    return {"directory": str(target), "verified": True, "scope": "additional local copy, not an independent disk or cloud backup", "archives": records}

def need_authorization():
    if command.get("authorized") is not True:
        raise ValueError("Explicit authorization required")

try:
    if sys.version_info < (3, 10):
        raise RuntimeError("Python 3.10 or newer is required")
    from migrator import migration
    from migrator.domain import Request, path
    from migrator.repository import endpoint
    action = command["action"]
    if action == "probe":
        env = {k:v for k,v in os.environ.items() if k not in ("GH_TOKEN","GITHUB_TOKEN","GH_DEBUG")}
        gh = shutil.which("gh")
        authenticated = bool(gh and subprocess.run(
            [gh,"auth","status","--hostname","github.com"], env=env,
            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, check=False, timeout=20
        ).returncode == 0)
        result = {"engine_version":"3.2","python_version":sys.version.split()[0],
                  "git_found":bool(shutil.which("git")),"gh_found":bool(gh),"github_authenticated":authenticated}
    elif action == "browse":
        note("Reading source files from GitHub")
        source = endpoint(command["source"])
        base = path(command.get("source_base", ""), True)
        paths = migration.list_source(source, command.get("source_branch") or "main", False)
        prefix = base + "/" if base else ""
        found = set()
        for item in paths:
            if not item.startswith(prefix):
                continue
            rel = item[len(prefix):]
            if not rel:
                continue
            found.add(rel)
            parts = rel.split("/")
            found.update("/".join(parts[:i]) for i in range(1,len(parts)))
        result = {"files": sorted(found), "browse_source":command["source"], "browse_branch":command.get("source_branch") or "main", "browse_base":command.get("source_base", "")}
    elif action == "prepare":
        need_authorization()
        req = Request(command["source"], command["destination"],
                      command.get("source_branch") or "main",
                      command.get("destination_branch") or "main",
                      command.get("source_base", ""), command.get("destination_base", ""),
                      tuple(command.get("selections", [])), command.get("disposition") or "retain",
                      False, command.get("allow_history_index") is True,
                      command.get("history_mode") or "native", command.get("expected_count",0),
                      command.get("omit_readme_history",True) is True)
        job, preview = migration.prepare(req, root, note, created)
        result = {"preview": preview, "status": migration.status(job), "link_audit": link_report(job)}
    elif action in ("inspect","resume","resolve","publish","finalize"):
        job = saved_job()
        if action == "inspect":
            info = migration.inspect_job(job)
            result = {"preview": info["preview"], "status": info["status"]}
            if info["preview"] is not None:
                result["link_audit"] = link_report(job)
        elif action in ("resume","resolve"):
            need_authorization()
            job, preview = migration.resume_prepare(job, note,
                command.get("key") if action=="resolve" else None,
                command.get("choice") if action=="resolve" else None)
            result = {"preview": preview, "status": migration.status(job), "link_audit": link_report(job)}
        elif action == "publish":
            need_authorization()
            report = link_report(job)
            check_destination(report)
            note("Verifying recovery bundle copies outside the migration job")
            backups = backup_copies(job, command["approval"])
            result = migration.publish(job, command["approval"], note)
            result["link_audit"] = report
            result["backup_copies"] = backups
            result.pop("job",None)
            result["preview"] = migration.get_plan(job)
            result["status"] = migration.status(job)
        else:
            need_authorization()
            if command.get("history_confirmed") is not True:
                raise ValueError("Confirm history access separately before source disposition")
            report = link_report(job)
            check_destination(report)
            check_source(report)
            note("Verifying recovery bundle copies before source disposition")
            backups = backup_copies(job, command["approval"])
            result = migration.finalize(job, command["approval"], True, note)
            result["link_audit"] = report
            result["backup_copies"] = backups
            result.pop("job",None)
            result["preview"] = migration.get_plan(job)
            result["status"] = migration.status(job)
    else:
        raise ValueError("Unsupported GitHub migration action")
    atomic("result.json", {"result":result,"job":job.name if job else ""})
except Exception as exc:
    result = {}
    if job:
        try:
            from migrator import migration
            result["status"] = migration.status(job)
            if (job / "plan.json").exists():
                result["preview"] = migration.get_plan(job)
                result["link_audit"] = link_report(job)
        except Exception:
            pass
    # Engine errors redact Git credentials; suppress absolute private job paths
    # and any credential-like strings in additional wrapper diagnostics.
    message = str(exc).split("\nLocal job:")[0]
    message = re.sub(r"https://[^/\s@]+@", "https://[redacted]@", message)
    message = re.sub(r"(gh[pousr]_[A-Za-z0-9_]+|github_pat_[A-Za-z0-9_]+)", "[redacted]", message)
    atomic("result.json", {"result":result,"error":message,"job":job.name if job else ""})
    sys.exit(2)
