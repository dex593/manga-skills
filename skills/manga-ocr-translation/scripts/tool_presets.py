"""Read Photoshop 8BTP tool libraries. No Photoshop, JavaScript or external service."""

import struct
from pathlib import Path


def need(ok, message):
    if not ok:
        raise ValueError(message)


class Reader:
    def __init__(self, data):
        self.data, self.pos = data, 0

    def take(self, n):
        stop = self.pos + n
        need(stop <= len(self.data), f"Truncated TPL at {self.pos}")
        self.pos = stop
        return self.data[stop - n : stop]

    def num(self):
        return int.from_bytes(self.take(4), "big")

    def text(self):
        return self.take(2 * self.num()).decode("utf-16-be").rstrip("\x00")

    def key(self):
        return self.take(self.num() or 4).decode("latin1")

    def descriptor(self, depth=0):
        need(depth < 48, "Too many nested descriptors")
        self.text()
        item = {"_class": self.key()}
        for _ in range(self.num()):
            key = self.key()
            item[key] = self.value(depth + 1)
        return item

    def value(self, depth):
        need(depth < 48, "Too many nested TPL values")
        kind = self.take(4)
        if kind in (b"Objc", b"GlbO"):
            return self.descriptor(depth)
        if kind == b"VlLs":
            return [self.value(depth + 1) for _ in range(self.num())]
        if kind == b"TEXT":
            return self.text()
        if kind == b"enum":
            self.key()
            return self.key()
        if kind == b"bool":
            return self.take(1) != b"\0"
        if kind in (b"long", b"comp"):
            return int.from_bytes(self.take(4 if kind == b"long" else 8), "big", signed=True)
        if kind == b"doub":
            return round(struct.unpack(">d", self.take(8))[0], 4)
        if kind == b"UntF":
            return (self.take(4), round(struct.unpack(">d", self.take(8))[0], 4))
        if kind == b"UnFl":
            self.take(4)
            self.take(8 * self.num())
        elif kind in (b"tdta", b"alis", b"Pth "):
            self.take(self.num())
        elif kind in (b"type", b"GlbC"):
            self.text()
            self.key()
        elif kind == b"obj ":
            for _ in range(self.num()):
                form = self.take(4)
                if form in (b"Idnt", b"indx"):
                    self.take(4)
                    continue
                self.text()
                self.key()
                if form in (b"prop", b"Enmr"):
                    self.key()
                    if form == b"Enmr":
                        self.key()
                elif form == b"rele":
                    self.take(4)
                elif form == b"name":
                    self.text()
                else:
                    need(form == b"Clss", "Unsupported TPL reference")
        else:
            raise ValueError(f"Unsupported TPL field {kind!r} at {self.pos-4}")


def style(index, name, descriptor):
    opts = descriptor.get("textToolCharacterOptions", {})
    t = opts.get("TxtS") or opts.get("textStyle")
    if not t:
        return None
    paragraph = descriptor.get("textToolParagraphOptions", {}).get("paragraphStyle", {})

    def field(key, longname, default=None):
        return t.get(key, t.get(longname, default))

    def points(value):
        if isinstance(value, tuple):
            need(value[0] == b"#Pnt", f"Preset {index}: expected points")
            return value[1]
        return value

    def rgb(c):
        if c.get("_class") == "Grsc":
            gray = c["Gry "]
            need(0 <= gray <= 100, "Bad gray value")
            return "#" + ("%02X" % round(255 * (1 - gray / 100))) * 3
        need(c.get("_class", "RGBC") in ("RGBC", "RGBColor"), f"Preset {index}: expected RGB")
        values = [
            round(c.get(k, c.get(full, 0)))
            for k, full in (("Rd  ", "red"), ("Grn ", "green"), ("Bl  ", "blue"))
        ]
        need(all(0 <= n <= 255 for n in values), "Bad RGB value")
        return "#%02X%02X%02X" % tuple(values)

    angle = descriptor.get("textToolOptions", {}).get("textNewTextOrientation")
    vertical = descriptor["_class"] == "typeVerticalCreateOrEditTool" or angle == 1
    alignment = paragraph.get("Algn", paragraph.get("alignment", "Cntr"))
    if name.startswith("$$$/") and "=" in name:
        name = name.split("=", 1)[1]
    size = field("Sz  ", "size", 0)
    pixels = isinstance(size, tuple) and size[0] == b"#Pxl"
    return dict(
        id=index,
        name=name,
        vertical=vertical,
        font=t.get("fontPostScriptName", ""),
        family=field("FntN", "fontName", ""),
        style=field("FntS", "fontStyleName", ""),
        size=size[1] if pixels else points(size),
        unit="px" if pixels else "pt",
        scale_x=field("HrzS", "horizontalScale", 100),
        scale_y=field("VrtS", "verticalScale", 100),
        tracking=field("Trck", "tracking", 0),
        bold=t.get("syntheticBold", False),
        italic=t.get("syntheticItalic", False),
        color=rgb(field("Clr ", "color", {})),
        leading_pt=0 if t.get("autoLeading", True) else points(field("Ldng", "leading", 0)),
        auto_leading=paragraph.get("autoLeadingPercentage", 1.2),
        align={"Cntr": "center", "Left": "left", "Rght": "right"}.get(alignment, alignment),
        antialias={0: "none", 1: "crisp", 2: "strong", 8: "smooth", 16: "sharp"}.get(
            field("AntA", "antiAlias"), "smooth"
        ),
        stroke_pt=points(t.get("lineWidth", 0)) if t.get("Strk", False) else 0,
        stroke_color=rgb(t.get("strokeColor", {})),
    )


def catalog(data):
    reader = Reader(data)
    need(reader.take(4) == b"8BTP" and reader.num() in (1, 2, 3), "Invalid Photoshop TPL header")
    presets = {}
    for _ in range(reader.num()):
        need(reader.take(4) == b"8BIM", "Missing TPL block")
        tag, length = reader.take(4), reader.num()
        block = Reader(reader.take(length))
        if tag == b"tptp":
            for i in range(1, block.num() + 1):
                name = block.text()
                need(block.num() == 16, f"Preset {i}: unknown descriptor version")
                preset = style(i, name, block.descriptor())
                if preset:
                    need(i not in presets, "Ambiguous TPL indices")
                    presets[i] = preset
            need(block.pos == length, "Unexpected trailing preset data")
        if reader.pos < len(data):
            reader.take(-length % 4)
    need(presets and reader.pos == len(data), "Missing text presets or damaged TPL")
    return presets


def resolve(root, selected=None):
    if selected:
        path = Path(selected).resolve(strict=True)
    else:
        options = [p for p in root.iterdir() if p.is_file() and p.suffix.lower() == ".tpl"]
        need(len(options) <= 1, "Multiple TPL files. Specify --tpl PATH")
        if not options:
            return None
        path = options[0].resolve()
    need(
        path.suffix.lower() == ".tpl" and path.is_file() and path.stat().st_size <= 128 << 20,
        "Expected a Photoshop .tpl file up to 128 MiB",
    )
    return path
