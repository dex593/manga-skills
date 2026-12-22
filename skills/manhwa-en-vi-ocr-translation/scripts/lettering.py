"""Font resolution, Vietnamese line breaking and exact alpha bounds for horizontal lettering."""

import base64
from functools import lru_cache
import hashlib
import io
import math
import os
from pathlib import Path
import re
import unicodedata

from tool_presets import need


def fonts_for(wanted, extra):
    try:
        from fontTools.ttLib import TTFont, TTLibError
    except ImportError as exc:
        raise ValueError("Install Pillow and fonttools before typesetting") from exc
    dirs = list(extra)
    if os.name == "nt":
        dirs.extend(
            [
                Path(os.environ["LOCALAPPDATA"]) / "Microsoft/Windows/Fonts",
                Path(os.environ["WINDIR"]) / "Fonts",
            ]
        )
    else:
        dirs.extend(
            Path(d).expanduser()
            for d in (
                "~/.fonts",
                "~/.local/share/fonts",
                "/usr/local/share/fonts",
                "/usr/share/fonts",
                "~/Library/Fonts",
                "/Library/Fonts",
                "/System/Library/Fonts",
            )
        )

    def key(name):
        return re.sub(r"[^\w]", "", name).casefold()

    names = set(wanted)
    found = {}
    hints = [key(ps).removesuffix("regular") for ps in names]
    for folder in dirs:
        if not folder.is_dir():
            continue
        files = sorted(
            (f for f in folder.rglob("*") if f.suffix.lower() in (".ttf", ".otf", ".ttc")),
            key=lambda f: (not any(key(f.stem).startswith(k) for k in hints), "-restored-" in f.name, str(f)),
        )
        for path in files:
            if names <= found.keys():
                return found
            try:
                with path.open("rb") as stream:
                    head = stream.read(12)
                count = int.from_bytes(head[8:12], "big") if head[:4] == b"ttcf" else 1
                for index in range(min(256, count)):
                    with TTFont(path, fontNumber=index, lazy=True) as font:
                        info = font["name"]
                        ps = info.getDebugName(6) or ""
                        family, subfamily = info.getDebugName(1), info.getDebugName(2)
                        names16 = (info.getDebugName(16) or family, info.getDebugName(17) or subfamily)
                        for requested in sorted(names - found.keys()):
                            style = wanted[requested]
                            if ps != requested and not (
                                key(ps) == key(requested)
                                and (style["family"], style["style"]) in ((family, subfamily), names16)
                            ):
                                continue
                            cmap = font.getBestCmap() or {}
                            found[requested] = (
                                path,
                                index,
                                {c for c, glyph in cmap.items() if glyph != ".notdef"},
                                hashlib.sha256(path.read_bytes()).hexdigest(),
                                ps,
                            )
            except (OSError, TTLibError, KeyError, UnicodeError):
                continue
    need(names <= found.keys(), "Missing exact PostScript fonts: " + ", ".join(sorted(names - found.keys())))
    return found


def inside(inner, outer):
    return all(inner[i] >= outer[i] and inner[i + 2] <= outer[i + 2] for i in (0, 1))


def overlap(a, b):
    return all(max(a[i], b[i]) < min(a[i + 2], b[i + 2]) for i in (0, 1))


def number(x, low, high, label):
    need(type(x) in (int, float) and low <= x <= high, f"Bad {label}: {x}")
    return x


def profile(n, shape, aspect):
    """Relative line widths. A tall balloon tapers more than a broad caption."""
    if n < 3:
        return [1.0] * n
    edge = 0.87 if shape == "rect" else min(0.78, max(0.51, 0.43 + 0.17 * aspect))
    return [1 - (1 - edge) * abs(2 * i / (n - 1) - 1) ** 2 for i in range(n)]


def contour(widths, shape, aspect):
    """Penalize a narrow waist, flipped shoulders and a peak on an outside line."""
    peak = max(widths)
    r = [w / peak for w in widths]
    n = len(r)
    if n <= 2:
        return 1.7 * (1 - min(r)) ** 2
    a, b = (n - 1) // 2, n // 2
    target = profile(n, shape, aspect)
    loss = sum((v - t) ** 2 for v, t in zip(r, target)) / n
    dip = max(min(max(r[:i]), max(r[i + 1 :])) - r[i] for i in range(1, n - 1))
    loss = 4 * loss + 10 * max(0, dip - 0.11) ** 2
    if shape == "ellipse":
        loss += 5 * (1 - max(r[a : b + 1])) ** 2
        loss += 2 * max(0, max(r[0], r[-1]) - 0.89) ** 2
    loss += 2 * max(0, abs(r[0] - r[-1]) - 0.22) ** 2
    return loss + 3 * sum(max(0, abs(u - v) - 0.43) ** 2 for u, v in zip(r, r[1:]))


def boundary_cost(line):
    word = line.split()[-1].casefold()
    if word in {"của", "với", "và", "những", "các", "một", "từng", "để", "tại", "vì", "về", "rằng"}:
        return 0.58
    return -0.18 if line[-1] in ",.!?;:…" else 0


def break_cost(lines):
    cost = sum(boundary_cost(line) for line in lines[:-1])
    if len(lines) >= 3:
        singles = sum(" " not in line and line[-1] not in "?!…." for line in lines)
        cost += 0.15 * singles + 0.45 * max(0, singles - 2)
        if len(lines) >= 4 and all(" " not in line for line in lines):
            cost += 1.15
    return cost


def layout_cost(lines, widths, ink_height, width, height, shape):
    peak = max(widths)
    cost = contour(widths, shape, width / height) + break_cost(lines)
    if len(" ".join(lines).split()) >= 3:
        ratio = (ink_height / height) / (peak / width)
        cost += 1.6 * max(0, abs(math.log(ratio / 0.92)) - 0.26) ** 2
        cost += 2.5 * max(0, 0.46 - ink_height / height) ** 2
    return cost + 0.055 * (len(lines) - 1)


def keep_breaks(text, phrases):
    """Only whole, adjacent words in the source may be tied together."""
    need(isinstance(phrases, list) and len(phrases) <= 100, "Bad keep_together list")
    words = text.split()
    locked = set()
    for phrase in phrases:
        need(isinstance(phrase, str) and 0 < len(phrase) <= 3000, "Invalid keep_together phrase")
        phrase = unicodedata.normalize("NFC", phrase)
        seq = phrase.split()
        need(2 <= len(seq) <= len(words) and phrase == " ".join(seq), "Invalid keep_together phrase")
        starts = [i for i in range(len(words)) if words[i : i + len(seq)] == seq]
        need(starts, f"Phrase absent from translation: {phrase}")
        for i in starts:
            locked.update(range(i + 1, i + len(seq)))
    return locked


def line_options(text, measure, width, height, leading, shape, forced, locked=()):
    """Keep several paths per break: the shortest prefix can make a poor silhouette."""
    if forced is not None:
        need(
            isinstance(forced, list)
            and 1 <= len(forced) <= 32
            and all(type(s) is str and s.strip() == s and s for s in forced)
            and " ".join(forced) == text,
            "Manual lines differ from translation",
        )
        need(
            all(line[0] not in ",.;:!?%)]}”" for line in forced[1:])
            and all(line[-1] not in "([{“" for line in forced[:-1]),
            "Manual line break separates punctuation",
        )
        need(
            all(sum(len(s.split()) for s in forced[:i]) not in locked for i in range(1, len(forced))),
            "Manual line splits a protected phrase",
        )
        yield forced
        return
    words = text.split(" ")
    count = len(words)
    need(all(words) and count <= 300, "Check spacing or split the long passage at a chamber")
    total = max(1, measure(text))
    scores = []
    space = measure(" ")
    limit = 5 if count <= 40 else 1
    for n in range(1, min(count - len(locked), 32, int(height / leading) + 1) + 1):
        if total > (width + space) * n + leading:
            continue
        weights = profile(n, shape, width / height)
        unit = max(1, total - (n - 1) * space) / sum(weights)
        states = {0: [(0, [])]}
        for row, weight in enumerate(weights):
            new = {}
            remaining = n - row - 1
            for start, paths in states.items():
                for end in range(start + 1 if remaining else count, count - remaining + 1):
                    if end in locked:
                        continue
                    line = " ".join(words[start:end])
                    w = measure(line)
                    if w > width + 0.15 * leading:
                        break
                    if (row and line[0] in ",.;:!?%)]}”") or (remaining and line[-1] in "([{“"):
                        continue
                    if n > 1 and not any(c.isalnum() for c in line):
                        continue
                    delta = ((w / unit) - weight) ** 2
                    if remaining:
                        delta += boundary_cost(line) * 0.45
                    options = new.setdefault(end, [])
                    for cost, lines in paths:
                        options.append((cost + delta, lines + [line]))
                    options.sort()
                    del options[limit:]
            if count > 40 and len(new) > 14:
                new = dict(sorted(new.items(), key=lambda pair: pair[1][0][0])[:14])
            states = new
            if not states:
                break
        for _, lines in states.get(count, []):
            widths = [measure(line) for line in lines]
            score = layout_cost(lines, widths, n * leading, width, height, shape)
            scores.append((score, lines))
    for _, lines in sorted(scores):
        yield lines


def compose(text, preset, entry, face, ppi, page_width=None, size_range=None):
    """Fit the chamber at page scale. The TPL supplies styling, never a size limit."""
    x, y, right, bottom = entry["safe_bbox"]
    short = min(right - x, bottom - y)
    need(short > 0, "Invalid safe chamber")
    page = page_width or max(320, 6 * short)
    kind = entry.get("kind", "dialogue")
    # Keep short interjections comparable to surrounding speech on the same page.
    ratio = {
        "emphasis": 0.052,
        "whisper": 0.022,
        "thought": 0.030,
        "narration": 0.028,
        "fear": 0.033,
        "title": 0.075,
    }.get(kind, 0.033)
    high = min(1024, max(12, page * ratio, short * 0.105))
    if kind == "dialogue":
        words = len(text.split())
        if entry["shape"] == "ellipse" and words == 1:
            high = min(1024, max(high, min(short * 0.20, page * 0.04)))
        elif entry["shape"] == "rect" and right - x >= 2 * (bottom - y) and words <= 4:
            # Short dialogue across artwork can use the vertical space without creating an orphan.
            high = min(1024, max(high, min(short * 0.40, page * 0.04)))
    low = max(6, min(high, page * (0.010 if kind == "whisper" else 0.012)))
    high = max(low, round(high * 2) / 2)
    if "size" in entry:
        pixels = number(entry["size"], 0.01, 100000, "size")
        if preset["unit"] == "pt":
            pixels *= ppi / 72
        low = high = number(pixels, 6, 1024, "pixel size")

    if size_range is not None:
        low, high = max(low, size_range[0]), min(high, size_range[1])
        need(low <= high, "Double balloon: locked size or readability floor exceeds the 2 pt limit")

    normalized = unicodedata.normalize("NFC", text)
    need(normalized and len(normalized) <= 3000 and normalized.isprintable(), "Invalid translation fragment")
    locked = keep_breaks(normalized, entry.get("keep_together", []))

    def attempt(px):
        return _render(text, preset, entry, face, ppi, px, locked)

    best = attempt(high)
    if best is not None:
        return _balance(best, attempt, low, entry)
    lo, hi = math.ceil(2 * low), math.ceil(2 * high) - 1
    while lo <= hi:
        mid = (lo + hi) // 2
        result = attempt(mid / 2)
        if result is None:
            hi = mid - 1
        else:
            best = result
            lo = mid + 1
    need(best is not None, "Cannot fit readable text. Recheck chamber, font and breaks.")
    return _balance(best, attempt, low, entry)


def _balance(best, attempt, low, entry):
    """Compare real ink across nearby sizes, including alternatives to flat two-line stacks."""
    if "lines" in entry or "size" in entry or len(best["text"].split()) < 3:
        return best
    largest = best["size_px"]

    def cost(item):
        return ink_cost(item, entry) + 3.2 * math.log(largest / item["size_px"])

    for ratio in (0.96, 0.91, 0.85, 0.80):
        size = round(largest * ratio * 2) / 2
        if low <= size < largest:
            candidate = attempt(size)
            if candidate and cost(candidate) < cost(best):
                best = candidate
    return best


def layout_flags(item):
    """Review signals only. A shout or a single long word can warrant a different silhouette."""
    boxes = item["line_boxes"]
    widths = [c - a for a, _, c, _ in boxes]
    peak = max(widths)
    x, y, r, b = item["safe_bbox"]
    height = boxes[-1][3] - boxes[0][1]
    flags = []
    if any(
        w < 0.74 * min(max(widths[:i]), max(widths[i + 1 :]))
        for i, w in enumerate(widths)
        if 0 < i < len(widths) - 1
    ):
        flags.append("pinched_middle")
    if len(widths) >= 3 and item["shape"] == "ellipse" and max(widths[1:-1]) < 0.87 * peak:
        flags.append("wide_edge")
    if len(item["text"].split()) >= 3:
        if height < 0.36 * (b - y) and peak > 0.64 * (r - x) and b - y > 1.15 * (r - x):
            flags.append("flat_in_tall_chamber")
        if peak * height < 0.17 * (r - x) * (b - y):
            flags.append("underfilled")
        if len(widths) >= 4 and sum(" " not in line for line in item["lines"]) >= len(widths) - 1:
            flags.append("fragmented")
    if item["preset"]["bold"]:
        flags.append("faux_bold")
    return flags


def ink_cost(item, entry):
    x, y, r, b = entry["safe_bbox"]
    boxes = item["line_boxes"]
    return layout_cost(
        item["lines"],
        [c - a for a, _, c, _ in boxes],
        boxes[-1][3] - boxes[0][1],
        r - x,
        b - y,
        entry["shape"],
    )


def _render(text, preset, entry, face, ppi, px, locked):
    from PIL import Image, ImageDraw, ImageFont, ImageFilter

    path, index, cmap, font_sha, actual = face
    normalized = unicodedata.normalize("NFC", text)
    missing = sorted({c for c in normalized if ord(c) not in cmap})
    need(not missing, f"{preset['font']} lacks glyphs {missing}")
    x, y, x1, y1 = entry["safe_bbox"]
    width, height = x1 - x, y1 - y
    pad = max(
        2,
        math.ceil((0.060 if entry["shape"] == "ellipse" else 0.045) * min(width, height)),
        entry.get("padding", 0),
    )
    w, h = width - 2 * pad, height - 2 * pad
    need(w > 0 and h > 0 and width * height <= 16000000, "Invalid type area")
    factor = ppi / 72
    color = entry.get("color", preset["color"])
    stroke = entry.get("stroke_color", preset["stroke_color"])
    need(
        all(isinstance(c, str) and re.fullmatch("#[a-fA-F0-9]{6}", c) for c in (color, stroke)), "Invalid RGB"
    )
    outline = number(entry.get("stroke_px", round(preset["stroke_pt"] * factor)), 0, 32, "stroke")
    need(type(outline) is int, "Use integer stroke_px")
    if outline and max(abs(int(color[i : i + 2], 16) - int(stroke[i : i + 2], 16)) for i in (1, 3, 5)) < 24:
        need("stroke_px" not in entry, "Stroke matches lettering color. Remove stroke or change the color.")
        outline = 0
    sx, sy = [number(preset[k], 10, 500, k) / 100 for k in ("scale_x", "scale_y")]
    align = entry.get("align", "center" if entry["shape"] == "ellipse" else preset["align"])
    need(align in ("left", "center", "right"), "Choose left/center/right")
    shape = entry["shape"]
    scale = 3
    ft = ImageFont.truetype(
        str(path), max(1, round(px * scale)), index=index, layout_engine=ImageFont.Layout.BASIC
    )
    # Recompute spacing in pixels; a fixed leading from the original print
    # document would also depend on its old point size and resolution.
    lead = px * min(1.4, max(1.05, number(preset["auto_leading"], 0, 100, "auto leading"))) * min(1.0, sy)
    leading = round(number(lead, 1, 8192, "leading"))
    tracking = number(preset["tracking"], -500, 2000, "tracking") * px * scale / 1000
    bold = max(1, round(px * scale * 0.025)) if preset["bold"] else 0
    slant = 0.21 if preset["italic"] else 0

    @lru_cache(maxsize=8192)
    def measure(s):
        return max(1, (ft.getlength(s) + tracking * (len(s) - 1) + 2 * bold) * sx / scale + 2 * outline)

    @lru_cache(maxsize=128)
    def glyphs(s):
        left, top, right, bottom = ft.getbbox(s, anchor="ls", stroke_width=bold)
        gap = max(6, 2 * bold + 3)
        sw = math.ceil(right - left + abs(tracking) * (len(s) - 1)) + 2 * gap
        sh = bottom - top + 2 * gap
        need(0 < sw * sh <= 24000000, "Line too large")
        mask = Image.new("L", (sw, sh))
        pen = ImageDraw.Draw(mask)
        origin = gap - left + max(0, -tracking * (len(s) - 1))
        if tracking:
            advance = 0
            for c in s:
                pen.text((origin + advance, gap - top), c, 255, font=ft, anchor="ls", stroke_width=bold)
                advance += ft.getlength(c) + tracking
        else:
            pen.text((origin, gap - top), s, 255, font=ft, anchor="ls", stroke_width=bold)
        if slant:
            mask = mask.transform(
                (sw + math.ceil(sh * slant), sh),
                Image.Transform.AFFINE,
                (1, slant, -sh * slant, 0, 1, 0),
                Image.Resampling.BICUBIC,
            )
        need(mask.width * mask.height * sx * sy / scale**2 <= 16000000, "Scaled line too large")
        mask = mask.resize(
            (max(1, round(mask.width * sx / scale)), max(1, round(sh * sy / scale))), Image.Resampling.BOX
        )
        if preset["antialias"] == "none":
            mask = mask.point(lambda p: 255 if p >= 128 else 0)
        elif preset["antialias"] in ("strong", "sharp", "crisp"):
            mask = mask.point(lambda p: max(0, min(255, (p - 100) * 1.25 + 110)) if p else 0)
        box = mask.getbbox()
        need(box, "Line without visible ink")
        pos = round((top - gap) * sy / scale) + box[1] - outline
        mask = mask.crop(box)
        ink = Image.new("RGBA", mask.size, color)
        ink.putalpha(mask)
        if outline:
            alpha = Image.new("L", (mask.width + 2 * outline, mask.height + 2 * outline))
            alpha.paste(mask, (outline, outline))
            base = Image.new("RGBA", alpha.size, stroke)
            base.putalpha(alpha.filter(ImageFilter.MaxFilter(2 * outline + 1)))
            base.alpha_composite(ink, (outline, outline))
            ink = base
        return ink, pos

    best = None
    tried = 0
    for lines in line_options(normalized, measure, w, h, leading, shape, entry.get("lines"), locked):
        if len(lines) > 1 and (len(lines) - 1) * leading > h + px:
            continue
        if any(measure(s) > w + px for s in lines):
            continue
        if len(lines) > 1 and any(not any(c.isalnum() for c in s) for s in lines):
            continue
        parts = [glyphs(s) for s in lines]
        spacing = leading
        for (prior, dy), (_, next_dy) in zip(parts, parts[1:]):
            spacing = max(spacing, prior.height + dy - next_dy + max(2, round(px * 0.055)))
        lw = max(im.width for im, _ in parts)
        top = min(i * spacing + offset for i, (_, offset) in enumerate(parts))
        bottom = max(i * spacing + offset + im.height for i, (im, offset) in enumerate(parts))
        # Photoshop's faux bold also increases advance widths on recomposition.
        # On long runs this grows with the number of letters, unlike a mask stroke.
        reserve = math.ceil(lw * 0.06) if bold else 0
        if lw + reserve > w or bottom - top > h:
            continue
        patches, local_bounds = [], []
        for i, (im, offset) in enumerate(parts):
            dx = {"center": (lw - im.width) // 2, "left": 0, "right": lw - im.width}[align] + 2
            dy = 2 + i * spacing + offset - top
            rect = [dx, dy, dx + im.width, dy + im.height]
            if local_bounds and rect[1] <= local_bounds[-1][3]:
                break
            local_bounds.append(rect)
            patches.append((im, (dx, dy)))
        if len(patches) != len(lines):
            continue
        canvas = Image.new("RGBA", (lw + 4, bottom - top + 4))
        for im, point in patches:
            canvas.alpha_composite(im, point)
        alpha = canvas.getchannel("A")

        # Project alpha onto each axis in Pillow. Limit optical correction so
        # asymmetric lines cannot pull the block against one side of the bubble.
        def center(length, start, extent, axis):
            weights = alpha.resize(axis, Image.Resampling.BOX).tobytes()
            mass = sum(weights)
            optical = sum((i + 0.5) * w for i, w in enumerate(weights)) / mass if mass else length / 2
            adjust = min(extent * 0.025, (extent - length) / 2 - pad + 2)
            shift = max(-adjust, min(adjust, length / 2 - optical))
            return round(start + (extent - length) / 2 + shift), optical

        box_x, cx = center(canvas.width, x, width, (canvas.width, 1))
        box_y, cy = center(canvas.height, y, height, (1, canvas.height))
        geometric = (x + (width - canvas.width) // 2, y + (height - canvas.height) // 2)
        for box_x, box_y in ((box_x, box_y), geometric):
            bounds = [[a + box_x, b + box_y, c + box_x, d + box_y] for a, b, c, d in local_bounds]
            if shape == "rect" or all(
                ((2 * a - x - x1) / w) ** 2 + ((2 * b - y - y1) / h) ** 2 <= 1
                for rect in bounds
                for a in (rect[0], rect[2])
                for b in (rect[1], rect[3])
            ):
                break
        else:
            continue
        box = [box_x, box_y, box_x + canvas.width, box_y + canvas.height]
        layout = dict(
            text=text,
            lines=lines,
            type_bbox=box,
            line_boxes=bounds,
            padding=pad,
            ppi=ppi,
            size_pt=round(px / factor, 4),
            size_px=round(px, 4),
            leading_px=spacing,
            baseline_y=box[1] + 2 - top,
            color=color,
            stroke_px=outline,
            stroke_color=stroke,
            align=align,
            optical_center=[round(box_x + cx, 3), round(box_y + cy, 3)],
            font_sha256=font_sha,
            resolved_font=actual,
        )
        score = ink_cost(layout, entry)
        if best is None or score < best[0]:
            best = (score, layout, canvas)
        tried += 1
        if tried >= 5:
            break
    if best is None:
        return None
    _, layout, canvas = best
    stream = io.BytesIO()
    canvas.save(stream, "PNG")
    layout["png"] = base64.b64encode(stream.getvalue()).decode("ascii")
    return layout
