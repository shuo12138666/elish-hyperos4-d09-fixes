package adbtools

import (
	"archive/zip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"elish-flasher/internal/flasher"
	"elish-flasher/internal/manifest"
	"elish-flasher/internal/redact"
	"elish-flasher/internal/runner"
)

type mockADBRunner struct {
	mu          sync.Mutex
	deviceCount int
	serial      string
	product     string
	rootReady   bool
	hasOldPogo  bool
	calls       [][]string
}

func (m *mockADBRunner) Run(_ context.Context, _ string, args []string, _ runner.LineHandler) runner.Result {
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
			return runner.Result{ExitCode: 0, Stdout: "List of devices attached\n\n"}
		}
		out := fmt.Sprintf("List of devices attached\n%s\tdevice product:%s\n", m.serial, m.product)
		return runner.Result{ExitCode: 0, Stdout: out, Combined: out}
	case "shell":
		cmd := strings.Join(args[1:], " ")
		switch {
		case strings.Contains(cmd, "getprop ro.product.device"):
			return runner.Result{ExitCode: 0, Stdout: m.product + "\n"}
		case strings.Contains(cmd, "getprop ro.product.vendor.device"):
			return runner.Result{ExitCode: 0, Stdout: m.product + "\n"}
		case strings.Contains(cmd, "getprop ro.boot.slot_suffix"):
			return runner.Result{ExitCode: 0, Stdout: "_a\n"}
		case strings.Contains(cmd, "su -c id"):
			if m.rootReady {
				return runner.Result{ExitCode: 0, Stdout: "uid=0(root) gid=0(root)\n"}
			}
			return runner.Result{ExitCode: 1, Stdout: ""}
		case strings.Contains(cmd, "CLEANED_DEPRECATED_POGO_USB"):
			if m.hasOldPogo {
				return runner.Result{ExitCode: 0, Stdout: "CLEANED_DEPRECATED_POGO_USB\n"}
			}
			return runner.Result{ExitCode: 0, Stdout: ""}
		case strings.Contains(cmd, "ksud module install"):
			return runner.Result{ExitCode: 0, Stdout: "Module installed successfully\n"}
		case strings.Contains(cmd, "cat /sys/power/mem_sleep"):
			return runner.Result{ExitCode: 0, Stdout: "[s2idle] deep\npm_keep 16384 0 - Live 0x0\n"}
		default:
			return runner.Result{ExitCode: 0, Stdout: "ok\n"}
		}
	case "install", "push", "kill-server":
		return runner.Result{ExitCode: 0, Stdout: "Success\n"}
	default:
		return runner.Result{ExitCode: 0}
	}
}

func TestT6_ADBPostBootWizardAndCleanup(t *testing.T) {
	// Prepare synthetic package with real audited pogo_kb_fix-v1.0.2.zip if available, else synthetic
	root := t.TempDir()
	manDir := filepath.Join(root, "资料与清单")
	modDir := filepath.Join(manDir, "extras", "modules")
	_ = os.MkdirAll(filepath.Join(manDir, "images"), 0o755)
	_ = os.MkdirAll(modDir, 0o755)
	_ = os.WriteFile(filepath.Join(manDir, "image_hashes.json"), []byte(`{"package":"test","images":{}}`), 0o644)

	realPogoZip := `E:\DevWork\elish_release_staging_v123\pogo_kb_fix-v1.0.2.zip`
	if data, err := os.ReadFile(realPogoZip); err == nil {
		_ = os.WriteFile(filepath.Join(modDir, "pogo_kb_fix-v1.0.2.zip"), data, 0o644)
	} else {
		t.Skip("real pogo_kb_fix-v1.0.2.zip not found for T6 daemon digest gate")
	}

	pkg, err := manifest.LoadPackage(root)
	if err != nil {
		t.Fatal(err)
	}

	// Subtest 6a: Root ready -> APK verify/install + auto-disable elish_pogo_usb + ksud install + cleanup
	t.Run("RootReadyAutoInstallAndCleanup", func(t *testing.T) {
		mock := &mockADBRunner{deviceCount: 1, serial: "TESTSERIAL999", product: "elish", rootReady: true, hasOldPogo: true}
		red := redact.New()
		mgr := NewManager(mock, red)

		// Verify real official KSU APK if present, and also verify tampered APK is rejected
		badAPK := filepath.Join(t.TempDir(), "fake.apk")
		_ = os.WriteFile(badAPK, []byte("not-an-apk"), 0o644)
		if err := mgr.InstallKSUManager(context.Background(), "adb.exe", badAPK, false, flasher.NopEmitter{}); err == nil {
			t.Fatal("expected tampered/non-official APK to be rejected")
		}

		realAPK := `E:\DevWork\elish_bundle_v12\elish_os4_D09_dashuoshu_v1.2\完整线刷包\KernelSU_v3.3.2_附加\KernelSU_v3.3.2_32767-release.apk`
		if _, err := os.Stat(realAPK); err == nil {
			if err := mgr.InstallKSUManager(context.Background(), "adb.exe", realAPK, false, flasher.NopEmitter{}); err != nil {
				t.Fatalf("official KSU APK install failed: %v", err)
			}
		}

		rep, err := mgr.InstallModules(context.Background(), "adb.exe", pkg, []string{"pogo_kb_fix"}, false, flasher.NopEmitter{})
		if err != nil {
			t.Fatalf("InstallModules failed: %v", err)
		}
		if rep.Mode != "ksud_installed" || !rep.CleanedOldPogoUSB || len(rep.Installed) != 1 {
			t.Fatalf("unexpected report: %+v", rep)
		}

		// Verify Cleanup calls adb kill-server
		mgr.Cleanup()
		foundKill := false
		for _, c := range mock.calls {
			if len(c) == 1 && c[0] == "kill-server" {
				foundKill = true
			}
		}
		if !foundKill {
			t.Fatalf("expected Cleanup() to invoke adb kill-server, calls=%v", mock.calls)
		}
	})

	// Subtest 6b: No Shell Root -> fallback push to /sdcard/Download/elish_v1.2_模块/
	t.Run("NoRootPushFallback", func(t *testing.T) {
		mock := &mockADBRunner{deviceCount: 1, serial: "TESTSERIAL888", product: "elish", rootReady: false}
		mgr := NewManager(mock, redact.New())
		rep, err := mgr.InstallModules(context.Background(), "adb.exe", pkg, []string{"pogo_kb_fix"}, false, flasher.NopEmitter{})
		if err != nil {
			t.Fatalf("fallback push failed: %v", err)
		}
		if rep.Mode != "pushed_fallback" || len(rep.Pushed) != 1 {
			t.Fatalf("expected pushed_fallback, got %+v", rep)
		}
		for _, c := range mock.calls {
			if strings.Contains(strings.Join(c, " "), "ksud module install") {
				t.Fatalf("unexpected ksud call without root: %v", c)
			}
		}
		mgr.Cleanup()
	})

	// Subtest 6c: Wrong device nabu -> hard abort with 0 pushes/installs
	t.Run("WrongDeviceBlocked", func(t *testing.T) {
		mock := &mockADBRunner{deviceCount: 1, serial: "NABU1234", product: "nabu", rootReady: true}
		mgr := NewManager(mock, redact.New())
		if _, err := mgr.InstallModules(context.Background(), "adb.exe", pkg, []string{"pogo_kb_fix"}, false, flasher.NopEmitter{}); err == nil {
			t.Fatal("expected error for ADB product=nabu")
		}
		for _, c := range mock.calls {
			if len(c) > 0 && (c[0] == "push" || c[0] == "install") {
				t.Fatalf("unexpected push/install for nabu: %v", c)
			}
		}
	})

	// Subtest 6d: Diagnostic ZIP redacts username & device serial
	t.Run("DiagnosticExportPIIRedacted", func(t *testing.T) {
		mock := &mockADBRunner{deviceCount: 1, serial: "SECRET987654", product: "elish", rootReady: true}
		red := redact.New()
		mgr := NewManager(mock, red)
		outDir := t.TempDir()
		user := os.Getenv("USERNAME")
		sampleLog := fmt.Sprintf("user=%s path=C:\\Users\\%s\\file serial=SECRET987654", user, user)

		zipPath, err := mgr.ExportDiagnosticZIP(context.Background(), "adb.exe", outDir, sampleLog, flasher.NopEmitter{})
		if err != nil {
			t.Fatalf("ExportDiagnosticZIP failed: %v", err)
		}
		zr, err := zip.OpenReader(zipPath)
		if err != nil {
			t.Fatal(err)
		}
		defer zr.Close()
		for _, f := range zr.File {
			rc, _ := f.Open()
			buf := make([]byte, 8192)
			n, _ := rc.Read(buf)
			_ = rc.Close()
			txt := string(buf[:n])
			if strings.Contains(txt, "SECRET987654") {
				t.Fatalf("serial leaked in %s: %s", f.Name, txt)
			}
			if len(user) >= 3 && strings.Contains(strings.ToLower(txt), strings.ToLower(user)) {
				t.Fatalf("username leaked in %s", f.Name)
			}
		}
	})
}
