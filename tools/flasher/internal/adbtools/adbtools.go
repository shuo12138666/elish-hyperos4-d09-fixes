package adbtools

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"elish-flasher/internal/flasher"
	"elish-flasher/internal/manifest"
	"elish-flasher/internal/redact"
	"elish-flasher/internal/runner"
)

const FallbackDeviceModuleDir = "/sdcard/Download/elish_v1.2_模块"

// ADBDevice holds live ADB connection state and device identity.
type ADBDevice struct {
	Connected    bool   `json:"connected"`
	DeviceCount  int    `json:"deviceCount"`
	State        string `json:"state"` // device | unauthorized | offline | recovery | none
	Product      string `json:"product"`
	VendorDevice string `json:"vendorDevice"`
	CurrentSlot  string `json:"currentSlot"`
	OSVersion    string `json:"osVersion"`
	Error        string `json:"error,omitempty"`
}

// InstalledModule summarizes a module present in /data/adb/modules/.
type InstalledModule struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	Disabled bool   `json:"disabled"`
	Removed  bool   `json:"removed"`
}

// HealthSnapshot contains strictly read-only on-device health telemetry.
type HealthSnapshot struct {
	Checked                 bool              `json:"checked"`
	RootReady               bool              `json:"rootReady"`
	MemSleep                string            `json:"memSleep"`
	PMKeepLoaded            bool              `json:"pmKeepLoaded"`
	PMKeepDetail            string            `json:"pmKeepDetail"`
	PogoUSBControl          string            `json:"pogoUsbControl"`
	PogoUSBRuntimeStatus    string            `json:"pogoUsbRuntimeStatus"`
	PogoDaemonStockPID      string            `json:"pogoDaemonStockPid"`
	PogoDaemonPatchedPID    string            `json:"pogoDaemonPatchedPid"`
	KSUManagerVersion       string            `json:"ksuManagerVersion"`
	KSUDVersion             string            `json:"ksudVersion"`
	InstalledModules        []InstalledModule `json:"installedModules"`
	DeprecatedPogoUSBActive bool              `json:"deprecatedPogoUsbActive"`
	PogoKBFixActive         bool              `json:"pogoKbFixActive"`
	Error                   string            `json:"error,omitempty"`
}

// ModuleInstallReport summarizes the result of a batch module install/push operation.
type ModuleInstallReport struct {
	Mode              string   `json:"mode"` // ksud_installed | pushed_fallback | dry_run
	Installed         []string `json:"installed"`
	Pushed            []string `json:"pushed"`
	CleanedOldPogoUSB bool     `json:"cleanedOldPogoUsb"`
	BaselineCheck     string   `json:"baselineCheck,omitempty"`
	NextSteps         string   `json:"nextSteps"`
}

// Manager runs ADB inspection, APK install, KernelSU module install/fallback, and diagnostic export.
type Manager struct {
	Runner      runner.CmdRunner
	Redactor    *redact.Redactor
	adbUsed     atomic.Bool
	lastADBPath atomic.Value
}

func NewManager(r runner.CmdRunner, red *redact.Redactor) *Manager {
	if r == nil {
		r = runner.NewOSRunner()
	}
	if red == nil {
		red = redact.New()
	}
	return &Manager{Runner: r, Redactor: red}
}

func (m *Manager) markADBUsed(adbExe string) {
	if adbExe != "" {
		m.lastADBPath.Store(adbExe)
		m.adbUsed.Store(true)
	}
}

// WasADBUsed returns true if any ADB command was executed during this session.
func (m *Manager) WasADBUsed() bool {
	return m.adbUsed.Load()
}

// Cleanup guarantees `adb kill-server` runs on shutdown whenever ADB was invoked.
func (m *Manager) Cleanup() {
	if !m.adbUsed.Load() {
		return
	}
	adbExe, _ := m.lastADBPath.Load().(string)
	if adbExe == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = m.Runner.Run(ctx, adbExe, []string{"kill-server"}, nil)
}

// ProbeADB detects connected ADB devices and checks elish identity.
func (m *Manager) ProbeADB(ctx context.Context, adbExe string) ADBDevice {
	dev := ADBDevice{State: "none"}
	if adbExe == "" {
		dev.Error = "未找到 adb.exe"
		return dev
	}
	m.markADBUsed(adbExe)

	res := m.Runner.Run(ctx, adbExe, []string{"devices", "-l"}, nil)
	if res.ExitCode != 0 {
		dev.Error = fmt.Sprintf("adb devices 失败 (exit=%d)", res.ExitCode)
		return dev
	}

	type entry struct {
		serial string
		state  string
	}
	var found []entry
	for _, raw := range strings.Split(res.Stdout, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			found = append(found, entry{serial: fields[0], state: strings.ToLower(fields[1])})
		}
	}

	dev.DeviceCount = len(found)
	if len(found) == 0 {
		return dev
	}
	if len(found) > 1 {
		dev.Connected = true
		dev.Error = fmt.Sprintf("检测到 %d 台 ADB 设备，请仅保留一台小米平板 5 Pro (elish)", len(found))
		return dev
	}

	m.Redactor.RegisterSerial(found[0].serial)
	dev.Connected = true
	dev.State = found[0].state
	if dev.State == "unauthorized" {
		dev.Error = "设备未授权 USB 调试，请在平板弹窗中勾选「一律允许」并点击确定"
		return dev
	}
	if dev.State != "device" && dev.State != "recovery" {
		dev.Error = fmt.Sprintf("ADB 设备当前状态为 %s，请重新插拔数据线", dev.State)
		return dev
	}

	dev.Product = strings.TrimSpace(m.shellOut(ctx, adbExe, "getprop ro.product.device"))
	dev.VendorDevice = strings.TrimSpace(m.shellOut(ctx, adbExe, "getprop ro.product.vendor.device"))
	slot := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(m.shellOut(ctx, adbExe, "getprop ro.boot.slot_suffix"))), "_")
	if slot == "a" || slot == "b" {
		dev.CurrentSlot = slot
	}
	dev.OSVersion = strings.TrimSpace(m.shellOut(ctx, adbExe, "getprop ro.mi.os.version.incremental"))
	if dev.OSVersion == "" {
		dev.OSVersion = strings.TrimSpace(m.shellOut(ctx, adbExe, "getprop ro.build.version.incremental"))
	}
	return dev
}

// RequireElishADB enforces single authorized elish ADB device.
func (m *Manager) RequireElishADB(ctx context.Context, adbExe string) (ADBDevice, error) {
	dev := m.ProbeADB(ctx, adbExe)
	if dev.Error != "" {
		return dev, errors.New(dev.Error)
	}
	if !dev.Connected || dev.DeviceCount != 1 {
		return dev, errors.New("未检测到已授权的 ADB 设备：请开启开发者选项 -> USB 调试并连接电脑")
	}
	if dev.State != "device" {
		return dev, fmt.Errorf("当前 ADB 状态为 %s，请确保设备已开机进入系统并授权 USB 调试", dev.State)
	}
	if !isElishDevice(dev.Product, dev.VendorDevice) {
		return dev, fmt.Errorf("机型门禁拦截：ADB 检测到 product=%q / vendor=%q（仅允许 elish）", dev.Product, dev.VendorDevice)
	}
	return dev, nil
}

// HealthSnapshot performs strictly read-only system health inspection over ADB.
func (m *Manager) HealthSnapshot(ctx context.Context, adbExe string) HealthSnapshot {
	snap := HealthSnapshot{}
	if _, err := m.RequireElishADB(ctx, adbExe); err != nil {
		snap.Error = err.Error()
		return snap
	}
	snap.Checked = true

	// Probe Shell Root (read-only `id`)
	idOut := m.shellOut(ctx, adbExe, "su -c id 2>/dev/null")
	snap.RootReady = strings.Contains(idOut, "uid=0")

	readCmd := func(cmd string) string {
		if snap.RootReady {
			return strings.TrimSpace(m.shellOut(ctx, adbExe, fmt.Sprintf("su -c '%s' 2>/dev/null", cmd)))
		}
		return strings.TrimSpace(m.shellOut(ctx, adbExe, cmd+" 2>/dev/null"))
	}

	snap.MemSleep = readCmd("cat /sys/power/mem_sleep")
	if snap.MemSleep == "" {
		snap.MemSleep = "(需 Root 或节点不可读)"
	}

	pmLine := readCmd("grep \"^pm_keep \" /proc/modules")
	if pmLine != "" {
		snap.PMKeepLoaded = true
		snap.PMKeepDetail = pmLine
	} else if snap.RootReady {
		snap.PMKeepDetail = "未加载"
	} else {
		snap.PMKeepDetail = "待授予 Shell Root"
	}

	snap.PogoUSBControl = readCmd("cat /sys/devices/platform/soc/a800000.ssusb/power/control")
	snap.PogoUSBRuntimeStatus = readCmd("cat /sys/devices/platform/soc/a800000.ssusb/power/runtime_status")
	snap.PogoDaemonStockPID = readCmd("pidof pogo_kb_daemon")

	ksuVer := m.shellOut(ctx, adbExe, "dumpsys package me.weishu.kernelsu 2>/dev/null | grep -m1 versionName=")
	if idx := strings.Index(ksuVer, "versionName="); idx >= 0 {
		snap.KSUManagerVersion = strings.TrimSpace(ksuVer[idx+len("versionName="):])
	}

	if snap.RootReady {
		snap.KSUDVersion = readCmd("if command -v ksud >/dev/null 2>&1; then ksud -V; elif [ -x /data/adb/ksud ]; then /data/adb/ksud -V; fi")
		snap.PogoDaemonPatchedPID = readCmd(`for p in /proc/[0-9]*; do [ -r "$p/cmdline" ] || continue; case "$(tr "\0" "\n" < "$p/cmdline" | head -n 1)" in *pogo_kb_daemon_patched) printf "%s " "${p##*/}" ;; esac; done`)

		modOut := readCmd(`for d in /data/adb/modules/*; do [ -d "$d" ] || continue; id="${d##*/}"; ver="$(sed -n "s/^version=//p" "$d/module.prop" 2>/dev/null | head -n 1)"; dis=0; [ -f "$d/disable" ] && dis=1; rem=0; [ -f "$d/remove" ] && rem=1; echo "$id|$ver|$dis|$rem"; done`)
		for _, line := range strings.Split(modOut, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.Split(line, "|")
			if len(parts) < 4 {
				continue
			}
			im := InstalledModule{
				ID:       parts[0],
				Version:  parts[1],
				Disabled: parts[2] == "1",
				Removed:  parts[3] == "1",
			}
			snap.InstalledModules = append(snap.InstalledModules, im)
			active := !im.Disabled && !im.Removed
			if im.ID == "elish_pogo_usb" && active {
				snap.DeprecatedPogoUSBActive = true
			}
			if im.ID == "pogo_kb_fix" && active {
				snap.PogoKBFixActive = true
			}
		}
	}

	return snap
}

// InstallKSUManager verifies the official APK v2 certificate and installs KernelSU Manager via ADB.
func (m *Manager) InstallKSUManager(ctx context.Context, adbExe, apkPath string, dryRun bool, emit flasher.Emitter) error {
	if emit == nil {
		emit = flasher.NopEmitter{}
	}
	if apkPath == "" {
		return errors.New("未找到 KernelSU Manager APK 文件")
	}
	cert := manifest.VerifyAPKSignV2(apkPath)
	if !cert.OfficialKSUOK {
		return fmt.Errorf("APK 签名校验拦截：%s（非官方 KernelSU 证书）", cert.ErrorMessage)
	}
	emit.Log("OK", fmt.Sprintf("官方 KernelSU APK v2 签名校验通过 (%d B, %s)", cert.CertSize, cert.CertSHA256[:16]+"..."))

	if dryRun {
		emit.Log("CMD", fmt.Sprintf("[DRY-RUN] adb install -r %s", filepath.Base(apkPath)))
		return nil
	}
	if _, err := m.RequireElishADB(ctx, adbExe); err != nil {
		return err
	}
	m.markADBUsed(adbExe)
	emit.Progress(40, "正在安装官方 KernelSU Manager...")
	emit.Log("CMD", fmt.Sprintf("adb install -r %s", filepath.Base(apkPath)))
	res := m.Runner.Run(ctx, adbExe, []string{"install", "-r", apkPath}, func(_ string, line string) {
		if t := strings.TrimSpace(line); t != "" {
			emit.Log("OUT", m.Redactor.Scrub(t))
		}
	})
	if res.ExitCode != 0 {
		return fmt.Errorf("adb install 失败 (exit=%d)", res.ExitCode)
	}
	emit.Progress(100, "KernelSU Manager 安装完成")
	emit.Log("OK", "官方 KernelSU Manager 安装成功（请打开一次以初始化 /data/adb/ksud，严禁点击更新内核）")
	return nil
}

// InstallModules installs selected KernelSU modules via ksud (if Root ready) or pushes to Download fallback.
func (m *Manager) InstallModules(ctx context.Context, adbExe string, pkg *manifest.PackageInfo, moduleIDs []string, dryRun bool, emit flasher.Emitter) (*ModuleInstallReport, error) {
	if emit == nil {
		emit = flasher.NopEmitter{}
	}
	if pkg == nil || !pkg.Found {
		return nil, errors.New("未加载线刷包目录")
	}
	if len(moduleIDs) == 0 {
		return nil, errors.New("请至少选择一个要安装的模块")
	}

	byID := make(map[string]manifest.ModuleInfo)
	for _, mod := range pkg.Modules {
		byID[mod.ID] = mod
	}

	var selected []manifest.ModuleInfo
	hasPogoKBFix := false
	for _, id := range moduleIDs {
		mod, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("未在包内找到模块: %s", id)
		}
		if mod.Deprecated || mod.ID == "elish_pogo_usb" {
			return nil, fmt.Errorf("已拦截废弃模块 %s（会导致 KeyboardAuthHelper 软重启循环）", mod.ID)
		}
		if mod.ID == "pogo_kb_fix" {
			if mod.DaemonValid == nil || !*mod.DaemonValid {
				return nil, errors.New("pogo_kb_fix 安全门禁拦截：pogo_kb_daemon_patched 哈希校验失败")
			}
			hasPogoKBFix = true
		}
		selected = append(selected, mod)
	}

	rep := &ModuleInstallReport{}
	if dryRun {
		rep.Mode = "dry_run"
		for _, mod := range selected {
			emit.Log("CMD", fmt.Sprintf("[DRY-RUN] 准备安装模块 %s (%s)", mod.Filename, mod.Version))
			rep.Installed = append(rep.Installed, mod.Filename)
		}
		rep.NextSteps = "演练完成（未对设备做任何改动）"
		return rep, nil
	}

	if _, err := m.RequireElishADB(ctx, adbExe); err != nil {
		return nil, err
	}
	m.markADBUsed(adbExe)

	// Probe Shell Root
	idOut := m.shellOut(ctx, adbExe, "su -c id 2>/dev/null")
	rootReady := strings.Contains(idOut, "uid=0")

	if rootReady {
		rep.Mode = "ksud_installed"
		emit.Log("OK", "已检测到 ADB Shell Root 权限，将通过 ksud 自动安装所选模块")

		// Auto-disable/remove deprecated elish_pogo_usb before installing pogo_kb_fix
		if hasPogoKBFix {
			cleanCmd := "su -c 'if [ -d /data/adb/modules/elish_pogo_usb ]; then touch /data/adb/modules/elish_pogo_usb/disable /data/adb/modules/elish_pogo_usb/remove; echo CLEANED_DEPRECATED_POGO_USB; fi'"
			out := m.shellOut(ctx, adbExe, cleanCmd)
			if strings.Contains(out, "CLEANED_DEPRECATED_POGO_USB") {
				rep.CleanedOldPogoUSB = true
				emit.Log("WARN", "检测到旧版废弃模块 elish_pogo_usb，已自动写入 disable/remove 标记以防软重启循环")
			}
		}

		for i, mod := range selected {
			remoteTmp := "/data/local/tmp/" + mod.Filename
			emit.Progress(15+(i*70/len(selected)), fmt.Sprintf("正在自动安装 %s (%d/%d)...", mod.Filename, i+1, len(selected)))
			emit.Log("CMD", fmt.Sprintf("adb push %s %s", mod.Filename, remoteTmp))
			if res := m.Runner.Run(ctx, adbExe, []string{"push", mod.Path, remoteTmp}, nil); res.ExitCode != 0 {
				return nil, fmt.Errorf("推送 %s 到设备失败 (exit=%d)", mod.Filename, res.ExitCode)
			}

			installCmd := fmt.Sprintf("su -c 'if command -v ksud >/dev/null 2>&1; then ksud module install %s; elif [ -x /data/adb/ksud ]; then /data/adb/ksud module install %s; else exit 127; fi'", remoteTmp, remoteTmp)
			emit.Log("CMD", fmt.Sprintf("adb shell ksud module install %s", remoteTmp))
			res := m.Runner.Run(ctx, adbExe, []string{"shell", installCmd}, func(_ string, line string) {
				if t := strings.TrimSpace(line); t != "" {
					emit.Log("OUT", m.Redactor.Scrub(t))
				}
			})
			// Always remove temporary zip
			_ = m.Runner.Run(ctx, adbExe, []string{"shell", "rm -f " + remoteTmp}, nil)

			if res.ExitCode != 0 {
				return nil, fmt.Errorf("ksud 安装 %s 失败 (exit=%d)：%s", mod.Filename, res.ExitCode, strings.TrimSpace(res.Combined))
			}
			rep.Installed = append(rep.Installed, mod.Filename)
			emit.Log("OK", fmt.Sprintf("模块已安装: %s (%s)", mod.Filename, mod.Version))
		}

		// Read-only baseline check
		baseOut := strings.TrimSpace(m.shellOut(ctx, adbExe, `su -c 'echo "mem_sleep=$(cat /sys/power/mem_sleep 2>/dev/null)"; grep -iE "pm_keep|kernelsu" /proc/modules 2>/dev/null'`))
		rep.BaselineCheck = m.Redactor.Scrub(baseOut)
		if baseOut != "" {
			emit.Log("INFO", "基线只读复核: "+strings.ReplaceAll(rep.BaselineCheck, "\n", " | "))
		}
		rep.NextSteps = "所选模块已全部安装完成，请重启一次平板使模块生效。"
		emit.Progress(100, "模块自动安装完成")
		return rep, nil
	}

	// Path 2: Foolproof fallback when Shell Root is not yet granted
	rep.Mode = "pushed_fallback"
	emit.Log("WARN", "当前尚未授予 ADB Shell Root 权限，自动切换为安全推送模式（推送至平板下载目录）")
	_ = m.Runner.Run(ctx, adbExe, []string{"shell", "mkdir -p " + FallbackDeviceModuleDir}, nil)

	for i, mod := range selected {
		remoteDst := FallbackDeviceModuleDir + "/" + mod.Filename
		emit.Progress(20+(i*75/len(selected)), fmt.Sprintf("正在推送 %s 至平板下载目录...", mod.Filename))
		emit.Log("CMD", fmt.Sprintf("adb push %s %s", mod.Filename, remoteDst))
		if res := m.Runner.Run(ctx, adbExe, []string{"push", mod.Path, remoteDst}, nil); res.ExitCode != 0 {
			return nil, fmt.Errorf("推送 %s 失败 (exit=%d)", mod.Filename, res.ExitCode)
		}
		rep.Pushed = append(rep.Pushed, mod.Filename)
		emit.Log("OK", "已推送至 "+remoteDst)
	}

	rep.NextSteps = "1. 打开平板上的 KernelSU 管理器 -> 点击「模块」->「安装」；2. 浏览至 Download/elish_v1.2_模块/ 选择已推送的 ZIP 安装（若曾装过旧版 elish_pogo_usb 请先卸载）；3. 安装完成后重启一次平板。"
	emit.Progress(100, "已推送至平板 Download/elish_v1.2_模块/")
	return rep, nil
}

// DisableDeprecatedPogoUSB marks /data/adb/modules/elish_pogo_usb disabled & pending removal via Shell Root.
func (m *Manager) DisableDeprecatedPogoUSB(ctx context.Context, adbExe string, dryRun bool, emit flasher.Emitter) error {
	if emit == nil {
		emit = flasher.NopEmitter{}
	}
	if dryRun {
		emit.Log("CMD", "[DRY-RUN] adb shell su -c 'touch /data/adb/modules/elish_pogo_usb/disable /data/adb/modules/elish_pogo_usb/remove'")
		return nil
	}
	if _, err := m.RequireElishADB(ctx, adbExe); err != nil {
		return err
	}
	m.markADBUsed(adbExe)
	res := m.Runner.Run(ctx, adbExe, []string{"shell", "su -c 'if [ -d /data/adb/modules/elish_pogo_usb ]; then touch /data/adb/modules/elish_pogo_usb/disable /data/adb/modules/elish_pogo_usb/remove; else exit 0; fi'"}, nil)
	if res.ExitCode != 0 {
		return errors.New("停用 elish_pogo_usb 失败（请确认已授予 Shell Root，或在 KernelSU 管理器内手动卸载）")
	}
	emit.Log("OK", "已对 elish_pogo_usb 写入 disable + remove 标记，重启后彻底移除")
	return nil
}

// RebootADB triggers adb reboot (system | bootloader | recovery | fastbootd).
func (m *Manager) RebootADB(ctx context.Context, adbExe, target string, dryRun bool, emit flasher.Emitter) error {
	if emit == nil {
		emit = flasher.NopEmitter{}
	}
	var args []string
	switch strings.ToLower(strings.TrimSpace(target)) {
	case "system", "":
		args = []string{"reboot"}
	case "bootloader":
		args = []string{"reboot", "bootloader"}
	case "recovery":
		args = []string{"reboot", "recovery"}
	case "fastbootd":
		args = []string{"reboot", "fastboot"}
	default:
		return fmt.Errorf("不支持的 ADB 重启目标: %q", target)
	}
	if dryRun {
		emit.Log("CMD", "[DRY-RUN] adb "+strings.Join(args, " "))
		return nil
	}
	if _, err := m.RequireElishADB(ctx, adbExe); err != nil {
		return err
	}
	m.markADBUsed(adbExe)
	emit.Log("CMD", "adb "+strings.Join(args, " "))
	res := m.Runner.Run(ctx, adbExe, args, nil)
	if res.ExitCode != 0 {
		return fmt.Errorf("adb %s 失败 (exit=%d)", strings.Join(args, " "), res.ExitCode)
	}
	return nil
}

// ExportDiagnosticZIP collects read-only, PII-redacted device diagnostics into a ZIP archive.
func (m *Manager) ExportDiagnosticZIP(ctx context.Context, adbExe, outDir, sessionLog string, emit flasher.Emitter) (string, error) {
	if emit == nil {
		emit = flasher.NopEmitter{}
	}
	if outDir == "" {
		outDir = os.TempDir()
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}

	ts := time.Now().Format("20060102_150405")
	zipPath := filepath.Join(outDir, fmt.Sprintf("elish_diag_%s.zip", ts))

	files := make(map[string]string)

	if adbExe != "" {
		dev := m.ProbeADB(ctx, adbExe)
		if dev.Connected && dev.State == "device" {
			emit.Progress(25, "正在只读采集设备属性与内核状态...")
			snap := m.HealthSnapshot(ctx, adbExe)
			var sb strings.Builder
			fmt.Fprintf(&sb, "product=%s\nvendor_device=%s\ncurrent_slot=%s\nos_version=%s\n", dev.Product, dev.VendorDevice, dev.CurrentSlot, dev.OSVersion)
			fmt.Fprintf(&sb, "root_ready=%v\nmem_sleep=%s\npm_keep_loaded=%v (%s)\n", snap.RootReady, snap.MemSleep, snap.PMKeepLoaded, snap.PMKeepDetail)
			fmt.Fprintf(&sb, "a800000_control=%s\na800000_runtime_status=%s\n", snap.PogoUSBControl, snap.PogoUSBRuntimeStatus)
			fmt.Fprintf(&sb, "ksu_manager=%s\nksud=%s\npogo_kb_fix_active=%v\ndeprecated_pogo_usb=%v\n", snap.KSUManagerVersion, snap.KSUDVersion, snap.PogoKBFixActive, snap.DeprecatedPogoUSBActive)
			for _, im := range snap.InstalledModules {
				fmt.Fprintf(&sb, "module: %s version=%s disabled=%v remove=%v\n", im.ID, im.Version, im.Disabled, im.Removed)
			}
			files["01_health_summary.txt"] = m.Redactor.Scrub(sb.String())

			emit.Progress(55, "正在只读采集系统属性与唤醒状态...")
			files["02_getprop_filtered.txt"] = m.Redactor.Scrub(m.shellOut(ctx, adbExe, "getprop | grep -iE 'product|mi\\.os|slot|vbmeta|pogo|elish|build\\.version'"))
			files["03_logcat_tail400.txt"] = m.Redactor.Scrub(m.shellOut(ctx, adbExe, "logcat -d -t 400 2>/dev/null"))
		} else {
			files["01_health_summary.txt"] = "No authorized ADB device connected at export time; session log only.\n"
		}
	}
	files["00_session_log.txt"] = m.Redactor.Scrub(sessionLog)

	emit.Progress(85, "正在写入 PII 脱敏诊断压缩包...")
	f, err := os.Create(zipPath)
	if err != nil {
		return "", err
	}
	zw := zip.NewWriter(f)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			_ = zw.Close()
			_ = f.Close()
			return "", err
		}
		_, _ = w.Write([]byte(content))
	}
	if err := zw.Close(); err != nil {
		_ = f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}

	emit.Progress(100, "脱敏诊断包导出完成")
	emit.Log("OK", "已导出脱敏诊断包: "+m.Redactor.Scrub(zipPath))
	return zipPath, nil
}

func (m *Manager) shellOut(ctx context.Context, adbExe, cmd string) string {
	m.markADBUsed(adbExe)
	res := m.Runner.Run(ctx, adbExe, []string{"shell", cmd}, nil)
	return res.Stdout
}

func isElishDevice(product, vendor string) bool {
	return strings.EqualFold(strings.TrimSpace(product), "elish") ||
		strings.EqualFold(strings.TrimSpace(vendor), "elish")
}
