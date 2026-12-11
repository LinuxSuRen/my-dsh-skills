---
name: esp8266-dev
description: ESP8266/ESP-12E 串口烧录、AT 固件探测、Arduino 工具链国内网络安装与 REST GPIO 固件联调方法论：bootloader 进入/退出陷阱、CH340 多适配器区分、arduino-cli 手动落位工具链、网页配网验证全流程，均为真机实测（NodeMCU 风格板 + CH340 + macOS）。
whenToUse: 对 ESP8266/ESP-12E/NodeMCU 做串口烧录、固件开发、AT 指令调试、GPIO 控制或 REST GPIO 固件部署时使用；串口静默/烧录失败/工具链下载卡住时按本技能排查。
---

# ESP8266 开发与烧录

## 接线与串口识别

- USB-TTL（CH340 等）接 ESP：`3V3`、`GND`、TX→RX、RX→TX；能跑即接线正确，很多板子丝印视角与模块一致（TX 接 TX 也能通）
- **多个同型号 CH340 无法从串口列表区分**：设备名只差一位（如 `usbserial-14330`/`14340`），应用自动选第一个串口会选错。区分法：mesh/BLE 测试板连上即持续吐乱码数据；ESP AT 固件安静、发指令才回话。拔掉其它适配器是最稳的排查手段
- macOS 上 `/dev/cu.*` 与 `/dev/tty.*` 可被多进程同时打开：设备应答被别的进程抢走时表现为"无响应"，先 `lsof /dev/cu.usbserial-*` 查占用

## 烧录（串口 + esptool/arduino-cli）

**进入 bootloader**：NodeMCU 风格丝印 **D3 = GPIO0**（不是 D0！D0=GPIO16）接 GND，然后断电重新上电。仅接线不复位不生效。

**烧完必须拔掉 D3 的接地线再上电**——这是最高频卡点：esptool 结尾的 `Hard resetting via RTS pin` 在 RTS 未接 EN 时**不会真的复位**；线不拔，每次上电都进 bootloader，表现为：串口完全静默（115200 与 74880 都无输出）、不开热点、不连网。**用 `esptool --port <port> flash-id` 一探即知**：能连上并报 flash 大小 = 还在 bootloader 模式。

```bash
arduino-cli compile --fqbn esp8266:esp8266:nodemcuv2 <sketch 目录>
arduino-cli upload -p /dev/cu.usbserial-XXXX --fqbn esp8266:esp8266:nodemcuv2 --input-dir <build 目录> <sketch 目录>
```

判定烧录成功以输出含 **`Hash of data verified`** 为准；arduino-cli 在 esptool 失败时也可能退出码 0，不能只看 exit code。

## AT 固件事实（探测过再设计方案）

- 原厂 ESP8266 AT 固件（实测 1.7.4）**没有任何 GPIO 读写指令**：`AT+GPIO`/`AT+SYSGPIO`/`AT+PIO` 等全部回 `ERROR`。GPIO 控制必须刷自制固件（如 [esp-gpio-rest](https://github.com/LinuxSuRen/esp-gpio-rest)）或 Tasmota/NodeMCU
- 探测 AT 固件身份：115200 8N1 发 `AT`、`AT+GMR`；`AT+CWJAP?` 查联网状态、`AT+CWMODE?` 查模式（2=纯 AP 时 CWJAP 连不上，先 `AT+CWMODE=1`）
- 读串口用"静默窗口"法（读到数据后继续等 300–500ms 无新数据才算完），固定 sleep 会吞应答

## arduino-cli 工具链：国内网络手动安装

ESP8266 core 及工具链全部托管在 GitHub Releases，国内直连（含走 ClashX HTTP 代理）只有 ~5KB/s 到 170KB/s 且常断流。可靠路径：**解析包索引拿 URL 与 SHA-256，curl 断点续传下载（`-x http://127.0.0.1:7890 -C -`），校验后手动落位**：

1. 索引：`~/Library/Arduino15/package_esp8266com_index.json`（core 3.1.2 需 5 件：core zip 39MB、xtensa-lx106-elf-gcc 76MB、python3 portable 25MB、mkspiffs、mklittlefs）
2. 落位布局（关键：**xtensa-gcc 解压要 `--strip-components=1`，且内部的 `xtensa-lx106-elf/` 目标目录保留不展开**；展开它会破坏 GCC 的 sysroot 相对寻址，报 `stdlib.h`/`coreasm.h` 找不到）：
   ```
   ~/Library/Arduino15/packages/esp8266/
   ├── hardware/esp8266/<版本>/          # core zip 解压后的内容
   ├── tools/xtensa-lx106-elf-gcc/<版本>/{bin,include,lib,...,xtensa-lx106-elf/}
   ├── tools/{mkspiffs,mklittlefs,python3}/<版本>/
   └── installed.json                    # 从索引生成，含 platforms + tools 清单
   ```
3. 验证：`arduino-cli core list` 显示 esp8266 已安装；`bin/xtensa-lx106-elf-gcc --version` 可执行（Intel Mac 原生；Apple Silicon 需 Rosetta）

## 配网与 REST 验证（esp-gpio-rest 固件流程）

1. 无凭证/烧录后首启：开热点 `gpio-esp`，Mac `networksetup -setairportnetwork en0 gpio-esp` 加入（IP 192.168.4.x），`curl -X POST http://192.168.4.1/save -d 'ssid=<SSID>&pass=<密码>'` 提交（应答可能为空，模块 3 秒后重启属预期）
2. 联网后 mDNS `gpio.local` 生效；找不到 IP 时 ping 扫描全网段后查 ARP 新增项
3. REST 验证（注意用 od/`-v` 看响应，空 body 不代表失败）：
   ```bash
   curl http://gpio.local/                  # 全量状态 JSON
   curl -X PUT http://gpio.local/gpio/4/1   # 拉高
   curl http://gpio.local/gpio/4            # 回读
   ```
   常见坑：REST 响应 body 为空但 HTTP 200，用 `curl -sv` 或 `od -c` 核实再下结论

## NodeMCU 丝印 ↔ GPIO 映射（REST 接口用 GPIO 编号）

| 丝印 | GPIO | 说明 |
| --- | --- | --- |
| D3 | 0 | **boot strapping：烧录接地、运行须高** |
| D4 | 2 | boot 须高（板上一般已上拉） |
| D8 | 15 | boot 须低（板上一般已下拉） |
| D0 | 16 | 无 strapping 作用，进不了烧录模式 |
| D1/D2 | 5/4 | 普通可用（D2=GPIO4 常接继电器） |
| D5~D7 | 14/12/13 | 普通可用 |

6–11 接内部 flash，绝不可用。GPIO0/2 上电读高属正常。
