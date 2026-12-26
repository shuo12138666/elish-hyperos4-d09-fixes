# Xiaomi Pad 5 Pro (`elish`) — HyperOS 4 (D09) 修复整合版 & KernelSU 模块套件

![Device](https://img.shields.io/badge/Device-Xiaomi%20Pad%205%20Pro%20(elish)-orange)
![Android](https://img.shields.io/badge/Android-17%20(HyperOS%204%20D09)-blue)
![Kernel](https://img.shields.io/badge/Kernel-4.19.325-informational)
![Release](https://img.shields.io/github/v/release/shuo12138666/elish-hyperos4-d09-fixes)
![Root](https://img.shields.io/badge/Root-KernelSU-success)

- **整合修复作者**：大硕鼠（大硕鼠12138）
- **当前版本**：`v1.0.0`（2026-12-23）
- **适配机型**：Xiaomi Pad 5 Pro Wi-Fi（代号 `elish`，型号 `M2105K81AC`）
- **上游基底**：酷安原移植包 `elish OS4.0.6.13.XLZCNXM.D09 node9`（2026-12-19 音效双清可用版，Android 17 / SDK 37，内核 `4.19.325-perf-gc22fd1a13cba`）
- **酷安原帖**：[点击访问](https://www.coolapk.com/feed/75758496?s=NTZmMTBiY2MxNzk1ZDdmZzZiMmM4NWUwega1675)

> [!WARNING]
> **刷机风险提示与免责声明（刷前必读）**
> 1. **解锁 Bootloader（BL）**：必须提前解锁 BL；解锁过程会清空设备数据并可能影响官方保修。
> 2. **完整数据备份**：刷机前请备份好个人重要文件、相册及聊天记录，防止分区异常导致数据丢失。
> 3. **校验文件完整性**：刷入前请务必对照 [`SHA256SUMS.txt`](./SHA256SUMS.txt) 校验下载包哈希值。
> 4. **回退方式**：若遇无法开机或系统异常，可通过 Fastboot 线刷回官方底包恢复（建议提前备好 MiFlash 与官方线刷包）。
> 5. **KernelSU 警告**：`elish` 为 `4.19` 非 GKI 内核，**严禁在 KernelSU Manager 内点击“更新内核”**，否则可能导致卡米或丢失 `deep` 配置。
> 6. **免责声明**：本仓库仅提供基于社区移植包的修复整合与验证记录，不对因刷机操作导致的变砖、数据丢失或硬件损坏承担责任。

---

## 下载地址

### 1. 完整整合线刷包（开箱即用，免刷 Root / 模块）
因作者人在海外，上传国内网盘较慢，目前先提供海外分流与热心机友补链的国内网盘：
- **Google Drive（完整线刷包压缩包）**：[点击下载](https://drive.google.com/file/d/1W3J2wTrYMGhXMr15wdkj4uaXgKDsWxnu/view?usp=drive_link)
- **OneDrive（完整分享目录）**：[点击访问](https://1drv.ms/f/c/374a711d9199b56c/IgDNNO6VDFcSQLr9NdSqCxXdAfG5vckFJuO6I45-4iwxijk?e=S982m6)
- **百度网盘（国内分流）**：[点击访问](https://pan.baidu.com/s/1cE2yDK8q9_hprd7EG8IuXw?pwd=ianp)（提取码：`ianp`）
- **夸克网盘（国内分流）**：[点击访问](https://pan.quark.cn/s/72f5eb7ef9fc?pwd=NRik#/list/share)（提取码：`NRik`）
- **123网盘（国内分流）**: [点击访问](https://1748563.share.123pan.cn/123pan/rzJ9-rRxkd). (提取码：`Jjne`)
  > 国内分流感谢酷安用户 **雾雨落残樱**（UID：`1667863`）和**杀戮碎岛つ** (UID:`1314189`)补链 🙏

### 2. 独立 KernelSU 模块 ＋ 通用取证工具 ＋ 校验清单
请直接前往 [**Releases**](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/latest) 下载，并对照 [`SHA256SUMS.txt`](./SHA256SUMS.txt) 校验：
- `elish_multiapp_volume.zip` (`v1.3.0`)
- `elish_power_ab.zip` (`v1.0.0`)
- `elish_pogo_usb.zip` (`v1.0.0-beta`)
- `elish_otg_hdd_recover-v1.0.0-beta.zip`（可选高阶实验模块：KernelSU Action 一键手动单次 VBUS 断电重连假死 2.5 寸机械硬盘，6 道安全护栏、零后台轮询，见 Pre-release `otg-recover-v1.0.0-beta`）
- **诊断取证工具（推荐，均内置自动 PII 脱敏以规避 `AUD-005` 隐私泄露）**：
  - Windows 端：`elish_diag_collector-v1.2.0.zip`（支持双击交互式 Root 选择、`pstore` + `dropbox` 崩溃黑匣子与默认开启的 PII 自动脱敏；旧版 `v1.0.0` `elish_diag_collector.zip` 无自动脱敏，上传 Issue 前不建议再直接使用）
  - 平板本机只读脚本：[`tools/collect_elish_diag.sh`](./tools/collect_elish_diag.sh)（单文件 POSIX `sh`，零系统写入，自动屏蔽序列号、MAC、IMEI/ICCID 与主机路径）
- [`SHA256SUMS.txt`](./SHA256SUMS.txt) ｜ [`BUILD_VERIFY_REPORT.md`](./BUILD_VERIFY_REPORT.md) ｜ [`docs/REDLINE_AUDIT_REPORT.md`](./docs/REDLINE_AUDIT_REPORT.md)

---

<details>
<summary><b>📑 展开目录（Quick Navigation）</b></summary>

- [下载地址](#下载地址)
- [修复总览与实测状态](#修复总览与实测状态)
- [已知问题与硬件限制](#已知问题与硬件限制)
- [核心修复原理详述](#核心修复原理详述)
- [使用方式与刷机提醒](#使用方式与刷机提醒)
- [致谢与上游来源（Credits）](#致谢与上游来源credits)
- [维护说明与更新记录](#维护说明与更新记录)
- [English Summary](#english-summary)

</details>

---

## 修复总览与实测状态

| 修复与优化项 | 当前状态 | 完整线刷包默认行为 | 独立 KernelSU 模块 |
| :--- | :--- | :--- | :--- |
| ① 多应用音量控制 ＋ 纵向滑块修复 | ✅ 已实机验收 | 内置 `MiSound.apk v1.3.0` ＋ 免 Root 首次悬浮窗自动授权 | `elish_multiapp_volume.zip` (`v1.3.0`) |
| ② SoundField 魔改音效自动恢复 | ✅ 已实机验收 | 事件驱动自动恢复 ＋ 开机定向广播唤起，无后台轮询 | `elish_multiapp_volume.zip` (`v1.3.0`) |
| ③ 息屏待机深度休眠（`deep`） | ✅ 已实机验证 | 四枚 `boot*.img` 原位固化 `mem_sleep_default=deep` | `elish_power_ab.zip` (`v1.0.0`) |
| ④ `pogo_kb_daemon` 默认省电关闭 | ✅ 已实机验证 | 默认 `persist.elish.pogo_kb.enable=0` 停用，保留属性开关 | `elish_power_ab.zip` (`v1.0.0`) |
| ⑤ 原装磁吸键盘（Pogo）USB 总线修复 | 🧪 Beta 征集实测 | 主包保持原版 `elish.xml` 零改动，避免误伤普通用户 | `elish_pogo_usb.zip` (`v1.0.0-beta`) |
| ⑥ 防随机重启模块 (`pm_keep_c29.ko`) | 🔒 绝对保留 | 零修改，整个 `vendor_a` 分区保持逐字节原始哈希 | 严禁卸载/替换，切换 `deep` 前强制核验已加载 |

---
## 已知问题、硬件限制与避坑提醒（Known Issues）

- **2.5 寸移动机械硬盘 OTG 热插拔（部分盘盒受影响 — `AUD-001` 根因已定位）**
  - **现象**：普通 U 盘热插拔正常；部分 2.5 寸机械硬盘开机前插着可识别，运行时热插拔出现指示灯常亮、盘片不转且无枚举。
  - **已验证根因与实测结论（2026-12-26）**：内核/DTBO 反汇编与实机验证表明，`ssusb@a600000`（`usb3`/`usb4`）无 `vbus_dwc3-supply`，物理 5V VBUS（`PM8150B` `reg 0x1140`）完全归 `usbpd`（`qcom,usb-pdphy@1700`）管理，因此 `authorized` / `mode` / `xhci` 复位均无法对已假死的盘盒断电重启；`boost_current=0` 仅为只读开关频率遥测（`reg 0x1150`），实际 OTG 限流 `reg 0x1152` 已为 3.0 A 硬件上限；**严禁在 OTG 升压开启时写入 `vbus_disable`（GPIO 74）**。实机验证单次手动 `echo sink > /sys/class/typec/port0/port_type`（约 1.2 秒物理断电并自动恢复 `[dual]`）配合临时 `a600000.ssusb/power/control=on`（枚举后立即恢复 `auto`，零后台轮询）可唤醒硬盘起转读写（过程中 `usbpd0: err(-11) starting host` 属非致命时序竞态）。
  - **建议方案**：高频日常连接 2.5 寸机械硬盘仍强烈建议使用**带 PD 外接供电的 Type-C 扩展坞**；高阶用户如需临时单次抢救，可选装独立 Pre-release 模块 `elish_otg_hdd_recover-v1.0.0-beta.zip`（通过 KernelSU Action 按钮手动单次触发，内置 6 道安全护栏、零后台轮询）。完整技术证据见 [`docs/REDLINE_AUDIT_REPORT.md`](./docs/REDLINE_AUDIT_REPORT.md)（`AUD-001`）。
- **`elish_pogo_usb` (`v1.0.0-beta`) 测试风险提醒**
  - 该模块仅面向原装磁吸键盘用户单独测试，主包保持原版 `elish.xml` 零改动。社区 Beta 反馈显示部分环境下存在**偶发重启或息屏/插拔后键盘断连重连异常**风险；如遇重启或断连，请使用 [`tools/collect_elish_diag.sh`](./tools/collect_elish_diag.sh) 或 Windows 端 `elish_diag_collector-v1.2.0.zip`（含 `pstore` + `dropbox` 崩溃黑匣子与自动脱敏，修复 `AUD-005`）采集日志并提交 Issue，日常无需键盘时建议在 KernelSU 中卸载该模块以恢复默认省电态。
- **严禁更新 KernelSU 内核**
  - `elish` 为非 GKI `4.19.325` 内核且依赖 `pm_keep_c29.ko`，请保持 **KernelSU v3.3.1**，不要在管理器内点击“更新内核”或跨大版本覆盖管理器。
- **谨慎混装第三方 OTG / 电源模块**
  - 避免安装带有后台高频轮询、默认强制打开 USB 调试/写公钥、无卸载回滚，或提供强改 `5000000`（5A）电流上限选项的第三方模块；若自写 OTG 脚本，切勿使用 `/sys/bus/usb/devices/usb*/authorized` 通配符误操作 `usb1`/`usb2`。
- **首刷功耗观察提示**
  - 刚刷完系统后 `com.xiaomi.aicr` 等组件初始化会短暂拉高耗电，测待机续航前建议先静置充电并让系统稳定一晚；目前 `deep` 实测基线（约 `27.8 mAh/h`）仍欢迎补充 8–12 小时跨夜样本。
- **已验证日常生态**
  - `KernelSU v3.3.1` + `Shizuku`（开机自启 + 无限制后台）+ `InstallerX-Revived` 运行稳定。


---

<details>
<summary><b>🔧 核心修复原理详述（点击展开）</b></summary>

### 1. 多应用音量控制 ＋ 魔改音效自动生效（`MiSound.apk v1.3.0`）
- **浮窗权限降级兼容**：Android 17 / HyperOS 4 下自签名 `MiSound` 缺少 `INTERNAL_SYSTEM_WINDOW` 权限导致系统拒绝创建 `TYPE_VOLUME_OVERLAY (2020)`。修改窗口创建路径，在 `2020` 失败时平滑降级为 `TYPE_APPLICATION_OVERLAY (2038)`。
- **展开页纵向滑块修复**：修复展开页滑块 `Lo/g` 继承 `VerticalSeekBar` 导致触摸事件被吞无法拖动的问题，同时完整保留原作者的 20 段 EQ 页面。
- **免 Root 一次性悬浮窗授权**：在 `product_a/etc/init/` 新增 `oneshot` 原生初始化脚本（`elish_dashuoshu_init`）。开机校验预装路径后，仅在明确识别到系统未配置默认态（兼容 `SYSTEM_ALERT_WINDOW: default` 与干净首刷的 `No operations. / Default mode: default`）时自动授予 `allow`；若查询异常或用户后续手动拒绝（`deny`/`ignore`）绝不强行覆盖。
- **事件驱动 SoundField 恢复引擎**：监听媒体起播边沿、音频路由切换与音量弹窗入口（带防抖与冷却，零后台轮询），修复 `LoudnessEnhancer` / `PresetReverb` 句柄失效自动重建与 DAP EQ 幂等写入；开机后独立发送一次 `com.miui.misound.action.ELISH_SOUNDFIELD_RESTORE` 广播，冷启动直接播放即可恢复调音。

### 2. 待机耗电优化（实测待机功耗直降约 47%）
同机同环境息屏读取内核电量计 `charge_counter` 实测对比：

| 测试状态 | 休眠策略与守护进程 | 连续时长 | 真实消耗 | 折合待机功耗 | 稳定性 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 原包默认基线 | `[s2idle]` ＋ `pogo_kb_daemon` 运行 | 6h 05m | -316 mAh | ~52.7 mAh/h | 无重启 |
| 优化后默认 | `[deep]` ＋ `pogo_kb_daemon` 停用 | 3h 10m | -88 mAh | ~27.8 mAh/h (-47.2%) | 连续运行 9h+，零重启 |

- **四枚 `boot*.img` 原位固化 `deep`**：仅修改 Android Boot Header v3 的 cmdline 区域（偏移 `0x2C..0x62C` 内 6 个字节），将 `mem_sleep_default=s2idle` 替换为 `mem_sleep_default=deep`（Kernel、Ramdisk 及其余字节与原包逐字节一致）。
- **零改动 `vendor_a` 停用 Pogo 守护**：反汇编确认 `pogo_kb_daemon` 每 2 秒轮询一次中断与 HID 设备。本版在 `product_a` 侧通过原生 init 属性触发器默认关闭该守护进程（`persist.elish.pogo_kb.enable=0`），不触碰 `vendor_a` 与防随机重启底线 `pm_keep_c29.ko`。

### 3. 原装磁吸键盘（Pogo）USB 总线修复（Beta）
- **根因定位**：反编译 `miui-services.jar` (`MiuiKeyboardManager`) 发现 `product/etc/device_features/elish.xml` 中 `support_iic_keyboard=true` 会使系统优先走 IIC 分支并跳过识别原装键盘（`VID=0x3206, PID=0x3FFC`）的 USB 键盘管理路径。
- **保守隔离策略**：因作者手头无原装键盘，完整线刷包保留原版 `elish.xml` 零修改。有原装键盘的机友请刷入独立测试模块 `elish_pogo_usb.zip (v1.0.0-beta)`，模块会自动挂载改为 USB 总线的 `elish.xml`（实时校验哈希与当次 `boot_id`），随后拉起 `pogo_kb_daemon`；卸载模块时 `uninstall.sh` 自动恢复默认省电关闭状态。

### 4. 系统重打包与离线完整性保障
- `product_a` 采用 `-zlz4hc,level=12` 与原始 UUID 重建，`fsck.erofs` 返回 `0`；`1,492 / 1,492` 个未修改普通文件逐一反抽 SHA-256 全部匹配，`1,916 / 1,916` 个原节点元数据（含 `XiaomiWallpaperFix.apk` 特殊属性）零差异。
- `super.img` 仅对 `mytiantian_dynamic_partitions_a` 中的 `product_a` 执行最小 LP 扩容（`5,160,423,424 B` → `5,161,091,072 B`，尾部 `651,264 B` 显式零填充），其余 5 个逻辑分区（`odm_a` / `system_a` / `system_ext_a` / `vendor_a` / `mi_ext_a`）零位移、流式解码哈希一致。
- 保留原版 `elish刷机工具.exe` 未修改，同步校准 `image_hashes.json` 与 `package_manifest.json`，全部 `27 / 27` 枚镜像通过刷前校验。

</details>

<details>
<summary><b>📦 使用方式与刷机提醒（点击展开）</b></summary>

### 方式 A：直接刷入完整线刷包（推荐，免 Root 开箱即用）
1. 解压完整线刷包，直接运行 `elish刷机工具.exe`（或 `资料与清单\FLASH.bat`）刷入；
2. 首次从官方或其他 ROM 刷入建议勾选 **清除用户数据（双清）**；如遇到卡 24% 或 AVB 提示，请确认开启 USB 调试或手动关闭 `vbmeta`；
3. **关于 KernelSU 内核**：若选择刷入 `boot_ksu_v331.img`，开机后请务必安装刷机包附带的 `KernelSU Manager v3.3.1`，**严禁在管理器中点击“更新内核”**（`elish` 为 `4.19` 非 GKI 内核，误刷会导致卡米或丢失 `deep` 配置）。

### 方式 B：已在原版 D09，按需刷入独立 KernelSU 模块
从 Releases 按需下载刷入：
- `elish_multiapp_volume.zip`：多应用音量 ＋ SoundField 自动恢复
- `elish_power_ab.zip`：`deep` 休眠（带 `pm_keep` 加载门禁）＋ 默认停用 Pogo，内置快捷开关：

```bash
su -c "sh /data/adb/modules/elish_power_ab/toggle_pogo.sh status"
su -c "sh /data/adb/modules/elish_power_ab/toggle_pogo.sh persist-on"
su -c "sh /data/adb/modules/elish_power_ab/toggle_pogo.sh deep-off"
```

</details>

<details>
<summary><b>🤝 致谢与上游来源（Credits · 点击展开）</b></summary>

本项目的底层 ROM 移植、内核适配、8 路功放零轮询守护、竖屏音频方位修复、Adreno 驱动、防重启模块与图形化刷机工具均来自酷安原移植包作者及各开源社区贡献者。整合版完整保留了原包 `《FLASH_README.md》` 与 `《A借物表.md》` 全文，在此向各位大佬致谢：

- **@sekuro_cn**：HyperOS 4.0.6.13 D09 原移植整合包、魔改音质音效与 Rust 声音引擎、8 扬声器功放守护及防息屏重启（`pm_keep_c29.ko`）等核心修复
- **@mytiantian_是天天吖**：`elish` HyperOS 3.0.304 底包
- **@Gerose**：`dagu` HyperOS 4.0.4.1 及同项目 11.16 修改版内核
- **梦归**：修改版 GPU 驱动
- **harbiu**：磁吸键盘适配方案
- **Tabbb3**：KernelSU 支持修改及图形化刷机工具优化方案与源码
- **雾雨落残樱**（UID：`1667863`）：百度网盘 / 夸克网盘国内分流补链
- 原帖评论区提供问题复现与排查方向的所有热心机友

</details>

<details>
<summary><b>📝 维护说明与更新记录（点击展开）</b></summary>

- 作者目前正在休圣诞假期，欢迎各位机友积极刷机实测，遇到任何 Bug 或持有原装磁吸键盘的机友，请直接在本仓库 [提交 Issue](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/issues) 并附上诊断日志包，圣诞假期结束后将统一排查日志并持续跟进修复。

### `v1.0.0`（2026-12-23）
- 首次发布 `elish` HyperOS 4 (D09) 修复整合版与独立 KernelSU 模块套件；
- 附带 `BUILD_VERIFY_REPORT.md`、`SHA256SUMS.txt` 与 GitHub Issue 模板；
- 补充 2.5 寸机械硬盘 OTG 热插拔排查记录与临时规避建议。

</details>

---

## English Summary

**Xiaomi Pad 5 Pro Wi-Fi (`elish` / `M2105K81AC`) — HyperOS 4 (D09) Fixes & KernelSU Module Suite**

- **Version**: `v1.0.0` (2026-12-23)
- **Base ROM**: Coolapk community port `elish OS4.0.6.13.XLZCNXM.D09 node9` (2026-12-19 build, Android 17 / SDK 37, Kernel `4.19.325-perf-gc22fd1a13cba`)
- **Key Fixes**:
  - **Multi-app volume & vertical slider fix** (`MiSound.apk v1.3.0`, fallback from `TYPE_VOLUME_OVERLAY` to `TYPE_APPLICATION_OVERLAY`, one-shot non-root overlay grant).
  - **Event-driven SoundField restore** without background polling.
  - **Deep sleep (`mem_sleep_default=deep`) & Pogo daemon disabled by default** (`~27.8 mAh/h` vs. `~52.7 mAh/h`, ~47% lower standby drain; `vendor_a` and `pm_keep_c29.ko` kept untouched).
  - **Pogo USB bus fix (Beta module)**: `elish_pogo_usb.zip` for users with the original magnetic keyboard.
- **Known Issues & Beta Warnings**:
  - **2.5" mechanical HDD OTG hot-plug (`AUD-001` verified)**: `ssusb@a600000` has no `vbus_dwc3-supply`; physical 5V VBUS (`PM8150B` `reg 0x1140`) is owned by `usbpd` (`qcom,usb-pdphy@1700`), `boost_current=0` is read-only `reg 0x1150` telemetry (`reg 0x1152` is already at 3.0 A hardware max), and `vbus_disable` (GPIO 74) is strictly forbidden during OTG boost. Live testing verified that a manual one-shot `echo sink > /sys/class/typec/port0/port_type` (~1.2 s VBUS cut, auto-restoring `[dual]`) paired with temporary `a600000.ssusb/power/control=on` (restored to `auto` immediately after enumeration) recovers HDD spin-up and R/W (zero background daemon/poller). A **powered PD Type-C hub** remains recommended for heavy daily HDD use.
  - **`elish_pogo_usb` Beta warning**: Isolated from the main ROM; beta testing indicates potential reboot/reconnect instability on some units. Please capture redacted crash/black-box logs with `tools/collect_elish_diag.sh` or `elish_diag_collector-v1.2.0.zip` (default-ON PII redaction, resolving `AUD-005`).
- **Downloads**: Check [Releases](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/latest) for standalone KernelSU modules, `elish_diag_collector-v1.2.0.zip` (recommended over `v1.0.0` for built-in PII redaction), `tools/collect_elish_diag.sh`, and `SHA256SUMS.txt`. Full flashing package links are listed in the Chinese download section above.
- **Disclaimer**: Unlocking the bootloader wipes data and carries inherent risk. Verify `SHA256SUMS.txt`, keep an official Fastboot ROM ready for rollback, and **do not update the kernel inside KernelSU Manager** (`4.19` non-GKI). Feedback and logs are welcome via [Issues](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/issues).
