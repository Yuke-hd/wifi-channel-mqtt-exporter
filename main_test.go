package main

import (
	"reflect"
	"testing"
)

const scanOutput = `BSS aa:bb:cc:dd:ee:01(on wlan0)
	freq: 2412
	SSID: another-network
	DS Parameter set: channel 1
	HT operation:
		 * secondary channel offset: no secondary
BSS aa:bb:cc:dd:ee:02(on wlan0)
	freq: 5745
	SSID: ASUS_5G
	HT operation:
		 * primary channel: 149
		 * secondary channel offset: above
	VHT capabilities:
		Supported Channel Width: 160 MHz
	VHT operation:
		 * channel width: 1 (80 MHz)
		 * center freq segment 1: 155
		 * center freq segment 2: 0
`

func TestDiscoverInterface(t *testing.T) {
	got, err := discoverInterface("phy#0\n\tInterface wlan0\n")
	if err != nil {
		t.Fatal(err)
	}
	if got != "wlan0" {
		t.Fatalf("discoverInterface() = %q, want wlan0", got)
	}
}

func TestParseTargetSSID(t *testing.T) {
	got, err := parseScan(scanOutput, "ASUS_5G")
	if err != nil {
		t.Fatal(err)
	}
	want := &message{SSID: "ASUS_5G", Bandwidth: "80 MHz", Channel: "149"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseScan() = %#v, want %#v", got, want)
	}
}

func TestMissingSSID(t *testing.T) {
	got, err := parseScan(scanOutput, "missing")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("parseScan() = %#v, want nil", got)
	}
}

func TestFrequencyAndBandwidthFallback(t *testing.T) {
	output := `BSS aa:bb:cc:dd:ee:ff(on wlan0)
	freq: 5180.0
	SSID: basic
`
	got, err := parseScan(output, "basic")
	if err != nil {
		t.Fatal(err)
	}
	want := &message{SSID: "basic", Bandwidth: "20 MHz", Channel: "36"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseScan() = %#v, want %#v", got, want)
	}
}

func TestRevisedVHTSignalingFor160MHz(t *testing.T) {
	output := `BSS 58:11:22:51:bd:e4(on wlan0)
	freq: 5300.0
	SSID: ASUS_5G
	HT operation:
		 * primary channel: 60
		 * secondary channel offset: above
	VHT capabilities:
		Supported Channel Width: 160 MHz
	VHT operation:
		 * channel width: 1 (80 MHz)
		 * center freq segment 1: 58
		 * center freq segment 2: 50
`
	got, err := parseScan(output, "ASUS_5G")
	if err != nil {
		t.Fatal(err)
	}
	want := &message{SSID: "ASUS_5G", Bandwidth: "160 MHz", Channel: "60"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseScan() = %#v, want %#v", got, want)
	}
}

func TestRevisedVHTSignalingFor80Plus80MHz(t *testing.T) {
	block := `
	VHT operation:
		 * channel width: 1 (80 MHz)
		 * center freq segment 1: 42
		 * center freq segment 2: 106
`
	if got := extractBandwidth(block); got != "80+80 MHz" {
		t.Fatalf("extractBandwidth() = %q, want 80+80 MHz", got)
	}
}

func TestChannelFromFrequency(t *testing.T) {
	tests := []struct {
		frequency int
		channel   int
		valid     bool
	}{
		{2412, 1, true},
		{2484, 14, true},
		{5745, 149, true},
		{5955, 1, true},
		{1000, 0, false},
	}
	for _, test := range tests {
		channel, valid := channelFromFrequency(test.frequency)
		if channel != test.channel || valid != test.valid {
			t.Errorf("channelFromFrequency(%d) = (%d, %v), want (%d, %v)", test.frequency, channel, valid, test.channel, test.valid)
		}
	}
}
