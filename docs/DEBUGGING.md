# elish HyperOS 4 (D09) 常用只读排查指南

> 提交 Issue 时请优先上传 `elish_diag_collector.zip` 生成的诊断包。若只需快速抓取待机基线或 USB/OTG 现场，可使用下方 Termux 单行命令（均为**纯只读**，不会修改系统分区或硬件状态）。

## 0. 进入 Root 环境

在 Termux 中先执行 `su`，确认提示符从 `$` 变成 `#`（否则写 `/sdcard/Download/` 或读部分节点会报 `Permission denied`）。

```sh
id
```

正常应包含 `uid=0(root)`。

## 1. 复核待机与保护基线

```sh
echo "=== mem_sleep ==="; cat /sys/power/mem_sleep; echo "=== ssusb_pm ==="; cat /sys/bus/platform/devices/a600000.ssusb/power/control; echo "=== pm_keep ==="; grep '^pm_keep' /proc/modules; echo "=== misound_overlay ==="; appops get com.miui.misound SYSTEM_ALERT_WINDOW
```

预期关键词：
- `mem_sleep` 包含 `[deep]`
- `ssusb_pm` 为 `auto`
- `pm_keep` 正常在列
- 如反馈音量悬浮窗异常，请附上 `misound_overlay` 的实际输出。

## 2. 抓取 OTG / USB 故障现场日志

插入问题外设后，整行复制粘贴执行（结果会同时打印在屏幕并保存到平板「下载」目录 `otg_debug.txt`）：

```sh
F=/sdcard/Download/otg_debug.txt; (echo "=== TIME ==="; date; echo "=== USB_BUSES ==="; for u in /sys/bus/usb/devices/usb*; do [ -e "$u" ] && echo "$u -> $(readlink -f "$u") | auth=$(cat "$u/authorized" 2>&1)"; done; echo "=== TYPEC ==="; grep . /sys/class/typec/port0/data_role /sys/class/typec/port0/power_role 2>&1; echo "=== VBUS ==="; grep . /sys/class/power_supply/usb/voltage_now /sys/class/power_supply/usb/typec_mode /sys/class/power_supply/usb/online /sys/class/power_supply/usb/boost_current 2>&1; echo "=== SSUSB ==="; grep . /sys/bus/platform/devices/a600000.ssusb/mode /sys/bus/platform/devices/a600000.ssusb/usb_data_enabled /sys/bus/platform/devices/a600000.ssusb/power/control /sys/bus/platform/devices/a600000.ssusb/power/runtime_status /sys/bus/platform/devices/a600000.ssusb/power/autosuspend_delay_ms 2>&1; echo "=== STORAGE ==="; ls -l /dev/block/sd[g-z]* 2>&1; sm list-volumes public 2>&1; echo "=== STANDBY ==="; cat /sys/power/mem_sleep 2>&1; grep '^pm_keep' /proc/modules 2>&1; echo "=== DMESG ==="; dmesg | grep -iE 'New USB|scsi|usb-storage|uas|pm8150b|vbus|ocp|usbpd|typec|dwc3|xhci|authorized|error -|disconnect' | tail -n 80) > "$F" 2>&1; ls -lh "$F"; cat "$F"
```

如果系统「文件管理 → Download」里暂时没看到刚生成的 `otg_debug.txt`，执行一次媒体索引刷新后重新进入目录：

```sh
am broadcast -a android.intent.action.MEDIA_SCANNER_SCAN_FILE -d file:///sdcard/Download/otg_debug.txt
```

## 3. 已确认的本机 USB 控制器参考拓扑（4.19.325）

- `a800000.ssusb` → `a800000.dwc3` → `xhci-hcd.1.auto`（`usb1` / `usb2`，常驻内部总线）
- `a600000.ssusb` → `a600000.dwc3` → `xhci-hcd.2.auto`（`usb3` / `usb4`，Type-C OTG 总线）
- `/sys/class/usb_role/` 与 `/sys/class/dual_role_usb/` 在本内核下均不存在。
