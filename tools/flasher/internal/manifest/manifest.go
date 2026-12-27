package manifest

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	ExpectedPogoDaemonSHA256 = "bec1e1cb4fdb57d9f4ef7487faa0a406a2af6199cf857be18b739efd423c72e5"
	ExpectedPogoDaemonSize   = 13272
)

// BootInspection holds parsed Android Boot Image Header v3 metadata.
type BootInspection struct {
	Path          string `json:"path"`
	Filename      string `json:"filename"`
	Size          int64  `json:"size"`
	ValidMagic    bool   `json:"validMagic"`
	HeaderVersion uint32 `json:"headerVersion"`
	Cmdline       string `json:"cmdline"`
	HasDeepSleep  bool   `json:"hasDeepSleep"`
	Error         string `json:"error,omitempty"`
}

// AVBInspection holds AVB0 header validation details for vbmeta images.
type AVBInspection struct {
	Filename   string `json:"filename"`
	ValidMagic bool   `json:"validMagic"`
	Flags      uint32 `json:"flags"`
	Disabled   bool   `json:"disabled"`
	Error      string `json:"error,omitempty"`
}

// ImageEntry represents an entry from image_hashes.json.
type ImageEntry struct {
	Filename       string          `json:"filename"`
	Path           string          `json:"path"`
	ExpectedSHA256 string          `json:"expectedSha256"`
	ExpectedSize   int64           `json:"expectedSize"`
	ActualSize     int64           `json:"actualSize"`
	Exists         bool            `json:"exists"`
	Partition      string          `json:"partition"`
	Note           string          `json:"note,omitempty"`
	Category       string          `json:"category"` // boot | vbmeta | core | firmware
	BootInfo       *BootInspection `json:"bootInfo,omitempty"`
	AVBInfo        *AVBInspection  `json:"avbInfo,omitempty"`
}

// BootOption describes a dynamically discovered boot*.img selectable by the user.
type BootOption struct {
	Filename       string         `json:"filename"`
	Path           string         `json:"path"`
	Title          string         `json:"title"`
	Badge          string         `json:"badge"`
	Description    string         `json:"description"`
	Recommended    bool           `json:"recommended"`
	IsKernelSU     bool           `json:"isKernelSu"`
	Size           int64          `json:"size"`
	ExpectedSHA256 string         `json:"expectedSha256,omitempty"`
	BootInfo       BootInspection `json:"bootInfo"`
}

// APKInfo represents a dynamically discovered KernelSU Manager APK.
type APKInfo struct {
	Filename   string        `json:"filename"`
	Path       string        `json:"path"`
	Size       int64         `json:"size"`
	SHA256     string        `json:"sha256"`
	CertResult APKCertResult `json:"certResult"`
}

// ModuleInfo represents a dynamically discovered KernelSU module ZIP.
type ModuleInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	VersionCode int    `json:"versionCode"`
	Author      string `json:"author"`
	Description string `json:"description"`
	Filename    string `json:"filename"`
	Path        string `json:"path"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
	Badge       string `json:"badge"`
	Warning     string `json:"warning,omitempty"`
	Deprecated  bool   `json:"deprecated"`
	HasS2Idle   bool   `json:"hasS2Idle"`
	DaemonValid *bool  `json:"daemonValid,omitempty"`
}

// PackageInfo is the complete discovered ROM package state.
type PackageInfo struct {
	Found         bool           `json:"found"`
	RootDir       string         `json:"rootDir"`
	ManifestDir   string         `json:"manifestDir"`
	ImagesDir     string         `json:"imagesDir"`
	LogsDir       string         `json:"logsDir"`
	PackageName   string         `json:"packageName"`
	Generated     string         `json:"generated"`
	Note          string         `json:"note"`
	FastbootPath  string         `json:"fastbootPath"`
	ADBPath       string         `json:"adbPath"`
	ImageCount    int            `json:"imageCount"`
	MissingCount  int            `json:"missingCount"`
	Images        []ImageEntry   `json:"images"`
	BootOptions   []BootOption   `json:"bootOptions"`
	KSUManagerAPK *APKInfo       `json:"ksuManagerApk,omitempty"`
	Modules       []ModuleInfo   `json:"modules"`
	LoadError     string         `json:"loadError,omitempty"`
}

type rawImageHashes struct {
	Package   string `json:"package"`
	Note      string `json:"note"`
	Generated string `json:"generated"`
	Images    map[string]struct {
		SHA256 string `json:"sha256"`
		Size   int64  `json:"size"`
		Note   string `json:"note"`
	} `json:"images"`
}

type rawPackageManifest struct {
	Package     string `json:"package"`
	CurrentNode string `json:"current_node"`
	Images      []struct {
		Partition string `json:"partition"`
		File      string `json:"file"`
		Size      int64  `json:"size"`
		SHA256    string `json:"sha256"`
		Origin    string `json:"origin"`
	} `json:"images"`
}

// DiscoverPackageRoot finds the folder containing 资料与清单\image_hashes.json from candidate directories.
func DiscoverPackageRoot(candidates ...string) string {
	seen := make(map[string]struct{})
	check := func(dir string) string {
		if dir == "" {
			return ""
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return ""
		}
		if _, ok := seen[abs]; ok {
			return ""
		}
		seen[abs] = struct{}{}
		if hasImageHashes(abs) {
			return abs
		}
		// User may have selected 资料与清单 directly
		if filepath.Base(abs) == "资料与清单" {
			parent := filepath.Dir(abs)
			if hasImageHashes(parent) {
				return parent
			}
		}
		// User may have selected outer release folder containing 完整线刷包
		sub := filepath.Join(abs, "完整线刷包")
		if hasImageHashes(sub) {
			return sub
		}
		// Or exe lives one level inside a subfolder of 完整线刷包
		parent := filepath.Dir(abs)
		if hasImageHashes(parent) {
			return parent
		}
		return ""
	}
	for _, c := range candidates {
		if found := check(c); found != "" {
			return found
		}
	}
	return ""
}

func hasImageHashes(root string) bool {
	p := filepath.Join(root, "资料与清单", "image_hashes.json")
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// LoadPackage parses manifests and dynamically discovers all boots, tools, APKs, and KernelSU modules.
func LoadPackage(pkgRoot string) (*PackageInfo, error) {
	info := &PackageInfo{}
	resolved := DiscoverPackageRoot(pkgRoot)
	if resolved == "" {
		info.LoadError = "未找到 资料与清单\\image_hashes.json，请选择完整线刷包目录"
		info.FastbootPath = resolveToolPath("", "fastboot.exe")
		info.ADBPath = resolveToolPath("", "adb.exe")
		return info, errors.New(info.LoadError)
	}

	manifestDir := filepath.Join(resolved, "资料与清单")
	imagesDir := filepath.Join(manifestDir, "images")
	logsDir := filepath.Join(manifestDir, "logs")

	info.Found = true
	info.RootDir = resolved
	info.ManifestDir = manifestDir
	info.ImagesDir = imagesDir
	info.LogsDir = logsDir
	info.FastbootPath = resolveToolPath(manifestDir, "fastboot.exe")
	info.ADBPath = resolveToolPath(manifestDir, "adb.exe")

	rawHashesBytes, err := os.ReadFile(filepath.Join(manifestDir, "image_hashes.json"))
	if err != nil {
		info.LoadError = fmt.Sprintf("读取 image_hashes.json 失败: %v", err)
		return info, err
	}
	rawHashesBytes = bytes.TrimPrefix(rawHashesBytes, []byte{0xEF, 0xBB, 0xBF})
	var rh rawImageHashes
	if err := json.Unmarshal(rawHashesBytes, &rh); err != nil {
		info.LoadError = fmt.Sprintf("解析 image_hashes.json 失败: %v", err)
		return info, err
	}
	info.PackageName = rh.Package
	info.Generated = rh.Generated
	info.Note = rh.Note

	// Optional package_manifest.json for richer partition descriptions
	partMap := make(map[string]string)
	if rawManBytes, err := os.ReadFile(filepath.Join(manifestDir, "package_manifest.json")); err == nil {
		rawManBytes = bytes.TrimPrefix(rawManBytes, []byte{0xEF, 0xBB, 0xBF})
		var pm rawPackageManifest
		if json.Unmarshal(rawManBytes, &pm) == nil {
			if info.PackageName == "" {
				info.PackageName = pm.Package
			}
			for _, im := range pm.Images {
				base := filepath.Base(strings.ReplaceAll(im.File, "\\", "/"))
				partMap[strings.ToLower(base)] = im.Partition
			}
		}
	}

	// Build sorted image inventory
	keys := make([]string, 0, len(rh.Images))
	for k := range rh.Images {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		ci, cj := imageSortRank(keys[i]), imageSortRank(keys[j])
		if ci != cj {
			return ci < cj
		}
		return strings.ToLower(keys[i]) < strings.ToLower(keys[j])
	})

	bootSeen := make(map[string]struct{})
	for _, fn := range keys {
		meta := rh.Images[fn]
		fullPath := filepath.Join(imagesDir, fn)
		entry := ImageEntry{
			Filename:       fn,
			Path:           fullPath,
			ExpectedSHA256: strings.ToLower(strings.TrimSpace(meta.SHA256)),
			ExpectedSize:   meta.Size,
			Partition:      partMap[strings.ToLower(fn)],
			Note:           meta.Note,
			Category:       classifyImage(fn),
		}
		if entry.Partition == "" {
			entry.Partition = defaultPartitionHint(fn)
		}
		if st, err := os.Stat(fullPath); err == nil && !st.IsDir() {
			entry.Exists = true
			entry.ActualSize = st.Size()
			if entry.Category == "boot" {
				bi := InspectBootImage(fullPath)
				entry.BootInfo = &bi
				bootSeen[strings.ToLower(fn)] = struct{}{}
				info.BootOptions = append(info.BootOptions, buildBootOption(fn, fullPath, entry.ExpectedSHA256, meta.Note, bi))
			} else if entry.Category == "vbmeta" {
				avb := InspectAVB0(fullPath)
				entry.AVBInfo = &avb
			}
		} else {
			info.MissingCount++
		}
		info.Images = append(info.Images, entry)
	}

	// Also dynamically pick up any extra boot*.img present in images\ even if not in image_hashes.json
	if dirEntries, err := os.ReadDir(imagesDir); err == nil {
		for _, de := range dirEntries {
			if de.IsDir() {
				continue
			}
			lower := strings.ToLower(de.Name())
			if strings.HasPrefix(lower, "boot") && strings.HasSuffix(lower, ".img") {
				if _, ok := bootSeen[lower]; !ok {
					fullPath := filepath.Join(imagesDir, de.Name())
					bi := InspectBootImage(fullPath)
					info.BootOptions = append(info.BootOptions, buildBootOption(de.Name(), fullPath, "", "", bi))
				}
			}
		}
	}

	// Order BootOptions cleanly: KernelSU first (recommended), then boot.img (TWRP), boot_normal, boot_skyward, others
	sort.Slice(info.BootOptions, func(i, j int) bool {
		ri, rj := bootOptionRank(info.BootOptions[i]), bootOptionRank(info.BootOptions[j])
		if ri != rj {
			return ri < rj
		}
		return strings.ToLower(info.BootOptions[i].Filename) < strings.ToLower(info.BootOptions[j].Filename)
	})

	info.ImageCount = len(info.Images)
	info.KSUManagerAPK = discoverKSUManagerAPK(resolved)
	info.Modules = discoverModules(resolved, manifestDir)

	return info, nil
}

// InspectBootImage reads Android Boot Image Header v3 magic and cmdline without loading the whole file.
func InspectBootImage(path string) BootInspection {
	bi := BootInspection{
		Path:     path,
		Filename: filepath.Base(path),
	}
	f, err := os.Open(path)
	if err != nil {
		bi.Error = err.Error()
		return bi
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		bi.Error = err.Error()
		return bi
	}
	bi.Size = st.Size()
	if bi.Size < 2048 {
		bi.Error = "文件过小，非有效 Android Boot 镜像"
		return bi
	}

	buf := make([]byte, 2048)
	n, err := io.ReadFull(f, buf)
	if err != nil && n < 1600 {
		bi.Error = fmt.Sprintf("读取 Boot 头部失败: %v", err)
		return bi
	}

	if !bytes.Equal(buf[0:8], []byte("ANDROID!")) {
		bi.Error = "缺少 ANDROID! 魔数"
		return bi
	}
	bi.ValidMagic = true
	bi.HeaderVersion = binary.LittleEndian.Uint32(buf[0x28:0x2c])

	if bi.HeaderVersion >= 3 {
		rawCmd := buf[0x2c : 0x2c+1536]
		if idx := bytes.IndexByte(rawCmd, 0); idx >= 0 {
			rawCmd = rawCmd[:idx]
		}
		bi.Cmdline = strings.TrimSpace(string(rawCmd))
	} else {
		// v0/v1/v2 cmdline starts at 0x40 (512 bytes)
		rawCmd := buf[0x40 : 0x40+512]
		if idx := bytes.IndexByte(rawCmd, 0); idx >= 0 {
			rawCmd = rawCmd[:idx]
		}
		bi.Cmdline = strings.TrimSpace(string(rawCmd))
	}

	bi.HasDeepSleep = strings.Contains(bi.Cmdline, "mem_sleep_default=deep")
	return bi
}

// InspectAVB0 verifies AVB0 magic and big-endian flags@0x78 == 2 (VERIFICATION_DISABLED).
func InspectAVB0(path string) AVBInspection {
	res := AVBInspection{Filename: filepath.Base(path)}
	f, err := os.Open(path)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer f.Close()

	buf := make([]byte, 256)
	if _, err := io.ReadFull(f, buf); err != nil {
		res.Error = fmt.Sprintf("读取 AVB0 头部失败: %v", err)
		return res
	}
	if !bytes.Equal(buf[0:4], []byte("AVB0")) {
		res.Error = "缺少 AVB0 魔数"
		return res
	}
	res.ValidMagic = true
	res.Flags = binary.BigEndian.Uint32(buf[0x78:0x7c])
	res.Disabled = (res.Flags == 2)
	if !res.Disabled {
		res.Error = fmt.Sprintf("AVB0 flags=%d（期望 2=VERIFICATION_DISABLED）", res.Flags)
	}
	return res
}

// HashFileSHA256 streams a file's SHA-256 with optional progress callback.
func HashFileSHA256(path string, onProgress func(done, total int64)) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return "", 0, err
	}
	total := st.Size()
	h := sha256.New()
	buf := make([]byte, 4*1024*1024)
	var done int64
	for {
		n, rerr := f.Read(buf)
		if n > 0 {
			_, _ = h.Write(buf[:n])
			done += int64(n)
			if onProgress != nil {
				onProgress(done, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return "", done, rerr
		}
	}
	return hex.EncodeToString(h.Sum(nil)), done, nil
}

// FindImage looks up an image entry by case-insensitive filename.
func (p *PackageInfo) FindImage(filename string) *ImageEntry {
	lower := strings.ToLower(filename)
	for i := range p.Images {
		if strings.ToLower(p.Images[i].Filename) == lower {
			return &p.Images[i]
		}
	}
	return nil
}

func resolveToolPath(manifestDir, exeName string) string {
	if manifestDir != "" {
		cand := filepath.Join(manifestDir, "platform-tools", exeName)
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand
		}
	}
	if p, err := exec.LookPath(exeName); err == nil {
		return p
	}
	return ""
}

func classifyImage(fn string) string {
	l := strings.ToLower(fn)
	if strings.HasPrefix(l, "boot") && strings.HasSuffix(l, ".img") {
		return "boot"
	}
	if strings.HasPrefix(l, "vbmeta") {
		return "vbmeta"
	}
	switch l {
	case "super.img", "vendor_boot.img", "dtbo.img":
		return "core"
	default:
		return "firmware"
	}
}

func imageSortRank(fn string) int {
	switch classifyImage(fn) {
	case "boot":
		return 1
	case "vbmeta":
		return 2
	case "core":
		return 3
	default:
		return 4
	}
}

func defaultPartitionHint(fn string) string {
	l := strings.ToLower(fn)
	switch l {
	case "super.img":
		return "super"
	case "cust.img":
		return "cust"
	case "vendor_boot.img":
		return "vendor_boot_a"
	case "dtbo.img":
		return "dtbo_a"
	case "vbmeta_disabled.img":
		return "vbmeta_a"
	case "vbmeta_system_disabled.img":
		return "vbmeta_system_a"
	default:
		if strings.HasPrefix(l, "boot") {
			return "boot_a"
		}
		stem := strings.TrimSuffix(l, ".img")
		return stem + "_a / " + stem + "_b"
	}
}

func buildBootOption(fn, fullPath, expectedSHA, note string, bi BootInspection) BootOption {
	l := strings.ToLower(fn)
	opt := BootOption{
		Filename:       fn,
		Path:           fullPath,
		Size:           bi.Size,
		ExpectedSHA256: expectedSHA,
		BootInfo:       bi,
	}
	switch {
	case strings.Contains(l, "ksu"):
		opt.IsKernelSU = true
		opt.Recommended = true
		opt.Title = "KernelSU Root"
		if strings.Contains(strings.ToLower(note), "3.3.2") || strings.Contains(l, "332") {
			opt.Title = "KernelSU v3.3.2 LKM"
		}
		opt.Badge = "推荐 Root"
		opt.Description = "内置 4.19.325 非 GKI LKM 与 deep 深睡（严禁管理器内更新内核）"
	case l == "boot.img":
		opt.Title = "默认启动镜像 (含 TWRP)"
		opt.Badge = "默认"
		opt.Description = "色彩修正版 TWRP Recovery + deep 深睡，免 Root 日常首选"
	case strings.Contains(l, "normal"):
		opt.Title = "普通纯净内核"
		opt.Badge = "纯净"
		opt.Description = "无第三方 Recovery，开机直进系统 + deep 深睡"
	case strings.Contains(l, "skyward"):
		opt.Title = "Skyward Recovery"
		opt.Badge = "第三方 Rec"
		opt.Description = "集成 Skyward Recovery（支持 Data 解密）+ deep 深睡"
	default:
		opt.Title = strings.TrimSuffix(fn, filepath.Ext(fn))
		opt.Badge = "可选"
		opt.Description = "动态发现的启动镜像"
	}
	return opt
}

func bootOptionRank(b BootOption) int {
	if b.IsKernelSU {
		return 1
	}
	l := strings.ToLower(b.Filename)
	switch {
	case l == "boot.img":
		return 2
	case strings.Contains(l, "normal"):
		return 3
	case strings.Contains(l, "skyward"):
		return 4
	default:
		return 5
	}
}

func discoverKSUManagerAPK(pkgRoot string) *APKInfo {
	searchRoots := []string{pkgRoot, filepath.Dir(pkgRoot)}
	var candidates []string
	for _, root := range searchRoots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if !strings.Contains(strings.ToLower(e.Name()), "kernelsu") {
				continue
			}
			subDir := filepath.Join(root, e.Name())
			subEntries, err := os.ReadDir(subDir)
			if err != nil {
				continue
			}
			for _, se := range subEntries {
				if !se.IsDir() && strings.HasSuffix(strings.ToLower(se.Name()), ".apk") {
					candidates = append(candidates, filepath.Join(subDir, se.Name()))
				}
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.Sort(sort.Reverse(sort.StringSlice(candidates)))
	best := candidates[0]
	sha, sz, err := HashFileSHA256(best, nil)
	if err != nil {
		return nil
	}
	return &APKInfo{
		Filename:   filepath.Base(best),
		Path:       best,
		Size:       sz,
		SHA256:     sha,
		CertResult: VerifyAPKSignV2(best),
	}
}

func discoverModules(pkgRoot, manifestDir string) []ModuleInfo {
	searchDirs := []string{
		filepath.Join(manifestDir, "extras", "modules"),
		filepath.Join(filepath.Dir(pkgRoot), "独立KernelSU模块"),
		filepath.Join(pkgRoot, "独立KernelSU模块"),
	}
	byID := make(map[string]ModuleInfo)
	for _, dir := range searchDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".zip") {
				continue
			}
			fullPath := filepath.Join(dir, e.Name())
			mod, ok := inspectModuleZip(fullPath)
			if !ok {
				continue
			}
			if prev, exists := byID[mod.ID]; !exists || mod.VersionCode > prev.VersionCode {
				byID[mod.ID] = mod
			}
		}
	}

	out := make([]ModuleInfo, 0, len(byID))
	for _, m := range byID {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		ri, rj := moduleSortRank(out[i]), moduleSortRank(out[j])
		if ri != rj {
			return ri < rj
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func inspectModuleZip(zipPath string) (ModuleInfo, bool) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return ModuleInfo{}, false
	}
	defer zr.Close()

	props := make(map[string]string)
	var daemonValid *bool
	hasS2Idle := false

	for _, f := range zr.File {
		base := filepath.Base(f.Name)
		switch base {
		case "module.prop":
			rc, err := f.Open()
			if err == nil {
				sc := bufio.NewScanner(rc)
				for sc.Scan() {
					line := strings.TrimSpace(sc.Text())
					if line == "" || strings.HasPrefix(line, "#") {
						continue
					}
					if k, v, ok := strings.Cut(line, "="); ok {
						props[strings.TrimSpace(k)] = strings.TrimSpace(v)
					}
				}
				_ = rc.Close()
			}
		case "pogo_kb_daemon_patched":
			rc, err := f.Open()
			if err == nil {
				data, rerr := io.ReadAll(rc)
				_ = rc.Close()
				if rerr == nil {
					sum := sha256.Sum256(data)
					ok := len(data) == ExpectedPogoDaemonSize && hex.EncodeToString(sum[:]) == ExpectedPogoDaemonSHA256
					daemonValid = &ok
				}
			}
		case "service.sh":
			rc, err := f.Open()
			if err == nil {
				data, _ := io.ReadAll(rc)
				_ = rc.Close()
				if bytes.Contains(data, []byte("s2idle")) {
					hasS2Idle = true
				}
			}
		}
	}

	id := props["id"]
	if id == "" {
		return ModuleInfo{}, false
	}
	vc, _ := strconv.Atoi(props["versionCode"])
	sha, sz, err := HashFileSHA256(zipPath, nil)
	if err != nil {
		return ModuleInfo{}, false
	}

	mod := ModuleInfo{
		ID:          id,
		Name:        props["name"],
		Version:     props["version"],
		VersionCode: vc,
		Author:      props["author"],
		Description: props["description"],
		Filename:    filepath.Base(zipPath),
		Path:        zipPath,
		Size:        sz,
		SHA256:      sha,
		HasS2Idle:   hasS2Idle,
		DaemonValid: daemonValid,
	}

	switch id {
	case "pogo_kb_fix":
		mod.Badge = "仅原装磁吸键盘 · 含 s2idle 防睡死"
		if !hasS2Idle {
			mod.Badge = "仅原装磁吸键盘"
		}
		mod.Warning = "无原装磁吸键盘请勿安装（会保持 Pogo 轮询并影响待机）；安装时将自动禁用旧版 elish_pogo_usb"
	case "elish_power_ab":
		mod.Badge = "待机省电优化"
	case "elish_multiapp_volume":
		mod.Badge = "多应用音量与音效"
	case "elish_otg_hdd_recover":
		mod.Name = "OTG 移动硬盘手动供电复位 (实验性)"
		mod.Description = "外接 2.5 寸机械硬盘热插拔失灵时按需触发 Type-C 5V 供电复位；含 6 项安全拦截，零后台常驻、不影响待机"
		mod.Badge = "高阶可选 · 硬盘救援"
	case "elish_pogo_usb":
		mod.Deprecated = true
		mod.Badge = "已废弃 · 严禁安装"
		mod.Warning = "修改 elish.xml 会触发 KeyboardAuthHelper 软重启循环，请改用 pogo_kb_fix"
	default:
		mod.Badge = "KernelSU 模块"
	}

	return mod, true
}

func moduleSortRank(m ModuleInfo) int {
	switch m.ID {
	case "pogo_kb_fix":
		return 1
	case "elish_power_ab":
		return 2
	case "elish_multiapp_volume":
		return 3
	case "elish_otg_hdd_recover":
		return 4
	case "elish_pogo_usb":
		return 99
	default:
		return 10
	}
}
