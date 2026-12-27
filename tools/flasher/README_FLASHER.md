# 小米平板 5 Pro (`elish`) — HyperOS 4 (D09) 开源单文件刷机工具 (`v2.1.0`)

基于 **Go (`CGO_ENABLED=0`) + Windows 内置 Edge WebView2** 构建的单文件原生 Windows GUI（**`双击打开_elish刷机工具.exe`**），零黑框控制台、零 `.bat`/`.ps1` 脚本、零第三方运行库，高分屏（`PerMonitorV2`）清晰渲染。

## 老用户（v1.0 / v1.1 完整线刷包）直接替换用法
1. 解压 `elish_open_flasher-v2.1.0-win64.zip`，将 **`双击打开_elish刷机工具.exe`** 放入原线刷包的 **`完整线刷包\`** 目录（与 `资料与清单\` 同级），可删除旧版 `elish刷机工具.exe` 与旧版 `.bat`/`.ps1` 脚本。
2. 双击 **`双击打开_elish刷机工具.exe`**，程序会自动识别同目录的 `资料与清单\image_hashes.json`、`images\boot*.img`（同时兼容旧版及清晰命名 `boot_ksu_v332_d09.img`）与 `platform-tools\`。
3. 如未自动定位，点击左下角 **「选择线刷包目录」** 选中 `完整线刷包` 文件夹即可。

## 核心安全特性
- **彻底根治 Slot-B AVB 错槽 Bug**：完整线刷前先执行 `fastboot set_active a` 并二次校验 `getvar current-slot == a`，再显式执行 `--disable-verity --disable-verification` 写入 `vbmeta_a` 与 `vbmeta_system_a`，代码中零无槽位 `vbmeta` 写入。
- **刷前全量硬门禁（Fail-Closed）**：单设备校验、`product == elish`、`unlocked == yes`、`is-userspace != yes`、27 枚镜像 SHA-256 全量校验、`AVB0 flags == 2` 校验、Android Boot Header v3 (`ANDROID!` + `mem_sleep_default=deep`) 校验、官方 KernelSU Manager APK v2 签名证书校验（`827` B，`c371061b...2d2d6`）。
- **5 标签一体化工作台**：一键线刷（含 DryRun 模拟演练联动与双清二次确认）、无损单刷 Boot 与显式 AVB / 切槽 / 重启、开机收尾与模块管理（自动停用易引发软重启的 `elish_pogo_usb`，未授 Root 自动推送至平板 `Download/elish_v1.2_模块/`）、全量校验与 PII 脱敏诊断导出、指南与致谢。
- **退出自动清理 ADB & 日志脱敏**：调用过 ADB 时退出必执行 `adb kill-server` 释放进程；所有日志与诊断包自动屏蔽本机用户名与设备序列号。

## 可复现源码构建（Go 1.22+ / Windows）
```powershell
# 1. 生成多分辨率矢量图标与内嵌 PerMonitorV2 清单资源 (.syso)
python -B -I tools/gen_icon.py
go run github.com/akavel/rsrc@latest -arch amd64 -manifest assets/app.manifest -ico assets/app.ico -o rsrc_windows_amd64.syso

# 2. 运行全部单元测试（含 Mock Fastboot / ADB 与安全门禁测试）
$env:CGO_ENABLED = "0"
go test -v ./...

# 3. 编译单文件无控制台 Windows GUI（严禁使用 UPX 加壳）
go build -trimpath -ldflags="-H=windowsgui -s -w" -o "dist/双击打开_elish刷机工具.exe" .
```

## 安全红线与致谢（Credits）
- **4.19 非 GKI 红线**：`elish` 为 `4.19.325` 非 GKI 内核且依赖 `pm_keep_c29.ko`，**严禁在 KernelSU Manager 内点击「更新内核」**。
- **致谢**：
  - **@sekuro_cn**：HyperOS 4.0.6.13 D09 原移植整合包、魔改音效、8 扬声器功放守护与 `pm_keep_c29.ko`
  - **justistab3-bot**（`elish-ksu-v331-lkm` / `v3.3.2-elish-4.19.325`）：KernelSU v3.3.2 非 GKI LKM 适配
  - **workbuddy（酷安社区）**：`pogo_kb_fix` 原作者（2 字节 `.rodata` `"83"` → `"KB"` 补丁修复磁吸键盘假拔下）
  - **@mytiantian_是天天吖 / @Gerose / 梦归 / harbiu / Tabbb3** 及酷安社区所有热心测试机友
  - **大硕鼠（shuo12138666）**：D09 修复整合、配套模块与本开源刷机工具
