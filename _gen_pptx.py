import json
from pptx import Presentation
from pptx.util import Inches, Pt
from pptx.dml.color import RGBColor
from pptx.enum.text import PP_ALIGN
from pptx.enum.shapes import MSO_SHAPE

# Load the plan
with open("/Users/trine/windborne/windborne_nail_forge_deck_plan.json", "r", encoding="utf-8") as f:
    deck = json.load(f)

prs = Presentation()
prs.slide_width = Inches(13.333)
prs.slide_height = Inches(7.5)

# Color palette
BG_COLOR = RGBColor(0xEE, 0xF0, 0xF5)
NAVY = RGBColor(0x2A, 0x2C, 0x54)
ACCENT = RGBColor(0x52, 0x7E, 0x96)
INK = RGBColor(0x23, 0x22, 0x2C)
INK_SOFT = RGBColor(0x70, 0x6F, 0x7A)
LINE = RGBColor(0xD5, 0xD8, 0xE2)

def add_bg(slide):
    bg = slide.background
    fill = bg.fill
    fill.solid()
    fill.fore_color.rgb = BG_COLOR

def add_navy_bar(slide):
    shape = slide.shapes.add_shape(MSO_SHAPE.RECTANGLE, Inches(0), Inches(0), prs.slide_width, Inches(0.08))
    shape.fill.solid()
    shape.fill.fore_color.rgb = NAVY
    shape.line.fill.background()

def add_snum(slide, num, total=12):
    txBox = slide.shapes.add_textbox(Inches(12.2), Inches(7.0), Inches(1.0), Inches(0.4))
    tf = txBox.text_frame
    p = tf.paragraphs[0]
    p.text = f"{num} / {total}"
    p.font.size = Pt(10)
    p.font.color.rgb = INK_SOFT
    p.alignment = PP_ALIGN.RIGHT

# Title slide
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide)
add_navy_bar(slide)

shape = slide.shapes.add_shape(MSO_SHAPE.RECTANGLE, Inches(0.6), Inches(1.5), Inches(0.12), Inches(4.5))
shape.fill.solid()
shape.fill.fore_color.rgb = NAVY
shape.line.fill.background()

txBox = slide.shapes.add_textbox(Inches(1.2), Inches(1.8), Inches(10.5), Inches(1.8))
tf = txBox.text_frame
tf.word_wrap = True
p = tf.paragraphs[0]
p.text = "Nail 锻造系统"
p.font.size = Pt(44)
p.font.bold = True
p.font.color.rgb = NAVY
p.space_after = Pt(8)
p2 = tf.add_paragraph()
p2.text = "把你的 AI 想法变成可交付的技能"
p2.font.size = Pt(26)
p2.font.color.rgb = ACCENT

txBox2 = slide.shapes.add_textbox(Inches(1.2), Inches(4.2), Inches(10.5), Inches(2.0))
tf2 = txBox2.text_frame
tf2.word_wrap = True
for t in ["Windborne · 独立站 AI 技能生产中台", "面向开发者 · 独立站主 · SaaS 创业者", "", "产品演示 · 2026"]:
    p = tf2.add_paragraph()
    p.text = t
    p.font.size = Pt(16) if "Windborne" in t else Pt(14)
    p.font.color.rgb = INK_SOFT
    p.space_after = Pt(8)

# Content slides
for sd in deck["slides"]:
    slide = prs.slides.add_slide(prs.slide_layouts[6])
    add_bg(slide)
    add_navy_bar(slide)
    add_snum(slide, sd["slide_number"])

    # Title
    txBox = slide.shapes.add_textbox(Inches(0.8), Inches(0.5), Inches(11.7), Inches(0.9))
    tf = txBox.text_frame
    tf.word_wrap = True
    p = tf.paragraphs[0]
    p.text = f"{sd['slide_number']}. {sd['title']}"
    p.font.size = Pt(32)
    p.font.bold = True
    p.font.color.rgb = NAVY

    # Key message
    txBox = slide.shapes.add_textbox(Inches(0.8), Inches(1.4), Inches(11.7), Inches(0.55))
    tf = txBox.text_frame
    tf.word_wrap = True
    p = tf.paragraphs[0]
    p.text = "✦  " + sd["key_message"]
    p.font.size = Pt(14)
    p.font.italic = True
    p.font.color.rgb = ACCENT

    # Body
    txBox = slide.shapes.add_textbox(Inches(0.8), Inches(2.1), Inches(11.7), Inches(3.4))
    tf = txBox.text_frame
    tf.word_wrap = True
    for i, line in enumerate(sd["body"].split('\n')):
        p = tf.paragraphs[0] if i == 0 else tf.add_paragraph()
        txt = line.strip()
        if txt:
            p.text = txt
            p.font.size = Pt(15)
            p.font.color.rgb = INK
            p.space_after = Pt(6)
        else:
            p.text = ""
            p.space_after = Pt(4)

    # Speaker notes
    txBox = slide.shapes.add_textbox(Inches(0.8), Inches(5.6), Inches(11.7), Inches(1.4))
    tf = txBox.text_frame
    tf.word_wrap = True
    p = tf.paragraphs[0]
    p.text = "—" * 60
    p.font.size = Pt(6)
    p.font.color.rgb = LINE
    p2 = tf.add_paragraph()
    p2.text = "🎤 " + sd["speaker_notes"]
    p2.font.size = Pt(11)
    p2.font.color.rgb = INK_SOFT

# Closing slide
slide = prs.slides.add_slide(prs.slide_layouts[6])
add_bg(slide)
add_navy_bar(slide)

shape = slide.shapes.add_shape(MSO_SHAPE.RECTANGLE, Inches(0.6), Inches(2.8), Inches(0.12), Inches(2.0))
shape.fill.solid()
shape.fill.fore_color.rgb = NAVY
shape.line.fill.background()

txBox = slide.shapes.add_textbox(Inches(1.2), Inches(2.8), Inches(10.5), Inches(1.5))
tf = txBox.text_frame
tf.word_wrap = True
p = tf.paragraphs[0]
p.text = "开始锻造"
p.font.size = Pt(40)
p.font.bold = True
p.font.color.rgb = NAVY
p.space_after = Pt(8)
p = tf.add_paragraph()
p.text = "你的第一个 Nail 免费 · 立即体验"
p.font.size = Pt(22)
p.font.color.rgb = ACCENT
p = tf.add_paragraph()
p.text = ""
p.space_after = Pt(16)
p = tf.add_paragraph()
p.text = "windborne.dev/forge"
p.font.size = Pt(18)
p.font.color.rgb = NAVY
p.font.bold = True

output_path = "/Users/trine/windborne/Windborne_Nail_Forge_Deck.pptx"
prs.save(output_path)
print(f"OK: {output_path}")
print(f"Slides: {len(prs.slides)} (title + 12 content + closing)")
