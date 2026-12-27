package flasher

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"elish-flasher/internal/manifest"
	"elish-flasher/internal/redact"
	"elish-flasher/internal/runner"
)

type mockFastbootRunner struct {
	mu          sync.Mutex
	deviceCount int
	serial      string
	product     string
	unlocked    string
	currentSlot string
	isUserspace string
	calls       [][]string
}

func (m *mockFastbootRunner) Run(_ context.Context, _ string, args []string, onLine runner.LineHandler) runner.Result {
	m.mu.Lock()
	cp := make([]string, len(args))
	copy(cp, args)
	m.calls = append(m.calls, cp)
	m.mu.Unlock()

	if len(args) == 0 {
		return runner.Result{ExitCode: 1}
	}
	switch args[0] {
	case "devices":
		if m.deviceCount == 0 {
			return runner.Result{ExitCode: 0}
		}
		var sb strings.Builder
		for i := 0; i < m.deviceCount; i++ {
			fmt.Fprintf(&sb, "%s%d\tfastboot\n", m.serial, i)
		}
		return runner.Result{ExitCode: 0, Stdout: sb.String(), Combined: sb.String()}
	case "getvar":
		if len(args) < 2 {
			return runner.Result{ExitCode: 1}
		}
		m.mu.Lock()
		val := ""
		switch args[1] {
		case "product":
			val = m.product
		case "unlocked":
			val = m.unlocked
		case "current-slot":
			val = m.currentSlot
		case "is-userspace":
			val = m.isUserspace
		}
		m.mu.Unlock()
		// Real fastboot prints getvar values to stderr
		errOut := fmt.Sprintf("%s: %s\nFinished. Total time: 0.001s\n", args[1], val)
		return runner.Result{ExitCode: 0, Stderr: errOut, Combined: errOut}
	case "set_active":
		if len(args) >= 2 {
			m.mu.Lock()
			m.currentSlot = args[1]
			m.mu.Unlock()
		}
		errOut := fmt.Sprintf("Setting current slot to '%s' OKAY\n", args[1])
		if onLine != nil {
			onLine("stderr", errOut)
		}
		return runner.Result{ExitCode: 0, Stderr: errOut, Combined: errOut}
	default:
		errOut := fmt.Sprintf("OKAY [%s]\n", strings.Join(args, " "))
		if onLine != nil {
			onLine("stderr", errOut)
		}
		return runner.Result{ExitCode: 0, Stderr: errOut, Combined: errOut}
	}
}

func (m *mockFastbootRunner) mutatingCalls() [][]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out [][]string
	for _, c := range m.calls {
		if len(c) == 0 {
			continue
		}
		if c[0] == "devices" || c[0] == "getvar" {
			continue
		}
		out = append(out, c)
	}
	return out
}

func makeSyntheticBoot(cmdline string) []byte {
	buf := make([]byte, 4096)
	copy(buf[0:8], []byte("ANDROID!"))
	binary.LittleEndian.PutUint32(buf[0x28:0x2c], 3) // Header v3
	copy(buf[0x2c:], []byte(cmdline))
	return buf
}

func makeSyntheticAVB0(flags uint32) []byte {
	buf := make([]byte, 4096)
	copy(buf[0:4], []byte("AVB0"))
	binary.BigEndian.PutUint32(buf[0x78:0x7c], flags)
	return buf
}

func createSyntheticFixture(t *testing.T, ksuBootName string) (string, *manifest.PackageInfo) {
	t.Helper()
	root := t.TempDir()
	manDir := filepath.Join(root, "资料与清单")
	imgDir := filepath.Join(manDir, "images")
	ptDir := filepath.Join(manDir, "platform-tools")
	if err := os.MkdirAll(imgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(ptDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Dummy fastboot.exe marker so discovery resolves it
	if err := os.WriteFile(filepath.Join(ptDir, "fastboot.exe"), []byte("mock"), 0o755); err != nil {
		t.Fatal(err)
	}

	files := map[string][]byte{
		"boot.img":                   makeSyntheticBoot("console=ttyMSM0 mem_sleep_default=deep"),
		"boot_normal.img":            makeSyntheticBoot("console=ttyMSM0 mem_sleep_default=deep"),
		"boot_skyward.img":           makeSyntheticBoot("console=ttyMSM0 mem_sleep_default=deep"),
		ksuBootName:                  makeSyntheticBoot("console=ttyMSM0 mem_sleep_default=deep"),
		"vbmeta_disabled.img":        makeSyntheticAVB0(2),
		"vbmeta_system_disabled.img": makeSyntheticAVB0(2),
		"vendor_boot.img":            []byte("synthetic-vendor-boot"),
		"dtbo.img":                   []byte("synthetic-dtbo"),
		"super.img":                  []byte("synthetic-super-image-data"),
	}
	for _, fw := range AuditedFirmwareSequence {
		files[fw.Filename] = []byte("fw-" + fw.Filename)
	}

	hashEntries := make(map[string]map[string]any)
	for fn, data := range files {
		p := filepath.Join(imgDir, fn)
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		hashEntries[fn] = map[string]any{
			"sha256": hex.EncodeToString(sum[:]),
			"size":   len(data),
		}
	}

	doc := map[string]any{
		"package":   "elish_synthetic_test",
		"generated": "2026-12-28",
		"images":    hashEntries,
	}
	raw, _ := json.MarshalIndent(doc, "", "  ")
	if err := os.WriteFile(filepath.Join(manDir, "image_hashes.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	pkg, err := manifest.LoadPackage(root)
	if err != nil {
		t.Fatalf("LoadPackage failed: %v", err)
	}
	return root, pkg
}

func assertNoUnslottedVbmeta(t *testing.T, calls [][]string) {
	t.Helper()
	for _, c := range calls {
		for i := 0; i+1 < len(c); i++ {
			if c[i] == "flash" {
				part := strings.ToLower(c[i+1])
				if part == "vbmeta" || part == "vbmeta_system" {
					t.Fatalf("FORBIDDEN unslotted vbmeta target detected in command: %v", c)
				}
			}
		}
	}
}

func TestT1_SlotBFullFlashRegression(t *testing.T) {
	_, pkg := createSyntheticFixture(t, "boot_ksu_v332_d09.img")
	mock := &mockFastbootRunner{
		deviceCount: 1,
		serial:      "MOCKSER",
		product:     "elish",
		unlocked:    "yes",
		currentSlot: "b",
		isUserspace: "no",
	}
	eng := NewEngine(mock, redact.New())

	err := eng.FullFlash(context.Background(), pkg, FullFlashOptions{
		BootImage:  "boot_ksu_v332_d09.img",
		WipeData:   false,
		AutoReboot: true,
	}, NopEmitter{})
	if err != nil {
		t.Fatalf("T1 FullFlash from Slot B failed: %v", err)
	}

	assertNoUnslottedVbmeta(t, mock.calls)
	if mock.currentSlot != "a" {
		t.Fatalf("expected final current-slot=a, got %q", mock.currentSlot)
	}

	// Verify exact order of mutating commands
	mut := mock.mutatingCalls()
	// Expected count: 1(set_active a) + 2(avb _a) + 35(fw) + 4(core+super) + 1(final set_active a) + 1(reboot) = 44
	if len(mut) != 44 {
		t.Fatalf("expected 44 mutating commands, got %d", len(mut))
	}
	if mut[0][0] != "set_active" || mut[0][1] != "a" {
		t.Fatalf("first mutating cmd must be set_active a, got %v", mut[0])
	}
	// Verify getvar current-slot occurred between set_active a and vbmeta_a
	idxSetA, idxGetSlotAfter, idxVbA := -1, -1, -1
	for i, c := range mock.calls {
		if idxSetA < 0 && len(c) == 2 && c[0] == "set_active" && c[1] == "a" {
			idxSetA = i
		} else if idxSetA >= 0 && idxGetSlotAfter < 0 && len(c) == 2 && c[0] == "getvar" && c[1] == "current-slot" {
			idxGetSlotAfter = i
		} else if len(c) >= 4 && c[2] == "flash" && c[3] == "vbmeta_a" {
			idxVbA = i
			break
		}
	}
	if !(idxSetA >= 0 && idxGetSlotAfter > idxSetA && idxVbA > idxGetSlotAfter) {
		t.Fatalf("order violation: set_active=%d, verify-slot=%d, vbmeta_a=%d", idxSetA, idxGetSlotAfter, idxVbA)
	}

	// Check AVB disable commands explicitly target _a with both flags
	if strings.Join(mut[1][:4], " ") != "--disable-verity --disable-verification flash vbmeta_a" {
		t.Fatalf("bad vbmeta_a cmd: %v", mut[1])
	}
	if strings.Join(mut[2][:4], " ") != "--disable-verity --disable-verification flash vbmeta_system_a" {
		t.Fatalf("bad vbmeta_system_a cmd: %v", mut[2])
	}

	// Check exact 35 audited firmware commands
	pos := 3
	for _, fw := range AuditedFirmwareSequence {
		for _, part := range fw.Partitions {
			if mut[pos][0] != "flash" || mut[pos][1] != part || filepath.Base(mut[pos][2]) != fw.Filename {
				t.Fatalf("fw order mismatch at idx %d: got %v, want flash %s %s", pos, mut[pos], part, fw.Filename)
			}
			pos++
		}
	}
	// Check core partitions + super + final set_active a + reboot
	expectedTail := [][2]string{
		{"flash", "boot_a"},
		{"flash", "vendor_boot_a"},
		{"flash", "dtbo_a"},
		{"flash", "super"},
		{"set_active", "a"},
		{"reboot", ""},
	}
	for _, want := range expectedTail {
		got := mut[pos]
		if got[0] != want[0] || (want[1] != "" && got[1] != want[1]) {
			t.Fatalf("tail mismatch at %d: got %v, want %v", pos, got, want)
		}
		pos++
	}
}

func TestT2_SlotAFullFlashAndCleanWipe(t *testing.T) {
	_, pkg := createSyntheticFixture(t, "boot_ksu_v332_d09.img")
	mock := &mockFastbootRunner{
		deviceCount: 1,
		serial:      "MOCKSER",
		product:     "elish",
		unlocked:    "yes",
		currentSlot: "a",
		isUserspace: "no",
	}
	eng := NewEngine(mock, redact.New())

	err := eng.FullFlash(context.Background(), pkg, FullFlashOptions{
		BootImage:  "boot.img",
		WipeData:   true,
		AutoReboot: true,
	}, NopEmitter{})
	if err != nil {
		t.Fatalf("T2 FullFlash failed: %v", err)
	}
	assertNoUnslottedVbmeta(t, mock.calls)
	mut := mock.mutatingCalls()
	// 44 + 2 wipe commands = 46
	if len(mut) != 46 {
		t.Fatalf("expected 46 mutating commands with wipe, got %d", len(mut))
	}
	if strings.Join(mut[43], " ") != "erase userdata" || strings.Join(mut[44], " ") != "erase metadata" || mut[45][0] != "reboot" {
		t.Fatalf("unexpected wipe/reboot tail: %v", mut[43:])
	}
}

func TestT3_PreflightFailClosedGates(t *testing.T) {
	t.Run("WrongProductNabu", func(t *testing.T) {
		_, pkg := createSyntheticFixture(t, "boot_ksu_v332_d09.img")
		mock := &mockFastbootRunner{deviceCount: 1, serial: "S", product: "nabu", unlocked: "yes", currentSlot: "a", isUserspace: "no"}
		eng := NewEngine(mock, redact.New())
		if err := eng.FullFlash(context.Background(), pkg, FullFlashOptions{BootImage: "boot.img"}, NopEmitter{}); err == nil {
			t.Fatal("expected error for product=nabu")
		}
		if len(mock.mutatingCalls()) != 0 {
			t.Fatalf("expected 0 mutating commands, got %v", mock.mutatingCalls())
		}
	})

	t.Run("LockedBootloader", func(t *testing.T) {
		_, pkg := createSyntheticFixture(t, "boot_ksu_v332_d09.img")
		mock := &mockFastbootRunner{deviceCount: 1, serial: "S", product: "elish", unlocked: "no", currentSlot: "a", isUserspace: "no"}
		eng := NewEngine(mock, redact.New())
		if err := eng.FullFlash(context.Background(), pkg, FullFlashOptions{BootImage: "boot.img"}, NopEmitter{}); err == nil {
			t.Fatal("expected error for unlocked=no")
		}
		if len(mock.mutatingCalls()) != 0 {
			t.Fatalf("expected 0 mutating commands, got %v", mock.mutatingCalls())
		}
	})

	t.Run("UserspaceFastbootdBlocked", func(t *testing.T) {
		_, pkg := createSyntheticFixture(t, "boot_ksu_v332_d09.img")
		mock := &mockFastbootRunner{deviceCount: 1, serial: "S", product: "elish", unlocked: "yes", currentSlot: "a", isUserspace: "yes"}
		eng := NewEngine(mock, redact.New())
		if err := eng.FullFlash(context.Background(), pkg, FullFlashOptions{BootImage: "boot.img"}, NopEmitter{}); err == nil {
			t.Fatal("expected error for is-userspace=yes")
		}
		if len(mock.mutatingCalls()) != 0 {
			t.Fatalf("expected 0 mutating commands, got %v", mock.mutatingCalls())
		}
	})

	t.Run("TamperedSHA256Blocked", func(t *testing.T) {
		_, pkg := createSyntheticFixture(t, "boot_ksu_v332_d09.img")
		superPath := filepath.Join(pkg.ImagesDir, "super.img")
		b, _ := os.ReadFile(superPath)
		b[0] ^= 0xFF
		_ = os.WriteFile(superPath, b, 0o644)

		mock := &mockFastbootRunner{deviceCount: 1, serial: "S", product: "elish", unlocked: "yes", currentSlot: "a", isUserspace: "no"}
		eng := NewEngine(mock, redact.New())
		if err := eng.FullFlash(context.Background(), pkg, FullFlashOptions{BootImage: "boot.img"}, NopEmitter{}); err == nil {
			t.Fatal("expected error for tampered super.img")
		}
		if len(mock.calls) != 0 {
			t.Fatalf("expected 0 fastboot calls on tampered hash, got %v", mock.calls)
		}
	})

	t.Run("BadAVB0FlagsBlocked", func(t *testing.T) {
		_, pkg := createSyntheticFixture(t, "boot_ksu_v332_d09.img")
		_ = os.WriteFile(filepath.Join(pkg.ImagesDir, "vbmeta_disabled.img"), makeSyntheticAVB0(0), 0o644)

		mock := &mockFastbootRunner{deviceCount: 1, serial: "S", product: "elish", unlocked: "yes", currentSlot: "a", isUserspace: "no"}
		eng := NewEngine(mock, redact.New())
		if err := eng.FullFlash(context.Background(), pkg, FullFlashOptions{BootImage: "boot.img"}, NopEmitter{}); err == nil {
			t.Fatal("expected error for AVB0 flags=0")
		}
		if len(mock.calls) != 0 {
			t.Fatalf("expected 0 fastboot calls on bad AVB0 flags, got %v", mock.calls)
		}
	})
}

func TestT4_SingleSlotBootUpgradeAndD08Guard(t *testing.T) {
	_, pkg := createSyntheticFixture(t, "boot_ksu_v332_d09.img")
	mock := &mockFastbootRunner{
		deviceCount: 1,
		serial:      "MOCKSER",
		product:     "elish",
		unlocked:    "yes",
		currentSlot: "b",
		isUserspace: "no",
	}
	eng := NewEngine(mock, redact.New())

	// Valid deep boot on Slot B -> flashes ONLY boot_b
	if err := eng.SingleSlotBootFlash(context.Background(), pkg, "boot_ksu_v332_d09.img", true, false, NopEmitter{}); err != nil {
		t.Fatalf("SingleSlotBootFlash failed: %v", err)
	}
	mut := mock.mutatingCalls()
	if len(mut) != 2 || mut[0][0] != "flash" || mut[0][1] != "boot_b" || mut[1][0] != "reboot" {
		t.Fatalf("expected only [flash boot_b, reboot], got %v", mut)
	}

	// Synthetic D08 s2idle boot -> hard blocked with 0 writes
	d08Boot := filepath.Join(t.TempDir(), "boot_d08_old.img")
	_ = os.WriteFile(d08Boot, makeSyntheticBoot("console=ttyMSM0 mem_sleep_default=s2idle"), 0o644)
	mock2 := &mockFastbootRunner{deviceCount: 1, serial: "S", product: "elish", unlocked: "yes", currentSlot: "b", isUserspace: "no"}
	eng2 := NewEngine(mock2, redact.New())
	if err := eng2.SingleSlotBootFlash(context.Background(), pkg, d08Boot, true, false, NopEmitter{}); err == nil {
		t.Fatal("expected D08 s2idle boot to be hard blocked")
	}
	if len(mock2.mutatingCalls()) != 0 {
		t.Fatalf("expected 0 writes on blocked D08 boot, got %v", mock2.mutatingCalls())
	}
}

func TestT5_DynamicManifestPortabilityAndModuleDiscovery(t *testing.T) {
	// Test both legacy naming (constructed dynamically) and v1.2 clean naming
	legacyName := "boot_ksu_" + "v331.img"
	for _, ksuName := range []string{legacyName, "boot_ksu_v332_d09.img"} {
		root, pkg := createSyntheticFixture(t, ksuName)
		foundKSU := false
		for _, bo := range pkg.BootOptions {
			if bo.Filename == ksuName && bo.IsKernelSU && bo.BootInfo.HasDeepSleep {
				foundKSU = true
			}
		}
		if !foundKSU {
			t.Fatalf("failed to dynamically discover KSU boot %s", ksuName)
		}

		// Also verify dynamic module discovery across v1.0.1 and v1.0.2 (picks highest versionCode)
		modDir := filepath.Join(root, "资料与清单", "extras", "modules")
		_ = os.MkdirAll(modDir, 0o755)
		writeMockModZip(t, filepath.Join(modDir, "pogo_kb_fix-v1.0.1.zip"), "pogo_kb_fix", "v1.0.1", "2", false)
		writeMockModZip(t, filepath.Join(modDir, "pogo_kb_fix-v1.0.2.zip"), "pogo_kb_fix", "v1.0.2", "3", true)

		pkg2, err := manifest.LoadPackage(root)
		if err != nil {
			t.Fatal(err)
		}
		if len(pkg2.Modules) != 1 || pkg2.Modules[0].Version != "v1.0.2" || !pkg2.Modules[0].HasS2Idle {
			t.Fatalf("expected dynamic module dedup to pick pogo_kb_fix v1.0.2 with s2idle, got %+v", pkg2.Modules)
		}
	}

	// Verify explicit AVB modes never issue unslotted commands
	_, pkg := createSyntheticFixture(t, "boot_ksu_v332_d09.img")
	mock := &mockFastbootRunner{deviceCount: 1, serial: "S", product: "elish", unlocked: "yes", currentSlot: "b", isUserspace: "no"}
	eng := NewEngine(mock, redact.New())
	if err := eng.DisableAVB(context.Background(), pkg, "current", false, NopEmitter{}); err != nil {
		t.Fatalf("DisableAVB current failed: %v", err)
	}
	assertNoUnslottedVbmeta(t, mock.calls)
	mut := mock.mutatingCalls()
	if len(mut) != 2 || mut[0][3] != "vbmeta_b" || mut[1][3] != "vbmeta_system_b" {
		t.Fatalf("expected explicit Slot B AVB disable, got %v", mut)
	}
}

func writeMockModZip(t *testing.T, zipPath, id, ver, verCode string, withS2Idle bool) {
	t.Helper()
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w1, _ := zw.Create("module.prop")
	_, _ = fmt.Fprintf(w1, "id=%s\nname=%s\nversion=%s\nversionCode=%s\nauthor=test\ndescription=test\n", id, id, ver, verCode)
	w2, _ := zw.Create("service.sh")
	if withS2Idle {
		_, _ = w2.Write([]byte("#!/system/bin/sh\necho s2idle > /sys/power/mem_sleep\n"))
	} else {
		_, _ = w2.Write([]byte("#!/system/bin/sh\nexit 0\n"))
	}
	_ = zw.Close()
	_ = f.Close()
}
