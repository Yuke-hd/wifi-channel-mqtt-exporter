import unittest

from wifi_channel_exporter import discover_interface, parse_scan


SCAN_OUTPUT = """BSS aa:bb:cc:dd:ee:01(on wlan0)
\tfreq: 2412
\tSSID: another-network
\tDS Parameter set: channel 1
\tHT operation:
\t\t * secondary channel offset: no secondary
BSS aa:bb:cc:dd:ee:02(on wlan0)
\tfreq: 5745
\tSSID: ASUS_5G
\tHT operation:
\t\t * primary channel: 149
\t\t * secondary channel offset: above
\tVHT capabilities:
\t\tSupported Channel Width: 160 MHz
\tVHT operation:
\t\t * channel width: 1 (80 MHz)
"""


class ParserTests(unittest.TestCase):
    def test_discovers_first_interface(self):
        self.assertEqual(discover_interface("phy#0\n\tInterface wlan0\n"), "wlan0")

    def test_parses_target_ssid(self):
        self.assertEqual(
            parse_scan(SCAN_OUTPUT, "ASUS_5G"),
            {"SSID": "ASUS_5G", "BANDWIDTH": "80 MHz", "CHAN": "149"},
        )

    def test_returns_none_when_ssid_is_missing(self):
        self.assertIsNone(parse_scan(SCAN_OUTPUT, "missing"))

    def test_falls_back_to_frequency_and_20_mhz(self):
        output = """BSS aa:bb:cc:dd:ee:ff(on wlan0)
\tfreq: 5180
\tSSID: basic
"""
        self.assertEqual(
            parse_scan(output, "basic"),
            {"SSID": "basic", "BANDWIDTH": "20 MHz", "CHAN": "36"},
        )


if __name__ == "__main__":
    unittest.main()
