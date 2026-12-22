"""Read-only checks for English-source manhwa TXT: EN-VI pairs or clean OCR."""

import argparse
from collections import Counter
import json
from pathlib import Path
import re
import sys
import unicodedata


CJK_SCRIPT = re.compile(r"[\u3400-\u4dbf\u4e00-\u9fff\uf900-\ufaff\U00020000-\U0002fa1f\U00030000-\U000323af\u1100-\u11ff\u3130-\u318f\ua960-\ua97f\uac00-\ud7ff\uffa0-\uffdc]")
SOURCE_LANG = "en"
READING_GUIDANCE = "Đối chiếu tên, ký tự dễ nhầm, thuật ngữ và thứ tự bóng với ảnh. So đáy ảnh trước và đầu ảnh sau. So bề rộng qua cụm chữ trên, mép cắt, cụm chữ dưới. Hai vùng phình có chữ riêng và eo hẹp ở giữa là bóng đôi. Giữ hai khoang riêng dù chung đuôi hoặc liền viền. Chỉ ghép mảnh của cùng một khoang bị cắt, ghi một lần ở ảnh có chữ đầu tiên và giữ cả hai header."
IMAGE_SUFFIXES = {".png", ".jpg", ".jpeg", ".webp", ".bmp", ".tif", ".tiff", ".avif"}
STOP = set("và là thì mà của cho để với nhưng nếu đã đang sẽ một những các ở này kia đấy rồi còn thế có không phải được rất cũng nên khi hay hoặc từ đến vào ra lên xuống như thôi quá vậy lại hơn nhất ấy đó nào gì bao nhiêu".split())


def page_key(value):
    value = value.strip().casefold()
    match = re.fullmatch(r"([0-9]+)(.*)", value)
    return str(int(match[1])) + match[2] if match else value


def coverage_errors(pages, image_ids, strict=False):
    expected = list(image_ids) if strict else [page_key(x) for x in image_ids]
    errors = []
    if not expected:
        errors.append({"code": "no_images", "line": None, "detail": "No supported page images found."})
    if len(expected) != len(set(expected)):
        errors.append({"code": "duplicate_image_id", "line": None,
                       "detail": "Several image files have the same normalized stem; inspect the mapping."})
    for code, ids in (("missing_pages", set(expected) - set(pages)),
                      ("pages_without_images", set(pages) - set(expected))):
        if ids:
            errors.append({"code": code, "line": None, "detail": sorted(ids)})
    return errors


def words(text):
    return re.findall(r"[^\W\d_]+", unicodedata.normalize("NFC", text).lower())


def phrases(tokens):
    result = Counter()
    for size in (1, 2, 3):
        for i in range(len(tokens) - size + 1):
            part = tokens[i:i + size]
            if any(len(word) > 1 and word not in STOP for word in part):
                result[" ".join(part)] += 1
    return result


def audit(text, image_ids=None, father_term=None, mode="translation", *, strict=False):
    if mode not in {"translation", "ocr"}:
        raise ValueError("mode must be 'translation' or 'ocr'")
    errors, warnings, pages, segments = [], [], [], []
    seen = set()
    current = None
    lines = text.lstrip("\ufeff").splitlines()

    def error(code, line, detail):
        errors.append({"code": code, "line": line, "detail": detail})

    def warn(code, segment, detail, **extra):
        warnings.append({"code": code, "page": segment["page"],
                         "line": segment["line"], "text": segment["target"] or segment["source"],
                         "detail": detail, **extra})

    i = 0
    while i < len(lines):
        line = lines[i]
        if not line.strip():
            i += 1
            continue
        header = re.fullmatch(r"//trang\s+(.+?)\s*", line)
        if header:
            if pages and i and lines[i - 1].strip():
                warnings.append({"code": "page_separator", "line": i + 1,
                                 "detail": "Expected a blank line before the next page header; check the sample."})
            current = header.group(1) if strict else page_key(header.group(1))
            if "\ufffd" in current:
                error("replacement_character", i + 1, "U+FFFD in page ID.")
            if current in seen:
                error("duplicate_page", i + 1, current)
            seen.add(current)
            pages.append(current)
            i += 1
            continue
        if line.strip() == "//trang":
            error("missing_page_id", i + 1, line)
            current = None
            i += 1
            continue
        if mode == "ocr":
            if current is None:
                error("source_before_page", i + 1, line)
            if line.startswith("//"):
                error("unexpected_source_prefix", i + 1, "OCR mode expects source lines without //.")
            segments.append({"page": current, "line": i + 1, "source": line.strip(), "target": ""})
            i += 1
            continue
        if line.startswith("//"):
            if current is None:
                error("source_before_page", i + 1, line)
            if not line[2:].strip():
                error("empty_source", i + 1, line)
            if i + 1 >= len(lines) or not lines[i + 1].strip() or lines[i + 1].startswith("//"):
                error("missing_target", i + 1, line)
                i += 1
                continue
            segments.append({"page": current, "line": i + 2,
                             "source": line[2:].strip(), "target": lines[i + 1].strip()})
            i += 2
        else:
            error("unpaired_target", i + 1, line)
            i += 1

    if not pages:
        error("no_pages", 1, "No //trang header found.")
    if pages and all(re.match(r"[0-9]+", p) for p in pages):
        def order_key(value):
            match = re.fullmatch(r"([0-9]+)(.*)", value)
            return int(match[1]), match[2]
        if pages != sorted(pages, key=order_key):
            warnings.append({"code": "page_order", "detail": "Page IDs are not in numeric-prefix order; verify the project mapping."})
    if image_ids is not None:
        errors.extend(coverage_errors(pages, image_ids, strict))

    # shortcut: punctuation can flag a possible split, only the two images can confirm it.
    if strict:
        for left, right in zip(segments, segments[1:]):
            if left["page"] != right["page"] and left["source"][-1:].isalnum():
                warn("image_boundary", left, "Inspect both edges. Keep both lobes of a double balloon separate. Join fragments only within one lobe.",
                     text=left["source"], next_page=right["page"],
                     line=left["line"] - (1 if mode == "translation" else 0))

    previous = None
    for segment in segments:
        source, target = segment["source"], segment["target"]
        if "\ufffd" in source + target:
            error("replacement_character", segment["line"], "U+FFFD suggests lost text or encoding damage.")
        if re.search(r"\[\[(?:CHUA_DOC_RO|UNREADABLE)\b", source + target):
            warn("unresolved_text", segment, "Working OCR marker remains; do not present this as dialogue.")
        # shortcut: script alone cannot tell a name from dialogue. Review against the image.
        if CJK_SCRIPT.search(source):
            warn("source_script_review", segment, "Check residual Korean/Hanja in the English edition.",
                 text=source, line=segment["line"] - (1 if mode == "translation" else 0))
        latin_letters = re.findall(r"[A-Za-z]", source)
        # shortcut: case alone cannot distinguish lettering from names or codes; review, never auto-lowercase.
        if len(latin_letters) > 1 and all(c.isupper() for c in latin_letters):
            warn("source_all_caps", segment, "Check sentence case; preserve acronyms, names and case-sensitive codes.",
                 text=source, line=segment["line"] - (1 if mode == "translation" else 0))
        if mode == "ocr":
            continue
        tokens = words(target)
        counts = phrases(tokens)
        # shortcut: lexical candidates cannot identify speakers or literary repetition; review against panels.
        repeats = sorted((p for p, n in counts.items() if n > 1), key=lambda p: (-len(p.split()), p))
        if repeats:
            warn("repetition_in_line", segment, repeats[:12])
        if previous:
            common = sorted(set(counts) & set(previous[1]), key=lambda p: (-len(p.split()), p))
            if common:
                warn("repetition_adjacent", segment, common[:12], previous_line=previous[0]["line"], previous_page=previous[0]["page"])
        if "nó" in tokens:
            warn("pronoun_no", segment, "Review whether 'nó' can be omitted or rephrased without changing meaning or tone.")
        other_father_terms = sorted(set(tokens) & ({"bố", "cha", "ba", "tía"} - {father_term}))
        if father_term and other_father_terms:
            warn("father_term", segment, {"expected": father_term, "candidates": other_father_terms,
                                          "note": "Numbers, proper names and quoted speech require manual classification."})
        if CJK_SCRIPT.search(target):
            warn("cjk_in_target", segment, "Check Korean/Hanja text left in the Vietnamese target or an intentional retained form.")
        if latin_letters and source.casefold() == target.casefold():
            warn("latin_source_copied", segment, {"source": source, "note": "Ordinary English needs translation; a name, code or deliberate retained form may be valid."})
        previous = (segment, counts)

    return {"pages": pages, "page_count": len(pages), "segment_count": len(segments),
            "errors": errors, "warnings": warnings}


def main():
    for stream in (sys.stdout, sys.stderr):
        if hasattr(stream, "reconfigure"):
            stream.reconfigure(encoding="utf-8")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("files", type=Path, nargs="+", help="Explicit TXT files in the same format; exclude profiles and notes.")
    parser.add_argument("--mode", choices=("translation", "ocr"), default="translation")
    parser.add_argument("--images", type=Path, help="Flat folder of page images; stems must match page IDs.")
    parser.add_argument("--report", type=Path, help="Optional JSON report, separate from the translation.")
    parser.add_argument("--father-term", choices=("bố", "cha", "ba", "tía"), help="Optional project convention; no preferred term by default.")
    args = parser.parse_args()
    if args.report and (args.report.resolve() in {p.resolve() for p in args.files} or args.report.suffix.lower() != ".json"):
        parser.error("--report must be a separate .json file, never an input file.")
    try:
        image_ids = None
        if args.images is not None:
            image_ids = [p.stem for p in args.images.iterdir() if p.is_file() and p.suffix.lower() in IMAGE_SUFFIXES]
        checks = []
        for path in args.files:
            checked = audit(path.read_text(encoding="utf-8-sig"), father_term=args.father_term, mode=args.mode)
            checked["file"] = str(path)
            checks.append(checked)
        if len(checks) == 1:
            result = checks[0]
        else:
            result = {"pages": [], "page_count": 0, "segment_count": 0,
                      "errors": [], "warnings": [], "files": [item["file"] for item in checks]}
            seen_pages = set()
            for checked in checks:
                overlap = seen_pages & set(checked["pages"])
                if overlap:
                    result["errors"].append({"code": "duplicate_page_across_files", "file": checked["file"],
                                             "line": None, "detail": sorted(overlap)})
                seen_pages.update(checked["pages"])
                result["pages"].extend(checked["pages"])
                for field in ("page_count", "segment_count"):
                    result[field] += checked[field]
                for field in ("errors", "warnings"):
                    result[field].extend({**item, "file": checked["file"]} for item in checked[field])
        if image_ids is not None:
            result["errors"].extend(coverage_errors(result["pages"], image_ids))
        result["mode"] = args.mode
        if args.report:
            args.report.write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    except (OSError, UnicodeError) as exc:
        print(f"Input/output error: {exc}", file=sys.stderr)
        return 2
    print(json.dumps({"pages": result["page_count"], "segments": result["segment_count"],
                      "errors": len(result["errors"]), "review_candidates": len(result["warnings"])}, ensure_ascii=True))
    if not args.report:
        for item in result["errors"]:
            print(json.dumps(item, ensure_ascii=True))
    return 1 if result["errors"] else 0


if __name__ == "__main__":
    sys.exit(main())
