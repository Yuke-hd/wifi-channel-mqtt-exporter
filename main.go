package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const iwTimeout = 90 * time.Second

type settings struct {
	SSID            string
	Interface       string
	IWPath          string
	MQTTHost        string
	MQTTPort        int
	MQTTTopic       string
	IntervalSeconds int
}

type message struct {
	SSID      string `json:"SSID"`
	Bandwidth string `json:"BANDWIDTH"`
	Channel   string `json:"CHAN"`
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func positiveEnvInt(key string, fallback int) (int, error) {
	value := getenv(key, strconv.Itoa(fallback))
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s 必须是大于 0 的整数，当前值为 %q", key, value)
	}
	return parsed, nil
}

func loadSettings() (settings, error) {
	port, err := positiveEnvInt("MQTT_PORT", 1883)
	if err != nil {
		return settings{}, err
	}
	interval, err := positiveEnvInt("SCAN_INTERVAL_SECONDS", 600)
	if err != nil {
		return settings{}, err
	}
	return settings{
		SSID:            getenv("WIFI_SSID", "ASUS_5G"),
		Interface:       os.Getenv("WIFI_INTERFACE"),
		IWPath:          getenv("IW_PATH", "/usr/sbin/iw"),
		MQTTHost:        getenv("MQTT_HOST", "192.168.0.55"),
		MQTTPort:        port,
		MQTTTopic:       getenv("MQTT_TOPIC", "wifi/5ghz"),
		IntervalSeconds: interval,
	}, nil
}

func runIW(iwPath string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), iwTimeout)
	defer cancel()

	command := exec.CommandContext(ctx, iwPath, args...)
	output, err := command.CombinedOutput()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", fmt.Errorf("iw 命令超时: %s %s", iwPath, strings.Join(args, " "))
	}
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail == "" {
			detail = err.Error()
		}
		return "", fmt.Errorf("iw 命令失败 (%s %s): %s", iwPath, strings.Join(args, " "), detail)
	}
	return string(output), nil
}

var interfacePattern = regexp.MustCompile(`(?m)^\s*Interface\s+(\S+)\s*$`)

func discoverInterface(iwDevOutput string) (string, error) {
	match := interfacePattern.FindStringSubmatch(iwDevOutput)
	if match == nil {
		return "", errors.New("未找到无线网络接口；请设置 WIFI_INTERFACE")
	}
	return match[1], nil
}

func channelFromFrequency(frequencyMHz int) (int, bool) {
	switch {
	case frequencyMHz == 2484:
		return 14, true
	case frequencyMHz >= 2412 && frequencyMHz <= 2472:
		return (frequencyMHz - 2407) / 5, true
	case frequencyMHz >= 5000 && frequencyMHz <= 5895:
		return (frequencyMHz - 5000) / 5, true
	case frequencyMHz >= 5955 && frequencyMHz <= 7115:
		return (frequencyMHz - 5950) / 5, true
	default:
		return 0, false
	}
}

var bssStartPattern = regexp.MustCompile(`(?m)^BSS\s`)

func splitBSSBlocks(scanOutput string) []string {
	indexes := bssStartPattern.FindAllStringIndex(scanOutput, -1)
	blocks := make([]string, 0, len(indexes))
	for index, location := range indexes {
		end := len(scanOutput)
		if index+1 < len(indexes) {
			end = indexes[index+1][0]
		}
		blocks = append(blocks, scanOutput[location[0]:end])
	}
	return blocks
}

var channelPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?mi)^\s*\*\s*primary channel:\s*(\d+)\s*$`),
	regexp.MustCompile(`(?mi)^\s*DS Parameter set:\s*channel\s+(\d+)\s*$`),
	regexp.MustCompile(`(?mi)^\s*channel:\s*(\d+)\s*$`),
}

var frequencyPattern = regexp.MustCompile(`(?m)^\s*freq:\s*(\d+)(\.\d+)?\s*$`)

func extractChannel(block string) (int, bool) {
	for _, pattern := range channelPatterns {
		if match := pattern.FindStringSubmatch(block); match != nil {
			channel, err := strconv.Atoi(match[1])
			return channel, err == nil
		}
	}
	if match := frequencyPattern.FindStringSubmatch(block); match != nil {
		frequency, err := strconv.Atoi(match[1])
		if err == nil {
			return channelFromFrequency(frequency)
		}
	}
	return 0, false
}

var bandwidthPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?mi)^\s*\*\s*channel width:\s*\d+\s*\((\d+)\s*MHz\)`),
	regexp.MustCompile(`(?mi)^\s*\*\s*STA channel width:\s*(\d+)\s*MHz`),
}

var offsetPattern = regexp.MustCompile(`(?i)secondary channel offset:\s*(above|below|no secondary)`)
var centerSegment1Pattern = regexp.MustCompile(`(?mi)^\s*\*\s*center freq segment 1:\s*(\d+)\s*$`)
var centerSegment2Pattern = regexp.MustCompile(`(?mi)^\s*\*\s*center freq segment 2:\s*(\d+)\s*$`)

func extractCenterSegment(pattern *regexp.Regexp, block string) (int, bool) {
	match := pattern.FindStringSubmatch(block)
	if match == nil {
		return 0, false
	}
	segment, err := strconv.Atoi(match[1])
	return segment, err == nil
}

func extractBandwidth(block string) string {
	maxWidth := 0
	for _, pattern := range bandwidthPatterns {
		for _, match := range pattern.FindAllStringSubmatch(block, -1) {
			width, err := strconv.Atoi(match[1])
			if err == nil && width > maxWidth {
				maxWidth = width
			}
		}
	}
	segment1, hasSegment1 := extractCenterSegment(centerSegment1Pattern, block)
	segment2, hasSegment2 := extractCenterSegment(centerSegment2Pattern, block)
	if hasSegment1 && hasSegment2 && segment2 != 0 {
		difference := segment1 - segment2
		if difference < 0 {
			difference = -difference
		}
		if difference == 8 {
			return "160 MHz"
		}
		return "80+80 MHz"
	}
	if match := offsetPattern.FindStringSubmatch(block); match != nil {
		width := 40
		if strings.EqualFold(match[1], "no secondary") {
			width = 20
		}
		if width > maxWidth {
			maxWidth = width
		}
	}
	if maxWidth == 0 {
		maxWidth = 20
	}
	return fmt.Sprintf("%d MHz", maxWidth)
}

var ssidPattern = regexp.MustCompile(`(?m)^\s*SSID:\s*(.*)$`)

func parseScan(scanOutput, targetSSID string) (*message, error) {
	for _, block := range splitBSSBlocks(scanOutput) {
		match := ssidPattern.FindStringSubmatch(block)
		if match == nil || strings.TrimSpace(match[1]) != targetSSID {
			continue
		}
		channel, ok := extractChannel(block)
		if !ok {
			return nil, fmt.Errorf("已找到 SSID %q，但无法解析信道", targetSSID)
		}
		return &message{
			SSID:      targetSSID,
			Bandwidth: extractBandwidth(block),
			Channel:   strconv.Itoa(channel),
		}, nil
	}
	return nil, nil
}

func scanOnce(config settings) (*message, error) {
	interfaceName := config.Interface
	if interfaceName == "" {
		output, err := runIW(config.IWPath, "dev")
		if err != nil {
			return nil, err
		}
		interfaceName, err = discoverInterface(output)
		if err != nil {
			return nil, err
		}
	}

	log.Printf("INFO 使用接口 %s 扫描 SSID %s", interfaceName, config.SSID)
	output, err := runIW(config.IWPath, "dev", interfaceName, "scan")
	if err != nil {
		return nil, err
	}
	result, err := parseScan(output, config.SSID)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, fmt.Errorf("扫描结果中未找到 SSID %q", config.SSID)
	}
	return result, nil
}

func publish(config settings, result *message) error {
	payload, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("编码 MQTT 消息: %w", err)
	}

	hostname, err := os.Hostname()
	if err != nil || hostname == "" {
		hostname = "unknown"
	}
	broker := "tcp://" + net.JoinHostPort(config.MQTTHost, strconv.Itoa(config.MQTTPort))
	options := mqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID(fmt.Sprintf("wifi-channel-mqtt-exporter-%s-%d", hostname, os.Getpid())).
		SetConnectTimeout(15 * time.Second).
		SetWriteTimeout(15 * time.Second)

	client := mqtt.NewClient(options)
	connectToken := client.Connect()
	if !connectToken.WaitTimeout(20 * time.Second) {
		return fmt.Errorf("连接 MQTT %s 超时", broker)
	}
	if err := connectToken.Error(); err != nil {
		return fmt.Errorf("连接 MQTT %s: %w", broker, err)
	}
	defer client.Disconnect(250)

	publishToken := client.Publish(config.MQTTTopic, 0, false, payload)
	if !publishToken.WaitTimeout(20 * time.Second) {
		return fmt.Errorf("发布到 MQTT 主题 %s 超时", config.MQTTTopic)
	}
	if err := publishToken.Error(); err != nil {
		return fmt.Errorf("发布到 MQTT 主题 %s: %w", config.MQTTTopic, err)
	}
	log.Printf("INFO 已发布到 %s: %s", config.MQTTTopic, payload)
	return nil
}

func runCycle(config settings) {
	result, err := scanOnce(config)
	if err == nil {
		err = publish(config, result)
	}
	if err != nil {
		log.Printf("ERROR 扫描或发布失败: %v", err)
	}
}

func main() {
	config, err := loadSettings()
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	for {
		runCycle(config)
		timer := time.NewTimer(time.Duration(config.IntervalSeconds) * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
