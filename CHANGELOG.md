# Changelog

本项目遵循语义化版本号记录变更；完整线刷整合包仅在攒够经实机验证的修复时重打包发布，小改动与诊断工具优先通过文档、独立 KernelSU 模块或工具包迭代。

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
