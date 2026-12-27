# Changelog

本项目遵循语义化版本号记录变更；完整线刷整合包仅在攒够经实机验证的修复时重打包发布，小改动与诊断工具优先通过文档、独立 KernelSU 模块或工具包迭代。

## [v1.2 Full Bundle & elish_open_flasher v1.1.0] — 2026-12-28

### Added & Fixed
- **开源零依赖 PowerShell 5.1 线刷与开机收尾工具 [`tools/flasher/`](./tools/flasher/) (`elish_open_flasher-v1.1.0.zip`)**：
  - 基于对闭源 `elish刷机工具.exe` 及旧版脚本的只读取证审计（详见 [`docs/FLASHER_AUDIT.md`](./docs/FLASHER_AUDIT.md)），全面替代闭源启动器与旧版无槽位脚本；
  - 彻底根治 Slot-B AVB 错槽 Bug：完整线刷前先执行 `fastboot set_active a` 并复核 `current-slot == a`，随后显式执行 `--disable-verity --disable-verification flash vbmeta_a` / `vbmeta_system_a`；
  - 所有 `fastboot.exe` / `adb.exe` 调用全面改用 `System.Diagnostics.Process` 独立重定向 stdout/stderr（仅按退出码判错，彻底消除 PS 5.1 下正常 `stderr` 触发假报错的问题）；
  - 新增 **模式 [2] 开机后一键收尾向导**：一键安装官方 KernelSU Manager v3.3.2，并单问确认是否使用小米原装磁吸键盘以自动校验安装（或推送）`pogo_kb_fix-v1.0.1.zip`、自动禁用/标记卸载已废弃 `elish_pogo_usb`，并在 `finally` 中强制执行 `adb kill-server` 防锁目录。
- **全合一傻瓜版完整线刷包 `v1.2`（`elish_os4_D09_大硕鼠_v1.2_完整线刷包.7z`）**：
  - 全部 `27 / 27` 枚分区镜像 100% 逐字节沿用 `v1.1` 已实机验收基线，仅将 `boot_ksu_v331.img` 恢复清晰命名 `boot_ksu_v332_d09.img`；
  - 彻底清除 `elish刷机工具.exe`、`boot_ksu_v331.img`、`elish_pogo_usb.zip`、`KernelSU_v3.3.1_附加` 及旧版无槽位脚本；同步收录 `pogo_kb_fix-v1.0.1.zip`、`elish_power_ab-v1.0.2.zip`、`elish_multiapp_volume-v1.3.1.zip`、`elish_otg_hdd_recover-v1.0.0-beta.zip`、`elish_diag_collector-v1.2.0.zip` 与 `collect_elish_diag.sh`；详见 [`docs/BUILD_VERIFY_REPORT_v1.2.md`](./docs/BUILD_VERIFY_REPORT_v1.2.md)。

## [v1.2.3] — 2026-12-28

### Added & Fixed
- **新增 `pogo_kb_fix-v1.0.2.zip`（仅限原装磁吸键盘用户，致谢 `workbuddy` / 酷安社区）**：
  - 逐字节保留经审计的 2 字节 `.rodata` 补丁版 `pogo_kb_daemon_patched`（`13,272` B，SHA-256 `bec1e1cb4fdb57d9f4ef7487faa0a406a2af6199cf857be18b739efd423c72e5`，仅修改偏移 `0x0b61..0x0b62`：`"83"` → `"KB"`），修复 `irq_count()` 误读触屏中断计数引发的假拔下与键盘断连；
  - **新增自动 `s2idle` 防睡死守卫**：开机确认 `pogo_kb_daemon_patched` 运行后自动将 `/sys/power/mem_sleep` 切换并回读校验为 `[s2idle]`，消除原装磁吸键盘与 `mem_sleep=deep` 叠加导致的待机睡死（休眠后无法唤醒）；禁用或卸载模块并重启后自动恢复 `deep`；
  - 保留 `customize.sh`（校验 `elish` 机型并在检测到已废弃 `elish_pogo_usb` 处于启用态时中止安装）、`uninstall.sh`（精准停止 `pogo_kb_daemon_patched` 并清理模块日志）、`128 KB` 日志截断与 `0644` 权限，以及 `service.sh` 开机等待超时安全退出保护。
- **正式废弃 `elish_pogo_usb.zip`（`v1.0.0-beta`）**：
  - 确认旧模块修改 `elish.xml`（`support_iic_keyboard=false` / `support_usb_keyboard=true`）会触发 `system_server` 内 `com.android.server.input.padkeyboard.KeyboardAuthHelper` / `MiDevAuthService` `SecurityException` 导致软重启循环，已在 `README.md` 标明废弃并引导迁移至 `pogo_kb_fix-v1.0.2.zip`。
- **`elish_power_ab` 升级至 `v1.0.3`（与 `pogo_kb_fix` 双向防睡死联动）**：
  - 保持 `pm_keep_guard.sh`、`boot-completed.sh`、`config.conf`、无键盘用户的 `mem_sleep_default=deep` 及 `a600000.ssusb` 行为零改动；
  - `service.sh` 检测到启用态 `/data/adb/modules/pogo_kb_fix` 时自动跳过 `deep`（`deep_policy=SKIPPED_POGO_KB_ACTIVE`），若当前为 `[deep]` 则主动切回 `s2idle` 并保持 `pogo_kb_daemon_patched` 运行；
  - `toggle_pogo.sh` 识别双进程 PID，`status`（严格只读）输出 `deep_policy=SKIPPED_POGO_KB_ACTIVE`；`deep-on` 在 `pogo_kb_fix` 启用时默认拒绝切换（需 `--force` 显式覆盖，且 `--force` 绝不绕过 `pm_keep_c29.ko` 哈希验证），并对启用态 `elish_pogo_usb` 输出明确告警与拒绝启动保护。

## [v1.2.2] — 2026-12-27

- 新增经实机验证的 `boot_ksu_v332_d09.img`。v1.0 用户只需更新当前槽 boot、安装官方 Manager v3.3.2 并打开一次更新 `ksud`，再重启。4.19 非 GKI 严禁在管理器内点击“更新内核”。
- 网盘整包 v1.1 随附 Manager v3.3.2。**Option A 文件名说明**：原版 `elish刷机工具.exe` 固定读取 `资料与清单/images/boot_ksu_v331.img`，界面仍显示 v3.3.1。v1.1 包内这个文件与独立下载的 `boot_ksu_v332_d09.img` 逐字节一致，实际为 **D09 KernelSU v3.3.2 LKM**。请勿改名。默认 `boot.img` 保持不变。
- 同步多应用音量 v1.3.1、电源 v1.0.1、OTG v1.0.0-beta、Pogo USB Beta 和取证工具 v1.2.0。见 [校验清单](./SHA256SUMS.txt) 与 [整包验收报告](./docs/BUILD_VERIFY_REPORT_v1.1.md)。
- KernelSU v3.3.2 LKM 适配致谢：[justistab3-bot/elish-ksu-v331-lkm](https://github.com/justistab3-bot/elish-ksu-v331-lkm/releases/tag/v3.3.2-elish-4.19.325)（`v3.3.2-elish-4.19.325`）。

## [v1.2.1] — 2026-12-27

### Added & Fixed
- **`elish_power_ab` 升级至 `v1.0.1`（实机验收版）**：
  - 集成 `boot-completed.sh` 与 `pm_keep_guard.sh` 守卫逻辑，保持 `vendor_a` 与 `pm_keep_c29.ko` 零改动，实机验证 `mem_sleep=s2idle [deep]` 与默认停用 `pogo_kb_daemon` 稳定运行。
- **`elish_multiapp_volume` 升级至 `v1.3.1`（关闭 `AUD-003`）**：
  - `MiSound.apk` 保持逐字节不变（`20,519,781` B，SHA-256 `b0a4b29e7c29df5d525a744ec340cf266be5dc87bf9ed72f73db7ce21d9f3341`）；
  - `service.sh` 在执行一次性 `appops set` 授权前新增严格 SHA-256 核验（支持 `sha256sum` / `toybox sha256sum` / `busybox sha256sum`），工具缺失、文件不可读或哈希不匹配时均 fail-closed 跳过且不写入成功标记，同时保留对用户显式 `deny`/`ignore` 的绝对尊重；
  - 修正模块 `README.md` 文档偏差（明确为单次带门禁授权，而非“最多重试 5 次”）。
- **Task 4 全分区审计与实机只读探针复核**：
  - 在 [`docs/REDLINE_AUDIT_REPORT.md`](./docs/REDLINE_AUDIT_REPORT.md) 中关闭 `AUD-003` 并补充 Task 4 实机复核结论：确认 `xiaomi_keyboard_conn_status=0`、`a800000.ssusb` 处于 `power/control=auto` / `runtime_status=suspended`、无残留 `ampguard`/`pogo_kb`/`kb_supervisor` 进程、`mem_sleep=s2idle [deep]` 且蓝牙音频听感正常，`kb_supervisor` 与 `MiSound` 全局 DAP 降级为 **Monitor**，保持 `vendor_a`、`pm_keep_c29.ko` 与 `MiSound.apk` Smali 零改动。

## [2026-12-26] — 工具升级、红线审计与 OTG 机械硬盘救援 Beta

### Added & Fixed
- **一键取证工具升级至 `v1.2.0`**（[`elish_diag_collector-v1.2.0.zip`](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/tag/v1.2.0)，关闭 `AUD-005`）：
  - 支持 Windows 双击交互式引导选择是否启用 Root 采集，无需手动敲命令行或复制长命令；
  - 集成 `pstore` + `dropbox` 崩溃黑匣子与双 USB 拓扑、`appops`、唤醒源 Top 25 等只读日志；
  - 默认开启 PII 自动脱敏（自动屏蔽序列号、MAC、IMEI/ICCID 与本机路径），同时提供平板本机单文件只读脚本 [`tools/collect_elish_diag.sh`](./tools/collect_elish_diag.sh)。
- **2.5 寸机械硬盘 OTG 假死根因闭环与高阶实验模块**（[`otg-recover-v1.0.0-beta`](https://github.com/shuo12138666/elish-hyperos4-d09-fixes/releases/tag/otg-recover-v1.0.0-beta)，验证 `AUD-001`）：
  - 完成内核/DTBO 离线反汇编与实机验证：确认 `ssusb@a600000` 无 `vbus_dwc3-supply`，物理 5V VBUS（`PM8150B` `reg 0x1140`）完全由 `usbpd` 控制；`boost_current=0` 仅为只读开关频率遥测（`reg 0x1150`），实际 OTG 限流 `reg 0x1152` 已为 3.0 A 硬件上限；明确禁止在 OTG 升压态写入 `vbus_disable`（GPIO 74）。
  - 发布可选高阶实验模块 `elish_otg_hdd_recover-v1.0.0-beta.zip`：通过 KernelSU Action 按钮手动单次触发 `typec/port0/port_type`（~1.2 s 物理断电并自动恢复 `[dual]`）配合临时 `power/control=on`（`trap` 无条件还原 `auto`），内置 6 道安全护栏、零后台轮询、零待机损耗。
- **红线安全审计与文档重构**：
  - 新增 [`docs/REDLINE_AUDIT_REPORT.md`](./docs/REDLINE_AUDIT_REPORT.md)、[`docs/DEBUGGING.md`](./docs/DEBUGGING.md) 与结构化 GitHub Issue 表单；
  - 重新梳理 `README.md` 下载直达表与 Releases 导航，避免不同标签间跳转迷路。

## [v1.0.0] — 2026-12-23

### Added & Fixed
- **多应用音量与 SoundField 音效恢复**：内置 `MiSound.apk v1.3.0`（浮窗降级 `TYPE_APPLICATION_OVERLAY (2038)`、修复展开页纵向滑块、事件驱动 SoundField 恢复与开机一次性广播），并在完整线刷包中加入免 Root 首次悬浮窗默认态自动授权。
- **待机深度休眠优化**：四枚 `boot*.img` 原位固化 `mem_sleep_default=deep`（保持 `vendor_a` 与 `pm_keep_c29.ko` 逐字节不变）；默认 `persist.elish.pogo_kb.enable=0` 停用每 2 秒轮询的 `pogo_kb_daemon`。
- **独立模块与取证工具**：发布 `elish_multiapp_volume.zip (v1.3.0)`、`elish_power_ab.zip (v1.0.0)`、`elish_pogo_usb.zip (v1.0.0-beta)`、`elish_diag_collector.zip` 及校验清单 `SHA256SUMS.txt`。
- **完整线刷包校验**：重建 `product_a` 并对 `super.img` 执行最小 LP 扩容，保留原版刷机工具与上游致谢文档，同步更新 `image_hashes.json` 与 `package_manifest.json`。
