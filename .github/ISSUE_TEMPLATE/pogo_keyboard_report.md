---
name: 原装磁吸键盘（Pogo）实机测试反馈
about: 反馈小米平板 5 Pro (elish) 澎湃 OS 4 大硕鼠整合版或 elish_pogo_usb 模块的磁吸键盘测试日志
title: "[Pogo 键盘测试] "
labels: ["pogo-keyboard", "help-wanted"]
---

> 感谢参与原装磁吸键盘测试！由于作者手头暂无原装磁吸键盘，需要真实硬件的 `dmesg` / `logcat` / `dumpsys input` 证据来确认 USB 总线配置与内核驱动状态。

### 1. 环境与刷入方式
- **系统版本**：（例如：`elish OS4.0.6.13.XLZCNXM.D09 大硕鼠整合版 v1.0` / `原版 D09 + 独立模块`）
- **刷入的 boot 类型**：（`boot.img` / `boot_normal.img` / `boot_skyward.img` / `boot_ksu_v331.img`）
- **是否安装了 `elish_pogo_usb.zip` (v1.0.0-beta)**：是 / 否
- **是否同时安装了 `elish_power_ab.zip`**：是 / 否
- **键盘型号**：小米原装触点磁吸键盘（双面保护壳键盘）/ 其他型号（请注明）

### 2. 实测现象
请勾选或补充插上键盘后的真实表现：
- [ ] 系统「设置 → 更多连接 / 键盘」中是否出现小米实体键盘入口
- [ ] 能否正常打字输入（字母/数字/回车/退格）
- [ ] 大写锁定 / 功能键 / 快捷键是否正常
- [ ] 拔下键盘再重新吸上后，能否自动重连
- [ ] 息屏 5 分钟后亮屏，键盘是否还能继续输入
- [ ] 插上键盘时待机掉电是否明显升高

**详细现象描述**：
（在此补充你观察到的现象、是否需要重启或重新插拔等）

### 3. 必附取证日志（关键！）
请在**插上磁吸键盘并尝试敲击几个按键后 1 分钟内**，将平板连上电脑运行随包提供的 **`elish_diag_collector.zip`（双击 `collect_elish_diag.bat`）**，并将生成的 `elish_logs_<时间戳>.zip` 直接拖到下方附件框上传：

<!-- 请将 elish_logs_YYYYMMDD_HHMMSS.zip 拖拽至此 -->

请顺手贴出 `SUMMARY.txt` 的前 25 行（确认 `Status` 与 `support_usb_keyboard` 状态）：
```text
（粘贴 SUMMARY.txt 内容）
```
