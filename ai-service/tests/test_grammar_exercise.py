"""Unit tests for the grammar exercise generation service.

These tests cover the short-term cache (key stability, TTL expiry, size
eviction, examples sensitivity) and the JSON extraction helper. They
deliberately do NOT call the LLM — that is exercised separately via the
integration test suite.

The module under test imports langchain_openai at load time, which may not
be installed in the local dev environment. We stub the heavy dependencies
in sys.modules before importing so the cache/extract logic can be tested
in isolation.
"""

import sys
import time
import unittest
from unittest.mock import MagicMock

# Stub transitive heavy deps before the service module imports them.
_MOCK = MagicMock()
for _mod in (
    "langchain_openai",
    "langchain_core.prompts",
    "langchain_core.language_models",
):
    sys.modules.setdefault(_mod, _MOCK)

from app.schemas.grammar_exercise import (
    GrammarExample,
    GrammarExerciseRequest,
    GrammarExerciseResponse,
)
from app.services.grammar_exercise import (
    _exercise_cache_key,
    _cache_get,
    _cache_set,
    _exercise_cache,
    _extract_json,
)


class ExerciseCacheKeyTest(unittest.TestCase):
    """The cache key must be stable for the same request and differ when any
    output-determining field changes.
    """

    def _req(self, **kw):
        base = dict(
            grammar_id="vi-tense",
            language="vi",
            title="时态标记",
            pattern="đã/đang/sẽ + Verb",
            explanation="越南语动词不变化",
            examples=[],
        )
        base.update(kw)
        return GrammarExerciseRequest(**base)

    def test_same_request_same_key(self):
        a = self._req()
        b = self._req()
        self.assertEqual(_exercise_cache_key(a), _exercise_cache_key(b))

    def test_hash_is_hex_sha256(self):
        key = _exercise_cache_key(self._req())
        self.assertEqual(len(key), 64)  # SHA-256 hex
        int(key, 16)  # raises ValueError if not valid hex

    def test_title_change_alters_key(self):
        self.assertNotEqual(
            _exercise_cache_key(self._req()),
            _exercise_cache_key(self._req(title="其他标题")),
        )

    def test_language_change_alters_key(self):
        self.assertNotEqual(
            _exercise_cache_key(self._req(language="vi")),
            _exercise_cache_key(self._req(language="ja")),
        )

    def test_examples_affect_key(self):
        """Two requests for the same grammar point with different example
        sentences should produce different cache keys — the exercises depend
        on the examples provided.
        """
        ex_a = [GrammarExample(target="Tôi ăn", chinese="我吃", pinyin="toi an")]
        ex_b = [GrammarExample(target="Tôi ngủ", chinese="我睡", pinyin="toi ngu")]
        self.assertNotEqual(
            _exercise_cache_key(self._req(examples=ex_a)),
            _exercise_cache_key(self._req(examples=ex_b)),
        )


class ExerciseCacheGetSetTest(unittest.TestCase):
    def setUp(self):
        # Isolate each test: clear the module-level cache.
        _exercise_cache.clear()

    def tearDown(self):
        _exercise_cache.clear()

    def test_miss_when_empty(self):
        self.assertIsNone(_cache_get("nonexistent-key"))

    def test_hit_after_set(self):
        req = GrammarExerciseRequest(
            grammar_id="vi-tense", language="vi", title="时态标记",
            pattern="", explanation="", examples=[],
        )
        key = _exercise_cache_key(req)
        resp = GrammarExerciseResponse(exercises=[])
        _cache_set(key, resp)
        self.assertIs(_cache_get(key), resp)

    def test_ttl_expiry(self):
        req = GrammarExerciseRequest(
            grammar_id="vi-tense", language="vi", title="时态标记",
            pattern="", explanation="", examples=[],
        )
        key = _exercise_cache_key(req)
        resp = GrammarExerciseResponse(exercises=[])
        _cache_set(key, resp)
        # Poison the timestamp to force expiry.
        _exercise_cache[key] = (time.monotonic() - 3601, resp)
        self.assertIsNone(_cache_get(key))

    def test_size_eviction_halves_cache(self):
        for i in range(300):
            req = GrammarExerciseRequest(
                grammar_id=f"pt-{i}", language="vi", title=f"t{i}",
                pattern="", explanation="", examples=[],
            )
            _cache_set(
                _exercise_cache_key(req),
                GrammarExerciseResponse(exercises=[]),
            )
        # After exceeding 256, the cache should have evicted the oldest half.
        self.assertLessEqual(len(_exercise_cache), 256)


class ExtractJSONTest(unittest.TestCase):
    """_extract_json must recover structured data from LLM output that may
    contain surrounding prose, markdown fences, or nested braces.
    """

    def test_plain_json(self):
        text = '{"exercises": [{"type": "fill_blank"}]}'
        result = _extract_json(text)
        self.assertEqual(result, {"exercises": [{"type": "fill_blank"}]})

    def test_ignores_leading_prose(self):
        text = "好的，这是练习题：\n\n```json\n{\"exercises\": []}\n```"
        result = _extract_json(text)
        self.assertEqual(result, {"exercises": []})

    def test_nested_braces_in_values(self):
        text = '{"exercises": [{"explanation": "用 {A} 填空"}]}'
        result = _extract_json(text)
        self.assertEqual(
            result,
            {"exercises": [{"explanation": "用 {A} 填空"}]},
        )

    def test_returns_none_for_invalid_json(self):
        self.assertIsNone(_extract_json("not json at all"))

    def test_returns_none_for_empty(self):
        self.assertIsNone(_extract_json(""))


if __name__ == "__main__":
    unittest.main()
