"""Regression tests for the optional TPL pipeline. Run with Python, Pillow and fonttools."""

import base64
from io import BytesIO
from pathlib import Path
import struct
import tempfile
import unittest
from types import SimpleNamespace

from PIL import Image, ImageFont
from fontTools.ttLib import TTFont
import lettering
import tool_presets
import typesetting


def specimen(name):
    def size(n):
        return struct.pack(">I", n)

    def key(s):
        return size(len(s)) + s.encode("ascii")

    def text(s):
        return size(len(s) + 1) + s.encode("utf-16-be") + b"\0\0"

    def obj(cls, fields):
        return text("") + key(cls) + size(len(fields)) + b"".join(key(k) + v for k, v in fields.items())

    style = obj(
        "TxtS",
        {
            "fontPostScriptName": b"TEXT" + text(name),
            "Sz  ": b"UntF#Pnt" + struct.pack(">d", 22),
            "syntheticItalic": b"bool\x01",
        },
    )
    desc = obj(
        "typeCreateOrEditTool", {"textToolCharacterOptions": b"Objc" + obj("null", {"TxtS": b"Objc" + style})}
    )
    body = size(2) + text("Crop") + size(16) + obj("cropTool", {}) + text("0. Chính") + size(16) + desc
    return b"8BTP" + size(3) + size(1) + b"8BIMtptp" + size(len(body)) + body + bytes(-len(body) % 4)


class Tests(unittest.TestCase):
    def test_binary(self):
        data = specimen("Regular")
        p = tool_presets.catalog(data)
        self.assertEqual(list(p), [2])
        self.assertEqual(p[2]["name"], "0. Chính")
        self.assertEqual(p[2]["size"], 22)
        self.assertEqual(tool_presets.catalog(data.replace(b"#Pnt", b"#Pxl"))[2]["unit"], "px")
        for bad in (data[:-12], b"JPEG" + data[4:], data.replace(b"UntF", b"oops")):
            with self.assertRaises(ValueError):
                tool_presets.catalog(bad)

    def test_typeset(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / "sample.ttf"
            path.write_bytes(ImageFont.load_default().font_bytes)
            with TTFont(path) as tt:
                name = tt["name"].getDebugName(6)
            preset = tool_presets.catalog(specimen(name))[2]
            face = lettering.fonts_for({name: preset}, [Path(d)])[name]
            e = dict(safe_bbox=[1, 1, 195, 185], shape="ellipse", stroke_px=2, stroke_color="#FFFFFF")
            item = lettering.compose("Are you coming?", preset, e, face, 72)
            self.assertEqual(" ".join(item["lines"]), item["text"])
            self.assertGreater(item["size_px"], preset["size"])
            box = item["type_bbox"]
            self.assertTrue(lettering.inside(box, e["safe_bbox"]))
            self.assertLessEqual(abs(item["optical_center"][0] - 98), 1)
            self.assertLessEqual(abs(item["optical_center"][1] - 93), 1)
            x, y, right, bottom = e["safe_bbox"]
            width, height = right - x - 2 * item["padding"], bottom - y - 2 * item["padding"]
            for line in item["line_boxes"]:
                for px in (line[0], line[2]):
                    for py in (line[1], line[3]):
                        self.assertLessEqual(
                            ((2 * px - x - right) / width) ** 2 + ((2 * py - y - bottom) / height) ** 2,
                            1,
                        )
            with Image.open(BytesIO(base64.b64decode(item["png"]))) as im:
                self.assertEqual(im.size, (box[2] - box[0], box[3] - box[1]))
                self.assertEqual(im.getchannel("A").getbbox(), (2, 2, im.width - 2, im.height - 2))
            wide = dict(safe_bbox=[0, 0, 460, 132], shape="rect")
            short = lettering.compose("Yes, I do.", preset, wide, face, 72, 1284)
            self.assertEqual(short["lines"], ["Yes, I do."])
            self.assertGreater(short["size_px"], 42.5)
            self.assertLessEqual(short["size_px"], 51.5)
            legacy = lettering.compose("Are you coming?", preset, {**e, "size": 8}, face, 72)
            self.assertEqual(legacy["size_px"], 8)
            for size in (0, 5, 220):
                changed = dict(preset, size=size, leading_pt=2 * size, align="left")
                self.assertEqual(item, lettering.compose("Are you coming?", changed, e, face, 72))
            bold = lettering.compose(
                "Big and bold",
                dict(preset, bold=True),
                dict(e, shape="rect", lines=["Big and bold"]),
                face,
                72,
            )
            x0, _, x1, _ = bold["line_boxes"][0]
            self.assertLessEqual(1.06 * (x1 - x0), right - x - 2 * bold["padding"])
            too_big = {**e, "size": 500}
            with self.assertRaises(ValueError):
                lettering.compose("Test", preset, too_big, face, 72)
            long_text = "This is a very long sentence that needs several lines"
            long_item = lettering.compose(
                long_text, preset, {"safe_bbox": [1, 1, 90, 60], "shape": "ellipse"}, face, 72
            )
            self.assertLess(long_item["size_px"], preset["size"] * 0.75)
            self.assertTrue(lettering.inside(long_item["type_bbox"], [1, 1, 90, 60]))
            with self.assertRaises(ValueError):
                lettering.compose("Test", preset, {**e, "lines": ["wrong"]}, face, 72)
            with self.assertRaises(ValueError):
                lettering.compose("Can ? I", preset, {**e, "lines": ["Can", "? I"]}, face, 72)
            with self.assertRaises(ValueError):
                lettering.compose("Test", preset, {**e, "lines": []}, face, 72)
            with self.assertRaises(ValueError):
                lettering.compose("Unbreakable", preset, {**e, "safe_bbox": [1, 1, 20, 16]}, face, 72)
            with self.assertRaises(ValueError):
                lettering.compose("Missing \U00020000", preset, e, face, 72)

    def test_egg_and_caption(self):
        egg = [55, 92, 100, 92, 55]
        waist = [95, 96, 54, 92, 96]
        flat = [100] * 5
        for bad in (waist, flat, [100, 82, 72, 62, 55]):
            self.assertLess(lettering.contour(egg, "ellipse", 0.7), lettering.contour(bad, "ellipse", 0.7))
        self.assertLess(lettering.contour(flat, "rect", 1), lettering.contour(flat, "ellipse", 1))
        self.assertLess(lettering.profile(5, "ellipse", 0.5)[0], lettering.profile(5, "ellipse", 2)[0])
        lines = ["Là tớ!", "Kei đây", "mà!"]
        self.assertLess(
            lettering.layout_cost(lines, [167, 210, 100], 223, 326, 457, "ellipse"),
            lettering.layout_cost(["Là tớ! Kei", "đây mà!"], [265, 215], 102, 326, 457, "ellipse"),
        )
        item = dict(
            safe_bbox=[0, 0, 300, 500],
            shape="ellipse",
            text="a b c",
            lines=["a", "b", "c"],
            line_boxes=[[0, 0, 220, 30], [0, 35, 105, 65], [0, 70, 204, 100]],
            preset={"bold": True},
        )
        self.assertEqual(
            set(lettering.layout_flags(item)),
            {"pinched_middle", "wide_edge", "flat_in_tall_chamber", "underfilled", "faux_bold"},
        )

    def test_phrases(self):
        sentence = "Tớ là người hùng của người hùng"
        locked = lettering.keep_breaks(sentence, ["người hùng"])
        self.assertEqual(locked, {3, 6})

        def candidates(lines=None):
            return list(lettering.line_options(sentence, len, 17, 40, 5, "ellipse", lines, locked))

        self.assertTrue(candidates())
        for lines in candidates():
            self.assertEqual(sum(line.count("người hùng") for line in lines), 2)
            self.assertEqual(" ".join(lines), sentence)
        with self.assertRaisesRegex(ValueError, "protected"):
            candidates(["Tớ là người", "hùng của người hùng"])
        for bad in ("người hùng", [None], ["người"], ["người khác"], ["người  hùng"]):
            with self.assertRaises(ValueError):
                lettering.keep_breaks(sentence, bad)

    def test_weight_and_outline(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / "sample.ttf"
            path.write_bytes(ImageFont.load_default().font_bytes)
            with TTFont(path) as tt:
                name = tt["name"].getDebugName(6)
            raw = dict(
                tool_presets.catalog(specimen(name))[2],
                bold=True,
                stroke_pt=2,
                color="#000000",
                stroke_color="#101010",
                style="Regular",
            )
            regular = typesetting.effective_preset(raw, {})
            self.assertFalse(regular["bold"])
            self.assertTrue(raw["bold"] and regular["italic"])
            self.assertTrue(typesetting.effective_preset(raw, {"faux_bold": True})["bold"])
            for bad in (dict(raw, style="Bold"), dict(raw, font="Family-Heavy"), dict(raw, bold=False)):
                with self.assertRaises(ValueError):
                    typesetting.effective_preset(bad, {"faux_bold": True})
            face = lettering.fonts_for({name: regular}, [Path(d)])[name]
            e = dict(safe_bbox=[0, 0, 250, 400], shape="ellipse", kind="emphasis", keep_together=["It is"])
            item = lettering.compose("It is me! Kei here!", regular, e, face, 72, 1284)
            self.assertEqual(item["stroke_px"], 0)
            self.assertGreaterEqual(len(item["lines"]), 3)
            self.assertIn("It is", item["lines"][0])
            with self.assertRaisesRegex(ValueError, "Stroke matches"):
                lettering.compose("It is me!", regular, dict(e, stroke_px=2), face, 72)
            light = lettering.compose(
                "It is me!", regular, dict(e, stroke_px=2, stroke_color="#FFFFFF"), face, 72
            )
            self.assertEqual(light["stroke_px"], 2)

    def test_double_balloon(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / "sample.ttf"
            path.write_bytes(ImageFont.load_default().font_bytes)
            with TTFont(path) as tt:
                name = tt["name"].getDebugName(6)
            preset = tool_presets.catalog(specimen(name))[2]
            args = SimpleNamespace(chapter="sample", font_dir=[Path(d)])
            page = dict(page="01", width=1200, height=500)
            boxes, entries = {}, {}
            for n, x in enumerate((0, 400, 800), 1):
                key = f"{n:04d}-01"
                boxes[key] = (page, [x + 100, 80, x + 125, 160])
                entries[key] = dict(
                    page="01",
                    preset_id=2,
                    kind="dialogue",
                    shape="ellipse",
                    safe_bbox=[x, 10, x + 300, 280],
                )
            a, b, single = entries.values()
            a["double_balloon"] = b["double_balloon"] = "D1"
            plan = dict(items=entries, ppi=144, regions_sha256="r", tpl_sha256="t")
            pairs = {"01": [("", "Hello"), ("", "Wait"), ("", "Wait")]}

            def run():
                return typesetting.render(args, boxes, plan, {2: preset}, "p", pairs, "v")["items"]

            a["size"] = 10
            result = run()
            self.assertEqual([e["size_pt"] for e in result[:2]], [10, 12])
            self.assertEqual(result[1]["size_px"], 24)
            self.assertGreater(result[2]["size_pt"], 12)
            b["size"] = 12
            self.assertEqual(run()[1]["size_pt"], 12)
            b["size"] = 12.01
            with self.assertRaisesRegex(ValueError, "2 pt"):
                run()
            single["double_balloon"] = "D1"
            with self.assertRaisesRegex(ValueError, "two distinct"):
                typesetting.double_balloons(entries)
            del single["double_balloon"], b["double_balloon"]
            with self.assertRaisesRegex(ValueError, "two distinct"):
                typesetting.double_balloons(entries)
            entries["0001-02"] = dict(a)
            with self.assertRaisesRegex(ValueError, "two distinct"):
                typesetting.double_balloons(entries)
            b["double_balloon"] = "D1"
            self.assertEqual(len(typesetting.double_balloons(entries)["D1"]), 3)

    def test_typographic_family(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / "sample.ttf"
            with TTFont(BytesIO(ImageFont.load_default().font_bytes)) as font:
                info = font["name"]
                info.setName("My Family", 16, 3, 1, 0x409)
                requested = info.getDebugName(6) + "-[ ]"
                style = dict(family="My Family", style=info.getDebugName(2))
                font.save(path)
            found = lettering.fonts_for({requested: style}, [Path(d)])
            self.assertEqual(found[requested][0], path)

    def test_review(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / "review.json"
            page = dict(page="01", image="01.png", width=200, height=200)
            keys = ["0001-01", "0002-01"]
            boxes = {k: (page, [90, 50, 110, 90]) for k in keys}
            items = {
                k: dict(page="01", preset_id=2, safe_bbox=[20, 10, 180, 190], type_bbox=[32, 40, 135, 80])
                for k in keys
            }
            template = typesetting.form(["01", "02"], items, "typeset_sha256", "abc")

            def check(report):
                path.write_bytes(typesetting.encode(report))
                return typesetting.reviewed(path, template, boxes, items)

            report = dict(
                template,
                reviewer="fixture",
                pages={"01": "PASS", "02": "PASS"},
                items={
                    k: dict(
                        page="01", preset_id=2, safe_bbox=[22, 12, 180, 190], status="PASS", note="checked"
                    )
                    for k in keys
                },
            )
            self.assertTrue(check(report))
            for bad in (
                dict(report, reviewer=""),
                dict(report, typeset_sha256="stale"),
                dict(report, items={}),
                dict(report, pages={"01": "PASS"}),
            ):
                with self.assertRaises(ValueError):
                    check(bad)
            for item in items.values():
                item.update(double_balloon="D1", size_pt=12)
            with self.assertRaises(ValueError):
                check(report)
            for row in report["items"].values():
                row["double_balloon"] = "D1"
            self.assertTrue(check(report))
            items[keys[1]]["size_pt"] = 14.0001
            with self.assertRaisesRegex(ValueError, "2 pt"):
                check(report)
            items[keys[1]]["size_pt"] = 14
            self.assertTrue(check(report))
            report["items"][keys[0]]["safe_bbox"][0] = 33
            with self.assertRaises(ValueError):
                check(report)


if __name__ == "__main__":
    unittest.main()
