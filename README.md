# Wi-Fi Channel MQTT Exporter

[English](#english) | [中文](#中文)

## 中文

这是一个轻量 Docker 服务：定期调用容器内的 `/usr/sbin/iw` 扫描指定 SSID，并将其当前信道和实际运行带宽发布到 MQTT。

### 默认配置

| 配置 | 默认值 | 环境变量 |
| --- | --- | --- |
| SSID | `ASUS_5G` | `WIFI_SSID` |
| MQTT 地址 | `192.168.0.55` | `MQTT_HOST` |
| MQTT 端口 | `1883` | `MQTT_PORT` |
| MQTT 主题 | `wifi/5ghz` | `MQTT_TOPIC` |
| 扫描间隔 | 600 秒（10 分钟） | `SCAN_INTERVAL_SECONDS` |
| 无线接口 | 自动发现 | `WIFI_INTERFACE` |

消息示例：

```json
{
  "SSID": "ASUS_5G",
  "BANDWIDTH": "80 MHz",
  "CHAN": "149"
}
```

### 运行

Linux 主机需要有支持 `iw` 扫描的无线网卡。所有程序依赖都安装在 Docker 镜像中，不需要在宿主机安装 Python、`iw` 或 Python 包。

```bash
docker compose up -d --build
docker compose logs -f
```

容器使用 host 网络命名空间和 `NET_ADMIN` capability，以访问主机无线接口并执行主动扫描。程序启动时立即扫描并发布一次，之后每隔 10 分钟重复。

如需覆盖默认值，请在项目目录创建 `.env`：

```dotenv
WIFI_INTERFACE=wlan0
WIFI_SSID=ASUS_5G
MQTT_HOST=192.168.0.55
MQTT_PORT=1883
MQTT_TOPIC=wifi/5ghz
SCAN_INTERVAL_SECONDS=600
```

如果未设置 `WIFI_INTERFACE`，程序会使用 `iw dev` 输出中的第一个无线接口。

停止并删除容器：

```bash
docker compose down
```

### 测试

解析器测试不需要安装 MQTT Python 包：

```bash
python3 -m unittest discover -s tests -v
```

## English

A lightweight Docker service that periodically invokes `/usr/sbin/iw` inside the container, scans for a specified SSID, and publishes its current channel and operating bandwidth to MQTT.

### Defaults

| Setting | Default | Environment variable |
| --- | --- | --- |
| SSID | `ASUS_5G` | `WIFI_SSID` |
| MQTT host | `192.168.0.55` | `MQTT_HOST` |
| MQTT port | `1883` | `MQTT_PORT` |
| MQTT topic | `wifi/5ghz` | `MQTT_TOPIC` |
| Scan interval | 600 seconds (10 minutes) | `SCAN_INTERVAL_SECONDS` |
| Wi-Fi interface | Auto-detected | `WIFI_INTERFACE` |

Example payload:

```json
{
  "SSID": "ASUS_5G",
  "BANDWIDTH": "80 MHz",
  "CHAN": "149"
}
```

### Run

The Linux host must have a wireless interface that supports scanning with `iw`. All application dependencies are installed inside the Docker image; Python, `iw`, and Python packages do not need to be installed on the host.

```bash
docker compose up -d --build
docker compose logs -f
```

The container uses the host network namespace and the `NET_ADMIN` capability to access the host Wi-Fi interface and perform active scans. It scans and publishes immediately after startup, then repeats every 10 minutes.

To override the defaults, create a `.env` file in the project directory:

```dotenv
WIFI_INTERFACE=wlan0
WIFI_SSID=ASUS_5G
MQTT_HOST=192.168.0.55
MQTT_PORT=1883
MQTT_TOPIC=wifi/5ghz
SCAN_INTERVAL_SECONDS=600
```

When `WIFI_INTERFACE` is not set, the first interface reported by `iw dev` is used.

Stop and remove the container:

```bash
docker compose down
```

### Test

The parser tests do not require the MQTT Python package on the host:

```bash
python3 -m unittest discover -s tests -v
```
