# D09 v1.2 全合一傻瓜版离线校验报告（2026-12-28）

- **整包目录**：`elish_os4_D09_dashuoshu_v1.2/`
- **基线保障**：全部 `27 / 27` 枚分区镜像 100% 逐字节沿用已实机验收的 `v1.1` 基线（仅将 `boot_ksu_v331.img` 清晰重命名为 `boot_ksu_v332_d09.img`，零修改 `super.img`、`vendor_a`、`pm_keep_c29.ko` 与四枚 `boot*.img`）。
- **核心核验结论**：
  - `boot_ksu_v332_d09.img`：`104,194,048` B，SHA-256 `76ef7e4007425ef12248a046d8e1ef835a1153d22ea03adec0cba565a401113f`，内核 SHA-256 `3a24c4b2a421a4b882acf8c37dd67f60410b0ed42018333c3772db16eec2021c`，Boot Header v3 cmdline 含 `mem_sleep_default=deep`。
  - 四枚 `boot*.img` 均通过 Android Boot Header v3 `mem_sleep_default=deep` 校验。
  - `KernelSU_v3.3.2_32767-release.apk`：ZIP 校验通过，官方 APK v2 首签名证书 `827` B，SHA-256 `c371061b19d8c7d7d6133c6a9bafe198fa944e50c1b31c9d8daa8d7f1fc2d2d6`。
  - `pogo_kb_fix-v1.0.1.zip`（双位置内置）：SHA-256 `7333863893bc60e6fc97e5fa63e616dd8acf10378e1d2e7f1f048a3057c1b060`，内含原字节 2B `.rodata` 补丁版 `pogo_kb_daemon_patched`（`13,272` B，SHA-256 `bec1e1cb4fdb57d9f4ef7487faa0a406a2af6199cf857be18b739efd423c72e5`）。
  - 遗留清理：100% 移除 `elish刷机工具.exe`、`boot_ksu_v331.img`、`elish_pogo_usb.zip`、`KernelSU_v3.3.1_附加` 及旧版无槽位 `.bat`/`.ps1` 脚本。
  - 开源线刷工具 `elish_flasher v1.1.0`：通过 Windows PowerShell 5.1 语法解析（0 错误）、11 项状态机 Mock 测试（`TC1–TC11`）及实包 27/27 离线校验。
