# Changelog

本项目遵循语义化版本号记录变更；完整线刷整合包仅在攒够经实机验证的修复时重打包发布，小改动优先通过文档或独立 KernelSU 模块迭代。

## [Unreleased] — 2026-12-25（文档与排查归档）

### Documentation & Findings
- 补充 OTG 2.5 寸机械硬盘热插拔复测结论：确认 `elish` 4.19.325 内核无 `/sys/class/usb_role/`，记录双 USB 控制器拓扑（`a800000.ssusb` 常驻 `usb1`/`usb2`，`a600000.ssusb` 动态 `usb3`/`usb4`）、`voltage_now=4992816`（约 `4.99V`）稳态读数与 `autosuspend_delay_ms=1000` 行为。
- 评估并暂停手动零轮询 OTG 软复位模块实验（`elish_otg_reset` 仅留作本地实验，不作为正式模块发布）；日常机械盘建议改用带 PD 外接供电的 Type-C 扩展坞。
- 新增 `docs/DEBUGGING.md`，汇总防断行 Termux 单行取证命令与基线复核清单。
- 在 README 中新增已知问题、第三方 OTG 模块避坑与首刷功耗测试提醒。

### Planned (假期后待跟进)
- 汇总 `elish_pogo_usb`（Beta）原装磁吸键盘真机回传日志与开启 `pogo_kb_daemon` 后的待机数据。
- 收集 8–12 小时跨夜 `deep` 待机与 `wakeup_sources` 样本。
- 后续小版本按需加固 `elish_power_ab` 中对 `pm_keep_c29.ko` 的本体校验，并在 `elish_diag_collector` 中补入双 USB 拓扑与 `appops` 只读采集项。

## [v1.0.0] — 2026-12-23

### Added & Fixed
- **多应用音量与 SoundField 音效恢复**：内置 `MiSound.apk v1.3.0`（浮窗降级 `TYPE_APPLICATION_OVERLAY (2038)`、修复展开页纵向滑块、事件驱动 SoundField 恢复与开机一次性广播），并在完整线刷包中加入免 Root 首次悬浮窗默认态自动授权。
- **待机深度休眠优化**：四枚 `boot*.img` 原位固化 `mem_sleep_default=deep`（保持 `vendor_a` 与 `pm_keep_c29.ko` 逐字节不变）；默认 `persist.elish.pogo_kb.enable=0` 停用每 2 秒轮询的 `pogo_kb_daemon`。
- **独立模块与取证工具**：发布 `elish_multiapp_volume.zip (v1.3.0)`、`elish_power_ab.zip (v1.0.0)`、`elish_pogo_usb.zip (v1.0.0-beta)`、`elish_diag_collector.zip` 及校验清单 `SHA256SUMS.txt`。
- **完整线刷包校验**：重建 `product_a` 并对 `super.img` 执行最小 LP 扩容，保留原版刷机工具与上游致谢文档，同步更新 `image_hashes.json` 与 `package_manifest.json`。
