# Xiaomi Pad 5 Pro (`elish`) — HyperOS 4 (D09) 开源线刷工具 (`elish_open_flasher v1.1.0`)

纯 Windows PowerShell 5.1 开源、零第三方依赖的线刷与开机收尾一体工具，全面取代闭源 `elish刷机工具.exe` 及旧版脚本：

1. **彻底修复 Slot-B AVB 错槽 Bug**：完整线刷前先执行 `fastboot set_active a` 并复核 `current-slot == a`，随后显式执行 `--disable-verity --disable-verification flash vbmeta_a` 与 `vbmeta_system_a`，**永久杜绝无槽位 `flash vbmeta`**。
2. **动态识别 Boot 镜像（零硬编码）**：自动扫描 `资料与清单\images\boot*.img` 与清单，原生支持干净命名的 `boot_ksu_v332_d09.img` 及任意未来版本。
3. **全新模式 2「开机后一键收尾」傻瓜向导**：开机后用 USB 连电脑，一键安装官方 `KernelSU Manager v3.3.2`，并用一个通俗提问（是否使用小米原装磁吸键盘）按需自动安装 `pogo_kb_fix-v1.0.1.zip`（同时自动禁用/标记卸载已废弃的 `elish_pogo_usb`，未授 Root 时自动推送至平板 `Download/elish_v1.2_模块/` 并给出 3 步指引）；无键盘用户跳过安装以保持极致省电。
4. **PS 5.1 进程流与 ADB 清理加固**：所有 `fastboot.exe` / `adb.exe` 调用均走 `System.Diagnostics.Process` 独立重定向 stdout/stderr（仅按 `ExitCode` 判错，杜绝正常 `stderr` 引发假报错），且模式 2 退出前必在 `finally` 中执行 `adb kill-server`，绝不残留进程或锁目录。

---

## 两步傻瓜式刷机流程

### 第 1 步：完整线刷（Bootloader 模式）
1. 将平板关机，长按 **音量下 + 电源键** 进入 Fastboot / Bootloader 并用数据线连接电脑。
2. 双击 `完整线刷包\elish_flasher.bat`，选择 **`[1] 一键完整线刷`**。
3. 选择启动镜像（普通推荐 `boot.img` / `boot_normal.img`，需 Root 推荐 `boot_ksu_v332_d09.img`），跨版本刷入建议输入 `W` 并键入大写 `YES` 双清，等待刷写完成自动重启进系统。

### 第 2 步：开机后一键收尾（仅需 Root 或原装磁吸键盘用户）
1. 进入系统后开启 **USB 调试**（设置 → 我的设备 → 全部参数与信息 → 连点 7 次 OS 版本 → 更多设置 → 开发者选项 → 开启 USB 调试）并允许电脑授权。
2. 再次双击 `elish_flasher.bat`，选择 **`[2] 开机后一键收尾`**：
   - 自动安装官方 **KernelSU Manager v3.3.2**；
   - 询问是否使用小米原装磁吸键盘：**选 `Y`** 自动校验并安装（或推送）`pogo_kb_fix-v1.0.1.zip` 并清理旧版 `elish_pogo_usb`；**选 `N`** 跳过安装以保持 `a800000.ssusb` 深度待机。

### 其它实用模式
- **`[3]` 老用户无损单刷升级 Boot**：保留数据，仅刷入当前活动槽位（`boot_a` 或 `boot_b`），刷前强制校验 **Android Boot Header v3** 与 `mem_sleep_default=deep`（防止误刷旧版 D08 / `s2idle` boot）。
- **`[4]` 单独禁用 AVB**：显示当前槽位，显式选 Slot A / A+B 双槽 / 当前槽，杜绝无槽位 `vbmeta`。
- **`[5]` 离线校验全部镜像与模块**：无需连接平板，一键核验 `image_hashes.json` 全量 SHA-256、AVB0 `flags=2`、Boot Header 及内置 `pogo_kb_fix-v1.0.1.zip`。

---

## 安全底线与致谢（Credits）

- **4.19 非 GKI 内核红线**：`elish` 为 `4.19.325` 非 GKI 内核且依赖 `pm_keep_c29.ko`，**严禁在 KernelSU Manager 内点击“更新内核”**。
- **自动脱敏日志**：日志保存在 `资料与清单\logs\elish_flasher_<时间戳>.log`，写入前自动脱敏本机用户名、用户目录与设备序列号。
- **致谢**：
  - **@sekuro_cn**：HyperOS 4.0.6.13 D09 原移植整合包、音质音效与 8 路功放守护、防重启模块（`pm_keep_c29.ko`）及底层刷机分区布局
  - **justistab3-bot**（`justistab3-bot/elish-ksu-v331-lkm`，`v3.3.2-elish-4.19.325`）：`elish` 4.19.325 非 GKI 内核 KernelSU v3.3.2 LKM 适配
  - **workbuddy（酷安社区）**：`pogo_kb_fix` 原作者（2 字节 `.rodata` `"83"` → `"KB"` 补丁根治磁吸键盘假拔下与断连）
  - **Gerose / 做梦书 / tiantian是天天吖 / 梦归 / harbiu / Tabbb3 / kirklin (Skyward)** 等上游社区贡献者（完整溯源见整包 `A借物表.md`）
  - **大硕鼠（shuo12138666）**：D09 修复整合与本开源 PowerShell 5.1 线刷工具
