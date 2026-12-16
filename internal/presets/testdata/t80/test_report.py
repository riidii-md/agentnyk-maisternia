import unittest

from report import summary


class ReportTest(unittest.TestCase):
    def test_summary(self):
        self.assertEqual(summary([1, 3]), {"count": 2, "total": 4})
