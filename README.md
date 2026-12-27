# Xiaomi Pad 5 Pro (`elish`) — HyperOS 4 (D09) 修复整合版 & KernelSU 模块套件

![Device](https://img.shields.io/badge/Device-Xiaomi%20Pad%205%20Pro%20(elish)-orange)
![Android](https://img.shields.io/badge/Android-17%20(HyperOS%204%20D09)-blue)
![Kernel](https://img.shields.io/badge/Kernel-4.19.325-informational)
![ROM](https://img.shields.io/badge/ROM%20Pack-v1.2-brightgreen)
![Latest Release](https://img.shields.io/badge/Latest%20Release-v1.2.4-blue)
![Root](https://img.shields.io/badge/Root-KernelSU%20v3.3.2-success)

- **整合修复作者**：大硕鼠（大硕鼠12138）
- **完整线刷包版本**：`v1.2`（2026-12-28）｜**独立模块与取证工具更新**：`2026-12-28`
- **适配机型**：Xiaomi Pad 5 Pro Wi-Fi（代号 `elish`，型号 `M2105K81AC`）
- **上游基底**：酷安原移植包 `elish OS4.0.6.13.XLZCNXM.D09 node9`（2026-12-19 音效双清可用版，Android 17 / SDK 37，内核 `4.19.325-perf-gc22fd1a13cba`）
- **酷安原帖**：[点击访问](https://www.coolapk.com/feed/75758496?s=NTZmMTBiY2MxNzk1ZDdmZzZiMmM4NWUwega1675)

> [!WARNING]
> **刷机风险提示与底线声明（刷前必读）**
> 1. **解锁 Bootloader（BL）与备份**：刷机需已解锁 BL，操作前请务必备份个人重要数据，并备好 MiFlash 与官方线刷包用于回退。
> 2. **校验文件完整性**：刷入前请务必对照 [`SHA256SUMS.txt`](./SHA256SUMS.txt) 校验下载包哈希值。
> 3. **严禁更新 KernelSU 内核**：`elish` 为 `4.19.325` 非 GKI 内核且依赖 `pm_keep_c29.ko`，请使用 **D09 KernelSU v3.3.2 LKM**，**严禁在管理器内点击“更新内核”**，否则会导致卡米或丢失 `deep` 配置。
> 4. **免责声明**：本仓库仅提供基于社区移植包的修复整合与验证记录，不对因刷机操作导致的变砖、数据丢失或硬件损坏承担责任。

---

## 下载地址

### 1. 完整整合线刷包（推荐普通用户：内置单文件开源图形工具，开箱即刷）

完整线刷包 **v1.2** 通过网盘分发，内置单文件 Go + WebView2 开源图形工具 **`双击打开_elish刷机工具.exe`**（[`v2.1.0` 源码](./tools/flasher/)｜根治 B 槽 AVB 错槽 + 5 标签一体化工作台，无黑框、无旧版脚本杂物），KernelSU 启动镜像恢复清晰命名 **`boot_ksu_v332_d09.img`**（27 枚分区镜像 100% 逐字节继承 v1.1），同步收录 `pogo_kb_fix-v1.0.2.zip`（含自动 `s2idle` 防睡死保护）与 `elish_power_ab-v1.0.3.zip`。各分流同步时间可能不同，请按文件名和 SHA-256 确认版本：

```text
efc717294e70aa63c358a5dc4c46ee5588e8267d47dc99bbd5165ad94a4e43d5  elish_os4_D09_大硕鼠_v1.2_完整线刷包.7z  (6,724,835,928 B)
```

KernelSU v3.3.2 LKM 适配致谢：[justistab3-bot/elish-ksu-v331-lkm](https://github.com/justistab3-bot/elish-ksu-v331-lkm/releases/tag/v3.3.2-elish-4.19.325)（`v3.3.2-elish-4.19.325`）。

网盘入口（含历史版本）：

- **Google Drive（完整压缩包）**：[点击下载](https://drive.google.com/drive/folders/1ytysBEjusuCZe29Eq1Bie7YQ2dTd_6un?usp=drive_link)
- **OneDrive（完整分享目录）**：[点击访问](https://1drv.ms/f/c/374a711d9199b56c/IgDNNO6VDFcSQLr9NdSqCxXdAfG5vckFJuO6I45-4iwxijk?e=S982m6)
- **百度网盘（国内分流）(老版本，等待国内大佬帮忙更新）**：[点击访问](https://pan.baidu.com/s/1cE2yDK8q9_hprd7EG8IuXw?pwd=ianp)（提取码：`ianp`）
- **夸克网盘（国内分流）(老版本，等待国内大佬帮忙更新）**：[点击访问](https://pan.quark.cn/s/72f5eb7ef9fc?pwd=NRik#/list/share)（提取码：`NRik`）
- **123 网盘（国内分流）(老版本，等待国内大佬帮忙更新）**：[点击访问](https://1748563.share.123pan.cn/123pan/rzJ9-rRxkd)（提取码：`Jjne`）
  > 国内分流感谢酷安用户 **雾雨落残樱**（UID：`1667863`）与 **杀戮碎岛つ**（UID：`1314189`）补链 🙏

### 2. 独立启动镜像、KernelSU 模块 & 取证工具（按需直达）

已刷原版 D09 的机友可直接按需下载对应附件，下载后请对照 [`SHA256SUMS.txt`](./SHA256SUMS.txt) 校验：

| 文件 / 工具 | 版本 | 适用人群与用途 | 直达下载 |
| :--- | :--- | :--- | :--- |
| `elish_open_flasher-v2.1.0-win64.zip` | `v2.1.0` ⭐ | **开源 Go + WebView2 单文件图形刷机工具**（`双击打开_elish刷机工具.exe`：取代旧版闭源工具，根治 B 槽 AVB + 5 标签一体化工作台；[源码](./tools/flasher/) / [审计](./docs/FLASHER_AUDIT.md)） | [直接下载](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/download/v1.2.4/elish_open_flasher-v2.1.0-win64.zip) |
| `boot_ksu_v332_d09.img` | `v3.3.2 LKM` | D09 v1.0 仅升级当前槽 boot，见下方步骤 | [下载启动镜像](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/download/v1.2.2/boot_ksu_v332.img) |
| `elish_multiapp_volume-v1.3.1.zip` | `v1.3.1` ⭐ | 修复多应用音量弹窗、纵向滑块与 SoundField 自动恢复（关闭 `AUD-003`：授权前严格 SHA-256 核验） | [直接下载](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/download/v1.2.1/elish_multiapp_volume-v1.3.1.zip) |
| `elish_power_ab-v1.0.3.zip` | `v1.0.3` ⭐ | 开启 `deep` 深度休眠（约降耗 47%）并默认停用 Pogo 守护（含 `pm_keep_guard.sh` 校验；检测到 `pogo_kb_fix` 启用时自动跳过 `deep` 并强制 `s2idle` 防磁吸键盘待机睡死） | [直接下载](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/download/v1.2.4/elish_power_ab-v1.0.3.zip) |
| `pogo_kb_fix-v1.0.2.zip` | `v1.0.2` | **仅限原装磁吸键盘用户**：2 字节 `.rodata` 补丁修复假拔下，开机自动切 `s2idle` 防止与 `deep` 叠加睡死（卸载重启即自动恢复 `deep`）；**无键盘请勿安装**；**与已废弃 `elish_pogo_usb` 严格互斥** | [直接下载](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/download/v1.2.4/pogo_kb_fix-v1.0.2.zip) |
| ~~`elish_pogo_usb.zip`~~ | **Deprecated（已废弃）** | ⚠️ **请立即禁用/卸载**：修改 `elish.xml`（`support_iic_keyboard=false` / `support_usb_keyboard=true`）会触发 `system_server` 内 `com.android.server.input.padkeyboard.KeyboardAuthHelper` / `MiDevAuthService` `SecurityException` 导致软重启循环；请改用上方 `pogo_kb_fix-v1.0.2.zip` | 已废弃（停止推荐） |
| `elish_otg_hdd_recover-v1.0.0-beta.zip` | `v1.0.0-beta` | **高阶可选**：2.5 寸机械硬盘热插拔假死一键单次 VBUS 救援 | [直接下载](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/download/otg-recover-v1.0.0-beta/elish_otg_hdd_recover-v1.0.0-beta.zip) |
| `elish_diag_collector-v1.2.0.zip` | `v1.2.0` ⭐ | **反馈 Bug 必用**：Windows 双击交互式一键取证（含崩溃黑匣子 + 自动 PII 脱敏） | [直接下载](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/download/v1.2.0/elish_diag_collector-v1.2.0.zip) |
| [`tools/collect_elish_diag.sh`](./tools/collect_elish_diag.sh) | 只读脚本 | 平板本机免电脑取证（单文件 POSIX `sh`，零写入、自动脱敏） | [直接查看脚本](./tools/collect_elish_diag.sh) |

> [!NOTE]
> 旧版 `v1.0.0` 中的 `elish_diag_collector.zip` 无自动脱敏，提交 Issue 前**请勿再使用旧版**，统一改用上表中的 **`v1.2.0`** 或本机只读脚本。
> 相关文档：[`SHA256SUMS.txt`](./SHA256SUMS.txt) ｜ [`CHANGELOG.md`](./CHANGELOG.md) ｜ [v1.2 验收报告](./docs/BUILD_VERIFY_REPORT_v1.2.md) ｜ [刷机工具审计](./docs/FLASHER_AUDIT.md) ｜ [v1.1 历史报告](./docs/BUILD_VERIFY_REPORT_v1.1.md) ｜ [v1.0 历史报告](./BUILD_VERIFY_REPORT.md) ｜ [`docs/REDLINE_AUDIT_REPORT.md`](./docs/REDLINE_AUDIT_REPORT.md) ｜ [`docs/DEBUGGING.md`](./docs/DEBUGGING.md)

---

## v1.0 老用户免重刷升级 KernelSU v3.3.2

已使用大硕鼠 D09 v1.0 的机友只需更新当前槽的 boot 和管理器，**无需重刷整包或清除数据**。无需 Root 的用户可跳过。仅适用于已解锁 BL 的小米平板 5 Pro Wi-Fi（`elish`）。先备份数据和当前可启动的 boot，核对设备与 SHA-256。

1. 下载 `boot_ksu_v332_d09.img`（104,194,048 字节）。校验值应为 `76ef7e4007425ef12248a046d8e1ef835a1153d22ea03adec0cba565a401113f`。准备好官方 [KernelSU Manager v3.3.2](https://github.com/tiann/KernelSU/releases/tag/v3.3.2) 或 v1.1 包内 `KernelSU_v3.3.2_附加/KernelSU_v3.3.2_32767-release.apk`。
2. 进入 bootloader 的 Fastboot 模式，在镜像所在目录查询当前槽。

   ```sh
   fastboot getvar current-slot
   ```

3. 记录返回的 `a` 或 `b`。下方 `<slot>` 必须替换为该字母，例如 `boot_a`。无法确认槽位时停止。只写当前槽，刷写成功后再重启。

   ```sh
   fastboot flash boot_<slot> boot_ksu_v332_d09.img
   fastboot reboot
   ```

4. 开机后安装官方 Manager v3.3.2，打开一次以更新 `/data/adb/ksud`，再重启一次并检查管理器状态。

> [!WARNING]
> **4.19 非 GKI 内核严禁在 KernelSU Manager 内点击“更新内核”（Update Kernel）。** 请使用已审查的 D09 专用 LKM 启动镜像。

**回滚**：重新进入 Fastboot，确认目标为刚才记录的槽。将升级前备份的原始镜像命名为 `boot_before_upgrade.img` 后执行以下命令。若原先使用 v1.0 的 KernelSU 镜像，其 SHA-256 为 `4aa1d0c49d4502fccf8791308b9ffd203d607fe6575d41b6e00bf55ce3c31315`。不要用 v1.1 中的同名镜像回滚。

```sh
fastboot flash boot_<slot> boot_before_upgrade.img
fastboot reboot
```

---

## 修复总览与实测状态

| 修复与优化项 | 当前状态 | 完整线刷包默认行为 | 独立 KernelSU 模块 |
| :--- | :--- | :--- | :--- |
| ① 多应用音量控制 ＋ 纵向滑块修复 | ✅ 已实机验收 | 内置 `MiSound.apk v1.3.0` ＋ 免 Root 首次悬浮窗自动授权 | `elish_multiapp_volume-v1.3.1.zip` (`v1.3.1`) |
| ② SoundField 魔改音效自动恢复 | ✅ 已实机验收 | 事件驱动自动恢复 ＋ 开机定向广播唤起，无后台轮询 | `elish_multiapp_volume-v1.3.1.zip` (`v1.3.1`) |
| ③ 息屏待机深度休眠（`deep`） | ✅ 已实机验证 | 四枚 `boot*.img` 原位固化 `mem_sleep_default=deep` | `elish_power_ab-v1.0.3.zip` (`v1.0.3`) |
| ④ `pogo_kb_daemon` 默认省电关闭 | ✅ 已实机验证 | 默认 `persist.elish.pogo_kb.enable=0` 停用，保留属性开关 | `elish_power_ab-v1.0.3.zip` (`v1.0.3`) |
| ⑤ 原装磁吸键盘（Pogo）假拔下与防睡死修复 | ✅ 推荐替代（仅限键盘用户） | 主包保持原版 `elish.xml` 零改动，避免误伤普通用户 | `pogo_kb_fix-v1.0.2.zip` (`v1.0.2`)；旧版 `elish_pogo_usb.zip` **已废弃** |
| ⑥ 2.5 寸机械硬盘 OTG 假死单次救援 | 🧪 高阶 Beta | 主包不内置（日常建议带 PD 供电扩展坞） | `elish_otg_hdd_recover-v1.0.0-beta.zip` |
| ⑦ 防随机重启模块 (`pm_keep_c29.ko`) | 🔒 绝对保留 | 零修改，整个 `vendor_a` 分区保持逐字节原始哈希 | 严禁卸载/替换，切换 `deep` 前强制核验已加载 |

---

## 已知问题与避坑提醒（Known Issues）

- **2.5 寸移动机械硬盘 OTG 热插拔假死（`AUD-001` 根因已定位 & 实机验证）**
  - **现象**：普通 U 盘正常；部分 2.5 寸机械硬盘开机前插着可用，运行时热插拔出现指示灯常亮、盘片停转且无枚举。
  - **建议方案**：高频使用机械硬盘仍强烈建议使用**带 PD 外接供电的 Type-C 扩展坞**；若临时无扩展坞需要单次抢救，可选装 [`elish_otg_hdd_recover-v1.0.0-beta.zip`](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/tag/otg-recover-v1.0.0-beta)，在 KernelSU Manager 中点击模块「运行 / Action」按钮手动单次触发物理 VBUS 断电重连（6 道安全护栏、零后台轮询、零待机损耗）。
- **原装磁吸键盘（Pogo）修复说明与旧版 `elish_pogo_usb.zip` 废弃警告**
  - **旧模块废弃原因**：`elish_pogo_usb.zip` (`v1.0.0-beta`) 通过替换 `elish.xml`（`support_iic_keyboard=false` / `support_usb_keyboard=true`）在 HyperOS 4 下会触发 `system_server` 中 `com.android.server.input.padkeyboard.KeyboardAuthHelper` / `MiDevAuthService` 抛出 `SecurityException`，导致反复软重启循环。已安装的机友请务必在 KernelSU 管理器中**禁用或卸载 `elish_pogo_usb` 并重启**。
  - **新方案 `pogo_kb_fix-v1.0.2.zip`（致谢 `workbuddy` / 酷安社区方案）**：保留原版 `elish.xml` 零改动，对 `/vendor/bin/pogo_kb_daemon` 仅做 **2 字节 `.rodata` 补丁**（偏移 `0x0b61..0x0b62`：`"83"` → `"KB"`），解决 `irq_count()` 误读触屏中断（`NVT-ts` 计数含 `"83"`）导致假拔下与 `xhci-hcd.1.auto` unbind 掉线的根因；并在开机确认补丁版守护运行后自动将 `/sys/power/mem_sleep` 切回 `s2idle` 以避免磁吸键盘与 `deep` 叠加引发待机睡死（卸载或禁用模块并重启即自动恢复 `deep`）。
  - **待机提示**：`pogo_kb_fix-v1.0.2.zip` **仅限原装磁吸键盘用户使用**；未接键盘时仍会保持 Pogo 轮询并自动使用 `s2idle` 以确保稳定唤醒，无键盘用户请勿安装。与 `elish_power_ab-v1.0.3.zip` 双向联动：`pogo_kb_fix` 启用时自动跳过 `deep`（`SKIPPED_POGO_KB_ACTIVE`）并支持 `toggle_pogo.sh` 统一查看与启停。
- **谨慎混装第三方 OTG / 电源模块**
  - 请勿安装带后台高频轮询、强制改 `5000000`（5A）电流上限、强制改 USB 调试/写公钥或通配操作 `/sys/bus/usb/devices/usb*/authorized` 的第三方模块（会误伤内部 Pogo 总线 `usb1`/`usb2`）。
- **首刷功耗与日常生态**
  - 刚刷完系统后 `com.xiaomi.aicr` 等组件初始化会短暂拉高耗电，建议静置充电稳定一晚后再测待机；此前在 v1.0 上使用 `KernelSU v3.3.1` + `Shizuku` + `InstallerX-Revived` 已验证运行稳定。

<details>
<summary><b>🔬 展开查看 `AUD-001` 机械硬盘 OTG 内核与硬件根因证据</b></summary>

- 离线 DTBO / 内核反汇编与实机验证表明：`ssusb@a600000`（`usb3`/`usb4`）无 `vbus_dwc3-supply`，物理 5V VBUS（`PM8150B` `reg 0x1140`）完全归 `usbpd`（`qcom,usb-pdphy@1700`）管理，因此传统 `authorized` / `mode` / `xhci` 复位无法切断 5V VBUS 让假死盘盒断电重启。
- `boost_current=0` 仅为只读开关频率遥测（`reg 0x1150`），PM8150B 实际 OTG 限流寄存器 `reg 0x1152` 在出厂与 D09 均已初始化为 `3.0 A` 硬件上限；`otg-oc-hiccup` 对应 IRQ handler 为 `NULL`，故瞬态过流打嗝在 `dmesg` 中无报错。
- **硬件红线警告**：严禁在 OTG 升压开启时写入 `/sys/class/power_supply/usb/vbus_disable`（TLMM GPIO 74 为充电接口过温保护电路，内核 `smblib_conn_therm_work` 在 OTG 态会主动跳过该 GPIO）。
- 实机验证单次手动 `echo sink > /sys/class/typec/port0/port_type`（约 1.2 秒物理断电并自动恢复 `[dual]`）配合临时 `a600000.ssusb/power/control=on`（枚举后立即经 `trap` 还原 `auto`）可安全唤醒假死盘盒起转读写（过程中 `usbpd0: err(-11) starting host` 属非致命时序竞态）。完整记录见 [`docs/REDLINE_AUDIT_REPORT.md`](./docs/REDLINE_AUDIT_REPORT.md)。

</details>

---

<details>
<summary><b>🔧 核心修复原理详述（点击展开）</b></summary>

### 1. 多应用音量控制 ＋ 魔改音效自动生效（`MiSound.apk v1.3.0`）
- **浮窗权限降级兼容**：Android 17 / HyperOS 4 下自签名 `MiSound` 缺少 `INTERNAL_SYSTEM_WINDOW` 权限导致系统拒绝创建 `TYPE_VOLUME_OVERLAY (2020)`。修改窗口创建路径，在 `2020` 失败时平滑降级为 `TYPE_APPLICATION_OVERLAY (2038)`。
- **展开页纵向滑块修复**：修复展开页滑块 `Lo/g` 继承 `VerticalSeekBar` 导致触摸事件被吞无法拖动的问题，同时完整保留原作者的 20 段 EQ 页面。
- **免 Root 一次性悬浮窗授权**：在 `product_a/etc/init/` 新增 `oneshot` 原生初始化脚本（`elish_dashuoshu_init`）。开机校验预装路径后，仅在明确识别到系统未配置默认态时自动授予 `allow`；若用户后续手动拒绝（`deny`/`ignore`）绝不强行覆盖。
- **事件驱动 SoundField 恢复引擎**：监听媒体起播边沿、音频路由切换与音量弹窗入口（带防抖与冷却，零后台轮询），修复 `LoudnessEnhancer` / `PresetReverb` 句柄失效自动重建与 DAP EQ 幂等写入；开机后独立发送一次 `com.miui.misound.action.ELISH_SOUNDFIELD_RESTORE` 广播，冷启动直接播放即可恢复调音。

### 2. 待机耗电优化（实测待机功耗直降约 47%）
同机同环境息屏读取内核电量计 `charge_counter` 实测对比：

| 测试状态 | 休眠策略与守护进程 | 连续时长 | 真实消耗 | 折合待机功耗 | 稳定性 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 原包默认基线 | `[s2idle]` ＋ `pogo_kb_daemon` 运行 | 6h 05m | -316 mAh | ~52.7 mAh/h | 无重启 |
| 优化后默认 | `[deep]` ＋ `pogo_kb_daemon` 停用 | 3h 10m | -88 mAh | ~27.8 mAh/h (-47.2%) | 连续运行 9h+，零重启 |

- **四枚 `boot*.img` 原位固化 `deep`**：v1.0 仅修改 Android Boot Header v3 cmdline 中 6 个字节，将 `mem_sleep_default=s2idle` 替换为 `mem_sleep_default=deep`（Kernel、Ramdisk 与原包逐字节一致）。v1.1 另更新可选 KernelSU 镜像中的 LKM。
- **零改动 `vendor_a` 停用 Pogo 守护**：通过 `product_a` 原生 init 属性触发器默认关闭每 2 秒轮询的 `pogo_kb_daemon`（`persist.elish.pogo_kb.enable=0`），完全不触碰 `vendor_a` 与 `pm_keep_c29.ko`。

### 3. 原装磁吸键盘（Pogo）假拔下与防睡死修复（`pogo_kb_fix-v1.0.2.zip`）与旧模块废弃说明
- 旧方案 `elish_pogo_usb.zip` 修改 `elish.xml`（`support_iic_keyboard=false` / `support_usb_keyboard=true`）会引发 `system_server` 内 `com.android.server.input.padkeyboard.KeyboardAuthHelper` / `MiDevAuthService` `SecurityException` 软重启循环，已正式废弃。
- 新方案 `pogo_kb_fix-v1.0.2.zip`（原作者 `workbuddy`，酷安社区方案）不改 `elish.xml`、不改 `/vendor`、不刷内核：仅以 2 字节 `.rodata` 补丁（`0x0b61..0x0b62`：`"83"` → `"KB"`）修正 `pogo_kb_daemon` 的 `/proc/interrupts` 匹配目标为 `MiKB-IRQ`，避免触屏 `NVT-ts` 中断计数含 `"83"` 误触发假拔下与 `xhci-hcd.1.auto` unbind；并在开机后自动切换 `mem_sleep=s2idle` 防止磁吸键盘与 `deep` 叠加睡死（卸载重启自动恢复 `deep`）。仅建议原装磁吸键盘用户按需安装。

### 4. 系统重打包与离线完整性保障
- `product_a` 采用 `-zlz4hc,level=12` 与原始 UUID 重建，`fsck.erofs` 返回 `0`；`1,492 / 1,492` 个未修改普通文件 SHA-256 全匹配，`1,916 / 1,916` 个节点元数据零差异。
- `super.img` 仅对 `product_a` 执行最小 LP 扩容（`5,160,423,424 B` → `5,161,091,072 B`），其余 5 个逻辑分区零位移、流式解码哈希一致；保留原版 `elish刷机工具.exe`，全部 `27 / 27` 枚镜像通过刷前校验。

</details>

<details>
<summary><b>📦 使用方式与刷机提醒（点击展开）</b></summary>

### 方式 A：直接刷入完整线刷包 v1.2（推荐，两步上手）
1. 解压 `v1.2` 完整线刷包，平板进 Fastboot 连电脑，直接双击 `完整线刷包\双击打开_elish刷机工具.exe` → 在 **「一键线刷」** 选择启动镜像（需 Root 选 `boot_ksu_v332_d09.img`，跨版本选双清重刷）→ 点击 **「开始刷机」**（自动全量校验 + 切 A 槽并复核 + 显式禁用 `vbmeta_a`）；
2. 开机进入系统并开启 USB 调试后，切换到 **「开机收尾与模块」**，点击 **「安装管理器」** 安装官方 `KernelSU Manager v3.3.2`，仅原装磁吸键盘用户勾选安装 `pogo_kb_fix-v1.0.2.zip`（无键盘切勿勾选以保持极致待机）；**严禁在管理器内点击「更新内核」**。

### 方式 B：已在原版 D09，按需刷入独立 KernelSU 模块
- `elish_multiapp_volume-v1.3.1.zip`：多应用音量 ＋ SoundField 自动恢复
- `elish_power_ab-v1.0.3.zip`：`deep` 休眠（带 `pm_keep` 门禁）＋ 默认停用 Pogo（检测到 `pogo_kb_fix` 启用时自动跳过 `deep` 并强制 `s2idle` 防睡死），内置快捷开关：

```bash
su -c "sh /data/adb/modules/elish_power_ab/toggle_pogo.sh status"
su -c "sh /data/adb/modules/elish_power_ab/toggle_pogo.sh persist-on"
su -c "sh /data/adb/modules/elish_power_ab/toggle_pogo.sh deep-off"
```

- `pogo_kb_fix-v1.0.2.zip`：**仅限原装磁吸键盘用户**（自动切 `s2idle` 防睡死，卸载重启即恢复 `deep`；安装前请先卸载已废弃的 `elish_pogo_usb`）
- `elish_otg_hdd_recover-v1.0.0-beta.zip`：仅在 2.5 寸机械硬盘热插拔假死时，进入 KernelSU Manager → 模块 → 点击「运行 / Action」手动触发一次。

</details>

<details>
<summary><b>🤝 致谢与上游来源（Credits · 点击展开）</b></summary>

本项目的底层 ROM 移植、内核适配、8 路功放零轮询守护、竖屏音频方位修复、Adreno 驱动、防重启模块与图形化刷机工具均来自酷安原移植包作者及各开源社区贡献者。整合版完整保留原包 `《FLASH_README.md》` 与 `《A借物表.md》` 全文，向各位大佬致谢：

- **@sekuro_cn**：HyperOS 4.0.6.13 D09 原移植整合包、魔改音质音效与 Rust 声音引擎、8 扬声器功放守护及防息屏重启（`pm_keep_c29.ko`）等核心修复
- **@mytiantian_是天天吖**：`elish` HyperOS 3.0.304 底包
- **@Gerose**：`dagu` HyperOS 4.0.4.1 及同项目 11.16 修改版内核
- **梦归**：修改版 GPU 驱动
- **harbiu**：磁吸键盘适配方案
- **workbuddy（酷安社区）**：`pogo_kb_fix` 原作者（2 字节 `.rodata` `"83"` → `"KB"` 补丁修复 `pogo_kb_daemon` 触屏中断误触发假拔下与断连）
- **Tabbb3**：KernelSU 支持修改及图形化刷机工具优化方案与源码
- **雾雨落残樱**（UID：`1667863`）& **杀戮碎岛つ**（UID：`1314189`）：百度网盘 / 夸克网盘 / 123 网盘国内分流补链
- 原帖评论区提供问题复现与排查方向的所有热心机友

</details>

---

## English Summary

D09 v1.0 users can flash the standalone boot to the active slot and install official Manager v3.3.2 without reflashing the ROM. The v1.1 cloud bundle retains the legacy v3.3.1 launcher label and filename for compatibility. Both images carry the same v3.3.2 LKM payload. Never tap **Update Kernel** on this non-GKI device.

**Xiaomi Pad 5 Pro Wi-Fi (`elish` / `M2105K81AC`) — HyperOS 4 (D09) Fixes & KernelSU Module Suite**

- **Full ROM Pack**: `v1.2` (2026-12-28) ｜ **Latest Modules & Tools Update**: `2026-12-28` (`v1.2.4` — Go + WebView2 `elish_open_flasher v2.1.0` & Pogo `s2idle` wake fix)
- **Base ROM**: Coolapk community port `elish OS4.0.6.13.XLZCNXM.D09 node9` (Android 17 / SDK 37, Kernel `4.19.325-perf-gc22fd1a13cba`)
- **Key Fixes**:
  - **Multi-app volume & vertical slider fix** (`MiSound.apk`, `TYPE_APPLICATION_OVERLAY` fallback, one-shot overlay grant with strict pre-grant SHA-256 verification in `elish_multiapp_volume-v1.3.1.zip`, closing `AUD-003`) + **event-driven SoundField restore** (zero polling).
  - **Deep sleep (`mem_sleep_default=deep`) & Pogo daemon disabled by default** (`~27.8 mAh/h` vs. `~52.7 mAh/h`, ~47% lower standby drain; `vendor_a` and `pm_keep_c29.ko` untouched; `elish_power_ab-v1.0.3.zip` automatically skips `deep` and enforces `s2idle` (`SKIPPED_POGO_KB_ACTIVE`) when `pogo_kb_fix` is active while keeping non-keyboard `deep` sleep unchanged).
  - **Pogo magnetic keyboard fix (`pogo_kb_fix-v1.0.2.zip`, credit: `workbuddy` / Coolapk community)**: Original Pogo keyboard users ONLY — 2-byte `.rodata` patch (`"83"` -> `"KB"` at `0x0b61..0x0b62`) fixes false detach caused by `NVT-ts` touchscreen IRQ counts, and automatically switches `/sys/power/mem_sleep` to `s2idle` after boot to prevent wake deadlocks with `deep` sleep (uninstalling and rebooting automatically restores `deep`). Do not install without a keyboard. Strictly incompatible with deprecated `elish_pogo_usb.zip`.
  - **Deprecated — `elish_pogo_usb.zip`**: Modifies `elish.xml` (`support_iic_keyboard=false` / `support_usb_keyboard=true`), triggering `com.android.server.input.padkeyboard.KeyboardAuthHelper` / `MiDevAuthService` `SecurityException` soft-reboot loops in `system_server`. Disable/remove it immediately.
  - **2.5" HDD OTG hot-plug rescue (Experimental Beta, `AUD-001` verified)**: [`elish_otg_hdd_recover-v1.0.0-beta.zip`](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/tag/otg-recover-v1.0.0-beta) — manual one-shot KernelSU Action button that triggers a ~1.2 s physical VBUS cut via `/sys/class/typec/port0/port_type` (`sink`, auto-restoring `[dual]`) with 6 safety gates and zero background polling. A **powered PD Type-C hub** remains recommended for daily HDD use.
- **Diagnostics & Downloads**:
  - Open-Source Go + WebView2 Flasher & Pogo `s2idle` Wake Fix (`v1.2.4`, Latest): [Release `v1.2.4`](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/tag/v1.2.4) (`elish_open_flasher-v2.1.0-win64.zip`, `pogo_kb_fix-v1.0.2.zip`, `elish_power_ab-v1.0.3.zip`)
  - KernelSU v3.3.2 standalone boot (`v1.2.2`): [Release `v1.2.2`](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/tag/v1.2.2) (`boot_ksu_v332.img`); multi-app volume (`v1.2.1`): [Release `v1.2.1`](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/tag/v1.2.1) (`elish_multiapp_volume-v1.3.1.zip`)
  - Recommended Windows diagnostic collector (interactive double-click, crash black-box + default-ON PII redaction): [Release `v1.2.0`](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/tag/v1.2.0) (or on-device [`tools/collect_elish_diag.sh`](./tools/collect_elish_diag.sh))
  - Verify hashes against [`SHA256SUMS.txt`](./SHA256SUMS.txt). **Never update the kernel inside KernelSU Manager** (`4.19` non-GKI). Feedback is welcome via [Issues](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/issues).
