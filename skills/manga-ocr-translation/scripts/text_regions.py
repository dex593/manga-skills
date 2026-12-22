"""OCR geometry in original, unrotated image pixels. All rectangles are half-open."""
import hashlib
import json


def require(ok, message):
    if not ok:
        raise ValueError(message)


def image_module():
    try:
        from PIL import Image
    except ImportError as exc:
        raise ValueError("OCR coordinates require Pillow. Run python -m pip install Pillow") from exc
    return Image


def image_record(page, path):
    Image = image_module()
    try:
        with Image.open(path) as im:
            require(getattr(im, "n_frames", 1) == 1, f"Use a single frame per image: {path.name}")
            width, height = im.size
    except Image.DecompressionBombError as exc:
        raise ValueError(f"Image too large for safe decoding: {path.name}") from exc
    sha = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            sha.update(chunk)
    return dict(page=page, image=path.name, width=width, height=height, sha256=sha.hexdigest())


def template(chapter, paths, sources, sha):
    pages = [image_record(page, path) for page, path in paths.items()]
    units = [dict(page=page, line=i, text=text, boxes=[dict(page=page, bbox=None)])
             for page, rows in sources.items() for i, text in enumerate(rows, 1)]
    return dict(version=1, chapter=chapter, coordinates="original_px_xyxy_half_open",
                ocr_sha256=sha, pages=pages, units=units)


def rectangle(box, page, key):
    require(isinstance(box, list) and len(box) == 4 and all(type(v) is int for v in box),
            f"{key}: expected four integer pixel coordinates")
    x0, y0, x1, y1 = box
    require(0 <= x0 < x1 <= page["width"] and 0 <= y0 < y1 <= page["height"],
            f"{key}: empty or out of bounds on {page['image']}")
    return box


def unique_keys(items):
    obj = dict(items)
    require(len(obj) == len(items), "Duplicate JSON key")
    return obj


def validate(path, expected):
    require(path.is_file(), f"Missing {path.name}. Run regions, then annotate every OCR unit.")
    raw = path.read_bytes()
    doc = json.loads(raw.decode("utf-8-sig"), object_pairs_hook=unique_keys)
    require(isinstance(doc, dict) and doc.keys() == expected.keys(), "Invalid regions document")
    require(type(doc["version"]) is int and doc["version"] == 1, "Unknown coordinate version")
    for field in ("chapter", "coordinates", "ocr_sha256", "pages"):
        require(doc[field] == expected[field], f"Wrong {field}: verify OCR, image order, size and hashes")
    for page in doc["pages"]:
        require(type(page["width"]) is int and type(page["height"]) is int, "Invalid image size")
    require(isinstance(doc["units"], list) and len(doc["units"]) == len(expected["units"]),
            "Expected exactly one entry per OCR line")
    pages = {p["page"]: p for p in doc["pages"]}
    position = {p: i for i, p in enumerate(pages)}
    boxes, seen = {}, set()
    for i, (unit, ref) in enumerate(zip(doc["units"], expected["units"]), 1):
        require(isinstance(unit, dict) and unit.keys() == ref.keys() and type(unit["line"]) is int
                and all(unit[k] == ref[k] for k in ("page", "line", "text")),
                f"Unit {i}: mismatched source page, line or text")
        require(isinstance(unit["boxes"], list) and unit["boxes"], f"Unit {i}: no boxes")
        last = position[unit["page"]]
        for j, fragment in enumerate(unit["boxes"], 1):
            key = f"{i:04d}-{j:02d}"
            require(isinstance(fragment, dict) and fragment.keys() == {"page", "bbox"}
                    and isinstance(fragment["page"], str) and fragment["page"] in pages,
                    f"{key}: invalid image reference")
            page = pages[fragment["page"]]
            current = position[fragment["page"]]
            require(current == last or (j > 1 and current == last + 1),
                    f"{key}: start on the OCR page, then use that page or its successor")
            last = current
            box = rectangle(fragment["bbox"], page, key)
            signature = (current, *box)
            require(signature not in seen, f"{key}: identical region reused")
            seen.add(signature)
            boxes[key] = (page, box)
    return hashlib.sha256(raw).hexdigest(), boxes


def previews(folder, paths, sha, boxes):
    """Save exact crops and unmarked context, with guides only in the outside margin."""
    Image = image_module()
    folder.mkdir(parents=True, exist_ok=True)
    review = dict(regions_sha256=sha, reviewer="", pages={p: "PENDING" for p in paths}, boxes={})
    groups = {}
    for key, (page, box) in boxes.items():
        groups.setdefault(page["page"], []).append((key, box))
        review["boxes"][key] = dict(page=page["page"], ink_bbox=None, status="PENDING")
    for page, entries in groups.items():
        with Image.open(paths[page]) as original:
            for key, (x0, y0, x1, y1) in entries:
                original.crop((x0, y0, x1, y1)).convert("RGBA").save(folder / (key + ".png"))
                left, top = max(0, x0 - 40), max(0, y0 - 40)
                right, bottom = min(original.width, x1 + 40), min(original.height, y1 + 40)
                context = original.crop((left, top, right, bottom)).convert("RGBA")
                w, h = context.size
                view = Image.new("RGBA", (w + 16, h + 16), "#20232a")
                view.paste(context, (8, 8))
                for x in (x0 - left + 8, x1 - left + 7):
                    for y in (0, h + 8):
                        view.paste("#00ffff", (x, y, x + 1, y + 8))
                for y in (y0 - top + 8, y1 - top + 7):
                    for x in (0, w + 8):
                        view.paste("#00ffff", (x, y, x + 8, y + 1))
                view.save(folder / (key + ".context.png"))
    return review


def review_ok(path, sha, paths, boxes):
    if not path.is_file():
        return False
    report = json.loads(path.read_text(encoding="utf-8-sig"), object_pairs_hook=unique_keys)
    require(isinstance(report, dict) and report.get("regions_sha256") == sha,
            "Region review is stale. Review the current coordinates again.")
    require(isinstance(report.get("reviewer"), str) and report["reviewer"].strip(),
            "Missing independent region reviewer")
    checked = report.get("boxes")
    require(isinstance(checked, dict) and checked.keys() == boxes.keys(), "Review every box exactly once")
    for key, (page, box) in boxes.items():
        item = checked[key]
        require(isinstance(item, dict) and item.get("status") == "PASS" and item.get("page") == page["page"],
                f"{key}: independent review incomplete or wrong page")
        a, b, c, d = rectangle(item.get("ink_bbox"), page, key + " ink")
        # Require two safety pixels around the full outline, clipped only at the image edge.
        x0, y0, x1, y1 = box
        require(x0 <= max(0, a - 2) and y0 <= max(0, b - 2)
                and x1 >= min(page["width"], c + 2) and y1 >= min(page["height"], d + 2),
                f"{key}: bbox clips reviewed ink, stroke or safety margin")
        require(max(a - x0, b - y0, x1 - c, y1 - d) <= 6, f"{key}: excessive empty margin")
    reviewed_pages = report.get("pages")
    require(isinstance(reviewed_pages, dict) and reviewed_pages.keys() == paths.keys(),
            "Review every image, including silent pages")
    for page in paths:
        require(reviewed_pages[page] == "PASS", f"Page {page}: independent review incomplete")
    return True
