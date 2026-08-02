#!/usr/bin/env python3
"""Scan a Wi-Fi SSID and publish its channel information to MQTT."""

from __future__ import annotations

import json
import logging
import os
import re
import signal
import subprocess
import threading
from dataclasses import dataclass

IW_PATH = os.getenv("IW_PATH", "/usr/sbin/iw")


@dataclass(frozen=True)
class Settings:
    ssid: str = os.getenv("WIFI_SSID", "ASUS_5G")
    interface: str | None = os.getenv("WIFI_INTERFACE") or None
    mqtt_host: str = os.getenv("MQTT_HOST", "192.168.0.55")
    mqtt_port: int = int(os.getenv("MQTT_PORT", "1883"))
    mqtt_topic: str = os.getenv("MQTT_TOPIC", "wifi/5ghz")
    interval_seconds: int = int(os.getenv("SCAN_INTERVAL_SECONDS", "600"))


def run_iw(*args: str) -> str:
    command = [IW_PATH, *args]
    try:
        result = subprocess.run(
            command,
            check=True,
            capture_output=True,
            text=True,
            timeout=90,
        )
    except subprocess.CalledProcessError as exc:
        detail = (exc.stderr or exc.stdout or "未知错误").strip()
        raise RuntimeError(f"iw 命令失败 ({' '.join(command)}): {detail}") from exc
    return result.stdout


def discover_interface(iw_dev_output: str) -> str:
    match = re.search(r"^\s*Interface\s+(\S+)\s*$", iw_dev_output, re.MULTILINE)
    if not match:
        raise RuntimeError("未找到无线网络接口；请设置 WIFI_INTERFACE")
    return match.group(1)


def channel_from_frequency(frequency_mhz: int) -> int | None:
    """Convert common 2.4/5/6 GHz centre frequencies to channel numbers."""
    if frequency_mhz == 2484:
        return 14
    if 2412 <= frequency_mhz <= 2472:
        return (frequency_mhz - 2407) // 5
    if 5000 <= frequency_mhz <= 5895:
        return (frequency_mhz - 5000) // 5
    if 5955 <= frequency_mhz <= 7115:
        return (frequency_mhz - 5950) // 5
    return None


def _split_bss_blocks(scan_output: str) -> list[str]:
    return [
        block
        for block in re.split(r"(?=^BSS\s)", scan_output, flags=re.MULTILINE)
        if block.startswith("BSS ")
    ]


def _extract_channel(block: str) -> int | None:
    patterns = (
        r"^\s*\*\s*primary channel:\s*(\d+)\s*$",
        r"^\s*DS Parameter set:\s*channel\s+(\d+)\s*$",
        r"^\s*channel:\s*(\d+)\s*$",
    )
    for pattern in patterns:
        match = re.search(pattern, block, re.MULTILINE | re.IGNORECASE)
        if match:
            return int(match.group(1))

    frequency = re.search(r"^\s*freq:\s*(\d+)(?:\.\d+)?\s*$", block, re.MULTILINE)
    return channel_from_frequency(int(frequency.group(1))) if frequency else None


def _extract_bandwidth(block: str) -> str:
    widths: list[int] = []
    for pattern in (
        r"^\s*\*\s*channel width:\s*\d+\s*\((\d+)\s*MHz\)",
        r"^\s*\*\s*STA channel width:\s*(\d+)\s*MHz",
    ):
        widths.extend(
            int(value)
            for value in re.findall(pattern, block, re.IGNORECASE | re.MULTILINE)
        )

    # HT scan output sometimes only describes a secondary-channel offset.
    offset = re.search(
        r"secondary channel offset:\s*(above|below|no secondary)",
        block,
        re.IGNORECASE,
    )
    if offset:
        widths.append(20 if offset.group(1).lower() == "no secondary" else 40)

    return f"{max(widths) if widths else 20} MHz"


def parse_scan(scan_output: str, target_ssid: str) -> dict[str, str] | None:
    for block in _split_bss_blocks(scan_output):
        ssid_match = re.search(r"^\s*SSID:\s*(.*)$", block, re.MULTILINE)
        if not ssid_match or ssid_match.group(1).strip() != target_ssid:
            continue

        channel = _extract_channel(block)
        if channel is None:
            raise RuntimeError(f"已找到 SSID {target_ssid!r}，但无法解析信道")

        return {
            "SSID": target_ssid,
            "BANDWIDTH": _extract_bandwidth(block),
            "CHAN": str(channel),
        }
    return None


def scan_once(settings: Settings) -> dict[str, str]:
    interface = settings.interface or discover_interface(run_iw("dev"))
    logging.info("使用接口 %s 扫描 SSID %s", interface, settings.ssid)
    result = parse_scan(run_iw("dev", interface, "scan"), settings.ssid)
    if result is None:
        raise RuntimeError(f"扫描结果中未找到 SSID {settings.ssid!r}")
    return result


def publish(settings: Settings, message: dict[str, str]) -> None:
    # Keep parsing/test utilities usable on hosts where only the container has
    # the MQTT dependency installed.
    import paho.mqtt.publish as mqtt_publish

    payload = json.dumps(message, ensure_ascii=False)
    mqtt_publish.single(
        settings.mqtt_topic,
        payload=payload,
        hostname=settings.mqtt_host,
        port=settings.mqtt_port,
        qos=0,
        retain=False,
    )
    logging.info("已发布到 %s: %s", settings.mqtt_topic, payload)


def main() -> None:
    logging.basicConfig(
        level=os.getenv("LOG_LEVEL", "INFO").upper(),
        format="%(asctime)s %(levelname)s %(message)s",
    )
    settings = Settings()
    if settings.interval_seconds <= 0:
        raise ValueError("SCAN_INTERVAL_SECONDS 必须大于 0")

    stopping = threading.Event()
    for sig in (signal.SIGINT, signal.SIGTERM):
        signal.signal(sig, lambda _signum, _frame: stopping.set())

    while not stopping.is_set():
        try:
            publish(settings, scan_once(settings))
        except Exception as exc:
            logging.error("扫描或发布失败: %s", exc)
        stopping.wait(settings.interval_seconds)


if __name__ == "__main__":
    main()
