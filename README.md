# Wi-Fi Channel MQTT Exporter

[English](#english) | [中文](#中文)

## 中文

这是一个用 Go 编写的轻量 Docker 服务。它定期调用容器内的 `/usr/sbin/iw` 扫描指定 SSID，并将当前信道和实际运行带宽发布到 MQTT。

程序使用 Docker 多阶段构建：Go 编译器和测试工具只存在于构建阶段，最终运行镜像基于 Alpine，不包含 Go、Python 或源代码。当前 ARM64 运行镜像约为 24 MB。

### 默认配置

| 配置 | 默认值 | 环境变量 |
| --- | --- | --- |
| SSID | `ASUS_5G` | `WIFI_SSID` |
| MQTT 地址 | `192.168.0.55` | `MQTT_HOST` |
| MQTT 端口 | `1883` | `MQTT_PORT` |
| MQTT 主题 | `wifi/5ghz` | `MQTT_TOPIC` |
| 扫描间隔 | 600 秒（10 分钟） | `SCAN_INTERVAL_SECONDS` |
| 无线接口 | 自动发现 | `WIFI_INTERFACE` |
| `iw` 路径 | `/usr/sbin/iw` | `IW_PATH` |

消息示例：

```json
{
  "SSID": "ASUS_5G",
  "BANDWIDTH": "80 MHz",
  "CHAN": "149"
}
```

### 在另一台主机上构建和运行

目标主机需要：

- Linux 和支持 `iw` 扫描的无线网卡
- Git
- Docker Engine 和 Docker Compose 插件

宿主机不需要安装 Go、Python、`iw` 或 MQTT 开发库。克隆 `go` 分支：

```bash
git clone --branch go --single-branch \
  https://github.com/Yuke-hd/wifi-channel-mqtt-exporter.git
cd wifi-channel-mqtt-exporter
```

运行构建脚本。脚本会在 Docker 中下载 Go 模块、运行测试、编译静态程序，并打包最终 Alpine 镜像：

```bash
./build-image.sh
```

默认生成：

```text
wifi-channel-mqtt-exporter:latest
```

也可以传入自定义镜像名称和标签：

```bash
./build-image.sh registry.example.com/wifi-channel-mqtt-exporter:v1
```

使用默认镜像启动服务：

```bash
docker compose up -d
docker compose logs -f
```

容器名和镜像名均为 `wifi-channel-mqtt-exporter`。容器使用 host 网络命名空间和 `NET_ADMIN` capability，以访问主机无线接口并执行主动扫描。程序启动时立即扫描并发布一次，之后每隔 10 分钟重复。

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

每次运行 `build-image.sh` 或 `docker compose build` 都会在构建阶段执行 Go 单元测试。宿主机无需安装 Go。

## English

A lightweight Docker service written in Go. It periodically invokes `/usr/sbin/iw` inside the container, scans for a specified SSID, and publishes its current channel and operating bandwidth to MQTT.

The project uses a multi-stage Docker build. The Go compiler and test tooling exist only in the builder stage; the final Alpine runtime image contains no Go toolchain, Python runtime, or source code. The current ARM64 runtime image is approximately 24 MB.

### Defaults

| Setting | Default | Environment variable |
| --- | --- | --- |
| SSID | `ASUS_5G` | `WIFI_SSID` |
| MQTT host | `192.168.0.55` | `MQTT_HOST` |
| MQTT port | `1883` | `MQTT_PORT` |
| MQTT topic | `wifi/5ghz` | `MQTT_TOPIC` |
| Scan interval | 600 seconds (10 minutes) | `SCAN_INTERVAL_SECONDS` |
| Wi-Fi interface | Auto-detected | `WIFI_INTERFACE` |
| `iw` path | `/usr/sbin/iw` | `IW_PATH` |

Example payload:

```json
{
  "SSID": "ASUS_5G",
  "BANDWIDTH": "80 MHz",
  "CHAN": "149"
}
```

### Build and run on another host

The target host needs:

- Linux and a wireless interface that supports scanning with `iw`
- Git
- Docker Engine and the Docker Compose plugin

Go, Python, `iw`, and MQTT development libraries do not need to be installed on the host. Clone the `go` branch:

```bash
git clone --branch go --single-branch \
  https://github.com/Yuke-hd/wifi-channel-mqtt-exporter.git
cd wifi-channel-mqtt-exporter
```

Run the build script. It downloads Go modules, runs tests, compiles the static application, and packages the final Alpine image entirely inside Docker:

```bash
./build-image.sh
```

The default output image is:

```text
wifi-channel-mqtt-exporter:latest
```

You can also provide a custom image name and tag:

```bash
./build-image.sh registry.example.com/wifi-channel-mqtt-exporter:v1
```

Start the service with the default image:

```bash
docker compose up -d
docker compose logs -f
```

Both the container and image are named `wifi-channel-mqtt-exporter`. The container uses the host network namespace and the `NET_ADMIN` capability to access the host Wi-Fi interface and perform active scans. It scans and publishes immediately after startup, then repeats every 10 minutes.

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

Every `build-image.sh` or `docker compose build` run executes the Go unit tests in the builder stage. Go does not need to be installed on the host.
