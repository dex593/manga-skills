"""Exercise the public CLI, with isolated series and fictitious inputs."""
import hashlib
import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile

from PIL import Image

from check_manga_txt import SOURCE_LANG


def main():
    with tempfile.TemporaryDirectory() as directory:
        root = Path(directory) / "Bộ thử"
        images = root / "chapter 1"
        images.mkdir(parents=True)
        for n in ("001.jpg", "002.png"):
            Image.new("RGB", (96, 80), "white").save(images / n)
        script = Path(__file__).resolve().with_name("series.py")

        def cli(*args, cwd=root, fail=False):
            cmd = [sys.executable, "-B", str(script), *map(str, args)]
            result = subprocess.run(cmd, cwd=cwd, capture_output=True, encoding="utf-8", errors="replace")
            assert (result.returncode != 0) == fail, (cmd, result.stdout, result.stderr)
            return result.stderr if fail else result.stdout

        assert Path(cli("root", "--images", images.name).strip()) == root.resolve()
        assert Path(cli("root", "--images", images, "--root", root, cwd=root.parent).strip()) == root.resolve()
        cli("root", "--images", "missing", fail=True)
        cli("root", "--images", root.parent, fail=True)
        old = images / "BO_TRUYEN.sqlite3"
        old.touch()
        cli("root", "--images", images, fail=True)
        cli("init", "sora", fail=True)
        assert not (root / "BO_TRUYEN.sqlite3").exists()
        old.unlink()
        assert {p.name for p in root.iterdir()} == {images.name}

        def run(action, *params, fail=False, series="sora"):
            return cli(action, root, series, *params, fail=fail)

        def start(ch, order, mode="translation", **opts):
            out = run("start", ch, "--mode", mode, "--order", order, **opts)
            return json.loads(out) if out and not opts.get("fail") else None

        ch = "chuong_01"
        next_ch = "chuong_02"
        imgs = ["--images", images]
        start(ch, 1, fail=True)
        assert not (root / "BO_TRUYEN.sqlite3").exists()
        cli("init", "sora")
        assert (root / "BO_TRUYEN.sqlite3").is_file() and (root / "GHI_CHU.md").is_file()
        assert Path(cli("root", "--images", images).strip()) == root.resolve()
        cli("root", "--images", ".", cwd=images, fail=True)
        cli("root", "--images", ".", cwd=root.parent, fail=True)
        cli("init", "wrong", cwd=images, fail=True)
        run("init")
        run("init", series="other", fail=True)
        start("../bad", 1, fail=True)
        first = json.loads(cli("start", "sora", ch, "--mode", "ocr", "--order", 1))
        assert not first["previous"] and first["lang"] == SOURCE_LANG
        assert "Run start" in run("check", ch, *imgs, fail=True)
        start(next_ch, 2, "ocr")
        src = "おはよう" if SOURCE_LANG == "ja" else "Good morning."
        ocr = root / "OCR" / (ch + "_ocr.txt")
        trans = root / "BAN_DICH" / (ch + "_trans.txt")
        source = "//trang 001\n" + src + "\n\n//trang 002\n"
        target = "//trang 001\n//" + src + "\nChào buổi sáng!\n\n//trang 002\n"
        for invalid in (source.replace("001", "1"), source.replace("001", "002").replace("002\n\n", "001\n\n"),
                        source.replace("\n\n", "\n"), source.replace("\n\n", "\n\n\n"),
                        "//trang 002\n\n//trang 001\n" + src, source.split("\n\n")[0]):
            ocr.write_text(invalid, encoding="utf-8")
            run("check", ch, *imgs, "--ocr-only", fail=True)
        ocr.write_text(source, encoding="utf-8")
        run("check", ch, *imgs, "--ocr-only", fail=True)
        regions = root / "OCR" / (ch + "_regions.json")
        review = root / "QA/OCR" / (ch + ".regions.review.json")

        def put(path, doc):
            path.write_text(json.dumps(doc, ensure_ascii=False), encoding="utf-8")

        def new_regions():
            blank = Path(run("regions", ch, *imgs).strip())
            return json.loads(blank.read_text(encoding="utf-8"))

        doc = new_regions()
        assert len(doc["pages"]) == 2 and doc["units"][0]["text"] == src
        assert doc["units"][0]["boxes"][0]["bbox"] is None
        run("check", ch, *imgs, "--ocr-only", fail=True)
        unit = doc["units"][0]
        for invalid in ([], [{"page": "002", "bbox": [0, 0, 4, 5]}],
                        [{"page": "001", "bbox": [0, 0, 4, 5]}] * 2,
                        *([{"page": "001", "bbox": box}] for box in
                          ([-1, 2, 5, 8], [0, 0, 97, 30], [1, 0, 1, 3], [True, 0, 2, 4], [0, 0.2, 3, 4]))):
            unit["boxes"] = invalid
            put(regions, doc)
            run("check", ch, *imgs, "--ocr-only", fail=True)
        # A single unit can have fragments in both source images. Page 002 has no new lines.
        unit["boxes"] = [dict(page="001", bbox=[4, 10, 54, 80]), dict(page="002", bbox=[0, 0, 30, 41])]
        put(regions, doc)
        original = regions.read_bytes()
        new_regions()
        assert original == regions.read_bytes()
        form = Path(run("regions", ch, *imgs, "--preview").strip())
        assert (form.parent / "0001-02.context.png").is_file()
        with Image.open(form.parent / "0001-01.png") as crop:
            assert crop.size == (50, 70)
        pending = json.loads(cli("check", "sora", ch, "--images", images.name, "--ocr-only"))
        assert not pending["OCR"]["reviewed"] and pending["OCR"]["regions"]["count"] == 2
        assert not trans.exists()
        first_doc = json.loads(original)
        for field, value in (("line", 2), ("text", "wrong"), ("page", "002")):
            wrong = json.loads(original)
            wrong["units"][0][field] = value
            put(regions, wrong)
            run("check", ch, *imgs, "--ocr-only", fail=True)
        regions.write_bytes(original)
        img = images / "002.png"
        contents = img.read_bytes()
        Image.new("RGB", (96, 80), "black").save(img)
        run("check", ch, *imgs, "--ocr-only", fail=True)
        img.write_bytes(contents)
        assert not trans.exists()
        manifest = root / "QA/OCR/pages.json"
        manifest.write_text(json.dumps({ch: ["001.jpg", "001.jpg"]}), encoding="utf-8")
        run("check", ch, *imgs, "--manifest", manifest, "--ocr-only", fail=True)
        manifest.write_text(json.dumps({ch: ["001.jpg", "002.png"]}), encoding="utf-8")
        run("check", ch, *imgs, "--manifest", manifest, "--ocr-only")
        start(ch, 1)
        # Two lobes remain two units, even across files or with identical wording.
        for separator in ("\n", "\n\n//trang 002\n"):
            tail = "\n\n//trang 002\n" if separator == "\n" else "\n"
            double = "//trang 001\n" + src + separator + src + tail
            paired = "//trang 001\n//" + src + "\nChào!" + separator + "//" + src + "\nChào!" + tail
            ocr.write_text(double, encoding="utf-8")
            trans.write_text(paired, encoding="utf-8")
            run("check", ch, *imgs, fail=True)  # Stale single-unit coordinates.
            both = new_regions()
            for i, item in enumerate(both["units"]):
                item["boxes"][0]["bbox"] = [5, 5 + i * 30, 55, 30 + i * 30]
            put(regions, both)
            results = json.loads(run("check", ch, *imgs))
            assert all(r["segment_count"] == 2 for r in results.values())
            assert ocr.read_text(encoding="utf-8") == double and trans.read_text(encoding="utf-8") == paired
            trans.write_text(target, encoding="utf-8")
            run("check", ch, *imgs, fail=True)
        ocr.write_text(source, encoding="utf-8")
        regions.write_bytes(original)
        for invalid in (target.replace(src, "Wrong"), target.replace("Chào buổi sáng!", ""),
                        target.replace("Chào buổi sáng!", "[[CHUA_DOC_RO]]")):
            trans.write_text(invalid, encoding="utf-8")
            run("check", ch, *imgs, fail=True)
        trans.write_text(target, encoding="utf-8")
        run("check", ch, *imgs)
        assert "approvals" in run("save", ch, *imgs, fail=True)
        for section, path in [("OCR", ocr), ("BAN_DICH", trans)]:
            sha = hashlib.sha256(path.read_bytes()).hexdigest()
            (root / "QA" / section / (ch + ".md")).write_text("Fixture\nSHA-256 " + sha + "\nĐẠT\n", encoding="utf-8")

        assert "approvals" in run("save", ch, *imgs, fail=True)
        # Test-only reviewer fixture. Production reviews require an independent visual pass.
        approvals = json.loads(form.read_text(encoding="utf8"))
        approvals.update(reviewer="fixture", pages={"001": "PASS", "002": "PASS"})
        approvals["boxes"]["0001-01"].update(status="PASS", ink_bbox=[6, 12, 52, 80])
        approvals["boxes"]["0001-02"].update(status="PASS", ink_bbox=[0, 0, 28, 39])
        for bad in ([3, 12, 52, 80], [5, 12, 52, 80], [6, 12, 54, 80], [6, 12, 55, 80],
                    [6, 12, 52, 81], [12, 20, 36, 70]):
            approvals["boxes"]["0001-01"]["ink_bbox"] = bad
            put(review, approvals)
            run("check", ch, *imgs, "--ocr-only", fail=True)
        approvals["boxes"]["0001-01"]["ink_bbox"] = [6, 12, 52, 80]
        failed = {**approvals, "pages": {"001": "PASS", "002": "FAIL"}}
        put(review, {**failed, "boxes": {**approvals["boxes"], "0001-02": dict(
            page="002", ink_bbox=[0, 0, 28, 39], status="FAIL")}})
        run("check", ch, *imgs, "--ocr-only", fail=True)
        report = root / "QA/OCR" / (ch + ".json")
        assert "0001-02" in json.loads(report.read_text(encoding="utf8"))["errors"][0]["detail"]
        put(review, failed)
        run("check", ch, *imgs, "--ocr-only", fail=True)
        assert "Page 002" in json.loads(report.read_text(encoding="utf8"))["errors"][0]["detail"]
        for field, invalid in (("pages", {"001": "PASS"}), ("reviewer", ""),
                               ("regions_sha256", "wrong"), ("boxes", {})):
            put(review, {**approvals, field: invalid})
            run("check", ch, *imgs, "--ocr-only", fail=True)
        put(review, approvals)
        assert json.loads(run("check", ch, *imgs))["OCR"]["reviewed"]
        first_doc["units"][0]["boxes"][0]["bbox"][0] = 3
        put(regions, first_doc)
        run("check", ch, *imgs, fail=True)  # Previous visual QA cannot approve a changed JSON.
        regions.write_bytes(original)

        memory = dict(series="sora", chapter=ch, order=1, lang=SOURCE_LANG, title="Chào",
                      translation_sha256=sha, summary="A chào B.", facts=[
                          dict(kind="address", subject="a", other="b", self_term="tôi", value="anh",
                               page="001", line=1, status="confirmed"),
                          dict(kind="address", subject="b", other="a", self_term="tôi", value="cô",
                               page="001", status="confirmed"),
                          dict(kind="term", subject="city", source="Sora", value="Sora",
                               page="001", status="tentative"),
                          dict(kind="rule", subject="tone", value="Trang trọng", page="002", status="confirmed")])
        mem = root / "QA/BAN_DICH" / (ch + ".memory.json")

        def write_memory():
            mem.write_text(json.dumps(memory), encoding="utf-8")

        write_memory()
        cli("save", "sora", ch, "--images", images.name)
        run("save", ch, *imgs)
        assert {p.name for p in images.iterdir()} == {"001.jpg", "002.png"}
        regions.unlink()
        review.unlink()
        run("save", ch, *imgs, fail=True)
        snapshot = root / "QA/OCR" / (ch + ".context.json")
        old = json.loads(snapshot.read_text(encoding="utf8"))
        snapshot.unlink()
        run("save", ch, *imgs, fail=True)
        old.pop("regions_required")
        put(snapshot, old)
        legacy = json.loads(run("check", ch, *imgs))["OCR"]["regions"]
        assert legacy["legacy"] and not legacy["reviewed"]
        start(ch, 1, "ocr")
        run("check", ch, *imgs, "--ocr-only", fail=True)
        regions.write_bytes(original)
        put(review, approvals)
        assert "Outdated context" in run("check", next_ch, *imgs, "--ocr-only", fail=True)
        start(next_ch, 1, fail=True)
        start(ch, 2, fail=True)
        for mode in ("ocr", "translation"):
            info = start(next_ch, 2, mode)
            assert info["previous"] == 1 and len(info["reference"]) == 2
            assert info["rules_and_tasks"][0]["value"] == "Trang trọng"
            assert info["to_verify"][0]["subject"] == "city"
        assert "Chào buổi sáng!" in run("find", "CHÀO", "--before", 2)
        assert not cli("find", "sora", "chào", "--before", 1).strip()
        assert not start(ch, 1)["previous"]
        memory["facts"][0]["line"] = 2
        write_memory()
        run("save", ch, *imgs, "--replace", fail=True)
        assert start(next_ch, 2)["recent"][0]["revision"] == 1
        memory["facts"][0].update(line=1, value="ngài")
        write_memory()
        run("save", ch, *imgs, fail=True)
        run("save", ch, *imgs, "--replace")
        assert "ngài" in run("find", "ngài", "--before", 2)
        assert not run("find", "anh", "--before", 2).strip()
        trans.write_text(target.replace("Chào buổi sáng!", "Chào!"), encoding="utf-8")
        run("save", ch, *imgs, "--replace", fail=True)
        db = sqlite3.connect(root / "BO_TRUYEN.sqlite3")
        for table, n in (("chapters", 2), ("current_chapters", 1), ("pages", 4), ("translations", 2), ("facts", 8)):
            assert db.execute("SELECT count(*) FROM " + table).fetchone()[0] == n
        assert db.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
        assert not db.execute("PRAGMA foreign_key_check").fetchall()
        db.close()
        print("Series workflow passed:", SOURCE_LANG)


if __name__ == "__main__":
    main()
