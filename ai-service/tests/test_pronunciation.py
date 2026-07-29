import unittest

from app.services.pronunciation import score_pronunciation


class PronunciationScoringTest(unittest.TestCase):
    def test_vietnamese_score_includes_tone_analysis(self):
        result = score_pronunciation("xin chào", "xin chao", "vi")

        self.assertIsNotNone(result["tone_analysis"])

    def test_english_score_does_not_award_vietnamese_tone_points(self):
        result = score_pronunciation("hello", "hullo", "en")

        self.assertIsNone(result["tone_analysis"])
        self.assertNotIn("tone_score", result["breakdown"])


if __name__ == "__main__":
    unittest.main()
