"""Small behavioral checks; no project files are modified."""

from pathlib import Path
import json
import subprocess
import sys
import tempfile

from check_manga_txt import audit, page_key


def codes(result, kind):
    return {item["code"] for item in result[kind]}


def main():
    good = "\ufeff//trang 001\n//Yes.\nVâng.\n//See you!\nHẹn gặp lại!\n\n//trang 2\n"
    result = audit(good, ["001", "002"])
    assert result["segment_count"] == 2 and result["page_count"] == 2
    assert not result["errors"] and not result["warnings"], result

    for leftover in ("한", "ㅋㅋ", "ᄀ", "漢"):
        result = audit("//trang 1\n//OK\n" + leftover)
        assert "cjk_in_target" in codes(result, "warnings")

    split = "//trang 001\nI can't\n\n//trang 002\ngo today.\n"
    assert "image_boundary" in codes(audit(split, mode="ocr", strict=True), "warnings")
    assert "image_boundary" not in codes(audit(split, mode="ocr"), "warnings")
    assert "image_boundary" not in codes(audit(split.replace("I can't", "I can't!"), mode="ocr", strict=True), "warnings")
    paired = audit("//trang 001\n//I can't\nA\n\n//trang 002\n//go today.\nB\n", strict=True)
    boundary = next(w for w in paired["warnings"] if w["code"] == "image_boundary")
    assert (boundary["page"], boundary["next_page"], boundary["line"]) == ("001", "002", 2)

    repeat = "//trang 1\n//a\nCầu đã hỏng. Ngày mai cầu sẽ được sửa.\n//b\nCầu cần sửa sớm.\n"
    result = audit(repeat)
    assert "repetition_in_line" in codes(result, "warnings")
    assert "repetition_adjacent" in codes(result, "warnings")
    assert not result["errors"]

    broken = "//trang 1\n//Not yet.\n//Next.\nDịch.\nDòng thừa.\n//trang 01\n"
    result = audit(broken, ["001", "002"])
    assert {"missing_target", "unpaired_target", "duplicate_page", "missing_pages"} <= codes(result, "errors")
    assert "no_pages" in codes(audit(""), "errors")
    assert "missing_page_id" in codes(audit("//trang\n"), "errors")

    result = audit("//trang 1\n//Thanks!\nThanks!\n//Dad called it.\nCha gọi nó.\n//Next.\n한국어\n", father_term="bố")
    assert {"latin_source_copied", "father_term", "pronoun_no", "cjk_in_target"} <= codes(result, "warnings")
    assert "father_term" not in codes(audit("//trang 1\n//Dad called.\nCha gọi.\n", father_term="cha"), "warnings")

    assert "latin_source_copied" not in codes(audit("//trang a\n//See you!\nHẹn gặp lại!\n"), "warnings")
    assert "latin_source_copied" in codes(audit("//trang a\n//See you!\nsee you!\n"), "warnings")
    for text in ("쿵", "Wait! 쿵"):
        suspect = audit("//trang a\n" + text, mode="ocr")
        assert "source_script_review" in codes(suspect, "warnings") and not suspect["errors"]
        paired = audit("//trang a\n//" + text + "\nĐợi đã!")
        assert any(w["code"] == "source_script_review" and w["line"] == 2 for w in paired["warnings"])
    caps = audit("//trang a\nI CAN'T GO.\n", mode="ocr")
    assert not caps["errors"] and "source_all_caps" in codes(caps, "warnings")
    assert caps["warnings"][0]["line"] == 2 and caps["warnings"][0]["text"] == "I CAN'T GO."
    assert "source_all_caps" not in codes(audit("//trang a\nI'll meet May at NASA.\nThe code is aB12.\n", mode="ocr"), "warnings")
    assert "source_all_caps" not in codes(audit("//trang a\nI\n", mode="ocr"), "warnings")
    caps_pair = audit("//trang a\n//I CAN'T GO.\nTôi không đi được.\n")
    caps_warning = next(w for w in caps_pair["warnings"] if w["code"] == "source_all_caps")
    assert caps_warning["line"] == 2 and caps_warning["text"] == "I CAN'T GO."
    retained = audit("//trang a\n//NASA\nNASA\n//aB12\naB12\n")
    assert not retained["errors"]
    assert "latin_source_copied" in codes(retained, "warnings")

    neutral = "//trang page_a\n//Dad called it.\nCha gọi nó.\n"
    assert "father_term" not in codes(audit(neutral), "warnings")
    assert "father_term" not in codes(audit(neutral, father_term="cha"), "warnings")
    assert "father_term" in codes(audit(neutral, father_term="bố"), "warnings")
    assert "pronoun_no" in codes(audit(neutral), "warnings")
    assert "pronoun_no" in codes(audit(neutral, father_term="bố"), "warnings")
    assert not audit("//trang opening\nOpening text.\n\n//trang closing\n", ["opening", "closing"], mode="ocr")["errors"]

    raw = "\ufeff//trang 007\nHello.\nSee you\nSee you\n\n//trang 007.\n\n//trang 8\n"
    result = audit(raw, ["7", "7.", "008"], mode="ocr")
    assert result["pages"] == ["7", "7.", "8"] and result["segment_count"] == 3
    assert not result["errors"] and not result["warnings"], result
    assert page_key("0007.") != page_key("0007")
    assert page_key("0007a") == "7a"
    assert "duplicate_image_id" in codes(audit(raw, ["7", "007", "7.", "8"], mode="ocr"), "errors")
    assert "duplicate_page" in codes(audit("//trang 7.\n\n//trang 007.\n", mode="ocr"), "errors")
    assert "source_before_page" in codes(audit("Yes.\n//trang 1\n", mode="ocr"), "errors")
    assert "unexpected_source_prefix" in codes(audit(good, mode="ocr"), "errors")
    assert "missing_page_id" in codes(audit("//trang\n", mode="ocr"), "errors")
    assert "no_images" in codes(audit(raw, [], mode="ocr"), "errors")
    result = audit("//trang 1\n\ufffd\n[[CHUA_DOC_RO: 1/2]]\n//trang 2\n", mode="ocr")
    assert "replacement_character" in codes(result, "errors")
    assert {"unresolved_text", "page_separator"} <= codes(result, "warnings")
    assert "page_order" in codes(audit("//trang 7.\n\n//trang 7\n", mode="ocr"), "warnings")

    script = Path(__file__).with_name("check_manga_txt.py")
    with tempfile.TemporaryDirectory() as directory:
        source = Path(directory) / "chapter.txt"
        source.write_text(good, encoding="utf-8")
        before = source.read_bytes()
        report = Path(directory) / "qa.json"
        run = subprocess.run([sys.executable, str(script), str(source), "--report", str(report)], capture_output=True)
        assert run.returncode == 0 and report.exists(), run.stderr
        assert source.read_bytes() == before
        rejected = subprocess.run([sys.executable, str(script), str(source), "--report", str(source)], capture_output=True)
        assert rejected.returncode == 2 and source.read_bytes() == before

        source.write_text("//trang a\nI CAN'T GO.\nThe code is aB12.\nNASA\n", encoding="utf-8")
        before = source.read_bytes()
        run = subprocess.run([sys.executable, str(script), str(source), "--mode", "ocr", "--report", str(report)], capture_output=True)
        checked = json.loads(report.read_text(encoding="utf-8"))
        assert run.returncode == 0 and not checked["errors"], run.stderr
        assert "source_all_caps" in codes(checked, "warnings")
        assert source.read_bytes() == before

        source.write_text(neutral, encoding="utf-8")
        for flags, expected in (([], {"pronoun_no"}), (["--father-term", "cha"], {"pronoun_no"}),
                                (["--father-term", "bố"], {"father_term", "pronoun_no"})):
            run = subprocess.run([sys.executable, str(script), str(source), "--report", str(report), *flags], capture_output=True)
            checked = json.loads(report.read_text(encoding="utf-8"))
            assert run.returncode == 0, run.stderr
            assert codes(checked, "warnings") & {"father_term", "pronoun_no"} == expected

        chapter = Path(directory) / "ocr.txt"
        extras = Path(directory) / "extras.txt"
        chapter.write_text("//trang 7\nSource text.\n\n//trang 8\n", encoding="utf-8")
        extras.write_text("//trang 007.\n", encoding="utf-8")
        for name in ("7.png", "7..png", "8.png"):
            (Path(directory) / name).touch()
        snapshot = {p.name: p.read_bytes() for p in Path(directory).iterdir() if p != report}
        command = [sys.executable, str(script), str(chapter), str(extras), "--mode", "ocr",
                   "--images", directory, "--report", str(report)]
        run = subprocess.run(command, capture_output=True)
        checked = json.loads(report.read_text(encoding="utf-8"))
        assert run.returncode == 0 and checked["page_count"] == 3, (run.stderr, checked)
        assert not checked["errors"] and not checked["warnings"], checked
        assert snapshot == {p.name: p.read_bytes() for p in Path(directory).iterdir() if p != report}

        extras.write_text("//trang 7\n\n//trang 9\n", encoding="utf-8")
        run = subprocess.run(command, capture_output=True)
        checked = json.loads(report.read_text(encoding="utf-8"))
        assert run.returncode == 1
        assert {"duplicate_page_across_files", "missing_pages", "pages_without_images"} <= codes(checked, "errors")

        json_input = Path(directory) / "input.json"
        json_input.write_text("//trang 999\n", encoding="utf-8")
        before = json_input.read_bytes()
        rejected = subprocess.run([sys.executable, str(script), str(chapter), str(json_input),
                                   "--mode", "ocr", "--report", str(json_input)], capture_output=True)
        assert rejected.returncode == 2 and json_input.read_bytes() == before
        invalid = Path(directory) / "invalid.txt"
        invalid.write_bytes(b"\xff")
        rejected = subprocess.run([sys.executable, str(script), str(invalid), "--mode", "ocr"], capture_output=True)
        assert rejected.returncode == 2
    print("All behavioral checks passed.")


if __name__ == "__main__":
    main()
