#!/usr/bin/env python3
"""gen_cards.py — Flashcard lexicon generator for XinChao.

Generates Go source files (seed_ja.go / seed_vi.go / seed_en.go) from
structured deck/card definitions. Run from the repo root:

    python3 scripts/gen_cards.py

Then format and validate:

    gofmt -w server-go/internal/flashcard/seed_*.go
    go test ./server-go/internal/flashcard/ -run TestSeedDataQuality

Design principles:
- One PrebuiltDeck per theme × level slice (~30-60 cards each).
- Card fields: FrontText (target language), BackText (Chinese gloss),
  Pronunciation (romanization), ExampleSentence (target language).
- No duplicate FrontText within a language (enforced by validation test).
- SortOrder is global ascending per language.
"""

from dataclasses import dataclass, field
from pathlib import Path
from textwrap import dedent

ROOT = Path(__file__).resolve().parent.parent
SEED_DIR = ROOT / "server-go" / "internal" / "flashcard"


# ─── Data model ──────────────────────────────────────────────────────────────

@dataclass
class Card:
    front: str
    back: str
    pron: str = ""
    example: str = ""
    example_zh: str = ""
    ipa: str = ""       # IPA phonetic notation (vi/en)
    furigana: str = ""  # Kana reading for Japanese kanji
    pinyin: str = ""    # Pinyin for Chinese text


@dataclass
class Deck:
    title: str
    lang: str
    description: str
    sort: int
    cards: list[Card] = field(default_factory=list)


# ─── Go code renderer ────────────────────────────────────────────────────────

def card_line(c: Card, indent: str = "\t\t\t\t") -> str:
    f = c.front.replace('"', '\\"')
    b = c.back.replace('"', '\\"')
    p = c.pron.replace('"', '\\"')
    e = c.example.replace('"', '\\"')
    z = c.example_zh.replace('"', '\\"')
    i = c.ipa.replace('"', '\\"')
    fg = c.furigana.replace('"', '\\"')
    py = c.pinyin.replace('"', '\\"')
    parts = [f'FrontText: "{f}"', f'BackText: "{b}"']
    if p: parts.append(f'Pronunciation: "{p}"')
    if i: parts.append(f'IPA: "{i}"')
    if fg: parts.append(f'Furigana: "{fg}"')
    if py: parts.append(f'Pinyin: "{py}"')
    if e: parts.append(f'ExampleSentence: "{e}"')
    if z: parts.append(f'ExampleTranslation: "{z}"')
    return indent + '{' + ', '.join(parts) + '},\n'


def render_decks(lang: str, decks: list[Deck]) -> str:
    var_name = {"ja": "jaDecksExpanded", "vi": "viDecksExpanded", "en": "enDecksExpanded"}[lang]
    lines = [
        "package flashcard\n\n",
        f"// Auto-generated expanded seed data ({lang}) — DO NOT EDIT.\n",
        f"// Regenerate: python3 scripts/gen_cards.py && gofmt -w server-go/internal/flashcard/seed_*.go\n\n",
        f"var {var_name} = []PrebuiltDeck{{\n",
    ]
    for i, d in enumerate(decks, 1):
        lines.append(f"\t// ─── {i}. {d.title} ───\n")
        lines.append("\t{\n")
        lines.append(f'\t\tTitle: "{d.title}", Language: "{d.lang}", ')
        lines.append(f'Description: "{d.description}", SortOrder: {d.sort},\n')
        lines.append("\t\tCards: []PrebuiltCard{\n")
        for c in d.cards:
            lines.append(card_line(c))
        lines.append("\t\t},\n")
        lines.append("\t},\n\n")
    lines.append("}\n")
    return "".join(lines)


def write_seed(lang: str, decks: list[Deck]) -> None:
    content = render_decks(lang, decks)
    out = SEED_DIR / f"seed_{lang}.go"
    out.write_text(content, encoding="utf-8")
    total = sum(len(d.cards) for d in decks)
    print(f"  {lang}: {len(decks)} decks, {total} cards → {out}")


# ─── Prompt template (for AI-assisted generation) ────────────────────────────

PROMPT_TEMPLATE = dedent("""\
You are a lexicographer creating flashcard data for a language learning app.
Generate {count} flashcard entries for: {topic} ({level}).

Output ONLY a JSON array. Each element:
{{
  "front": "<word/phrase in TARGET_LANGUAGE>",
  "back": "<Chinese meaning, concise>",
  "pron": "<romanization>",
  "example": "<example sentence in TARGET_LANGUAGE using this word>"
}}

Rules:
- front must be in the target language only (no Chinese characters for kana languages unless they ARE the learning target).
- pron: use romaji for Japanese, IPA-free phonetic for Vietnamese, standard spelling for English.
- example: natural, everyday sentence, ≤ 20 words, must contain the front word.
- Do NOT include words already in the provided exclusion list.
- No duplicates within this batch.
- back: 2-6 Chinese characters, no punctuation.

Exclusion list (do NOT include these): {exclude}
""")


# ─── Import existing seed (for merge workflows) ──────────────────────────────

def existing_fronts(lang: str) -> set[str]:
    """Read existing FrontText values from a seed file to build exclusion list."""
    import re
    path = SEED_DIR / f"seed_{lang}.go"
    if not path.exists():
        return set()
    text = path.read_text(encoding="utf-8")
    return set(re.findall(r'FrontText:\s*"([^"]+)"', text))


# ─── Main ────────────────────────────────────────────────────────────────────

def main():
    # Import deck definitions from language modules.
    from data_ja import ja_decks  # noqa: E402
    from data_vi import vi_decks  # noqa: E402
    from data_en import en_decks  # noqa: E402

    print("Generating flashcard seed files…")
    write_seed("ja", ja_decks)
    write_seed("vi", vi_decks)
    write_seed("en", en_decks)
    print("Done. Run: gofmt -w server-go/internal/flashcard/seed_*.go")


if __name__ == "__main__":
    main()
