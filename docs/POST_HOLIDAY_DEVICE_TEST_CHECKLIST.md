# Post-Holiday On-Device Test & Verification Checklist (`elish` HyperOS 4 D09)

- **Target Device**: Xiaomi Pad 5 Pro Wi-Fi (`elish` / `M2105K81AC`)
- **Target Software**: `elish_os4_D09_大硕鼠_v1.0` (`OS4.0.6.13.XLZCNXM.D09 node9`, Android 17 / SDK 37, Kernel `4.19.325-perf-gc22fd1a13cba`) + KernelSU modules (`v1.0.0` / `v1.3.0`)
- **Primary Diagnostic Tool**: `tools/collect_elish_diag.sh` (100% read-only POSIX `sh`, automatic PII redaction before writing)
- **Companion Audit Report**: `docs/REDLINE_AUDIT_REPORT.md`

> **SAFETY REDLINES BEFORE TESTING**
> 1. **NEVER click "Update Kernel" inside KernelSU Manager** (`elish` is a `4.19` non-GKI kernel; updating breaks boot or drops `mem_sleep_default=deep`).
> 2. **NEVER unload, replace, or modify `pm_keep_c29.ko` (`pm_keep`) or `vendor_a`** — doing so risks screen-off random reboots.
> 3. **NEVER write to PMIC current-limit sysfs nodes** or manipulate ADB configuration during OTG/Pogo tests.
> 4. All inspection commands below are **read-only** unless explicitly labeled `[STATE CHANGE — OPT-IN TEST]`.

---

## Test Session Metadata

- **Tester / Date**: `_______________________` / `2026-__-__`
- **Build Under Test**: `[ ] Full Flash ROM v1.1` | `[ ] Upstream D09 + Standalone KSU Modules`
- **Boot Image Flashed**: `[ ] boot.img` | `[ ] boot_normal.img` | `[ ] boot_skyward.img` | `[ ] boot_ksu_v331.img (v1.1) | [ ] boot_ksu_v332_d09.img`
- **KernelSU Manager Version** (if rooted): `___________` (v1.1 expects `v3.3.2` despite the legacy `boot_ksu_v331.img` name)
- **Saved Redacted Diagnostic Snapshots**: `elish_diag_*.txt`

---

## Phase 0: Pre-Flight, Integrity & Diagnostic Collector Verification

### 0.1 Verify Downloaded Archive Hashes (Host PC)

Note (`AUD-009`): Committed `SHA256SUMS.txt` is LF-only, but uses nested cloud-folder relative paths (and Windows `core.autocrlf=true` checkouts expand it to CRLF). Verify flat GitHub Release downloads by matching basenames directly (and stripping `\r` if checked out on Windows).

**Read-Only Commands (Host — Git Bash / Linux / macOS)**:
```sh
# Compare release zip files directly against expected v1.0.0 hashes
sha256sum elish_multiapp_volume.zip elish_power_ab.zip elish_pogo_usb.zip elish_diag_collector.zip
```

**Expected SHA-256 Outputs**:
- `elish_multiapp_volume.zip`: `668f7a26912e3796eee18886984c88c9f278726f9b646a02b3f9e41983313266`
- `elish_power_ab.zip`: `ebd5580d61230f2d9f6b8eb66bf27aa08fcc670d3ed100c6c5c9447d871d9d67`
- `elish_pogo_usb.zip`: `4be4864a277f685f51031d1b827facaf2e1cc984b926c237ba3319984682da28`
- `elish_diag_collector.zip`: `2ac38b852c7e4cfd2911e762f0a1d6ac4def45367fa13680c2d839bdc2574817`
- Full-ROM images (if flashing `01_完整线刷包`): `super.img` (`385f4925...2d5f`), `boot.img` (`d63207b1...e363`), `boot_normal.img` (`bbe41bc1...2e72`), `boot_skyward.img` (`2f3cf963...7413`), `boot_ksu_v331.img` (`4aa1d0c4...1315`).

- [ ] **PASS** / [ ] **FAIL** — All downloaded archives/images match `SHA256SUMS.txt` verbatim.

### 0.2 Deploy & Verify `tools/collect_elish_diag.sh` (Read-Only Baseline Snapshot)

**Commands (Host -> Device)**:
```sh
# Push read-only collector to /sdcard/Download/
adb push tools/collect_elish_diag.sh /sdcard/Download/collect_elish_diag.sh

# Sanity-check PII redaction pipeline on device mksh (writes zero files)
adb shell "printf '%s\n' 'androidboot.serialno=a1b2c3d4 aa:bb:cc:dd:ee:ff C:\Users\TestUser\x 4.19.325-perf' | sh /sdcard/Download/collect_elish_diag.sh --redact-stdin"

# Capture baseline diagnostic snapshot (root recommended for dmesg / /proc/modules / /data/adb)
adb shell "su -c 'sh /sdcard/Download/collect_elish_diag.sh /sdcard/Download'"
# Non-root fallback (full ROM without KSU):
# adb shell "sh /sdcard/Download/collect_elish_diag.sh /sdcard/Download"
```

**Expected Output**:
- `--redact-stdin` replaces serial, MAC, and `C:\Users\TestUser` with `[REDACTED_*]` tokens while keeping `4.19.325-perf` intact.
- Creates a single timestamped file `/sdcard/Download/elish_diag_YYYYMMDD_HHMMSS.txt` with zero errors and zero system modifications.
- Pull and visually inspect the generated file to confirm raw `ro.serialno` does NOT appear anywhere in the file.

- [ ] **PASS** / [ ] **FAIL** — `tools/collect_elish_diag.sh` executes cleanly on Android `/system/bin/sh`, redacts PII, and captures baseline snapshot.

### 0.3 Confirm Device Identity, OS Build & Active Slot

**Read-Only Command**:
```sh
adb shell "getprop ro.product.device; getprop ro.product.model; getprop ro.mi.os.version.incremental; getprop ro.build.version.sdk; getprop ro.boot.slot_suffix; uname -r"
```

**Expected Output**:
- `elish`, `M2105K81AC`, `OS4.0.6.13.XLZCNXM.D09` (or matching D09 incremental), `37`, `_a` (or active slot), `4.19.325-perf-gc22fd1a13cba`.

- [ ] **PASS** / [ ] **FAIL** — Device, SDK 37, and kernel `4.19.325-perf-gc22fd1a13cba` match baseline.

---

## Phase 1: Deep Sleep Standby Baseline (`~27.8 mAh/h`) & `pm_keep_c29.ko` Verification

### 1.1 Verify `pm_keep_c29.ko`, `mem_sleep=deep`, and `pogo_kb_daemon` Default State

**Read-Only Commands**:
```sh
adb shell -T "su -c sh" << 'EOF'
echo "=== pm_keep ==="
grep '^pm_keep ' /proc/modules || echo NOT_LOADED
echo "=== cmdline mem_sleep ==="
tr ' ' '\n' < /proc/cmdline | grep -E 'mem_sleep|slot_suffix'
echo "=== mem_sleep ==="
cat /sys/power/mem_sleep
echo "=== pogo props & pid ==="
echo "persist.elish.pogo_kb.enable=$(getprop persist.elish.pogo_kb.enable)"
echo "init.svc.pogo_kb_daemon=$(getprop init.svc.pogo_kb_daemon)"
echo "pid=$(pidof pogo_kb_daemon || echo none)"
EOF
```

**Expected Output**:
- `pm_keep` line present in `/proc/modules` (live).
- Full ROM: `/proc/cmdline` contains `mem_sleep_default=deep`. (Standalone `elish_power_ab` on stock boot may still show `s2idle` in cmdline, while `/sys/power/mem_sleep` switches after boot+15s.)
- `/sys/power/mem_sleep` shows `[deep]` bracketed (e.g. `s2idle [deep]`).
- `persist.elish.pogo_kb.enable=0`, `init.svc.pogo_kb_daemon=stopped` (or empty), `pid=none`.

- [ ] **PASS** / [ ] **FAIL** — `pm_keep` loaded, `[deep]` active, `pogo_kb_daemon` stopped (`persist=0`).

### 1.2 Controlled Overnight / 3h+ Deep-Sleep Standby Drain Test

**Procedure**:
1. Disconnect USB cable and magnetic keyboard; Wi-Fi state documented (note ON vs Airplane mode); close foreground apps; charge above 60%.
2. Record **T0** readings right before turning screen off:
   ```sh
   adb shell "su -c 'date; cat /proc/uptime; cat /sys/power/mem_sleep; cat /sys/class/power_supply/battery/charge_counter; cat /sys/class/power_supply/battery/capacity; cat /sys/power/suspend_stats/success 2>/dev/null || cat /sys/power/suspend_stats 2>/dev/null | head -n 5'"
   ```
3. Unplug USB and leave screen off untouched for **>= 3 hours** (ideally 6–8 hours overnight).
4. Reconnect USB, record **T1** readings immediately, and capture a diagnostic snapshot with `tools/collect_elish_diag.sh`:
   ```sh
   adb shell "su -c 'date; cat /proc/uptime; cat /sys/power/mem_sleep; cat /sys/class/power_supply/battery/charge_counter; cat /sys/class/power_supply/battery/capacity; cat /sys/power/suspend_stats/success 2>/dev/null || cat /sys/power/suspend_stats 2>/dev/null | head -n 5'"
   adb shell "su -c 'sh /sdcard/Download/collect_elish_diag.sh /sdcard/Download'"
   ```
5. Compute drain rate: `drain_mAh = (charge_counter_T0 - charge_counter_T1) / 1000`, `rate_mAh_per_h = drain_mAh / hours`.

**Expected Pass Criteria**:
- `/proc/uptime` increased monotonically by `>= elapsed_seconds` (zero random reboots).
- `suspend_stats` `success` count increased (`> 0`), confirming real `deep` suspend entry.
- Drain rate in the **~25–35 mAh/h** band (baseline target `~27.8 mAh/h`, clearly below stock `~52.7 mAh/h` s2idle+pogo baseline).
- No abnormal kernel wakeup source holding `prevent_suspend_time_ms` in `elish_diag_*.txt`.

- **Measured T0 -> T1**: `_______ uAh` -> `_______ uAh` over `____ h` = `_____ mAh/h`, `uptime` continuous: `[ ] Yes / [ ] No`
- [ ] **PASS** / [ ] **FAIL** — Deep sleep standby baseline achieved with zero random reboots.

### 1.3 Standalone `elish_power_ab` CLI & Uninstall Residue Check (Skip if Full ROM Without Module)

**Read-Only Check**:
```sh
adb shell "su -c 'sh /data/adb/modules/elish_power_ab/toggle_pogo.sh status; ls -lh /data/local/tmp/elish_power_opt.log'"
```
**Expected**: `ENABLE_DEEP_SLEEP : 1`, `DISABLE_POGO_DAEMON : 1`, `pm_keep_loaded : pm_keep ...`, `mem_sleep : s2idle [deep]`, `pogo_kb_daemon pid(s) : none`.

- `[STATE CHANGE — OPT-IN TEST]` Verify `AUD-002` residue awareness: if you run `toggle_pogo.sh persist-on` and later uninstall `elish_power_ab` (which has no `uninstall.sh`), reboot and verify `getprop persist.elish.pogo_kb.enable` — confirm whether it stayed `1` (known audit defect `AUD-002`) and manually reset with `su -c 'setprop persist.elish.pogo_kb.enable 0; stop pogo_kb_daemon; rm -f /data/local/tmp/elish_power_opt.log'`.

- [ ] **PASS** / [ ] **FAIL** / [ ] **N/A** — `elish_power_ab` status & cleanup behavior verified.

---

## Phase 2: Pogo Magnetic Keyboard Beta (`elish_pogo_usb`) & Fail-Closed USB Guard Verification

### 2.1 Verify Main Package Isolation (Before Installing `elish_pogo_usb`)

**Read-Only Command**:
```sh
adb shell "su -c 'sha256sum /product/etc/device_features/elish.xml; ls -laZ /product/etc/device_features/elish.xml; grep -nE \"support_(iic|usb)_keyboard\" /product/etc/device_features/elish.xml'"
```

**Expected Output (Main ROM / Stock D09)**:
- SHA-256 = `fb86ce9236ecd66b58b95a77503de12f56fd69904e954cc333b988217ab2586b` (37,557 B, untouched stock IIC XML).
- `support_iic_keyboard` is `true`, and `support_usb_keyboard` is absent.

- [ ] **PASS** / [ ] **FAIL** — Main package keeps stock `elish.xml` isolated and unmodified.

### 2.2 Install `elish_pogo_usb.zip` (`v1.0.0-beta`), Verify Bind-Mount, SELinux, `boot_id` & Diff

- `[STATE CHANGE — OPT-IN TEST]` Flash `elish_pogo_usb.zip` in KernelSU Manager and reboot. Wait at least 30 seconds after unlock (`service.sh` has a 20s settle delay).

**Read-Only Verification Commands**:
```sh
adb shell -T "su -c sh" << 'EOF'
echo "=== elish.xml hash & context ==="
sha256sum /product/etc/device_features/elish.xml
ls -laZ /product/etc/device_features/elish.xml
grep -nE 'support_(iic|usb)_keyboard' /product/etc/device_features/elish.xml
echo "=== mount table check (AUD-006: check for double-mount & rw/ro flags) ==="
mount | grep -E 'elish\.xml|/product'
echo "=== boot_id & module logs ==="
echo "live_boot_id=$(cat /proc/sys/kernel/random/boot_id)"
cat /data/local/tmp/elish_pogo_usb_mount.log
cat /data/local/tmp/elish_pogo_usb.log
echo "=== pogo daemon ==="
echo "persist=$(getprop persist.elish.pogo_kb.enable) svc=$(getprop init.svc.pogo_kb_daemon) pid=$(pidof pogo_kb_daemon || echo none)"
EOF
```

**Expected Output**:
- Live `elish.xml` SHA-256 = `957c5d0797299d2883d85fecdbe8017cbda49a8273dc837a7b1f1c5a17b42d87` (37,608 B).
- Line 759 `support_iic_keyboard` = `false`, line 760 `support_usb_keyboard` = `true`.
- `elish_pogo_usb_mount.log` shows `verify_match=PASS`; `elish_pogo_usb.log` shows `verify_boot_id=PASS`, `verify_live=PASS`, `action=STARTED_RUNNING`.
- Record exact SELinux context from `ls -laZ` and mount flags from `mount | grep elish.xml` (verify `AUD-006`: whether KernelSU double-mounted or left `rw` bind-mount, and whether `system_server` hits any `avc: denied` in `dmesg`).

- [ ] **PASS** / [ ] **FAIL** / [ ] **N/A (no Pogo keyboard)** — `elish_pogo_usb` bind-mount, `boot_id`, and SELinux verification passed with zero `avc: denied`.

### 2.3 Original Magnetic Keyboard Hardware & `a600000.ssusb` Guard Precondition Verification

Dock the original Xiaomi magnetic Pogo keyboard (`VID=0x3206, PID=0x3FFC`) and test:
1. Settings -> Additional connectivity / Physical keyboard UI appears.
2. Typing (letters, numbers, Enter, Backspace), Caps Lock, Fn/shortcuts, touchpad (if present), landscape/portrait rotation.
3. Detach keyboard -> wait 5s -> re-attach: auto-reconnects without reboot.
4. Screen off for 5 minutes (entering `deep` sleep) -> wake screen -> keyboard resumes typing.
5. Capture read-only USB/xHCI/Type-C/charging/mount guard state (baseline for `AUD-001` future recovery design) and run `tools/collect_elish_diag.sh`:

**Read-Only Commands (within 60s of docking & typing)**:
```sh
adb shell -T "su -c sh" << 'EOF'
echo "=== pogo_conn_status ==="
cat /sys/devices/platform/soc/soc:xiaomi_keyboard/xiaomi_keyboard_conn_status 2>&1
echo "=== a600000.ssusb xHCI root hubs & authorized ==="
for h in /sys/devices/platform/soc/a600000.ssusb/*/*/usb* /sys/devices/platform/soc/a600000.ssusb/*/usb*; do
  [ -d "$h" ] || continue
  echo "HUB $h: authorized=$(cat "$h/authorized" 2>/dev/null) default=$(cat "$h/authorized_default" 2>/dev/null) id=$(cat "$h/idVendor" 2>/dev/null):$(cat "$h/idProduct" 2>/dev/null)"
done
echo "=== USB devices (skipping serial) ==="
for d in /sys/bus/usb/devices/*; do
  [ -f "$d/idVendor" ] || continue
  echo "$d: $(cat "$d/idVendor" 2>/dev/null):$(cat "$d/idProduct" 2>/dev/null) class=$(cat "$d/bDeviceClass" 2>/dev/null) prod=$(cat "$d/product" 2>/dev/null)"
done
echo "=== Fail-closed guard signals (charging / typec / external mounts) ==="
echo "usb_online=$(cat /sys/class/power_supply/usb/online 2>/dev/null)"
echo "batt_status=$(cat /sys/class/power_supply/battery/status 2>/dev/null)"
for p in /sys/class/typec/port*; do
  [ -d "$p" ] && echo "$p: data=$(cat "$p/data_role" 2>/dev/null) power=$(cat "$p/power_role" 2>/dev/null)"
done
grep -E '/mnt/media_rw|/storage/' /proc/mounts | head -n 10
echo "=== dmesg pogo/xhci/avc ==="
dmesg | grep -iE '3206|3ffc|nanosic|pogo|xiaomi_keyboard|xhci|avc:.*elish' | tail -n 40
EOF
adb shell "su -c 'sh /sdcard/Download/collect_elish_diag.sh /sdcard/Download'"
```

- [ ] **PASS** / [ ] **FAIL** / [ ] **N/A** — Keyboard enumerates (`3206:3ffc`), types reliably, survives detach/reattach and 5-min sleep, and `a600000.ssusb` root-hub sysfs layout recorded for `AUD-001`.

### 2.4 Verify `elish_pogo_usb` Disable Residue (`AUD-004`) vs Uninstall Cleanup

- `[STATE CHANGE — OPT-IN TEST]`
  1. **Disable-only check** (on full ROM without `elish_power_ab`): Disable `elish_pogo_usb` in KernelSU Manager (do not uninstall), reboot, and run:
     ```sh
     adb shell -T "su -c sh" << 'EOF'
     sha256sum /product/etc/device_features/elish.xml
     echo "persist=$(getprop persist.elish.pogo_kb.enable) svc=$(getprop init.svc.pogo_kb_daemon) pid=$(pidof pogo_kb_daemon || echo none)"
     EOF
     ```
     Record whether `elish.xml` reverted to stock `fb86ce92...` while `persist.elish.pogo_kb.enable` stayed `1` (confirming `AUD-004`).
  2. **Uninstall check**: Re-enable or directly remove `elish_pogo_usb` in KernelSU Manager, reboot, and re-run the same read-only command plus `ls /data/local/tmp/elish_pogo_usb*.log`.
     **Expected**: `elish.xml` = `fb86ce92...86b`, `persist.elish.pogo_kb.enable=0`, `pogo_kb_daemon` stopped (`pid=none`), both `/data/local/tmp/elish_pogo_usb*.log` deleted by `uninstall.sh`.

- [ ] **PASS** / [ ] **FAIL** / [ ] **N/A** — Disable behavior documented and `uninstall.sh` cleanly restores stock `elish.xml` and `persist=0`.

---

## Phase 3: MiSound `v1.3.0`, Multi-App Volume, SoundField Restore & Uninstall Residue Check

### 3.1 Verify Active `MiSound.apk` Binary, Signature, Mounts & AppOps State

Note (`AUD-015`): `dumpsys package com.miui.misound` shows `versionName=16-4.0-4-20260917` (`versionCode=260917`), NOT `v1.3.0`. Always verify by SHA-256.

**Read-Only Commands**:
```sh
adb shell -T "su -c sh" << 'EOF'
echo "=== MiSound APK hash & SELinux ==="
sha256sum /product/priv-app/MiSound/MiSound.apk
ls -laZ /product/priv-app/MiSound
mount | grep -E 'MiSound|/product/priv-app'
echo "=== Package & AppOps ==="
pm path com.miui.misound
dumpsys package com.miui.misound | grep -E 'versionCode=|versionName=|codePath=|signatures:' | head -n 10
cmd appops get --user 0 com.miui.misound SYSTEM_ALERT_WINDOW
echo "=== Settings ==="
echo "sound_assist_key=$(settings get global sound_assist_key)"
echo "key_ignore_music_focus_req=$(settings get global key_ignore_music_focus_req)"
for k in amp_label amp_map amp_mode bass_boost bass_level dap_result eq_bands eq_preset gains loudness loudness_gain reverb reverb_preset volume; do
  echo "elish.soundfield.$k=$(settings get global "elish.soundfield.$k")"
done
echo "=== Module / Init logs ==="
cat /data/local/tmp/elish_multiapp_volume_mount.log 2>/dev/null || echo "(no module mount log)"
cat /data/local/tmp/elish_multiapp_volume.log 2>/dev/null || echo "(no module service log)"
cat /data/local/tmp/elish_dashuoshu_init.log 2>/dev/null || echo "(no full-ROM init log)"
EOF
```

**Expected Output**:
- SHA-256 = `b0a4b29e7c29df5d525a744ec340cf266be5dc87bf9ed72f73db7ce21d9f3341` (20,519,781 B).
- `pm path com.miui.misound` = `package:/product/priv-app/MiSound/MiSound.apk`.
- `cmd appops get --user 0 com.miui.misound SYSTEM_ALERT_WINDOW` shows `SYSTEM_ALERT_WINDOW: allow`.
- No `.replace` file inside `/product/priv-app/MiSound`.

- [ ] **PASS** / [ ] **FAIL** — Patched `MiSound.apk` active with valid hash, SELinux context, and `SYSTEM_ALERT_WINDOW: allow`.

### 3.2 Multi-App Volume Overlay, Vertical Slider Drag & 20-Band EQ Functional Test

1. Enable **Sound assistant -> Adjust media sound in multiple apps** (`sound_assist_key=1`).
2. Start media playback in two apps (e.g., music + video/browser), press hardware Volume key, tap the round Sound Assistant icon to expand the multi-app volume overlay.
3. Drag each app's vertical volume slider up and down smoothly (`Lo/g` `SeekBar` fix).
4. Open MiSound SoundField 20-band EQ page and drag EQ sliders (`VerticalSeekBar` preserved).
5. Inspect logcat (read-only):
   ```sh
   adb shell "logcat -d -v threadtime -s ElishVolFix ElishSoundRestore ElishDapEq MediaVolumeConr VolumeUIService | tail -n 50"
   ```

**Expected Output**:
- Overlay renders cleanly without `BadTokenException`; `ElishVolFix` logs `fallback TYPE_VOLUME_OVERLAY(2020) -> TYPE_APPLICATION_OVERLAY(2038)`.
- Expanded vertical volume sliders drag smoothly and actually change per-app volume (`fromUser=true`).
- 20-band EQ sliders remain fully functional.

- [ ] **PASS** / [ ] **FAIL** — Overlay fallback, vertical volume sliders, and 20-band EQ all pass.

### 3.3 Cold-Boot SoundField Auto-Restore & Zero-Polling Verification

1. Save a non-default SoundField EQ/loudness/reverb preset, then **cold-reboot** the tablet.
2. Do NOT open MiSound UI after unlock. Wait 15 seconds, then start media playback directly.
3. Wait 60 seconds with audio paused (idle) and check logcat for zero periodic polling:
   ```sh
   adb shell "logcat -d -v threadtime -s ElishSoundRestore ElishDapEq | tail -n 40"
   ```

**Expected Output**:
- `ElishSoundRestore` logs boot wakeup (`reason=receiver` or `reason=app_init`) and playback edge (`restored-verified` or `already-applied`), audible SoundField tuning applies immediately on first playback.
- During the 60s idle window with no playback/device changes, **zero** repeated `ElishSoundRestore` lines appear (confirming zero polling).

- [ ] **PASS** / [ ] **FAIL** — SoundField auto-restores on cold boot with zero idle polling.

### 3.4 AppOps Non-Override Gate & Standalone Module Uninstall Residue (`AUD-007`)

- `[STATE CHANGE — OPT-IN TEST]`
  1. In Android Settings (App info -> Display over other apps), manually revoke overlay permission for MiSound (`deny`/`ignore`), reboot, and run:
     ```sh
     adb shell "cmd appops get --user 0 com.miui.misound SYSTEM_ALERT_WINDOW"
     ```
     **Expected**: Remains `deny`/`ignore` (never forcibly re-granted!). Then re-enable overlay permission manually in Settings after confirming.
  2. **(Standalone `elish_multiapp_volume` module users only)**: If testing uninstall, remove module -> reboot -> verify `AUD-007` residue (`ls /data/local/tmp/elish_multiapp_volume*.log` and `cmd appops get --user 0 com.miui.misound SYSTEM_ALERT_WINDOW`) and clean up orphaned logs manually if desired.

- [ ] **PASS** / [ ] **FAIL** / [ ] **N/A** — Manual user AppOps revocation is strictly respected across reboots; uninstall residue checked.

---

## Phase 4: OTG 2.5" Mechanical HDD Contrast Tests (GitHub Issue #1)

> **Background (GitHub Issue #1 / `README.md:79`)**: On `elish` (`4.19.325`), connecting a 2.5" mechanical HDD at boot enumerates normally, but runtime hot-plug raises `pm8150b_charger` / `msm-dwc3` / `xhci-hcd` (`data_role=[host]`, `power_role=[source]`) followed by `dwc3_msm_is_superspeed: host SS:0` and `DWC3 in low power mode` after ~1.87s with no `over-current` / `-71` / `-110` error and spin-down after ~0.5s. **Do NOT touch PMIC current limits during these tests.**

Record hardware used:
- **2.5" HDD Enclosure Model & USB Bridge Chip (VID:PID)**: `_________________________`
- **Contrast USB Flash Drive / HID Device**: `_________________________`
- **PD-Powered Type-C Hub Model & Charger Wattage**: `_________________________`

### 4.1 Baseline Reproduction (Direct Hot-Plug of 2.5" Mechanical HDD)

1. Boot tablet with OTG port empty (use wireless ADB or local Termux so Type-C port is free for OTG!).
2. Hot-plug the 2.5" mechanical HDD directly via USB-C OTG adapter; wait 5 seconds and note spin-up/spin-down behavior.
3. Capture read-only state immediately (via wireless ADB or on-device terminal):
   ```sh
   su -c '
     echo "=== Type-C roles ==="
     for p in /sys/class/typec/port*; do [ -d "$p" ] && echo "$p: data=$(cat $p/data_role 2>/dev/null) power=$(cat $p/power_role 2>/dev/null)"; done
     echo "=== a600000.ssusb power ==="
     echo control=$(cat /sys/devices/platform/soc/a600000.ssusb/power/control 2>/dev/null) runtime=$(cat /sys/devices/platform/soc/a600000.ssusb/power/runtime_status 2>/dev/null)
     echo "=== USB block devices ==="
     ls -la /sys/block/sd* 2>/dev/null || echo "no sd* block devices"
     echo "=== dmesg OTG window ==="
     dmesg | grep -iE "pm8150b|usbpd|dwc3|ssusb|xhci|over-current|error -71|error -110|scsi|usb-storage" | tail -n 50
   '
   ```

- **Result**: `[ ] Reproduced (no enum, DWC3 low power)` | `[ ] Enumerated normally`

### 4.2 Contrast Test A (Issue #1 Request #1): Swap to Standard USB Flash Drive / Mouse **WITHOUT Rebooting**

1. Unplug the failed 2.5" HDD. **Do NOT reboot the tablet.**
2. Plug a regular USB flash drive (or USB keyboard/mouse) into the same OTG port and wait 5 seconds.
3. Run the same read-only command block above + `ls /sys/bus/usb/devices/*/idVendor` and `sh /sdcard/Download/collect_elish_diag.sh /sdcard/Download`.

**Diagnostic Interpretation**:
- **Flash drive works immediately** -> `a600000.ssusb` / xHCI host controller is NOT wedged; strongly confirms 5V VBUS cold-start inrush limitation of the 2.5" HDD.
- **Flash drive also fails until reboot** -> Host controller / Type-C / DWC3 state machine IS wedged after HDD failure (kernel/driver state bug).

- **Contrast Test A Result**: `[ ] Flash drive WORKS (host healthy)` | `[ ] Flash drive FAILS (host wedged)` | `[ ] N/A`

### 4.3 Contrast Test B (Issue #1 Request #2): Hot-Plug Same 2.5" HDD via **PD-Powered Type-C Hub**

1. Connect external PD charger power to the Type-C hub, connect the hub to the tablet, then hot-plug the same 2.5" mechanical HDD into the powered hub.
2. Wait 10 seconds, verify whether the HDD stays spun up, enumerates as `/sys/block/sd*`, and mounts cleanly in Files.
3. Capture `dmesg` + `sh /sdcard/Download/collect_elish_diag.sh /sdcard/Download` (and post findings back to GitHub Issue #1).

- **Contrast Test B Result**: `[ ] HDD WORKS on PD hub (confirms 5V inrush hypothesis)` | `[ ] HDD still FAILS on PD hub` | `[ ] N/A`
- [ ] **PASS** / [ ] **FAIL** / [ ] **N/A** — Issue #1 contrast tests completed and redacted snapshot archived.

---

## Phase 5: Out-of-Tree Full-ROM Verification (`elish_dashuoshu_init`, `boot*.img`, `super.img` / `vendor_a`)

Because these artifacts were **UNVERIFIED-OUT-OF-TREE** during offline audit (`AUD-017`), perform this direct on-device audit on the flashed full ROM (`01_完整线刷包`):

### 5.1 Audit `/product/etc/init/elish_dashuoshu_init.rc` & `.sh` On-Device

**Read-Only Commands**:
```sh
adb shell -T "su -c sh" << 'EOF'
echo "=== Perms & SELinux ==="
ls -laZ /product/etc/init/elish_dashuoshu_init.rc /product/etc/init/elish_dashuoshu_init.sh
echo "=== init service state ==="
echo "init.svc.elish_dashuoshu_init=$(getprop init.svc.elish_dashuoshu_init)"
echo "=== RC content ==="
nl -ba /product/etc/init/elish_dashuoshu_init.rc
echo "=== SH content ==="
nl -ba /product/etc/init/elish_dashuoshu_init.sh
echo "=== Init execution log ==="
cat /data/local/tmp/elish_dashuoshu_init.log 2>&1
EOF
```

**Verify Every Item Against Redlines**:
- [ ] **PASS** / [ ] **FAIL** — Permissions are `0644` (`.rc`) and `0755` (`.sh`), SELinux label `u:object_r:system_file:s0`, zero CRLF/BOM.
- [ ] **PASS** / [ ] **FAIL** — `.rc` declares service `oneshot` (zero background daemon; `init.svc.elish_dashuoshu_init=stopped` after boot).
- [ ] **PASS** / [ ] **FAIL** — `.rc` property trigger disables `pogo_kb_daemon` when `persist.elish.pogo_kb.enable=0` (and confirm behavior when `persist.elish.pogo_kb.enable` is unset vs `1`).
- [ ] **PASS** / [ ] **FAIL** — `.sh` contains zero polling loops, zero ADB/PMIC writes, verifies `MiSound.apk` path/hash fail-closed, respects manual AppOps `deny`/`ignore`, and sends explicit `-n` SoundField restore broadcast.

### 5.2 Verify `boot*.img`, `vendor_a` (`pm_keep_c29.ko`) & Special `product_a` Metadata

**Read-Only Commands**:
```sh
adb shell -T "su -c sh" << 'EOF'
echo "=== Kernel & cmdline ==="
uname -a
sed 's/androidboot\.serialno=[^ ]*/androidboot.serialno=[REDACTED]/g' /proc/cmdline
echo "=== pm_keep_c29.ko on vendor_a ==="
find /vendor/lib/modules -name '*pm_keep*' -exec ls -laZ {} + -exec sha256sum {} +
grep '^pm_keep ' /proc/modules
echo "=== XiaomiWallpaperFix.apk special metadata (BUILD_VERIFY_REPORT.md:21) ==="
stat /product/overlay/XiaomiWallpaperFix.apk 2>/dev/null || ls -laZ /product/overlay/XiaomiWallpaperFix.apk
EOF
```

**Expected Output**:
- `/proc/cmdline` includes `mem_sleep_default=deep` (no garbage characters after `deep`).
- `pm_keep_c29.ko` exists intact under `/vendor/lib/modules` and is loaded (`pm_keep` in `/proc/modules`).
- `/product/overlay/XiaomiWallpaperFix.apk` preserves `uid=666, gid=0, mode=0000` (`----------`) per `BUILD_VERIFY_REPORT.md:21`.

- [ ] **PASS** / [ ] **FAIL** / [ ] **N/A (standalone modules only)** — Full-ROM `boot*.img`, `vendor_a`/`pm_keep_c29.ko`, and `product_a` metadata verified.

---

## Phase 6: Rollback, Cleanup & Recovery Readiness

### 6.1 Safe Rollback Matrix

| Scenario | Safe Rollback Procedure | Verification Check |
| :--- | :--- | :--- |
| Revert `deep` to `s2idle` temporarily (standalone `elish_power_ab`) | `su -c "sh /data/adb/modules/elish_power_ab/toggle_pogo.sh deep-off"` | `cat /sys/power/mem_sleep` shows `[s2idle] deep` |
| Remove `elish_pogo_usb` Beta cleanly | Remove in KernelSU Manager -> **Reboot** (executes `uninstall.sh`). If only *disabled* (`AUD-004`), run `su -c "setprop persist.elish.pogo_kb.enable 0; stop pogo_kb_daemon"` | `elish.xml` hash = `fb86ce92...86b`; `persist.elish.pogo_kb.enable=0`; `pidof pogo_kb_daemon` empty |
| Remove `elish_power_ab` without residue (`AUD-002`) | Remove in KernelSU Manager -> Reboot -> run `su -c "setprop persist.elish.pogo_kb.enable 0; rm -f /data/local/tmp/elish_power_opt.log"` | `getprop persist.elish.pogo_kb.enable` = `0`; log file absent |
| Remove `elish_multiapp_volume` without residue (`AUD-007`) | Remove in KernelSU Manager -> Reboot -> run `su -c "rm -f /data/local/tmp/elish_multiapp_volume_mount.log /data/local/tmp/elish_multiapp_volume.log"` (optional: `cmd appops set --user 0 com.miui.misound SYSTEM_ALERT_WINDOW default`) | Logs absent; stock `MiSound.apk` active if on upstream D09 |
| Bootloop after bad module | Trigger KernelSU Safe Mode (press Volume Down repeatedly during boot animation) to auto-disable all modules -> reboot -> remove offending module | Device boots to launcher with `/data/adb/modules/*/disable` created |
| Full ROM emergency recovery | Reboot to Fastboot (`Volume Down + Power`), flash verified `boot_normal.img` (or official MiFlash fastboot ROM) | Fastboot completes cleanly and boots |

- [ ] **PASS** / [ ] **FAIL** — Official Fastboot ROM / stock `boot_normal.img` backup confirmed available on host PC before starting tests.
- [ ] **PASS** / [ ] **FAIL** — Final clean `tools/collect_elish_diag.sh` snapshot saved and verified free of PII before attaching to any GitHub Issue.
