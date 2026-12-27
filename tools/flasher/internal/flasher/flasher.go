package flasher

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"elish-flasher/internal/manifest"
	"elish-flasher/internal/redact"
	"elish-flasher/internal/runner"
)

// FirmwareItem maps one OS3.0.304 firmware image to its exact audited target partition(s).
type FirmwareItem struct {
	Filename   string
	Partitions []string
}

// AuditedFirmwareSequence matches FLASHER_AUDIT.md verbatim (18 images, 35 commands).
var AuditedFirmwareSequence = []FirmwareItem{
	{Filename: "abl.img", Partitions: []string{"abl_a", "abl_b"}},
	{Filename: "aop.img", Partitions: []string{"aop_a", "aop_b"}},
	{Filename: "bluetooth.img", Partitions: []string{"bluetooth_a", "bluetooth_b"}},
	{Filename: "cmnlib.img", Partitions: []string{"cmnlib_a", "cmnlib_b"}},
	{Filename: "cmnlib64.img", Partitions: []string{"cmnlib64_a", "cmnlib64_b"}},
	{Filename: "cust.img", Partitions: []string{"cust"}},
	{Filename: "devcfg.img", Partitions: []string{"devcfg_a", "devcfg_b"}},
	{Filename: "dsp.img", Partitions: []string{"dsp_a", "dsp_b"}},
	{Filename: "featenabler.img", Partitions: []string{"featenabler_a", "featenabler_b"}},
	{Filename: "hyp.img", Partitions: []string{"hyp_a", "hyp_b"}},
	{Filename: "imagefv.img", Partitions: []string{"imagefv_a", "imagefv_b"}},
	{Filename: "keymaster.img", Partitions: []string{"keymaster_a", "keymaster_b"}},
	{Filename: "modem.img", Partitions: []string{"modem_a", "modem_b"}},
	{Filename: "qupfw.img", Partitions: []string{"qupfw_a", "qupfw_b"}},
	{Filename: "tz.img", Partitions: []string{"tz_a", "tz_b"}},
	{Filename: "uefisecapp.img", Partitions: []string{"uefisecapp_a", "uefisecapp_b"}},
	{Filename: "xbl.img", Partitions: []string{"xbl_a", "xbl_b"}},
	{Filename: "xbl_config.img", Partitions: []string{"xbl_config_a", "xbl_config_b"}},
}

// FastbootDevice holds live probed bootloader/fastboot device telemetry.
type FastbootDevice struct {
	Connected   bool   `json:"connected"`
	DeviceCount int    `json:"deviceCount"`
	Serial      string `json:"serial"` // redacted for UI/logs
	Mode        string `json:"mode"`   // fastboot | fastbootd | none
	Product     string `json:"product"`
	Unlocked    string `json:"unlocked"`
	CurrentSlot string `json:"currentSlot"` // a | b | ""
	IsUserspace string `json:"isUserspace"` // yes | no | ""
	Error       string `json:"error,omitempty"`
}

// Emitter delivers structured logs, step states, and progress to UI/logs.
type Emitter interface {
	Log(level, msg string)
	Progress(pct int, detail string)
	Step(id, status, detail string)
}

// NopEmitter discards events (useful in tests or non-streaming calls).
type NopEmitter struct{}

func (NopEmitter) Log(string, string)       {}
func (NopEmitter) Progress(int, string)     {}
func (NopEmitter) Step(string, string, string) {}

// Engine executes fail-closed fastboot operations using an injected CmdRunner.
type Engine struct {
	Runner   runner.CmdRunner
	Redactor *redact.Redactor
}

func NewEngine(r runner.CmdRunner, red *redact.Redactor) *Engine {
	if r == nil {
		r = runner.NewOSRunner()
	}
	if red == nil {
		red = redact.New()
	}
	return &Engine{Runner: r, Redactor: red}
}

// FullFlashOptions configures a full Slot-A flash job.
type FullFlashOptions struct {
	BootImage    string `json:"bootImage"`
	WipeData     bool   `json:"wipeData"`
	SkipFirmware bool   `json:"skipFirmware"`
	AutoReboot   bool   `json:"autoReboot"`
	DryRun       bool   `json:"dryRun"`
}

// ProbeFastboot queries connected fastboot device count and bootloader variables.
func (e *Engine) ProbeFastboot(ctx context.Context, fastbootExe string) FastbootDevice {
	dev := FastbootDevice{Mode: "none"}
	if fastbootExe == "" {
		dev.Error = "未找到 fastboot.exe"
		return dev
	}

	res := e.Runner.Run(ctx, fastbootExe, []string{"devices"}, nil)
	if res.ExitCode != 0 {
		dev.Error = fmt.Sprintf("fastboot devices 失败 (exit=%d)", res.ExitCode)
		return dev
	}

	type fbEntry struct {
		serial string
		mode   string
	}
	var found []fbEntry
	for _, raw := range strings.Split(res.Stdout, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			found = append(found, fbEntry{serial: fields[0], mode: strings.ToLower(fields[1])})
		}
	}

	dev.DeviceCount = len(found)
	if len(found) == 0 {
		return dev
	}
	if len(found) > 1 {
		dev.Connected = true
		dev.Error = fmt.Sprintf("检测到 %d 台 Fastboot 设备，请仅保留一台小米平板 5 Pro (elish)", len(found))
		return dev
	}

	e.Redactor.RegisterSerial(found[0].serial)
	dev.Connected = true
	dev.Serial = "<DEVICE_SERIAL>"
	dev.Mode = found[0].mode

	dev.Product = e.getVar(ctx, fastbootExe, "product")
	dev.Unlocked = strings.ToLower(e.getVar(ctx, fastbootExe, "unlocked"))
	dev.CurrentSlot = normalizeSlot(e.getVar(ctx, fastbootExe, "current-slot"))
	dev.IsUserspace = strings.ToLower(e.getVar(ctx, fastbootExe, "is-userspace"))
	if dev.IsUserspace == "yes" {
		dev.Mode = "fastbootd"
	} else if dev.Mode == "" {
		dev.Mode = "fastboot"
	}
	return dev
}

// PreflightGate enforces strict single-device, elish, unlocked, bootloader-only guards.
func (e *Engine) PreflightGate(ctx context.Context, fastbootExe string, requireBootloader bool) (FastbootDevice, error) {
	dev := e.ProbeFastboot(ctx, fastbootExe)
	if dev.Error != "" {
		return dev, errors.New(dev.Error)
	}
	if dev.DeviceCount == 0 {
		return dev, errors.New("未检测到处于 Fastboot (Bootloader) 模式的设备，请长按 电源+音量下 进入 Fastboot 后重试")
	}
	if dev.DeviceCount != 1 {
		return dev, fmt.Errorf("检测到 %d 台设备，必须仅连接 1 台设备", dev.DeviceCount)
	}
	if strings.ToLower(dev.Product) != "elish" {
		return dev, fmt.Errorf("机型门禁拦截：当前 product=%q（仅允许 elish）", dev.Product)
	}
	if dev.Unlocked != "yes" {
		return dev, fmt.Errorf("Bootloader 锁状态门禁拦截：unlocked=%q（必须为 yes）", dev.Unlocked)
	}
	if requireBootloader && dev.IsUserspace == "yes" {
		return dev, errors.New("模式门禁拦截：当前处于 userspace fastbootd，完整刷入必须在 Bootloader Fastboot 下执行")
	}
	return dev, nil
}

// FullFlash executes the complete audited Slot-A flash pipeline with Slot-B AVB root-cause fix.
func (e *Engine) FullFlash(ctx context.Context, pkg *manifest.PackageInfo, opts FullFlashOptions, emit Emitter) error {
	if emit == nil {
		emit = NopEmitter{}
	}
	if pkg == nil || !pkg.Found {
		return errors.New("未加载有效的线刷包目录（缺少 资料与清单\\image_hashes.json）")
	}
	if pkg.FastbootPath == "" && !opts.DryRun {
		return errors.New("未找到 fastboot.exe，请检查 资料与清单\\platform-tools\\")
	}

	// Stage 1: Preflight & full integrity verification
	emit.Step("preflight", "running", "核验镜像 SHA-256、AVB0 与 Boot Header v3")
	emit.Progress(2, "前置安全校验中...")

	bootName := strings.TrimSpace(opts.BootImage)
	if bootName == "" {
		bootName = "boot.img"
	}
	bootPath := filepath.Join(pkg.ImagesDir, bootName)
	if filepath.IsAbs(bootName) {
		bootPath = bootName
		bootName = filepath.Base(bootPath)
	}

	bi := manifest.InspectBootImage(bootPath)
	if !bi.ValidMagic {
		emit.Step("preflight", "error", "Boot 镜像缺少 ANDROID! 魔数")
		return fmt.Errorf("启动镜像 %s 校验失败: %s", bootName, bi.Error)
	}
	if !bi.HasDeepSleep {
		emit.Step("preflight", "error", "Boot 镜像缺少 mem_sleep_default=deep")
		return fmt.Errorf("启动镜像 %s 缺少 mem_sleep_default=deep（已拦截旧版 D08/s2idle 镜像）", bootName)
	}
	emit.Log("OK", fmt.Sprintf("Boot Header v%d 校验通过: %s (含 mem_sleep_default=deep)", bi.HeaderVersion, bootName))

	vbPath := filepath.Join(pkg.ImagesDir, "vbmeta_disabled.img")
	vbSysPath := filepath.Join(pkg.ImagesDir, "vbmeta_system_disabled.img")
	for _, vp := range []string{vbPath, vbSysPath} {
		avb := manifest.InspectAVB0(vp)
		if !avb.ValidMagic || !avb.Disabled {
			emit.Step("preflight", "error", "vbmeta AVB0 flags 校验失败")
			return fmt.Errorf("AVB0 安全门禁拦截 %s: %s", filepath.Base(vp), avb.Error)
		}
		emit.Log("OK", fmt.Sprintf("AVB0 头部校验通过: %s (flags=%d)", avb.Filename, avb.Flags))
	}

	// Build exact required hash verification list
	reqFiles := []string{"vbmeta_disabled.img", "vbmeta_system_disabled.img"}
	if !opts.SkipFirmware {
		for _, fw := range AuditedFirmwareSequence {
			reqFiles = append(reqFiles, fw.Filename)
		}
	}
	reqFiles = append(reqFiles, bootName, "vendor_boot.img", "dtbo.img", "super.img")

	for idx, fn := range reqFiles {
		if err := ctx.Err(); err != nil {
			return err
		}
		entry := pkg.FindImage(fn)
		targetPath := filepath.Join(pkg.ImagesDir, fn)
		if fn == bootName && filepath.IsAbs(opts.BootImage) {
			targetPath = bootPath
		}
		if entry == nil {
			if fn == bootName {
				emit.Log("WARN", fmt.Sprintf("自定义启动镜像 %s 未登记在 image_hashes.json，跳过清单哈希比对", fn))
				continue
			}
			emit.Step("preflight", "error", "清单缺失 "+fn)
			return fmt.Errorf("image_hashes.json 缺失必需条目: %s", fn)
		}
		if !entry.Exists {
			emit.Step("preflight", "error", "磁盘缺失 "+fn)
			return fmt.Errorf("缺失必需镜像文件: %s", targetPath)
		}
		emit.Progress(3+idx*17/len(reqFiles), fmt.Sprintf("正在校验 SHA-256 (%d/%d): %s", idx+1, len(reqFiles), fn))
		actual, _, err := manifest.HashFileSHA256(targetPath, nil)
		if err != nil {
			emit.Step("preflight", "error", "读取失败 "+fn)
			return fmt.Errorf("计算 %s SHA-256 失败: %w", fn, err)
		}
		if !strings.EqualFold(actual, entry.ExpectedSHA256) {
			emit.Step("preflight", "error", "SHA-256 不匹配: "+fn)
			return fmt.Errorf("SHA-256 校验失败（文件损坏或被篡改）: %s\n期望: %s\n实际: %s", fn, entry.ExpectedSHA256, actual)
		}
	}
	emit.Log("OK", fmt.Sprintf("全部 %d 枚必需镜像 SHA-256 校验通过", len(reqFiles)))

	// Hardware pre-flight gate
	if opts.DryRun {
		if pkg.FastbootPath != "" {
			dev := e.ProbeFastboot(ctx, pkg.FastbootPath)
			if dev.Connected {
				if _, err := e.PreflightGate(ctx, pkg.FastbootPath, true); err != nil {
					emit.Step("preflight", "error", err.Error())
					return err
				}
				emit.Log("INFO", fmt.Sprintf("[DRY-RUN] 已识别真机 elish (初始槽位=%s)，以下所有写入仅模拟打印", dev.CurrentSlot))
			} else {
				emit.Log("INFO", "[DRY-RUN] 当前未连接真机，将模拟 Slot B -> Slot A 全流程（零写入）")
			}
		} else {
			emit.Log("INFO", "[DRY-RUN] 模拟演练模式，跳过物理设备写入")
		}
	} else {
		dev, err := e.PreflightGate(ctx, pkg.FastbootPath, true)
		if err != nil {
			emit.Step("preflight", "error", err.Error())
			return err
		}
		emit.Log("OK", fmt.Sprintf("设备门禁通过: product=%s unlocked=%s 初始槽位=%s is-userspace=%s",
			dev.Product, dev.Unlocked, dev.CurrentSlot, dev.IsUserspace))
	}
	emit.Step("preflight", "done", "全部前置校验与硬件门禁通过")

	// Stage 2: Pre-switch to Slot A + re-verify current-slot == a (fixes Slot-B AVB bug)
	emit.Step("slot_a", "running", "切换到 A 槽并复核 current-slot == a")
	emit.Progress(22, "正在切换活动槽位至 A 槽...")
	if err := e.runFastboot(ctx, pkg.FastbootPath, []string{"set_active", "a"}, opts.DryRun, emit); err != nil {
		emit.Step("slot_a", "error", "切换 A 槽失败")
		return fmt.Errorf("切换至 A 槽失败: %w", err)
	}
	if !opts.DryRun {
		verifiedSlot := normalizeSlot(e.getVar(ctx, pkg.FastbootPath, "current-slot"))
		if verifiedSlot != "a" {
			emit.Step("slot_a", "error", fmt.Sprintf("切槽复核失败: current-slot=%q", verifiedSlot))
			return fmt.Errorf("切槽复核失败：执行 set_active a 后 current-slot=%q（期望 a），已中止写入", verifiedSlot)
		}
		emit.Log("OK", "活动槽位已确认切换为 a (getvar current-slot == a)")
	}
	emit.Step("slot_a", "done", "已锁定活动槽位 A")

	// Stage 3: Explicit Slot-A AVB Disable (NEVER unslotted!)
	emit.Step("avb_a", "running", "显式禁用 vbmeta_a 与 vbmeta_system_a")
	emit.Progress(26, "正在显式禁用 A 槽 AVB...")
	if err := e.flashSlotAVB(ctx, pkg.FastbootPath, "a", vbPath, vbSysPath, opts.DryRun, emit); err != nil {
		emit.Step("avb_a", "error", err.Error())
		return err
	}
	emit.Step("avb_a", "done", "已显式写入 vbmeta_a 与 vbmeta_system_a (flags=2)")

	// Stage 4: 18 Firmware images (35 commands, exact audited order)
	if opts.SkipFirmware {
		emit.Step("firmware", "skipped", "用户选择跳过固件分区")
		emit.Log("WARN", "已跳过 18 枚底层固件分区刷写")
	} else {
		emit.Step("firmware", "running", "刷写 18 枚 OS3.0.304 底层固件 (35 条指令)")
		cmdIdx := 0
		totalFwCmds := 35
		for _, fw := range AuditedFirmwareSequence {
			imgPath := filepath.Join(pkg.ImagesDir, fw.Filename)
			for _, part := range fw.Partitions {
				cmdIdx++
				pct := 28 + (cmdIdx * 24 / totalFwCmds)
				emit.Progress(pct, fmt.Sprintf("刷写底层固件 (%d/%d): %s <- %s", cmdIdx, totalFwCmds, part, fw.Filename))
				if err := e.runFastboot(ctx, pkg.FastbootPath, []string{"flash", part, imgPath}, opts.DryRun, emit); err != nil {
					emit.Step("firmware", "error", fmt.Sprintf("%s 刷写失败", part))
					return fmt.Errorf("固件分区 %s 刷写失败: %w", part, err)
				}
			}
		}
		emit.Step("firmware", "done", "18 枚固件 (35 条双槽/cust 指令) 刷写完成")
	}

	// Stage 5: Core A-slot partitions + super.img
	emit.Step("core_super", "running", "刷写 boot_a / vendor_boot_a / dtbo_a / super")
	coreSteps := []struct {
		part string
		path string
		pct  int
	}{
		{"boot_a", bootPath, 55},
		{"vendor_boot_a", filepath.Join(pkg.ImagesDir, "vendor_boot.img"), 58},
		{"dtbo_a", filepath.Join(pkg.ImagesDir, "dtbo.img"), 60},
		{"super", filepath.Join(pkg.ImagesDir, "super.img"), 65},
	}
	for _, cs := range coreSteps {
		emit.Progress(cs.pct, fmt.Sprintf("正在刷写 %s <- %s", cs.part, filepath.Base(cs.path)))
		if err := e.runFastboot(ctx, pkg.FastbootPath, []string{"flash", cs.part, cs.path}, opts.DryRun, emit); err != nil {
			emit.Step("core_super", "error", fmt.Sprintf("%s 刷写失败", cs.part))
			return fmt.Errorf("核心分区 %s 刷写失败: %w", cs.part, err)
		}
	}
	emit.Step("core_super", "done", "核心分区与 super.img 刷写完成")

	// Stage 6: Re-confirm Slot A + optional wipe + optional reboot
	emit.Step("finalize", "running", "复核 A 槽、收尾清数据与重启")
	emit.Progress(92, "再次确认活动槽位为 A 槽...")
	if err := e.runFastboot(ctx, pkg.FastbootPath, []string{"set_active", "a"}, opts.DryRun, emit); err != nil {
		emit.Step("finalize", "error", "最终 set_active a 失败")
		return fmt.Errorf("最终激活 A 槽失败: %w", err)
	}
	if opts.WipeData {
		emit.Progress(95, "正在执行双清 (erase userdata + metadata)...")
		if err := e.runFastboot(ctx, pkg.FastbootPath, []string{"erase", "userdata"}, opts.DryRun, emit); err != nil {
			emit.Step("finalize", "error", "erase userdata 失败")
			return fmt.Errorf("擦除 userdata 失败: %w", err)
		}
		if err := e.runFastboot(ctx, pkg.FastbootPath, []string{"erase", "metadata"}, opts.DryRun, emit); err != nil {
			emit.Step("finalize", "error", "erase metadata 失败")
			return fmt.Errorf("擦除 metadata 失败: %w", err)
		}
	} else {
		emit.Log("INFO", "保留数据模式：跳过 userdata / metadata 擦除")
	}
	if opts.AutoReboot {
		emit.Progress(98, "正在重启进入系统...")
		if err := e.runFastboot(ctx, pkg.FastbootPath, []string{"reboot"}, opts.DryRun, emit); err != nil {
			emit.Step("finalize", "error", "重启命令失败")
			return fmt.Errorf("重启失败: %w", err)
		}
	} else {
		emit.Log("INFO", "已关闭自动重启，设备停留在 Bootloader Fastboot")
	}

	emit.Progress(100, "完整线刷流程已全部完成！")
	emit.Step("finalize", "done", "全部完成")
	return nil
}

// DisableAVB explicitly disables AVB on Slot A, Both (A+B), or explicit Current Slot (never unslotted).
func (e *Engine) DisableAVB(ctx context.Context, pkg *manifest.PackageInfo, slotMode string, dryRun bool, emit Emitter) error {
	if emit == nil {
		emit = NopEmitter{}
	}
	if pkg == nil || !pkg.Found {
		return errors.New("未加载有效的线刷包目录")
	}

	vbPath := filepath.Join(pkg.ImagesDir, "vbmeta_disabled.img")
	vbSysPath := filepath.Join(pkg.ImagesDir, "vbmeta_system_disabled.img")

	for _, fn := range []string{"vbmeta_disabled.img", "vbmeta_system_disabled.img"} {
		entry := pkg.FindImage(fn)
		full := filepath.Join(pkg.ImagesDir, fn)
		avb := manifest.InspectAVB0(full)
		if !avb.ValidMagic || !avb.Disabled {
			return fmt.Errorf("AVB0 校验失败 %s: %s", fn, avb.Error)
		}
		if entry != nil {
			actual, _, err := manifest.HashFileSHA256(full, nil)
			if err != nil || !strings.EqualFold(actual, entry.ExpectedSHA256) {
				return fmt.Errorf("%s SHA-256 校验失败", fn)
			}
		}
	}

	var slots []string
	switch strings.ToLower(strings.TrimSpace(slotMode)) {
	case "a", "":
		slots = []string{"a"}
	case "both", "ab":
		slots = []string{"a", "b"}
	case "current":
		if dryRun {
			slots = []string{"a"}
			emit.Log("INFO", "[DRY-RUN] 当前活动槽位演练解析为 a")
		} else {
			dev, err := e.PreflightGate(ctx, pkg.FastbootPath, true)
			if err != nil {
				return err
			}
			if dev.CurrentSlot != "a" && dev.CurrentSlot != "b" {
				return fmt.Errorf("无法确认当前活动槽位 (current-slot=%q)，已中止", dev.CurrentSlot)
			}
			slots = []string{dev.CurrentSlot}
		}
	default:
		return fmt.Errorf("无效槽位模式: %q（仅支持 a / both / current）", slotMode)
	}

	if !dryRun && slotMode != "current" {
		if _, err := e.PreflightGate(ctx, pkg.FastbootPath, true); err != nil {
			return err
		}
	}

	emit.Progress(30, "开始显式写入禁用版 vbmeta...")
	for i, s := range slots {
		if err := e.flashSlotAVB(ctx, pkg.FastbootPath, s, vbPath, vbSysPath, dryRun, emit); err != nil {
			return err
		}
		emit.Progress(30+(i+1)*70/len(slots), fmt.Sprintf("槽位 %s AVB 禁用完成", strings.ToUpper(s)))
	}
	emit.Log("OK", fmt.Sprintf("显式禁用 AVB 完成（目标槽位: %s）", strings.Join(slots, ", ")))
	return nil
}

// SingleSlotBootFlash upgrades ONLY boot_<current-slot> after enforcing Boot Header v3 + deep sleep guard.
func (e *Engine) SingleSlotBootFlash(ctx context.Context, pkg *manifest.PackageInfo, bootPath string, autoReboot, dryRun bool, emit Emitter) error {
	if emit == nil {
		emit = NopEmitter{}
	}
	if bootPath == "" {
		return errors.New("未选择 Boot 镜像文件")
	}
	if pkg != nil && pkg.Found && !filepath.IsAbs(bootPath) {
		bootPath = filepath.Join(pkg.ImagesDir, bootPath)
	}

	bi := manifest.InspectBootImage(bootPath)
	if !bi.ValidMagic {
		return fmt.Errorf("启动镜像非法 (%s): %s", filepath.Base(bootPath), bi.Error)
	}
	if !bi.HasDeepSleep {
		return fmt.Errorf("启动镜像 %s 缺少 mem_sleep_default=deep，已拦截（防止误刷旧版 D08 启动镜像）", filepath.Base(bootPath))
	}
	emit.Log("OK", fmt.Sprintf("Boot Header v%d 校验通过: %s (mem_sleep_default=deep)", bi.HeaderVersion, bi.Filename))

	if pkg != nil && pkg.Found {
		if entry := pkg.FindImage(filepath.Base(bootPath)); entry != nil && strings.EqualFold(filepath.Clean(entry.Path), filepath.Clean(bootPath)) {
			emit.Progress(20, "正在校验 Boot 镜像 SHA-256...")
			actual, _, err := manifest.HashFileSHA256(bootPath, nil)
			if err != nil {
				return fmt.Errorf("读取 Boot SHA-256 失败: %w", err)
			}
			if !strings.EqualFold(actual, entry.ExpectedSHA256) {
				return fmt.Errorf("Boot 镜像 %s SHA-256 不匹配（期望 %s，实际 %s）", entry.Filename, entry.ExpectedSHA256, actual)
			}
			emit.Log("OK", "Boot 镜像 SHA-256 与清单完全匹配")
		}
	}

	targetSlot := "a"
	fastbootExe := ""
	if pkg != nil {
		fastbootExe = pkg.FastbootPath
	}
	if !dryRun {
		if fastbootExe == "" {
			return errors.New("未找到 fastboot.exe")
		}
		dev, err := e.PreflightGate(ctx, fastbootExe, true)
		if err != nil {
			return err
		}
		if dev.CurrentSlot != "a" && dev.CurrentSlot != "b" {
			return fmt.Errorf("无法识别当前活动槽位 (current-slot=%q)，已中止单刷", dev.CurrentSlot)
		}
		targetSlot = dev.CurrentSlot
	} else {
		emit.Log("INFO", "[DRY-RUN] 模拟当前槽位为 a，仅演练单槽 boot 刷写")
	}

	part := "boot_" + targetSlot
	emit.Progress(55, fmt.Sprintf("正在单刷 %s <- %s（不擦除数据）...", part, filepath.Base(bootPath)))
	if err := e.runFastboot(ctx, fastbootExe, []string{"flash", part, bootPath}, dryRun, emit); err != nil {
		return fmt.Errorf("刷写 %s 失败: %w", part, err)
	}
	if autoReboot {
		emit.Progress(90, "正在重启设备...")
		if err := e.runFastboot(ctx, fastbootExe, []string{"reboot"}, dryRun, emit); err != nil {
			return fmt.Errorf("重启失败: %w", err)
		}
	}
	emit.Progress(100, fmt.Sprintf("单槽 %s 升级完成", part))
	return nil
}

// SetActiveSlot switches the bootloader active slot explicitly to a or b and verifies it.
func (e *Engine) SetActiveSlot(ctx context.Context, fastbootExe, slot string, dryRun bool, emit Emitter) error {
	if emit == nil {
		emit = NopEmitter{}
	}
	s := normalizeSlot(slot)
	if s != "a" && s != "b" {
		return fmt.Errorf("非法目标槽位: %q（仅允许 a 或 b）", slot)
	}
	if !dryRun {
		if _, err := e.PreflightGate(ctx, fastbootExe, true); err != nil {
			return err
		}
	}
	if err := e.runFastboot(ctx, fastbootExe, []string{"set_active", s}, dryRun, emit); err != nil {
		return err
	}
	if !dryRun {
		got := normalizeSlot(e.getVar(ctx, fastbootExe, "current-slot"))
		if got != s {
			return fmt.Errorf("切槽复核失败：期望 %s，实际 %q", s, got)
		}
	}
	emit.Log("OK", fmt.Sprintf("活动槽位已切换并复核为 %s", strings.ToUpper(s)))
	return nil
}

// QuickReboot executes fastboot reboot actions (system / bootloader / recovery / fastbootd).
func (e *Engine) QuickReboot(ctx context.Context, fastbootExe, target string, dryRun bool, emit Emitter) error {
	if emit == nil {
		emit = NopEmitter{}
	}
	if !dryRun && fastbootExe == "" {
		return errors.New("未找到 fastboot.exe")
	}
	var args []string
	switch strings.ToLower(strings.TrimSpace(target)) {
	case "system", "":
		args = []string{"reboot"}
	case "bootloader":
		args = []string{"reboot-bootloader"}
	case "recovery":
		args = []string{"reboot", "recovery"}
	case "fastbootd":
		args = []string{"reboot", "fastboot"}
	default:
		return fmt.Errorf("不支持的重启目标: %q", target)
	}
	return e.runFastboot(ctx, fastbootExe, args, dryRun, emit)
}

func (e *Engine) flashSlotAVB(ctx context.Context, fastbootExe, slot, vbPath, vbSysPath string, dryRun bool, emit Emitter) error {
	if slot != "a" && slot != "b" {
		return fmt.Errorf("AVB 目标槽位非法: %q", slot)
	}
	vbPart := "vbmeta_" + slot
	vbSysPart := "vbmeta_system_" + slot

	args1 := []string{"--disable-verity", "--disable-verification", "flash", vbPart, vbPath}
	if err := e.runFastboot(ctx, fastbootExe, args1, dryRun, emit); err != nil {
		return fmt.Errorf("禁用 %s 失败: %w", vbPart, err)
	}
	args2 := []string{"--disable-verity", "--disable-verification", "flash", vbSysPart, vbSysPath}
	if err := e.runFastboot(ctx, fastbootExe, args2, dryRun, emit); err != nil {
		return fmt.Errorf("禁用 %s 失败: %w", vbSysPart, err)
	}
	return nil
}

func (e *Engine) runFastboot(ctx context.Context, fastbootExe string, args []string, dryRun bool, emit Emitter) error {
	display := "fastboot " + formatArgsForLog(args)
	if dryRun {
		emit.Log("CMD", "[DRY-RUN] "+e.Redactor.Scrub(display))
		return nil
	}
	emit.Log("CMD", e.Redactor.Scrub(display))
	res := e.Runner.Run(ctx, fastbootExe, args, func(_ string, line string) {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			emit.Log("OUT", e.Redactor.Scrub(trimmed))
		}
	})
	if res.ExitCode != 0 {
		return fmt.Errorf("%s 返回退出码 %d", display, res.ExitCode)
	}
	return nil
}

func (e *Engine) getVar(ctx context.Context, fastbootExe, key string) string {
	res := e.Runner.Run(ctx, fastbootExe, []string{"getvar", key}, nil)
	return parseFastbootVar(res.Combined, key)
}

func parseFastbootVar(output, key string) string {
	lowerKey := strings.ToLower(key)
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(raw)
		line = strings.TrimPrefix(line, "(bootloader)")
		line = strings.TrimSpace(line)
		if idx := strings.IndexByte(line, ':'); idx > 0 {
			k := strings.ToLower(strings.TrimSpace(line[:idx]))
			if k == lowerKey {
				return strings.TrimSpace(line[idx+1:])
			}
		}
	}
	return ""
}

func normalizeSlot(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.TrimPrefix(s, "_")
	if s == "a" || s == "b" {
		return s
	}
	return ""
}

func formatArgsForLog(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		if strings.HasSuffix(strings.ToLower(a), ".img") {
			out[i] = filepath.Base(a)
		} else {
			out[i] = a
		}
	}
	return strings.Join(out, " ")
}
