"""Coordinate translation layout without changing source OCR or the bilingual text."""

import base64
from collections import Counter
import hashlib
import io
import json
import os
from tempfile import NamedTemporaryFile

import lettering
import text_regions as regions
from tool_presets import catalog, need, resolve

KINDS = {
    "dialogue",
    "thought",
    "emphasis",
    "whisper",
    "fear",
    "narration",
    "device",
    "title",
    "handwriting",
    "print",
    "sfx",
    "other",
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def read(path):
    return json.loads(path.read_text(encoding="utf-8-sig"), object_pairs_hook=regions.unique_keys)


def write(path, data):
    path.parent.mkdir(parents=True, exist_ok=True)
    with NamedTemporaryFile(dir=path.parent, delete=False) as f:
        f.write(data)
    os.replace(f.name, path)


def encode(doc):
    return (json.dumps(doc, ensure_ascii=False, indent=2, allow_nan=False) + "\n").encode("utf-8")


def configure(args, info, old=None):
    selected = getattr(args, "tpl", None)
    if old:
        selected = old.get("typeset", {}).get("explicit")
    path = resolve(args.root, selected)
    if not path:
        need(
            not (args.root / "OCR" / (args.chapter + "_type_plan.json")).is_file(),
            "This chapter has a type plan. Restore the TPL or specify start --tpl PATH",
        )
    args.tpl_path = path
    if path:
        raw = path.read_bytes()
        presets = catalog(raw)
        cfg = dict(
            file=path.name, sha256=sha(raw), horizontal=sum(not p["vertical"] for p in presets.values())
        )
        if selected:
            cfg["explicit"] = str(path)
        info["typeset"] = cfg
        info["actions"].append(
            "Có TPL. Chạy typeset --plan khi OCR. Đo khoang độc lập, chọn preset theo cảnh. "
            "Bóng đôi lệch tối đa 2 pt. So bố cục theo thân bóng, tránh thắt eo và đậm giả. "
            "Sau dịch chạy typeset, kiểm chéo bố cục và layout_flags.json trước check/save. Đọc references/typesetting.md."
        )


def make_plan(args, boxes, regions_sha, presets):
    root, chapter = args.root, args.chapter
    work = root / "QA/_work" / chapter / "typeset"
    plan_file = root / "OCR" / (chapter + "_type_plan.json")
    plan = dict(
        version=1,
        chapter=chapter,
        regions_sha256=regions_sha,
        tpl_sha256=sha(args.tpl_path.read_bytes()),
        ppi=72,
        items={},
    )
    for key, (page, box) in boxes.items():
        plan["items"][key] = dict(
            page=page["page"],
            source_bbox=box,
            kind="",
            double_balloon=None,
            preset_id=None,
            reason="",
            safe_bbox=None,
            shape="ellipse",
        )
    write(work / "presets.json", encode(list(presets.values())))
    out = work / "plan.template.json" if plan_file.exists() else plan_file
    write(out, encode(plan))
    print(out)
    print(work / "presets.json")


def inputs(args, paths, boxes, regions_sha):
    path = args.root / "OCR" / (args.chapter + "_type_plan.json")
    raw = args.tpl_path.read_bytes()
    presets = catalog(raw)
    if getattr(args, "plan", False):
        make_plan(args, boxes, regions_sha, presets)
        return None
    plan = read(path)
    need(
        isinstance(plan, dict)
        and plan.get("version") == 1
        and plan.get("chapter") == args.chapter
        and plan.get("regions_sha256") == regions_sha
        and plan.get("tpl_sha256") == sha(raw),
        "Outdated plan. Compare against a new typeset --plan template",
    )
    lettering.number(plan.get("ppi"), 1, 2400, "ppi")
    items = plan.get("items")
    need(isinstance(items, dict) and items.keys() == boxes.keys(), "One plan per source fragment required")
    for key, (page, box) in boxes.items():
        item = items[key]
        need(
            isinstance(item, dict)
            and item.get("page") == page["page"]
            and item.get("source_bbox") == box
            and set(item)
            <= {
                "page",
                "source_bbox",
                "kind",
                "double_balloon",
                "preset_id",
                "reason",
                "safe_bbox",
                "shape",
                "size",
                "padding",
                "color",
                "stroke_px",
                "stroke_color",
                "align",
                "lines",
                "keep_together",
                "faux_bold",
                "part",
            },
            f"{key}: wrong OCR fragment",
        )
        need(
            item.get("kind") in KINDS
            and item.get("shape") in ("ellipse", "rect")
            and type(item.get("reason")) is str
            and item["reason"].strip(),
            f"{key}: classify the dialogue and explain the choice",
        )
        index = item.get("preset_id")
        need(
            type(index) is int
            and index in presets
            and not presets[index]["vertical"]
            and presets[index]["font"],
            f"{key}: invalid horizontal preset",
        )
        need(type(item.get("faux_bold", False)) is bool, f"{key}: invalid faux_bold")
        if "faux_bold" in item:
            effective_preset(presets[index], item)
        if "size" in item:
            factor = plan["ppi"] / 72 if presets[index]["unit"] == "pt" else 1
            pixels = lettering.number(item["size"], 0.01, 100000, f"{key}: size") * factor
            lettering.number(pixels, 6, 1024, f"{key}: pixel size")
        safe = regions.rectangle(item.get("safe_bbox"), page, key)
        need(lettering.overlap(box, safe), f"{key}: safe area detached from source")
        need(type(item.get("padding", 0)) is int and item.get("padding", 0) >= 0, f"{key}: padding")
    double_balloons(items)
    return plan, presets, sha(path.read_bytes())


def double_balloons(items):
    """Each label joins two OCR units, including all fragments across image seams."""
    groups, units = {}, {}
    for key, entry in items.items():
        label = entry.get("double_balloon")
        unit = key.split("-")[0]
        need(units.setdefault(unit, label) == label, f"{key}: inconsistent double balloon across fragments")
        if label is not None:
            need(type(label) is str and label.strip() == label and label, f"{key}: invalid double_balloon")
            groups.setdefault(label, []).append(key)
    for label, keys in groups.items():
        need(len({key.split("-")[0] for key in keys}) == 2, f"{label}: expected two distinct OCR units")
    return groups


def check_double_sizes(label, items):
    sizes = [item["size_pt"] for item in items]
    need(round(max(sizes) - min(sizes), 4) <= 2, f"{label}: double balloon exceeds 2 pt")


def form(paths, items, key, number):
    return {
        key: number,
        "reviewer": "",
        "pages": dict.fromkeys(paths, "PENDING"),
        "items": {
            i: dict(
                page=item["page"],
                preset_id=None,
                safe_bbox=None,
                double_balloon=None,
                status="PENDING",
                note="",
            )
            for i, item in items.items()
        },
    }


def reviewed(path, expected, boxes, layout):
    if not path.is_file():
        return False
    review = read(path)
    key = next(iter(expected))
    need(isinstance(review, dict) and review.get(key) == expected[key], "Stale typeset approval")
    need(type(review.get("reviewer")) is str and review["reviewer"].strip(), "Missing independent reviewer")
    need(
        review.get("pages") == dict.fromkeys(expected["pages"], "PASS"),
        "Review all pages, including blank ones",
    )
    rows = review.get("items")
    need(isinstance(rows, dict) and rows.keys() == boxes.keys(), "Missing or extra layout reviews")
    for i, (page, source) in boxes.items():
        row, actual = rows[i], layout[i]
        need(
            isinstance(row, dict)
            and row.get("status") == "PASS"
            and row.get("page") == page["page"]
            and row.get("double_balloon") == actual.get("double_balloon")
            and type(row.get("preset_id")) is int
            and row.get("preset_id") == actual["preset_id"]
            and type(row.get("note")) is str
            and row["note"].strip(),
            f"{i}: reviewer must verify preset, typography and placement",
        )
        safe = regions.rectangle(row.get("safe_bbox"), page, i)
        need(
            lettering.overlap(source, safe)
            and lettering.inside(actual.get("type_bbox", actual["safe_bbox"]), safe),
            f"{i}: crosses independently measured chamber",
        )
    for label, keys in double_balloons(layout).items():
        if key == "typeset_sha256":
            check_double_sizes(label, [layout[k] for k in keys])
    return True


def effective_preset(preset, entry):
    # A Photoshop synthetic bold expands the glyph on both sides, like an extra stroke.
    bold = entry.get("faux_bold", False)
    if bold:
        need(
            preset["bold"]
            and not any(
                word in (preset["style"] + " " + preset["font"]).casefold()
                for word in ("bold", "heavy", "black")
            ),
            "Choose a regular TPL face before requesting faux bold",
        )
    return dict(preset, bold=bold)


def render(args, boxes, plan, presets, plan_sha, pairs, trans_sha):
    entries = plan["items"]
    chosen = {key: effective_preset(presets[e["preset_id"]], e) for key, e in entries.items()}
    faces = lettering.fonts_for({s["font"]: s for s in chosen.values()}, args.font_dir) if boxes else {}
    doc = dict(
        version=1,
        chapter=args.chapter,
        coordinates="original_px_xyxy_half_open",
        regions_sha256=plan["regions_sha256"],
        tpl_sha256=plan["tpl_sha256"],
        translation_sha256=trans_sha,
        plan_sha256=plan_sha,
        items=[],
    )

    def fit(key, part, size_range=None):
        entry, preset = entries[key], chosen[key]
        try:
            ink = lettering.compose(
                part, preset, entry, faces[preset["font"]], plan["ppi"], boxes[key][0]["width"], size_range
            )
        except (OSError, ValueError) as exc:
            raise ValueError(f"{key} {preset['name']}: {exc}") from exc
        return {**entry, **ink, "id": key, "preset": preset}

    fitted = {}
    pixels = 0
    n = 0
    for rows in pairs.values():
        for _, vi in rows:
            n += 1
            group = []
            j = 1
            while f"{n:04d}-{j:02d}" in entries:
                group.append(f"{n:04d}-{j:02d}")
                j += 1
            pieces = [entries[i].get("part", vi if len(group) == 1 else None) for i in group]
            need(
                all(type(v) is str and v and v.strip() == v for v in pieces) and " ".join(pieces) == vi,
                f"Unit {n}: split part values must reproduce the exact translation",
            )
            for key, part in zip(group, pieces):
                item = fit(key, part)
                x, y, right, bottom = item["type_bbox"]
                pixels += (right - x) * (bottom - y)
                need(pixels <= 100_000_000, "Layout exceeds Viewer limit of 100 million pixels")
                fitted[key] = item
    need(len(fitted) == len(boxes), "Incomplete layout")
    for label, keys in double_balloons(entries).items():
        gap = 2 * plan["ppi"] / 72
        smallest = min(fitted[k]["size_px"] for k in keys)
        # Keep explicit locks. A smaller automatic layout may have room to grow.
        floor = max([smallest] + [fitted[k]["size_px"] - gap for k in keys if "size" in entries[k]])
        for key in keys:
            item = fitted[key]
            if not floor <= item["size_px"] <= floor + gap and "size" not in entries[key]:
                fitted[key] = fit(key, item["text"], (floor, floor + gap))
        check_double_sizes(label, [fitted[k] for k in keys])

    seen = {}
    pixels = 0
    for key, item in fitted.items():
        page = item["page"]
        x, y, right, bottom = item["type_bbox"]
        pixels += (right - x) * (bottom - y)
        need(pixels <= 100_000_000, "Layout exceeds Viewer limit of 100 million pixels")
        for old in seen.setdefault(page, []):
            need(
                not lettering.overlap(old["type_bbox"], item["type_bbox"]),
                f"{key} overlaps {old['id']}. Review both chambers",
            )
        for other, (p, source) in boxes.items():
            if p["page"] == page and other != key:
                need(not lettering.overlap(source, item["type_bbox"]), f"{key} crosses OCR {other}")
        seen[page].append(item)
        doc["items"].append(item)
    return doc


def previews(folder, paths, doc):
    from PIL import Image, ImageDraw

    folder.mkdir(parents=True, exist_ok=True)
    for page, path in paths.items():
        group = [e for e in doc["items"] if e["page"] == page]
        with Image.open(path) as src:
            view = src.convert("RGBA")
        guides = view.copy()
        # A QA mock only. Never use this flat backing as an image repair.
        for e in group:
            x, y, r, b = e["source_bbox"]
            edge = [view.getpixel((a, c)) for a in range(x, r) for c in (y, b - 1)]
            edge.extend(view.getpixel((a, c)) for c in range(y, b) for a in (x, r - 1))
            view.paste(Counter(edge).most_common(1)[0][0], (x, y, r, b))
        for e in group:
            layer = Image.open(io.BytesIO(base64.b64decode(e["png"]))).convert("RGBA")
            layer.save(folder / (e["id"] + ".png"))
            view.alpha_composite(layer, tuple(e["type_bbox"][:2]))
        view.convert("RGB").save(folder / (page + ".preview.png"))
        draw = ImageDraw.Draw(guides)
        for e in group:
            for key, color in (
                ("source_bbox", "#f67628"),
                ("safe_bbox", "#009870"),
                ("type_bbox", "#2652ff"),
            ):
                x, y, r, b = e[key]
                shape = draw.ellipse if key == "safe_bbox" and e["shape"] == "ellipse" else draw.rectangle
                shape((x, y, r - 1, b - 1), outline=color, width=1)
        guides.convert("RGB").save(folder / (page + ".guides.png"))


def process(args, paths, boxes, regions_sha, pairs=None, trans_sha=None, generate=False):
    prepared = inputs(args, paths, boxes, regions_sha)
    if prepared is None:
        return
    plan, presets, plan_sha = prepared
    root, chapter = args.root, args.chapter
    work = root / "QA/_work" / chapter / "typeset"
    plan_form = form(paths, plan["items"], "plan_sha256", plan_sha)
    if pairs is None:
        write(work / "plan.review.template.json", encode(plan_form))
        approved = reviewed(
            root / "QA/OCR" / (chapter + ".typeplan.review.json"), plan_form, boxes, plan["items"]
        )
        return dict(reviewed=approved, count=len(boxes), plan_sha256=plan_sha)
    doc = render(args, boxes, plan, presets, plan_sha, pairs, trans_sha)
    raw = encode(doc)
    need(len(raw) <= 128 << 20, "Layout exceeds Viewer limit of 128 MiB")
    digest = sha(raw)
    folder = work / digest[:16]
    draft = folder / (chapter + "_typeset.json")
    review = form(paths, plan["items"], "typeset_sha256", digest)
    if generate:
        previews(folder, paths, doc)
        write(draft, raw)
        write(folder / "review.template.json", encode(review))
        flags = {e["id"]: issues for e in doc["items"] if (issues := lettering.layout_flags(e))}
        write(folder / "layout_flags.json", encode(flags))
        if flags:
            print(f"Review {len(flags)} lettering choices in {folder / 'layout_flags.json'}")
        print(draft)
        return
    need(draft.is_file() and draft.read_bytes() == raw, "Run typeset and review the current draft")
    approved = reviewed(
        root / "QA/BAN_DICH" / (chapter + ".typeset.review.json"),
        review,
        boxes,
        {e["id"]: e for e in doc["items"]},
    )
    return dict(reviewed=approved, sha256=digest, plan_sha256=plan_sha, count=len(boxes), raw=raw)
