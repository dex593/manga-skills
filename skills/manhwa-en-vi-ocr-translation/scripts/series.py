"""Strict chapter delivery and per-series translation memory. Python 3.9+."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import sqlite3
import sys
from tempfile import NamedTemporaryFile

import text_regions
import typesetting
from check_manga_txt import IMAGE_SUFFIXES, READING_GUIDANCE, SOURCE_LANG, audit

DB = "BO_TRUYEN.sqlite3"
CHAPTER = r"(?:tap_[0-9]{2,}_)?(?:chuong_[0-9]{2,}(?:_[a-z0-9]+)*|bia_dau|phu_luc|bia_cuoi)"
KINDS = {"name", "alias", "personality", "voice", "address", "relationship",
         "term", "event", "note", "rule", "task"}
SCHEMA = """
CREATE TABLE series (id TEXT PRIMARY KEY NOT NULL);
CREATE TABLE chapters (
    id INTEGER PRIMARY KEY, chapter TEXT NOT NULL, seq INTEGER NOT NULL,
    revision INTEGER NOT NULL, lang TEXT NOT NULL, title TEXT NOT NULL, summary TEXT NOT NULL,
    digest TEXT NOT NULL, ocr_sha256 TEXT NOT NULL, translation_sha256 TEXT NOT NULL,
    saved_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, UNIQUE(chapter,revision)
);
CREATE INDEX chronological ON chapters(seq);
CREATE VIEW current_chapters AS SELECT * FROM chapters WHERE id IN
    (SELECT max(id) FROM chapters GROUP BY chapter);
CREATE TABLE pages (
    version_id INTEGER REFERENCES chapters(id), page TEXT, position INTEGER NOT NULL,
    PRIMARY KEY(version_id,page)
);
CREATE TABLE translations (
    version_id INTEGER, page TEXT, line INTEGER, source TEXT NOT NULL, vi TEXT NOT NULL,
    PRIMARY KEY(version_id,page,line), FOREIGN KEY(version_id,page) REFERENCES pages
);
CREATE TABLE facts (
    version_id INTEGER, kind TEXT NOT NULL, subject TEXT NOT NULL, other TEXT NOT NULL,
    scope TEXT NOT NULL, source TEXT NOT NULL, self_term TEXT NOT NULL, value TEXT NOT NULL,
    status TEXT NOT NULL, page TEXT NOT NULL, line INTEGER, remark TEXT NOT NULL,
    PRIMARY KEY(version_id,kind,subject,other,scope),
    FOREIGN KEY(version_id,page) REFERENCES pages,
    FOREIGN KEY(version_id,page,line) REFERENCES translations
);
CREATE INDEX by_subject ON facts(subject,kind);
PRAGMA user_version=1;
"""


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def write_json(path, value):
    with NamedTemporaryFile(dir=path.parent, delete=False, mode="w", encoding="utf-8") as temp:
        json.dump(value, temp, ensure_ascii=False, indent=2)
        temp.write("\n")
    os.replace(temp.name, path)


def load(path):
    return json.loads(path.read_text(encoding="utf-8-sig"))


def project_root(images, override=None):
    """Resolve the agent's original workspace without writing to the image folder."""
    root = (override or Path.cwd()).resolve()
    images = images.resolve(strict=True)
    require(images.is_dir(), "Expected an image directory")
    require(override or images.is_relative_to(root),
            "Images outside workspace. Verify the series and specify --root.")
    for folder in (images, *images.parents):
        if folder == root:
            break
        require(not (folder / DB).exists(), "Check existing series DB: " + str(folder))
    if override is None:
        for parent in root.parents:
            require(not (parent / DB).exists(), "Check parent series DB: " + str(parent))
        for db in root.glob("*/" + DB):
            require(db.resolve() == (root / DB).resolve(),
                    "Nested series DB found. Verify the series and specify --root: " + str(db))
    return root


def connect(root, series, action):
    require(re.fullmatch(r"[a-z0-9][a-z0-9_-]*", series), "Invalid series ID")
    db = root / DB
    new = action == "init" and not db.exists()
    if new:
        for parent in root.resolve().parents:
            require(not (parent / DB).exists(), "Series DB found in parent: " + str(parent))
        root.mkdir(parents=True, exist_ok=True)
        db.touch(exist_ok=False)
    mode = "rw" if new or action == "save" else "ro"
    conn = sqlite3.connect(db.resolve().as_uri() + "?mode=" + mode, uri=True, timeout=10)
    conn.row_factory = sqlite3.Row
    conn.execute("PRAGMA foreign_keys=ON")
    if new:
        conn.executescript("BEGIN;\n" + SCHEMA)
        conn.execute("INSERT INTO series VALUES(?)", (series,))
        conn.commit()
    require(conn.execute("PRAGMA user_version").fetchone()[0] == 1, "Unknown database version")
    require([r[0] for r in conn.execute("SELECT id FROM series")] == [series],
            "Wrong series ID. Check the series root.")
    if action == "init":
        for folder in ("OCR", "BAN_DICH", "QA/OCR", "QA/BAN_DICH"):
            (root / folder).mkdir(parents=True, exist_ok=True)
        notes = root / "GHI_CHU.md"
        if not notes.exists():
            template = Path(__file__).resolve().parents[1] / "assets/project-notes.template.md"
            notes.write_text(template.read_text(encoding="utf-8").replace("Mã bộ và đường dẫn BO_TRUYEN.sqlite3",
                             "Mã bộ `" + series + "` · [BO_TRUYEN.sqlite3](BO_TRUYEN.sqlite3)"), encoding="utf-8")
    return conn


def page_order(folder, manifest, chapter):
    names = [p.name for p in folder.iterdir() if p.is_file() and p.suffix.lower() in IMAGE_SUFFIXES]
    require(names and len({Path(n).stem for n in names}) == len(names), "Empty or ambiguous image set")
    if manifest:
        groups = load(manifest)
        require(isinstance(groups, dict) and chapter in groups, "Chapter missing from manifest")
        for key, group in groups.items():
            require(re.fullmatch(CHAPTER, key) and isinstance(group, list) and group
                    and all(isinstance(n, str) for n in group), "Invalid manifest group: " + key)
        require(sorted(n for group in groups.values() for n in group) == sorted(names),
                "Manifest must include each image filename exactly once")
        names = groups[chapter]
    else:
        def natural(name):
            stem = Path(name).stem
            return ([int(s) if s.isdigit() else s.casefold() for s in re.split(r"([0-9]+)", stem)], stem)
        names.sort(key=natural)
    return {Path(name).stem: folder / name for name in names}


def read_txt(path, mode, expected):
    data = path.read_bytes()
    text = data.decode("utf-8-sig")
    result = audit(text, mode=mode, strict=True)
    result.update(sha256=digest(data), file=path.name, mode=mode)
    errors = result["errors"]
    if result["pages"] != expected:
        errors.append({"code": "page_sequence", "expected": expected})
    blocks = text.splitlines()
    if not blocks or any(s != s.strip() for s in blocks) or any(
            (s == "" and (i == 0 or i + 1 == len(blocks) or not blocks[i+1].startswith("//trang ")))
            or (s.startswith("//trang ") and i > 0 and blocks[i-1])
            for i, s in enumerate(blocks)):
        errors.append({"code": "noncanonical_spacing"})
    if [s for s in blocks if s.startswith("//trang ")] != ["//trang " + p for p in expected]:
        errors.append({"code": "header_format"})
    if mode == "translation" and any(w["code"] == "unresolved_text" for w in result["warnings"]):
        errors.append({"code": "unresolved_translation"})
    pages = {}
    if not errors:
        for block in text.rstrip("\r\n").replace("\r\n", "\n").replace("\r", "\n").split("\n\n"):
            header, *rows = block.splitlines()
            pages[header[8:]] = rows
    return result, pages


def review_ok(path, sha):
    if not path.is_file():
        return False
    lines = path.read_text(encoding="utf-8-sig").strip().splitlines()
    return len(lines) > 2 and lines[-2:] == ["SHA-256 " + sha, "ĐẠT"]


def region_files(args):
    name = args.chapter
    return (args.root / "OCR" / (name + "_regions.json"),
            args.root / "QA/OCR" / (name + ".regions.review.json"))


def prepare_regions(args):
    paths = page_order(args.images, args.manifest, args.chapter)
    target, _ = region_files(args)
    txt = target.with_name(args.chapter + "_ocr.txt")
    result, rows = read_txt(txt, "ocr", list(paths))
    require(not result["errors"], "Fix OCR first: " + str(result["errors"][:3]))
    expected = text_regions.template(args.chapter, paths, rows, result["sha256"])
    work = args.root / "QA/_work" / args.chapter
    if args.preview:
        sha, boxes = text_regions.validate(target, expected)
        folder = work / "regions" / sha[:16]
        review = text_regions.previews(folder, paths, sha, boxes)
        output = folder / "review.template.json"
        write_json(output, review)
    else:
        # Do not replace coordinates on a rerun, even if the OCR has changed.
        output = work / "regions.template.json" if target.exists() else target
        output.parent.mkdir(parents=True, exist_ok=True)
        write_json(output, expected)
    print(output)


def check_regions(conn, args, paths, rows, result):
    target, review = region_files(args)
    state = dict(file=target.name, reviewed=False, count=0)
    result["regions"] = state
    if result["errors"]:
        return
    try:
        if not args.ocr_only and not target.exists() and not review.exists():
            snapshot = args.root / "QA/OCR" / (args.chapter + ".context.json")
            legacy = conn.execute("SELECT 1 FROM current_chapters WHERE chapter=? AND ocr_sha256=?",
                                  (args.chapter, result["sha256"])).fetchone()
            old = load(snapshot) if legacy and snapshot.is_file() else {}
            if (isinstance(old, dict) and old.get("mode") == "ocr" and old.get("series") == args.series
                    and old.get("chapter") == args.chapter and "regions_required" not in old):
                state["legacy"] = True
                result["warnings"].append({"code": "legacy_without_regions"})
                return
        expected = text_regions.template(args.chapter, paths, rows, result["sha256"])
        sha, boxes = text_regions.validate(target, expected)
        state.update(sha256=sha, count=len(boxes))
        state["reviewed"] = text_regions.review_ok(review, sha, paths, boxes)
        if not state["reviewed"]:
            result["warnings"].append({"code": "region_review_pending", "file": review.name})
    except (ValueError, OSError) as exc:
        result["errors"].append({"code": "invalid_regions", "detail": str(exc)})


def type_inputs(args, paths, sources, ocr_sha):
    expected = text_regions.template(args.chapter, paths, sources, ocr_sha)
    return text_regions.validate(region_files(args)[0], expected)


def prepare_typeset(args):
    require(args.tpl_path, "Put a .tpl at series root or use start --tpl PATH")
    paths = page_order(args.images, args.manifest, args.chapter)
    ocr, sources = read_txt(args.root/"OCR"/(args.chapter+"_ocr.txt"), "ocr", list(paths))
    require(not ocr["errors"], "Fix the OCR before typesetting")
    regions_sha, boxes = type_inputs(args, paths, sources, ocr["sha256"])
    if args.plan:
        typesetting.process(args, paths, boxes, regions_sha)
        return
    suffix = "_trans_trau_chuot.txt" if args.polished else "_trans.txt"
    report, rows = read_txt(args.root/"BAN_DICH"/(args.chapter+suffix), "translation", list(paths))
    require(not report["errors"], "Fix translation errors before typesetting")
    pairs = {page:list(zip(lines[::2], lines[1::2])) for page,lines in rows.items()}
    require(all([s[2:] for s,_ in pairs[p]] == sources[p] for p in paths), "Translation/OCR mismatch")
    typesetting.process(args, paths, boxes, regions_sha, pairs, report["sha256"], generate=True)


def check(conn, args):
    root, chapter = args.root, args.chapter
    paths = page_order(args.images, args.manifest, chapter)
    expected = list(paths)
    reports = {}
    sources, pairs = {}, {}
    for section, suffix, mode in [("OCR", "_ocr", "ocr"), ("BAN_DICH", "_trans", "translation")]:
        if args.ocr_only and section == "BAN_DICH":
            break
        if section == "BAN_DICH" and args.polished:
            suffix += "_trau_chuot"
        target = root / section / (chapter + suffix + ".txt")
        result, rows = read_txt(target, mode, expected)
        if section == "OCR":
            sources = rows
            check_regions(conn, args, paths, rows, result)
        else:
            for page, lines in rows.items():
                pairs[page] = list(zip(lines[::2], lines[1::2]))
                if [s[2:] for s, _ in pairs[page]] != sources.get(page):
                    result["errors"].append({"code": "ocr_mismatch", "page": page})
        qa = root / "QA" / section
        result["reviewed"] = not result["errors"] and review_ok(qa / (chapter + ".md"), result["sha256"])
        if section == "OCR":
            regions = result["regions"]
            result["reviewed"] = result["reviewed"] and (regions["reviewed"] or regions.get("legacy", False))
        if args.tpl_path and (args.ocr_only or section == "BAN_DICH") and not result["errors"]:
            try:
                ocr_sha = result["sha256"] if args.ocr_only else reports["OCR"]["sha256"]
                region_sha, boxes = type_inputs(args, paths, sources, ocr_sha)
                state = typesetting.process(args, paths, boxes, region_sha,
                                            None if args.ocr_only else pairs, result["sha256"])
                raw = state.pop("raw", None)
                result["typeset"] = state
                result["reviewed"] = result["reviewed"] and state["reviewed"]
                if not state["reviewed"]:
                    result["warnings"].append({"code":"typeset_review_pending"})
                elif raw and result["reviewed"] and reports["OCR"]["reviewed"]:
                    typesetting.write(root/"BAN_DICH"/(chapter+"_typeset.json"), raw)
            except (ValueError, OSError, TypeError, KeyError) as exc:
                result["reviewed"] = False
                result["errors"].append({"code":"invalid_typeset", "detail":str(exc)})
        write_json(qa / (chapter + ".json"), result)
        reports[section] = {k: result[k] for k in ("file", "page_count", "segment_count", "sha256", "reviewed")}
        if section == "OCR":
            reports[section]["regions"] = result["regions"]
        if "typeset" in result:
            reports[section]["typeset"] = result["typeset"]
        reports[section].update(errors=len(result["errors"]), warnings=len(result["warnings"]))
    total = root / "QA/tong_hop.json"
    summary = load(total) if total.exists() else {}
    require(isinstance(summary, dict), "Invalid QA/tong_hop.json")
    old = summary.get(chapter, {})
    if (args.ocr_only and old.get("OCR", {}).get("sha256") == reports["OCR"]["sha256"]
            and old["OCR"].get("regions") == reports["OCR"]["regions"] and "BAN_DICH" in old
            and old["BAN_DICH"].get("typeset", {}).get("plan_sha256")
            == reports["OCR"].get("typeset", {}).get("plan_sha256")):
        summary[chapter] = {**reports, "BAN_DICH": old["BAN_DICH"]}
    else:
        summary[chapter] = reports
    write_json(total, summary)
    print(json.dumps(reports, ensure_ascii=False))
    require(not any(x["errors"] for x in reports.values()), "Invalid output. See QA reports.")
    return reports, pairs


def timeline(conn, chapter, seq):
    require(type(seq) is int and seq > 0, "Order must be a positive integer")
    clash = conn.execute("SELECT chapter,seq,lang FROM current_chapters WHERE chapter=? OR seq=?",
                         (chapter, seq)).fetchall()
    require(all((r["chapter"], r["seq"], r["lang"]) == (chapter, seq, SOURCE_LANG) for r in clash),
            "Chapter, language or reading order conflicts with existing memory")


def context(conn, series, chapter, seq, mode):
    timeline(conn, chapter, seq)
    history = [dict(r) for r in conn.execute(
        "SELECT chapter,seq,revision,title,summary,lang,digest FROM current_chapters WHERE seq<? ORDER BY seq",
        (seq,))]
    current, pending, events = {}, {}, []
    for row in conn.execute("""
        SELECT c.chapter,c.seq,c.lang,f.* FROM current_chapters c JOIN facts f ON f.version_id=c.id
        JOIN pages p ON p.version_id=c.id AND p.page=f.page
        WHERE c.seq<? ORDER BY c.seq,p.position,coalesce(f.line,0),f.rowid
    """, (seq,)):
        item = {k: v for k, v in dict(row).items() if v not in ("", None) and k != "version_id"}
        key = tuple(row[k] for k in ("kind", "subject", "other", "scope"))
        if row["kind"] == "event":
            if history and row["chapter"] == history[-1]["chapter"]:
                events.append(item)
        elif row["status"] == "closed":
            current.pop(key, None)
            pending.pop(key, None)
        elif row["status"] == "confirmed":
            current[key] = item
            pending.pop(key, None)
        else:
            pending[key] = item
    guidance = [READING_GUIDANCE,
                "Xem quy ước và việc còn mở. Phân biệt lời kể với dữ kiện xác nhận."]
    if mode == "ocr":
        guidance.append("Chép theo nguồn. Không thay chữ trong tranh bằng tên dịch hoặc phỏng đoán.")
        guidance.append("Ghi JSON vùng chữ theo pixel ảnh gốc. Bao cả stroke và dấu. Sub-agent đo lại từng vùng.")
    else:
        guidance.append("Đối chiếu chiều xưng hô, quan hệ và giọng theo cảnh. Rà lại các câu được nhắc lại.")
    return dict(series=series, chapter=chapter, order=seq, mode=mode, lang=SOURCE_LANG,
                **({"regions_required": True} if mode == "ocr" else {}),
                actions=guidance, previous=len(history),
                history_sha256=digest(json.dumps(history, sort_keys=True).encode()),
                recent=history[-3:], last_events=events,
                rules_and_tasks=[r for r in current.values() if r["kind"] in ("rule", "task")],
                reference=[r for r in current.values() if r["kind"] not in ("rule", "task")],
                to_verify=list(pending.values()))


def lookup(conn, phrase, before):
    require(phrase.strip() and before > 0, "Specify a search phrase and positive order")
    for table, fields in (("facts", "f.*"), ("translations", "f.*"), ("chapters", "c.title,c.summary")):
        join = "" if table == "chapters" else "JOIN " + table + " f ON f.version_id=c.id"
        sql = "SELECT c.chapter,c.lang," + fields + " FROM current_chapters c " + join + " WHERE c.seq<? ORDER BY c.seq DESC"
        count = 0
        for row in conn.execute(sql, (before,)):
            if any(phrase.casefold() in str(v).casefold() for v in row):
                print(json.dumps({table: dict(row)}, ensure_ascii=False))
                count += 1
                if count == 50:
                    break


def start_or_verify(conn, args):
    mode = args.mode if args.action == "start" else ("ocr" if args.ocr_only else "translation")
    path = args.root / "QA" / ("OCR" if mode == "ocr" else "BAN_DICH") / (args.chapter + ".context.json")
    if args.action == "start":
        info = context(conn, args.series, args.chapter, args.order, mode)
        typesetting.configure(args, info)
        write_json(path, info)
        print(json.dumps(info, ensure_ascii=False, indent=2))
        return
    require(path.is_file(), "Run start for this chapter and mode before processing")
    snapshot = load(path)
    require(isinstance(snapshot, dict), "Invalid context snapshot")
    actual = context(conn, args.series, args.chapter, snapshot.get("order"), mode)
    typesetting.configure(args, actual, snapshot)
    require(snapshot == actual, "Outdated context. Run start again and review changed decisions.")
    return actual


def clean(value):
    return isinstance(value, str) and bool(value.strip()) and value == value.strip() and "\ufffd" not in value


def save(conn, args, reports, pairs, info):
    require(all(v["reviewed"] for v in reports.values()), "Both OCR and translation need matching QA approvals")
    memory = load(args.root / "QA/BAN_DICH" / (args.chapter + ".memory.json"))
    fields = {"series", "chapter", "order", "lang", "title", "summary", "facts", "translation_sha256"}
    require(isinstance(memory, dict) and set(memory) == fields, "Invalid chapter memory fields")
    require(all(memory[k] == info[k] for k in ("series", "chapter", "order", "lang"))
            and type(memory["order"]) is int, "Memory identity mismatch")
    require(clean(memory["title"]) and clean(memory["summary"]), "Missing title or summary")
    require(isinstance(memory["facts"], list), "facts must be a list")
    sha = reports["BAN_DICH"]["sha256"]
    require(memory["translation_sha256"] == sha, "Memory does not match the reviewed translation")
    fingerprint = digest(json.dumps([memory, reports["OCR"]["sha256"]], sort_keys=True).encode())
    prior = conn.execute("SELECT * FROM current_chapters WHERE chapter=?", (args.chapter,)).fetchone()
    if prior and prior["digest"] == fingerprint:
        print("Already saved, revision", prior["revision"])
        return
    require(not prior or args.replace, "Chapter already exists. Review differences before --replace")
    rev = prior["revision"] + 1 if prior else 1
    version = conn.execute("""
        INSERT INTO chapters(chapter,seq,revision,lang,title,summary,digest,ocr_sha256,translation_sha256)
        VALUES(?,?,?,?,?,?,?,?,?)""", (args.chapter, info["order"], rev, SOURCE_LANG, memory["title"],
                                      memory["summary"], fingerprint, reports["OCR"]["sha256"], sha)).lastrowid
    for position, (page, rows) in enumerate(pairs.items(), 1):
        conn.execute("INSERT INTO pages VALUES(?,?,?)", (version, page, position))
        conn.executemany("INSERT INTO translations VALUES(?,?,?,?,?)",
                         [(version, page, i, src[2:], vi) for i, (src, vi) in enumerate(rows, 1)])
    for i, fact in enumerate(memory["facts"], 1):
        message = "Invalid fact #" + str(i)
        required = {"kind", "subject", "value", "page", "status"}
        optional = {"other", "scope", "source", "self_term", "line", "remark"}
        require(isinstance(fact, dict) and required <= fact.keys() <= required | optional, message)
        require(all(clean(v) for k, v in fact.items() if k != "line"), message)
        kind, page, line = fact["kind"], fact["page"], fact.get("line")
        require(kind in KINDS and fact["status"] in ("confirmed", "tentative", "reported", "closed"), message)
        require(page in pairs and ("line" not in fact or (type(line) is int and 1 <= line <= len(pairs[page]))),
                message + " (unknown page/line)")
        if kind in ("address", "relationship"):
            require("other" in fact and fact["other"] != fact["subject"], message + " (direction)")
        if kind == "address":
            require("self_term" in fact, message + " (self_term)")
        if kind in ("name", "term", "alias"):
            require("source" in fact, message + " (source)")
        conn.execute("INSERT INTO facts VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
                     (version, kind, fact["subject"], fact.get("other", ""), fact.get("scope", ""),
                      fact.get("source", ""), fact.get("self_term", ""), fact["value"], fact["status"],
                      page, line, fact.get("remark", "")))
    return rev


def main():
    if hasattr(sys.stdout, "reconfigure"):
        sys.stdout.reconfigure(encoding="utf-8")
    parser = argparse.ArgumentParser(description=__doc__)
    actions = parser.add_subparsers(dest="action", required=True)
    resolve = actions.add_parser("root", help="Check the workspace root without creating files")
    resolve.add_argument("--images", type=Path, required=True)
    resolve.add_argument("--root", type=Path, help="Explicit series directory for a verified exception")
    for action in ("init", "start", "find", "regions", "typeset", "check", "save"):
        p = actions.add_parser(action)
        p.add_argument("root", type=Path, nargs="?", help="Series root (default: working directory)")
        p.add_argument("series", help="Stable series ID, e.g. sky-train")
        if action == "find":
            p.add_argument("phrase")
            p.add_argument("--before", type=int, required=True)
        if action in ("start", "regions", "typeset", "check", "save"):
            p.add_argument("chapter", help="e.g. chuong_01 or tap_02_chuong_01")
        if action == "start":
            p.add_argument("--tpl", type=Path, help="Photoshop TPL, defaults to the single TPL at series root")
            p.add_argument("--mode", choices=("ocr", "translation"), required=True)
            p.add_argument("--order", type=int, required=True)
        if action in ("regions", "typeset", "check", "save"):
            p.add_argument("--images", type=Path, required=True)
            p.add_argument("--manifest", type=Path)
            if action == "regions":
                p.set_defaults(ocr_only=True)
                p.add_argument("--preview", action="store_true", help="Render QA crops and a blank review form")
                continue
            p.add_argument("--polished", action="store_true")
            p.add_argument("--font-dir", type=Path, action="append", default=[])
            if action == "typeset":
                p.add_argument("--plan", action="store_true", help="Make an OCR placement template and preset catalog")
                continue
            if action == "check":
                p.add_argument("--ocr-only", action="store_true")
            else:
                p.set_defaults(ocr_only=False)
                p.add_argument("--replace", action="store_true")
    args = parser.parse_args()
    if args.action == "typeset":
        args.ocr_only = args.plan
    if args.action == "root":
        print(project_root(args.images, args.root))
        return
    if args.root is None:
        args.root = project_root(Path.cwd()) if args.action == "init" else Path.cwd()
    if hasattr(args, "chapter"):
        require(re.fullmatch(CHAPTER, args.chapter), "Invalid chapter ID")
    conn = connect(args.root, args.series, args.action)
    try:
        with conn:
            conn.execute("BEGIN IMMEDIATE" if args.action == "save" else "BEGIN")
            if args.action == "init":
                print(args.root / DB, args.series)
            elif args.action == "find":
                lookup(conn, args.phrase, args.before)
            else:
                info = start_or_verify(conn, args)
                if args.action == "regions":
                    prepare_regions(args)
                elif args.action == "typeset":
                    prepare_typeset(args)
                elif args.action != "start":
                    reports, pairs = check(conn, args)
                    if args.action == "save":
                        revision = save(conn, args, reports, pairs, info)
        if args.action == "save" and revision:
            print("Saved", args.chapter, "revision", revision)
    finally:
        conn.close()


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, sqlite3.Error, TypeError, KeyError, ImportError) as exc:
        sys.exit("series: " + str(exc))
