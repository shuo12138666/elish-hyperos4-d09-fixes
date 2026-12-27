# D09 v1.2 离线完整性验收报告（2026-12-28）

- **整包目录**：`elish_os4_D09_dashuoshu_v1.2/`
- **对应 GitHub 独立工具与模块发布**：`v1.2.4`（`shuo12138666/elish-hyperos4-d09-fixes`）
- **基线保障**：全部 `27 / 27` 枚分区镜像 100% 逐字节沿用已实机验收的 `v1.1` 基线（仅将 KernelSU 启动镜像恢复清晰命名 `boot_ksu_v332_d09.img`，零修改 `super.img`、`vendor_a`、`pm_keep_c29.ko` 与四枚 `boot*.img`）。
- **核心核验结论**：
  - **`双击打开_elish刷机工具.exe`（`v2.1.0`）**：`8,288,256` B，SHA-256 `c1dcfd25c70bd3523c47a3c367c7adbf4f9ac3a1176b7c2821f8a74d526cdff8`，`CGO_ENABLED=0` + `-trimpath -ldflags="-H=windowsgui -s -w"`（无 UPX），`PE_SUBSYSTEM=2 (WINDOWS_GUI)`，内嵌 `PerMonitorV2` 清单与高分屏矢量图标；通过 Go 全套测试（`T1–T7` 含真实 27 镜像验证）及零 PII 校验。
  - **`boot_ksu_v332_d09.img`**：`104,194,048` B，SHA-256 `76ef7e4007425ef12248a046d8e1ef835a1153d22ea03adec0cba565a401113f`，内核 SHA-256 `3a24c4b2a421a4b882acf8c37dd67f60410b0ed42018333c3772db16eec2021c`，Boot Header v3 cmdline 含 `mem_sleep_default=deep`。
  - **四枚 `boot*.img`**：全部通过 Android Boot Header v3 `ANDROID!` 与 `mem_sleep_default=deep` 校验；两枚 `vbmeta*_disabled.img` 全部通过 `AVB0 flags=2` 校验。
  - **`KernelSU_v3.3.2_32767-release.apk`**：ZIP 校验通过，官方 APK v2 首签名证书 `827` B，SHA-256 `c371061b19d8c7d7d6133c6a9bafe198fa944e50c1b31c9d8daa8d7f1fc2d2d6`。
  - **`pogo_kb_fix-v1.0.2.zip`（双位置内置）**：`11,385` B，SHA-256 `77d6ee209f7b92635dbff28b2b0dded9cd4c3d19fd3b3e2c0c19aeae5d3ea0aa`，内含原字节 2B `.rodata` 补丁 `pogo_kb_daemon_patched`（`13,272` B，SHA-256 `bec1e1cb4fdb57d9f4ef7487faa0a406a2af6199cf857be18b739efd423c72e5`）及开机自动 `s2idle` 防睡死守卫。
  - **`elish_power_ab-v1.0.3.zip`**：`9,709` B，SHA-256 `993fc0e5a860b0f18d46a0e67105032f6a8f5e728062332484047b8da07befde`，保留 `pm_keep_guard.sh`（`cd54a716...c645`）原字节不动，与 `pogo_kb_fix` 双向防睡死联动。
  - **遗留清理**：100% 移除旧版 `elish刷机工具.exe`、`elish_flasher.exe`、`.bat`/`.ps1` 脚本、旧命名 KSU 启动镜像、`elish_pogo_usb.zip` 与 `KernelSU_v3.3.1_附加`；打包前已清空 `资料与清单\logs\`。
