package manifest

import (
	"os"
	"strings"
	"testing"
)

func TestT7_RealV12BundleReadOnlyVerification(t *testing.T) {
	bundleRoot := `E:\DevWork\elish_bundle_v12\elish_os4_D09_dashuoshu_v1.2\完整线刷包`
	if _, err := os.Stat(bundleRoot); err != nil {
		t.Skipf("real v1.2 bundle not present at %s: %v", bundleRoot, err)
	}

	pkg, err := LoadPackage(bundleRoot)
	if err != nil {
		t.Fatalf("LoadPackage(%s) failed: %v", bundleRoot, err)
	}
	if !pkg.Found || pkg.ImageCount != 27 || pkg.MissingCount != 0 {
		t.Fatalf("expected 27/27 images ready, got found=%v count=%d missing=%d", pkg.Found, pkg.ImageCount, pkg.MissingCount)
	}

	// Verify all 4 boot*.img carry Boot Header v3 + mem_sleep_default=deep
	if len(pkg.BootOptions) != 4 {
		t.Fatalf("expected 4 boot options, got %d", len(pkg.BootOptions))
	}
	for _, bo := range pkg.BootOptions {
		if !bo.BootInfo.ValidMagic || bo.BootInfo.HeaderVersion != 3 || !bo.BootInfo.HasDeepSleep {
			t.Fatalf("boot option %s failed Header v3 / deep check: %+v", bo.Filename, bo.BootInfo)
		}
	}

	// Verify official KernelSU Manager APK v2 certificate
	if pkg.KSUManagerAPK == nil || !pkg.KSUManagerAPK.CertResult.OfficialKSUOK {
		t.Fatalf("official KernelSU Manager APK v2 cert verification failed: %+v", pkg.KSUManagerAPK)
	}

	// Verify all 27 real image SHA-256 hashes match image_hashes.json
	for _, im := range pkg.Images {
		actual, sz, err := HashFileSHA256(im.Path, nil)
		if err != nil {
			t.Fatalf("HashFileSHA256(%s) failed: %v", im.Filename, err)
		}
		if sz != im.ExpectedSize {
			t.Fatalf("%s size mismatch: got %d, want %d", im.Filename, sz, im.ExpectedSize)
		}
		if !strings.EqualFold(actual, im.ExpectedSHA256) {
			t.Fatalf("%s sha256 mismatch: got %s, want %s", im.Filename, actual, im.ExpectedSHA256)
		}
		if im.AVBInfo != nil && (!im.AVBInfo.ValidMagic || !im.AVBInfo.Disabled) {
			t.Fatalf("%s AVB0 flags check failed: %+v", im.Filename, im.AVBInfo)
		}
	}

	// Verify dynamic module discovery (pogo_kb_fix v1.0.2 + s2idle, elish_power_ab v1.0.3, localized OTG, zero elish_pogo_usb)
	foundPogo := false
	foundPower := false
	foundOTG := false
	for _, m := range pkg.Modules {
		if m.ID == "elish_pogo_usb" {
			t.Fatal("deprecated elish_pogo_usb should not exist in v1.2 bundle")
		}
		if m.ID == "pogo_kb_fix" {
			foundPogo = true
			if m.Version != "v1.0.2" || !m.HasS2Idle {
				t.Fatalf("expected pogo_kb_fix v1.0.2 with s2idle, got %+v", m)
			}
			if m.DaemonValid == nil || !*m.DaemonValid {
				t.Fatal("pogo_kb_fix daemon digest check failed")
			}
		}
		if m.ID == "elish_power_ab" {
			foundPower = true
			if m.Version != "v1.0.3" {
				t.Fatalf("expected elish_power_ab v1.0.3, got %s", m.Version)
			}
		}
		if m.ID == "elish_otg_hdd_recover" {
			foundOTG = true
			if m.Name != "OTG 移动硬盘手动供电复位 (实验性)" {
				t.Fatalf("expected localized Chinese OTG name, got %q", m.Name)
			}
		}
	}
	if !foundPogo || !foundPower || !foundOTG {
		t.Fatalf("missing expected modules: pogo=%v power=%v otg=%v", foundPogo, foundPower, foundOTG)
	}
}
