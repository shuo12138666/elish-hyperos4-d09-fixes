# Redline & Security Audit Report — `elish-hyperos4-d09-fixes` (`v1.0.0`)

- **Audit Target**: Xiaomi Pad 5 Pro Wi-Fi (`elish` / `M2105K81AC`) — HyperOS 4 (D09) Fixes & KernelSU Module Suite
- **Repository / Branch**: `E:\DevWork\elish-hyperos4-d09-fixes` (`chore/audit-and-diagnostics`, base `main` @ `ba44c08` / tag `v1.0.0`)
- **Release Baseline Audited**: GitHub Release `v1.0.0` (2026-12-23), verified SHA-256 against `SHA256SUMS.txt`
- **Audit Mode**: Static code, manifest/DEX binary, archive metadata, and documentation cross-check (read-only; zero repository runtime artifacts modified)

---

## Executive Summary

An exhaustive redline and security audit was performed across all tracked repository documents and all four SHA-256-verified GitHub Release `v1.0.0` archives (`elish_multiapp_volume.zip`, `elish_power_ab.zip`, `elish_pogo_usb.zip`, and `elish_diag_collector.zip`), including bytecode/manifest inspection of the patched `MiSound.apk` (`classes.dex`, `AndroidManifest.xml`, `META-INF/ELISHVOL.RSA`) and XML analysis of the Beta `elish.xml`.

### Severity Distribution

| Severity | Count | Finding IDs |
| :--- | ---: | :--- |
| **Critical** | 0 | — |
| **High** | 5 | `AUD-001`, `AUD-002`, `AUD-003`, `AUD-004`, `AUD-005` |
| **Medium** | 5 | `AUD-006`, `AUD-007`, `AUD-008`, `AUD-010`, `AUD-011` |
| **Low** | 5 | `AUD-009`, `AUD-012`, `AUD-013`, `AUD-014`, `AUD-015` |
| **Info** | 2 | `AUD-016`, `AUD-017` |
| **Total** | **17** | |

### Key Conclusions

1. **Core Safety Invariants Preserved (PASS)**:
   - **Zero author-introduced polling loops or background daemons**: All three module `service.sh` scripts terminate cleanly after bounded boot waits (`<= 120s` + fixed settle delay). Bytecode inspection of `MiSound.apk!classes.dex` (`Lcom/miui/misound/view/SoundFieldRestore;`) confirms strictly event-driven audio callbacks (`AudioPlaybackCallback` + `AudioDeviceCallback`) on a background `HandlerThread("ElishSoundRestore", 10)` with debounce (`400 ms` / `500 ms`), cooldown (`2000 ms`), zero `Timer`/`ScheduledExecutorService`, and zero `WakeLock`.
   - **Zero ADB manipulation & zero PMIC current-limit writes**: No script modifies `adb_enabled`, `persist.sys.usb.config`, `adbd`, or any `/sys/class/power_supply/*` writable limit node.
   - **`pm_keep_c29.ko` safety gate enforced in `elish_power_ab`**: Both `elish_power_ab.zip!service.sh:37-43` and `elish_power_ab.zip!toggle_pogo.sh:105-108` verify `^pm_keep ` in `/proc/modules` and refuse (`SKIP_UNSAFE`) to write `deep` to `/sys/power/mem_sleep` if unloaded.
   - **No USB driver rebinding or wildcard bus writes**: Zero writes to `/sys/bus/usb/drivers/*/bind|unbind` or wildcard `/sys/bus/usb/devices/*/authorized`.
2. **Primary Redline Gaps Requiring Attention (High)**:
   - **`AUD-001` (Redline 3 / OTG Recovery — Verified `GO (manual, one-shot, guarded)`)**: Offline DTB/DTBO + AArch64 kernel disassembly (Task 5) and live on-device tests confirmed that `elish_pogo_usb.zip` cleanly isolates `elish.xml` USB flags (`support_iic_keyboard=false`, `support_usb_keyboard=true`) on `a800000.ssusb` (`usb1`/`usb2`), whereas Type-C OTG (`ssusb@a600000`, `usb3`/`usb4`) has **no `vbus_dwc3-supply`** — physical 5V VBUS (`PM8150B` `reg 0x1140`) is exclusively owned by `usbpd` (`qcom,usb-pdphy@1700`), explaining why `authorized` / `mode` / `xhci` resets never power-cycled wedged 2.5" HDD bridges. `boost_current=0` is read-only boost-frequency telemetry (`reg 0x1150`), `reg 0x1152` is already at its 3.0 A hardware ceiling, and `vbus_disable` (GPIO 74) is strictly forbidden during OTG boost. Live testing verified that a manual, one-shot `echo sink > /sys/class/typec/port0/port_type` (~1.2 s 5V cut, auto-restoring `[dual]`) paired with temporary `a600000.ssusb/power/control=on` keep-alive (immediately restored to `auto` after enumeration) recovers HDD spin-up and read/write with zero background daemon/poller (`usbpd0: err(-11) starting host` observed as a non-fatal timing race; PD-powered hub remains recommended for heavy daily HDD use).
   - **`AUD-002` & `AUD-004` (Standby Baseline & Cross-Module Fail-Closed Gaps)**: `elish_power_ab.zip` has no `uninstall.sh`, leaving persistent `persist.elish.pogo_kb.enable` mutated in `/data/property` (which can silently keep `pogo_kb_daemon` running after `persist-on` + uninstall, regressing standby from ~27.8 mAh/h toward ~52.7 mAh/h) and leaving unbounded append-only logs. Furthermore, `elish_power_ab.zip!service.sh:61-67` skips stopping `pogo_kb_daemon` whenever `/data/adb/modules/elish_pogo_usb` exists and lacks `disable`/`remove`, even when `elish_pogo_usb` fails its live `elish.xml` hash/`boot_id` verification.
   - **`AUD-003` (MiSound AppOps Fail-Open Gap — CLOSED / RESOLVED in `elish_multiapp_volume v1.3.1`)**: `v1.3.0` `service.sh` logged `active_apk_sha256` without verifying it before granting `SYSTEM_ALERT_WINDOW allow`. Resolved in `elish_multiapp_volume-v1.3.1.zip` (`SHA256SUMS.txt`: `772a5403...c11a`): `service.sh` now computes the active APK's SHA-256 immediately before `appops set` (supporting `sha256sum`, `toybox sha256sum`, `busybox sha256sum`) and fails closed on missing tool, unreadable file, or hash mismatch against `b0a4b29e7c29df5d525a744ec340cf266be5dc87bf9ed72f73db7ce21d9f3341`, while keeping `MiSound.apk` byte-identical.
   - **`AUD-005` (PII Leakage in `elish_diag_collector v1.0.0` — CLOSED in `v1.2.0` & `tools/collect_elish_diag.sh`)**: `v1.0.0` `elish_diag_collector.zip!collect_elish_diag.ps1` wrote unredacted device serials, host Windows user paths (`$OutDir`), and unfiltered logs into uploadable `.zip` archives and `SUMMARY.txt`. Resolved via default-ON PII auto-redaction in both on-device `tools/collect_elish_diag.sh` and Windows `elish_diag_collector-v1.2.0.zip` (`SHA256SUMS.txt`: `4f727eca...108d`).
3. **Explicit Out-of-Tree Audit Boundary (`AUD-017`)**:
   - The full flash package (`01_完整线刷包`: `super.img`, `boot*.img`, `vendor_a`/`pm_keep_c29.ko`, `product_a/etc/init/elish_dashuoshu_init.rc` & `.sh`, `elish刷机工具.exe`, `image_hashes.json`, `package_manifest.json`) is hosted on external cloud drives and is **not** present in git or GitHub Release `v1.0.0`. All out-of-tree artifacts are marked `UNVERIFIED-OUT-OF-TREE` with zero fabricated line citations; on-device verification procedures are provided in `docs/POST_HOLIDAY_DEVICE_TEST_CHECKLIST.md` (Phase 5).

---

## 1. Audit Scope & Artifact Inventory

### 1.1 Tracked Repository Files (`main` / `v1.0.0` Committed Git Blobs)

| File Path (`main:` blob) | Bytes | SHA-256 | Committed EOL (`git ls-files --eol`) | UTF-8 BOM | NUL Bytes |
| :--- | ---: | :--- | :--- | :---: | ---: |
| `README.md` | 15,033 | `21bfd5d47a67eff7b93f220a634a41ff61d7e578a3a4e96ce06d635a272562a1` | `i/lf` (0 CRLF / 178 LF; Windows checkout `w/crlf` = 15,211 B without `.gitattributes`) | No | 0 |
| `BUILD_VERIFY_REPORT.md` | 9,430 | `31b5537d8607ce2733acb57d0c86f4afc27602c23d7375385dc597d043524480` | `i/-text` (0 CRLF / 107 LF; marked binary by git due to NUL bytes) | No | **2** (offsets 4053–4054) |
| `SHA256SUMS.txt` | 1,195 | `c3fd1ac6be9f27ccb9e76c791a3e0fea6bd33d6c9c329e1e765f0c5e11bb1d4b` | `i/lf` (0 CRLF / 12 LF; byte-identical to Release `v1.0.0` asset; Windows checkout `w/crlf` = 1,207 B under `core.autocrlf=true`) | No | 0 |
| `.github/ISSUE_TEMPLATE/pogo_keyboard_report.md` (`main` baseline; superseded on `chore/audit-and-diagnostics`) | 2,037 | `7b7bce1521462262b4cd19cb33cce483f556ade8411936f8642e077f303e4f09` | `i/lf` (0 CRLF / 37 LF) | No | 0 |

### 1.2 Verified GitHub Release `v1.0.0` Archives & Payloads

All four release zip archives matched `SHA256SUMS.txt` byte-for-byte.

| Artifact | Bytes | SHA-256 | `SHA256SUMS.txt` Match | Internal EOL / Perms Summary |
| :--- | ---: | :--- | :---: | :--- |
| `elish_multiapp_volume.zip` | 20,525,395 | `668f7a26912e3796eee18886984c88c9f278726f9b646a02b3f9e41983313266` | PASS | All text files strict LF, no BOM, 0 NUL; scripts `0755`, docs/APK `0644`. **No `uninstall.sh`.** |
| `elish_multiapp_volume.zip!system/product/priv-app/MiSound/MiSound.apk` | 20,519,781 | `b0a4b29e7c29df5d525a744ec340cf266be5dc87bf9ed72f73db7ce21d9f3341` | PASS (matches `BUILD_VERIFY_REPORT.md:22`) | APK Sig v2/v3 (`META-INF/ELISHVOL.RSA`, `CN=ElishVolFix`); `versionCode=260917`, `versionName=16-4.0-4-20260917`, `targetSdk=36`; 4 native `.so` stored uncompressed (`STORED`). |
| `elish_power_ab.zip` | 5,561 | `ebd5580d61230f2d9f6b8eb66bf27aa08fcc670d3ed100c6c5c9447d871d9d67` | PASS | All text files strict LF, no BOM, 0 NUL; scripts `0755`, `config.conf`/`module.prop`/`README.md` `0644`. **No `uninstall.sh`.** |
| `elish_pogo_usb.zip` | 12,646 | `4be4864a277f685f51031d1b827facaf2e1cc984b926c237ba3319984682da28` | PASS | All text files strict LF, no BOM, 0 NUL; scripts (incl. `uninstall.sh`) `0755`, `elish.xml`/`module.prop`/`README.md` `0644`. |
| `elish_pogo_usb.zip!system/product/etc/device_features/elish.xml` | 37,608 | `957c5d0797299d2883d85fecdbe8017cbda49a8273dc837a7b1f1c5a17b42d87` | N/A (Beta overlay) | Strict LF, 782 lines, exact `+51` B vs stock `37,557` B (`BUILD_VERIFY_REPORT.md:23`). |
| `elish_diag_collector.zip` | 8,211 | `2ac38b852c7e4cfd2911e762f0a1d6ac4def45367fa13680c2d839bdc2574817` | PASS | `.bat` ASCII+CRLF (`0777`), `.ps1` UTF-8 BOM+CRLF (`0666`), `README.txt` UTF-8 no-BOM+CRLF (`0666`). |
| Release `SHA256SUMS.txt` (GitHub asset) | 1,195 | `c3fd1ac6be9f27ccb9e76c791a3e0fea6bd33d6c9c329e1e765f0c5e11bb1d4b` | PASS (byte-identical to `main:SHA256SUMS.txt`) | 0 CRLF / 12 LF; local Windows `core.autocrlf=true` checkouts expand to CRLF (`AUD-009`). |

### 1.3 Explicit Out-of-Tree Audit Boundary

The following full flash-package artifacts are hosted exclusively on external cloud drives (Google Drive / OneDrive / Baidu Pan / Quark per `README.md:30-35`) and are **not** stored in git or attached to GitHub Release `v1.0.0`:

- `01_完整线刷包/资料与清单/images/super.img` (`SHA256SUMS.txt:4`: `385f4925...2d5f`), containing:
  - `product_a/etc/init/elish_dashuoshu_init.rc` & `product_a/etc/init/elish_dashuoshu_init.sh` (attested in `README.md:89,101`, `BUILD_VERIFY_REPORT.md:24`)
  - `product_a/etc/device_features/elish.xml` (attested untouched `37,557` B / `fb86ce92...86b` in `BUILD_VERIFY_REPORT.md:23`)
  - `product_a/priv-app/MiSound/MiSound.apk` (attested `b0a4b29e...341` in `BUILD_VERIFY_REPORT.md:22`)
  - `vendor_a` (attested byte-identical `b40a831c...9d3` including `pm_keep_c29.ko` in `BUILD_VERIFY_REPORT.md:46`)
  - `odm_a`, `system_a`, `system_ext_a`, `mi_ext_a` (attested byte-identical in `BUILD_VERIFY_REPORT.md:42-47`)
- `boot.img`, `boot_normal.img`, `boot_skyward.img`, `boot_ksu_v331.img` (`SHA256SUMS.txt:5-8`, `BUILD_VERIFY_REPORT.md:53-60`)
- `elish刷机工具.exe`, `image_hashes.json`, `package_manifest.json`, `FLASH.bat`, `FLASH_README.md`, `A借物表.md` (`README.md:110,118,138`, `BUILD_VERIFY_REPORT.md:77`)

No source or binary line numbers are cited for these unavailable files. All claims concerning them are strictly attributed to `README.md` / `BUILD_VERIFY_REPORT.md` and deferred to on-device inspection in `docs/POST_HOLIDAY_DEVICE_TEST_CHECKLIST.md` (Phase 5).

---

## 2. Redline Compliance Matrix

| Redline / Criterion | Scope Component | Status | Linked Findings | Summary Basis |
| :--- | :--- | :---: | :--- | :--- |
| **RL-1**: Zero-polling only; zero background daemons | KernelSU module scripts (`customize.sh`, `post-fs-data.sh`, `service.sh`, `toggle_pogo.sh`, `uninstall.sh`) | **PASS** | `AUD-011`, `AUD-012` | Only bounded boot-wait loops (`<= 120s`), zero persistent background jobs/daemons created by modules. |
| **RL-1**: Zero-polling SoundField recovery hooks | `MiSound.apk` (`SoundFieldRestore` & `BTChangeStaticBroadCastReceiver`) | **PASS** | `AUD-014`, `AUD-015` | Verified in `classes.dex`: event-driven `AudioPlaybackCallback` / `AudioDeviceCallback`, `HandlerThread` idle `epoll_wait`, 2000 ms cooldown, zero timers/wakelocks. |
| **RL-1**: `pogo_kb_daemon` lifecycle (upstream 2s polling daemon) | `elish_power_ab` & `elish_pogo_usb` | **PARTIAL** | `AUD-002`, `AUD-004`, `AUD-012` | Disabled by default in `elish_power_ab`, but `elish_pogo_usb` starts it unconditionally without checking keyboard attach status, and disable/uninstall edge cases can leave it running. |
| **RL-1**: Full-ROM `elish_dashuoshu_init.{rc,sh}` oneshot & trigger | Out-of-tree `product_a` | **UNVERIFIED-OUT-OF-TREE** | `AUD-017` | Attested as `oneshot` in `README.md:89,101` & `BUILD_VERIFY_REPORT.md:24`; binary/script unavailable offline. |
| **RL-2**: No ADB manipulation | All 4 release archives | **PASS** | — | Zero changes to `adb_enabled`, `adbd`, `persist.sys.usb.config`, or `svc usb`. |
| **RL-2**: No PMIC current-limit writes | All 4 release archives | **PASS** | — | Zero writes to `/sys/class/power_supply/*` or PMIC sysfs nodes; battery nodes accessed strictly read-only. |
| **RL-2**: Deep sleep standby baseline (~27.8 mAh/h) & `pm_keep_c29.ko` guard | `elish_power_ab` (`service.sh`, `toggle_pogo.sh`) | **PARTIAL** | `AUD-002`, `AUD-004`, `AUD-010` | `pm_keep` load gate enforced before `deep` write (`service.sh:37-43`, `toggle_pogo.sh:105-108`), but missing `uninstall.sh`, cross-module fail-open (`AUD-004`), and CRLF config parsing hazard (`AUD-010`) risk baseline regression. |
| **RL-2**: `boot*.img` cmdline `mem_sleep_default=deep` & untouched `vendor_a`/`pm_keep_c29.ko` | Out-of-tree `boot*.img` & `super.img` | **UNVERIFIED-OUT-OF-TREE** | `AUD-017` | Attested in `BUILD_VERIFY_REPORT.md:46,53-60`; verify on hardware (Checklist Phases 1 & 5). |
| **RL-3**: Pogo USB keyboard isolated from main IIC package & `elish.xml` USB/IIC flags | `elish_pogo_usb.zip!elish.xml` + `README.md` | **PASS** (Beta) / **UNVERIFIED-OUT-OF-TREE** (main ROM) | `AUD-016`, `AUD-017` | Beta `elish.xml:759-760` verified (`support_iic_keyboard=false`, `support_usb_keyboard=true`, +51 B over stock). Main ROM `elish.xml` untouched hash requires on-device check. |
| **RL-3**: OTG / USB VBUS recovery (`a600000.ssusb` vs `usbpd`) with fail-closed guards (charging, mounting, system-state) | `elish_pogo_usb.zip`, `elish_power_ab.zip`, Task 5 + live OTG test | **VERIFIED — GO (manual, one-shot, guarded)** | `AUD-001` | Offline kernel/DTBO proof + live test confirm `authorized`/`mode`/`xhci` cannot cut 5V VBUS (`usbpd` owns `PM8150B reg 0x1140`); one-shot `port_type` (`sink`, ~1.2 s off, auto-`[dual]`) + temporary `power/control=on`->`auto` verified safe on-demand; `vbus_disable` (GPIO 74) strictly forbidden. |
| **RL-3**: Never perform USB driver rebinding or wildcard bus writes | All 4 release archives | **PASS** | `AUD-001` | Zero writes to `bind`/`unbind` or wildcard `/sys/bus/usb/devices/*`. |
| **RL-4**: SELinux / permission / mount-timing & AppOps hygiene | `elish_multiapp_volume`, `elish_pogo_usb`, `elish_power_ab` | **PARTIAL** | `AUD-003`, `AUD-006`, `AUD-011` | `post-fs-data.sh` bind-mounts `/data` (`rw`) while keeping `$MODDIR/system/...` (KSU overlay overlap), `chcon --reference` silently fails on toybox, `service.sh` lacks APK SHA-256 gate in `elish_multiapp_volume`, logs lack `chmod 0644`. |
| **RL-4**: Partial-install & uninstall residue completeness | All 3 KernelSU modules | **GAP** | `AUD-002`, `AUD-004`, `AUD-007`, `AUD-012` | Only `elish_pogo_usb` ships `uninstall.sh`; `elish_multiapp_volume` and `elish_power_ab` have NO `uninstall.sh`. Disable-without-uninstall on `elish_pogo_usb` retains `persist.elish.pogo_kb.enable=1`. |
| **RL-4**: Encoding, line-endings & binary cleanliness | Repo files + release archives | **PARTIAL** | `AUD-008`, `AUD-009` | Module zips and committed `main:` text blobs are LF/no-BOM, but `BUILD_VERIFY_REPORT.md:53` has 2 raw NUL bytes and missing `.gitattributes` allows Windows `core.autocrlf=true` checkouts to introduce CRLF in `SHA256SUMS.txt`. |
| **RL-4**: Privacy / PII hygiene & cross-document accuracy | `elish_diag_collector` + all `README.md` / `BUILD_VERIFY_REPORT.md` | **PARTIAL** | `AUD-005`, `AUD-013`, `AUD-014`, `AUD-015` | `elish_diag_collector.zip` leaks raw serials/paths/logs with zero redaction; multiple doc discrepancies found across module READMEs vs scripts/DEX. |

---

## 3. Master Findings Summary Table

| ID | Severity | Artifact & Verified Line Numbers | Redline / Category | Summary |
| :--- | :---: | :--- | :--- | :--- |
| `AUD-001` | **High** (Verified: `GO (manual, one-shot, guarded)`) | `elish_pogo_usb.zip!service.sh:1-76`; `elish_pogo_usb.zip!post-fs-data.sh:1-62`; `elish_power_ab.zip!service.sh:1-87`; `elish_power_ab.zip!toggle_pogo.sh:1-159`; Task 5 kernel/DTBO + live OTG test | RL-3 / OTG VBUS Architecture & Guarded Recovery | `ssusb@a600000` lacks `vbus_dwc3-supply` (`usbpd` owns `PM8150B reg 0x1140`); `boost_current=0` is read-only `reg 0x1150` telemetry (`reg 0x1152` already 3.0 A max); `vbus_disable` (GPIO 74) forbidden; verified manual one-shot `port_type` `sink` (~1.2 s VBUS cut, auto-`[dual]`) + temp `power/control=on`->`auto` recovers HDD |
| `AUD-002` | **High** | `elish_power_ab.zip` (missing `uninstall.sh`); `elish_power_ab.zip!service.sh:4,72,87`; `elish_power_ab.zip!toggle_pogo.sh:6,36,83,96` | RL-2 & RL-4 / Uninstall Residue | Missing `uninstall.sh` leaves persisted `persist.elish.pogo_kb.enable` (risking standby drain regression) and unbounded append-only log |
| `AUD-003` | **High** (**CLOSED / RESOLVED in `v1.3.1`**) | `elish_multiapp_volume.zip!service.sh:28-38,73-85,106-108` -> `elish_multiapp_volume-v1.3.1.zip` | RL-4 / Fail-Closed Gap | Closed in `elish_multiapp_volume v1.3.1`: strict fail-closed pre-grant SHA-256 verification against `b0a4b29e...3341` before `appops set`; `MiSound.apk` unmodified |
| `AUD-004` | **High** | `elish_power_ab.zip!service.sh:61-67`; `elish_pogo_usb.zip!service.sh:53-60`; `elish_pogo_usb.zip!README.md:21-24` | RL-2 & RL-3 / Cross-Module Fail-Closed | `elish_power_ab` yields unconditionally to `elish_pogo_usb` even on mount failure; disabling `elish_pogo_usb` leaves `persist.elish.pogo_kb.enable=1` |
| `AUD-005` | **High** | `elish_diag_collector.zip!collect_elish_diag.ps1:99-109,210-211,251,272-281,299,309,461-490,501`; `main:.github/ISSUE_TEMPLATE/pogo_keyboard_report.md:30-37` | RL-4 / Privacy & PII | Released Windows diagnostic collector captures unredacted device serial, host username path, and raw logs into issue-upload zips |
| `AUD-006` | **Medium** | `elish_multiapp_volume.zip!post-fs-data.sh:36-44,57-71`; `elish_pogo_usb.zip!post-fs-data.sh:26-29,41-50`; `customize.sh` (all 3 modules) | RL-4 / SELinux & Mount Timing | Dual `system/` overlay + `post-fs-data` `rw` bind-mount overlap; `toybox chcon --reference` silent no-op; missing SELinux context arg in `customize.sh` |
| `AUD-007` | **Medium** | `elish_multiapp_volume.zip` (missing `uninstall.sh`); `elish_multiapp_volume.zip!customize.sh:1-29`; `elish_multiapp_volume.zip!service.sh:3,73`; `elish_multiapp_volume.zip!post-fs-data.sh:7` | RL-4 / Uninstall Residue & Co-Install | Missing `uninstall.sh` leaves AppOps grant and logs behind; `customize.sh` lacks co-install check against full ROM built-in v1.3.0 |
| `AUD-008` | **Medium** | `BUILD_VERIFY_REPORT.md:53` (byte offsets 4053–4054) | RL-4 / Encoding Corruption | Two literal NUL bytes (`0x00 0x00`) embedded in Markdown cause `git` to treat `BUILD_VERIFY_REPORT.md` as binary |
| `AUD-009` | **Low** | `SHA256SUMS.txt:1-12` (missing `.gitattributes`) | RL-4 / Checkout EOL & Checksum Paths | Missing `.gitattributes` exposes Windows `core.autocrlf=true` checkouts to CRLF expansion in `SHA256SUMS.txt`; nested cloud-folder paths mismatch flat Release downloads |
| `AUD-010` | **Medium** | `elish_power_ab.zip!service.sh:12-14,24,46,87`; `elish_power_ab.zip!toggle_pogo.sh:60,114,142-146` | RL-4 / Shell Safety & Redirection | Unsafe `. "$CONF"` sourcing (CRLF breaks comparisons), `> /sys/power/mem_sleep 2>&1` redirects stderr into sysfs, `deep-on` mutates config before `pm_keep` check |
| `AUD-011` | **Medium** | `elish_multiapp_volume.zip!service.sh:11-16`; `elish_power_ab.zip!service.sh:17-22`; `elish_pogo_usb.zip!service.sh:5,10-15,25,39`; `elish_pogo_usb.zip!post-fs-data.sh:5,15,19` | RL-4 / Fail-Closed Timing & State Storage | Boot-wait loops fall through on 120s timeout; `elish_pogo_usb` stores `boot_id` trust gate in volatile `/data/local/tmp`; root logs lack `chmod 0644` |
| `AUD-012` | **Low** | `elish_pogo_usb.zip!service.sh:53-66`; `elish_pogo_usb.zip!uninstall.sh:3-4`; `elish_power_ab.zip!service.sh:72-80`; `elish_power_ab.zip!toggle_pogo.sh:83-91` | RL-1 & RL-2 / Daemon Lifecycle | `elish_pogo_usb` starts 2s-polling daemon regardless of keyboard attach state; `kill $PIDS` fallback may trigger init respawn if `stop` failed; `uninstall.sh` has no PID check |
| `AUD-013` | **Low** | `elish_diag_collector.zip!collect_elish_diag.ps1:122-131,238-240,317,366,422-424,443-445` | RL-4 / Diagnostic Collector Quality | Predictable `/data/local/tmp/_elish_*` root paths; `pm_keep_not_loaded` marks report `INVALID`; queries nonexistent `elish.soundfield.applied` key & omits USB/mount probes; `0777`/`0666` zip perms |
| `AUD-014` | **Low** | `elish_multiapp_volume.zip!README.md:11-12`; `elish_pogo_usb.zip!README.md:16`; `elish_power_ab.zip!README.md:8` | RL-4 / Documentation Accuracy | Multiple doc drifts: false "5 retries" claim, 400 ms vs 500/600 ms SoundField delays, nonexistent `real_logs\` path, omitted `pm_keep` gate in `elish_power_ab` README |
| `AUD-015` | **Low** | `elish_multiapp_volume.zip!service.sh:106`; `elish_multiapp_volume.zip!system/product/priv-app/MiSound/MiSound.apk` (`AndroidManifest.xml`, `classes.dex`) | RL-4 / APK Mechanism & Metadata | `ELISH_SOUNDFIELD_RESTORE` action is absent from APK manifest/DEX (works via explicit component `-n` targeting unpermissioned `exported="true"` receiver); APK `versionName` is `16-4.0-4-20260917` (not `v1.3.0`) |
| `AUD-016` | **Info** | `elish_pogo_usb.zip!system/product/etc/device_features/elish.xml:75,298,686,759-760` | RL-3 / XML Hygiene | USB/IIC switch verified exact (+51 B); notes inherited upstream duplicate `support_high_resolution` and stray `$` text node after comment |
| `AUD-017` | **Info** | `README.md:30-35,89-110`; `BUILD_VERIFY_REPORT.md:10-107`; `SHA256SUMS.txt:4-8` | Out-of-Tree Boundary | Full flash-package binaries & `elish_dashuoshu_init.{rc,sh}` reside on external cloud drives and require post-holiday on-device audit |

---

## 4. Detailed Findings Deep-Dive

### `AUD-001` — OTG 5V VBUS Ownership, `authorized` Non-Viability & Verified Guarded Manual Recovery (`GO (manual, one-shot, guarded)`)

- **Severity**: `High` — **Disposition**: **Verified `GO (manual, one-shot, guarded)`** (supersedes earlier unverified `authorized`-hook gap after Task 5 offline kernel/DTBO disassembly and live on-device verification)
- **Exact File Path**:
  - `elish_pogo_usb.zip!service.sh`
  - `elish_pogo_usb.zip!post-fs-data.sh`
  - `elish_power_ab.zip!service.sh`
  - `elish_power_ab.zip!toggle_pogo.sh`
  - Reference investigation: Task 5 D09 `4.19.325` kernel/DTBO disassembly (`OTG_FIX_FEASIBILITY_REPORT.md`) & live on-device OTG tests
- **Exact Line Numbers**: `elish_pogo_usb.zip!service.sh:1-76`, `elish_pogo_usb.zip!post-fs-data.sh:1-62`, `elish_power_ab.zip!service.sh:1-87`, `elish_power_ab.zip!toggle_pogo.sh:1-159`
- **Redline / Category**: Redline 3 — Pogo USB Keyboard Isolation & Fail-Closed OTG/USB Recovery
- **Verified Hardware & Firmware Root Cause (Task 5 + Live Device Verification)**:
  1. **`ssusb@a600000` lacks `vbus_dwc3-supply`; `usbpd` owns physical 5V VBUS**: `elish` DTBO (`fragment@8`, `fragment@15`, `fragment@85`) and AArch64 disassembly of `dwc3_otg_start_host` confirm that `ssusb@a600000` has no `vbus_dwc3-supply`. Physical 5V OTG VBUS (`qcom,smb5-vbus`, `PM8150B` `reg 0x1140` bit 0) is owned exclusively by `usbpd` (`qcom,usb-pdphy@1700`). Consequently, toggling `a600000.ssusb` xHCI root-hub `authorized`, `mode`, or `xhci` resets never invokes `smblib_vbus_regulator_disable` and **cannot power-cycle** a wedged 2.5" HDD USB-SATA bridge.
  2. **`boost_current=0` is read-only telemetry; OTG OCP limit is already at 3.0 A hardware max**: `/sys/class/power_supply/usb/boost_current` (`ENUM[117]`) is read-only cached boost-frequency telemetry (`reg 0x1150`, 600–1200 kHz), **not** an OTG current limit. The actual PM8150B OTG current limit (`reg 0x1152`) is already programmed to its hardware ceiling of **3.0 A** (`3,000,000 uA`) on both Stock Android 13 and HyperOS 4 D09 (`otg-oc-hiccup` and `otg-oc-disable-sw` have `handler=NULL` and `otg-fail` is masked by `debug_mask`, so transient inrush droop/OCP hiccup is silent in `dmesg`).
  3. **`vbus_disable` (GPIO 74) is strictly forbidden (`HARD REJECT`)**: `/sys/class/power_supply/usb/vbus_disable` drives TLMM GPIO 74 (`vbus-disable-gpio`), a connector over-temperature charging cutoff/crowbar FET (`qcom,support-conn-therm`). Kernel `smblib_conn_therm_work` explicitly skips asserting GPIO 74 during OTG on `elish` (`otg_present == 1 && !support_ext_5v_boost`) and disables `reg 0x1140` instead; writing `1` to `vbus_disable` while PM8150B 5V OTG boost is active is strictly forbidden as a hardware short/stress hazard.
  4. **Live On-Device Test Verified (`GO (manual, one-shot, guarded)`)**: Executing a manual, one-shot `echo sink > /sys/class/typec/port0/port_type` cleanly disables CC (`reg 0x1544`), physically cuts 5V VBUS (`reg 0x1140 = 0`) for **~1.2 s**, and automatically restores `[dual]` on kernel `-ETIMEDOUT` (fail-safe; never leaves Type-C wedged and never touches internal Pogo `a800000.ssusb` / `usb1`/`usb2`). Pairing this one-shot VBUS cycle with a temporary `a600000.ssusb/power/control=on` keep-alive (immediately restored to `auto` after enumeration so the ~27.8 mAh/h `deep` standby baseline is preserved) allows 2.5" mechanical HDD spin-up, enumeration, and full read/write. `usbpd0: err(-11) starting host` was observed as a non-fatal timing race during recovery.
- **Evidence**:
  - `elish_pogo_usb.zip!service.sh:52-66` only performs `setprop persist.elish.pogo_kb.enable 1` and `start pogo_kb_daemon`:
    ```sh
    echo "verify_live=PASS"
    setprop persist.elish.pogo_kb.enable 1 2>&1
    ...
    if [ "$PROP_VAL" = "1" ]; then
      start pogo_kb_daemon 2>&1
    ```
  - Static search across all three KernelSU module archives (`elish_multiapp_volume.zip`, `elish_power_ab.zip`, `elish_pogo_usb.zip`) confirms **0 references** to `a600000.ssusb`, `xhci`, `authorized`, `/sys/class/typec`, `/sys/class/power_supply/usb`, or `/proc/mounts` (note: `elish_diag_collector.zip!collect_elish_diag.ps1:91,279` only reads `authorized` / greps `xhci` in `dmesg` read-only), and confirms compliance across all four archives with the prohibition on driver `bind`/`unbind` and wildcard `/sys/bus/usb/devices/*` writes.
  - Isolation of `elish.xml` USB flags IS confirmed in `elish_pogo_usb.zip!system/product/etc/device_features/elish.xml:759-760`:
    ```xml
        <bool name="support_iic_keyboard">false</bool>
        <bool name="support_usb_keyboard">true</bool>
    ```
- **Non-Invasive Remediation Recommendation**:
  1. Keep Pogo USB changes (`a800000.ssusb` / `usb1`/`usb2`) strictly isolated inside `elish_pogo_usb.zip` (never merge into the main IIC ROM until real-device logs prove stability). Do **not** add obsolete `authorized` / `mode` / `xhci` bind-unbind hooks or any `vbus_disable` (GPIO 74) writes.
  2. For 2.5" HDD OTG hot-plug recovery, only permit a **manual, one-shot, user-invoked** `port_type` (`sink` -> ~1.2 s auto-`[dual]`) VBUS power-cycle paired with temporary `a600000.ssusb/power/control=on` (unconditionally restored to `auto` on exit/trap), gated by fail-closed checks (not charging / `usb/online == 0`, Type-C `data_role` == `[host]`, zero mounted `/mnt/media_rw/*` or `/sys/block/sd*` external storage, `sys.boot_completed=1`, zero background daemon/poller).
  3. Continue recommending a **PD-powered / externally powered Type-C hub** for heavy daily 2.5" mechanical HDD use.

---

### `AUD-002` — Missing `uninstall.sh` in `elish_power_ab.zip` Leaves Persistent Property & Unbounded Log Residue

- **Severity**: `High`
- **Exact File Path**:
  - `elish_power_ab.zip` (archive root — absent `uninstall.sh`)
  - `elish_power_ab.zip!service.sh`
  - `elish_power_ab.zip!toggle_pogo.sh`
- **Exact Line Numbers**: `elish_power_ab.zip!service.sh:4,72,87`, `elish_power_ab.zip!toggle_pogo.sh:6,36,83,96`
- **Redline / Category**: Redline 2 (Standby Baseline ~27.8 mAh/h) & Redline 4 (Uninstall Residue)
- **Concrete Trigger Scenario**:
  1. A user on the full ROM (or stock D09) installs `elish_power_ab.zip`, temporarily runs `toggle_pogo.sh persist-on` (which executes `setprop persist.elish.pogo_kb.enable 1` at `toggle_pogo.sh:96`), and later **uninstalls** `elish_power_ab` via KernelSU Manager expecting default power policy to resume. Because `elish_power_ab.zip` has no `uninstall.sh`, `persist.elish.pogo_kb.enable=1` remains permanently stored in `/data/property/persistent_properties`. On every subsequent boot, `pogo_kb_daemon` (2s polling loop) continues running, silently regressing standby power consumption from the ~27.8 mAh/h baseline toward ~52.7 mAh/h.
  2. Over months of reboots, `elish_power_ab.zip!service.sh:87` appends (`>> "$LOG"`) ~25 lines per boot to `/data/local/tmp/elish_power_opt.log` with no truncation, rotation, or uninstall cleanup.
- **Evidence**:
  - Archive inventory of `elish_power_ab.zip`: contains only `config.conf`, `customize.sh`, `module.prop`, `README.md`, `service.sh`, `toggle_pogo.sh` (no `uninstall.sh`).
  - `elish_power_ab.zip!service.sh:4,72,87`:
    ```sh
    LOG="/data/local/tmp/elish_power_opt.log"
    ...
      setprop persist.elish.pogo_kb.enable 0 2>/dev/null
    ...
    } >> "$LOG"
    ```
  - `elish_power_ab.zip!toggle_pogo.sh:36,83,96`:
    ```sh
      echo "[$TS][toggle_pogo] $1" >> "$LOG" 2>/dev/null
    ...
      setprop persist.elish.pogo_kb.enable 0 2>/dev/null
    ...
      setprop persist.elish.pogo_kb.enable 1 2>/dev/null
    ```
- **Non-Invasive Remediation Recommendation**:
  - Add a minimal `uninstall.sh` (`0755`, LF) to `elish_power_ab.zip` in the next module release that removes `/data/local/tmp/elish_power_opt.log` and resets `persist.elish.pogo_kb.enable` cleanly (e.g., to `0` on full ROM where `elish_dashuoshu_init.rc` exists, or clears/documents expected state if `elish_pogo_usb` is not active).
  - Cap `/data/local/tmp/elish_power_opt.log` size (e.g., truncate or keep tail when exceeding 64 KB) before appending.
  - Until updated, include explicit post-uninstall property/log verification in `docs/POST_HOLIDAY_DEVICE_TEST_CHECKLIST.md` (Phases 1 & 6).

---

### `AUD-003` — `elish_multiapp_volume.zip!service.sh` Fails Open on Bind-Mount Failure (CLOSED / RESOLVED in `v1.3.1`)

- **Severity**: `High` — **Status**: **CLOSED / RESOLVED** in `elish_multiapp_volume-v1.3.1.zip` (`SHA256SUMS.txt`: `772a5403351a39ced901a4c1c9ae41c5d8aba8969f9e20f428c0d0d31680c11a`)
- **Exact File Path**: `elish_multiapp_volume.zip!service.sh`
- **Exact Line Numbers**: `elish_multiapp_volume.zip!service.sh:28-38,73-85,106-108`
- **Redline / Category**: Redline 4 — Fail-Closed Branch Completeness & AppOps Integrity
- **Concrete Trigger Scenario**: On a device where `elish_multiapp_volume.zip!post-fs-data.sh:62-68` fails to bind-mount the patched `MiSound.apk` over `/product/priv-app/MiSound` (for example due to `mi_ext` mount-ordering race, KernelSU overlay conflict, or SELinux denial), the unpatched stock `MiSound.apk` remains active at `/product/priv-app/MiSound/MiSound.apk`. When `service.sh` runs after boot, `pm path com.miui.misound` still returns `package:/product/priv-app/MiSound/MiSound.apk` (matching `EXPECTED_PATH`). Because `service.sh` never compares `active_apk_sha256` against `$MODDIR/system/product/priv-app/MiSound/MiSound.apk` (nor checks a `boot_id` from `post-fs-data.sh`), it proceeds to execute `cmd appops set --user 0 com.miui.misound SYSTEM_ALERT_WINDOW allow` on the unpatched stock APK, permanently writes `$MODDIR/.appops_init_u0`, and fires the `ELISH_SOUNDFIELD_RESTORE` broadcast. Even if the bind-mount later succeeds on a subsequent reboot, `.appops_init_u0` already exists while the prior boot silently misconfigured stock MiSound.
- **Evidence**:
  - `elish_multiapp_volume.zip!service.sh:28-38`:
    ```sh
      PM_OUT="$(pm path "$PKG" 2>&1)"
      echo "apk_path=$PM_OUT"
      echo "active_apk_sha256=$(get_sha256 "$TGT_APK")"
    ...
      # Action A: Strict first-time AppOps gate (user 0 only; NEVER overrides user decision)
      if [ "$PM_OUT" != "$EXPECTED_PATH" ]; then
        echo "appops_init=SKIP (path mismatch)"
      elif [ -f "$MARKER" ]; then
    ```
  - Contrast with `elish_pogo_usb.zip!service.sh:26-49`, which explicitly computes both `SRC_SHA` and `TGT_SHA` and aborts (`exit 0`) if `[ "$TGT_SHA" != "$SRC_SHA" ]`.
- **Non-Invasive Remediation Recommendation**:
  - In the next release of `elish_multiapp_volume.zip!service.sh`, compute `SRC_SHA="$(get_sha256 "$MODDIR/system/product/priv-app/MiSound/MiSound.apk")"` and `TGT_SHA="$(get_sha256 "$TGT_APK")"`, and fail closed (`SKIP` both Action A AppOps grant and Action B broadcast) whenever `[ -z "$SRC_SHA" ] || [ "$TGT_SHA" != "$SRC_SHA" ]`.

---

### `AUD-004` — Cross-Module Fail-Open Yield in `elish_power_ab` & Persistent Property Residue When Disabling `elish_pogo_usb`

- **Severity**: `High`
- **Exact File Path**:
  - `elish_power_ab.zip!service.sh`
  - `elish_pogo_usb.zip!service.sh`
  - `elish_pogo_usb.zip!README.md`
- **Exact Line Numbers**: `elish_power_ab.zip!service.sh:61-67`, `elish_pogo_usb.zip!service.sh:39-50,53-60`, `elish_pogo_usb.zip!README.md:21-24`
- **Redline / Category**: Redline 2 (Standby Baseline) & Redline 3 (Pogo Isolation / Fail-Closed)
- **Concrete Trigger Scenario**:
  - **Scenario A (Mount failure + co-install)**: Both `elish_power_ab` and `elish_pogo_usb` are installed. On boot, `elish_pogo_usb`'s `post-fs-data.sh` bind-mount fails (`verify_match=FAIL`). `elish_pogo_usb!service.sh:46-50` correctly fails closed and refuses to start `pogo_kb_daemon`. However, `elish_power_ab!service.sh:61-67` ran 5 seconds earlier and only checked directory existence (`-d $POGO_MOD && ! -f disable && ! -f remove`), so it logged `SKIP_STOP` and left `pogo_kb_daemon` running against stock IIC `elish.xml` (on stock D09 or if `persist.elish.pogo_kb.enable` was previously `1`), draining standby battery without providing USB keyboard support.
  - **Scenario B (Disable without uninstall on full ROM)**: A user on the full ROM (no `elish_power_ab`) tests `elish_pogo_usb`, then clicks **Disable** (not Remove) in KernelSU Manager. KernelSU skips `post-fs-data.sh`, `service.sh`, and `uninstall.sh`. On reboot, `elish.xml` reverts to stock IIC, while `persist.elish.pogo_kb.enable=1` (written at `elish_pogo_usb.zip!service.sh:53`) remains persisted in `/data/property`, keeping `pogo_kb_daemon` active across reboots unless the user executes the manual shell command documented in `elish_pogo_usb.zip!README.md:21-24`.
- **Evidence**:
  - `elish_power_ab.zip!service.sh:61-67`:
    ```sh
      POGO_MOD_ACTIVE=0
      if [ -d "$POGO_MOD" ] && [ ! -f "$POGO_MOD/disable" ] && [ ! -f "$POGO_MOD/remove" ]; then
        POGO_MOD_ACTIVE=1
      fi

      if [ "$POGO_MOD_ACTIVE" = "1" ]; then
        echo "pogo_action=SKIP_STOP (elish_pogo_usb module is active and takes priority)"
    ```
  - `elish_pogo_usb.zip!service.sh:53`:
    ```sh
      setprop persist.elish.pogo_kb.enable 1 2>&1
    ```
  - `elish_pogo_usb.zip!README.md:21-24`:
    ````markdown
    - **在 KernelSU 管理器中仅点击禁用（未卸载）时**：若要立刻恢复停用守护，请执行：
    ```sh
    su -c 'setprop persist.elish.pogo_kb.enable 0; stop pogo_kb_daemon'
    ```
    ````
- **Non-Invasive Remediation Recommendation**:
  - In a future `elish_power_ab` revision, verify that `/product/etc/device_features/elish.xml` actually matches `$POGO_MOD/system/product/etc/device_features/elish.xml` (SHA-256 equality) before setting `POGO_MOD_ACTIVE=1`; otherwise stop `pogo_kb_daemon` fail-closed.
  - In a future `elish_pogo_usb` revision, consider using a non-persistent boot-scoped mechanism (or calling `start pogo_kb_daemon` only when live `elish.xml` matches, avoiding durable `persist.elish.pogo_kb.enable=1` mutation if compatible with `elish_dashuoshu_init.rc`'s trigger design) so disabling the module automatically reverts Pogo on next reboot.

---

### `AUD-005` — Unredacted PII Exposure in `elish_diag_collector.zip` (`collect_elish_diag.ps1`)

- **Severity**: `High`
- **Exact File Path**:
  - `elish_diag_collector.zip!collect_elish_diag.ps1`
  - `main:.github/ISSUE_TEMPLATE/pogo_keyboard_report.md` (replaced on `chore/audit-and-diagnostics`)
- **Exact Line Numbers**: `elish_diag_collector.zip!collect_elish_diag.ps1:99-109,210-211,251,272-281,299,309,461-490,501`; `main:.github/ISSUE_TEMPLATE/pogo_keyboard_report.md:30-37`
- **Redline / Category**: Redline 4 — Privacy & Diagnostic Security Hygiene
- **Concrete Trigger Scenario**: A community tester runs `collect_elish_diag.bat` per `elish_diag_collector.zip!README.txt:12` and uploads the auto-generated `elish_logs_<timestamp>.zip` plus the first 25 lines of `SUMMARY.txt` to a public GitHub Issue. Both `SUMMARY.txt` and the 15 raw logs contain **zero PII redaction**, publicly exposing:
  1. Hardware device serial number (`Serial : $Serial` in `SUMMARY.txt`, plus `androidboot.serialno=` in `12_dmesg.txt` and USB serials);
  2. Host Windows username and full folder path (`OutputDir : $OutDir`, e.g., `C:\Users\<RealName>\Downloads\elish_logs_...`);
  3. Wi-Fi MAC addresses / BSSIDs / SSIDs, IP addresses, installed apps, account/network activity, and notification/process metadata inside unfiltered `03_dumpsys_batterystats_charged.txt`, `12_dmesg.txt`, `13_logcat_filtered.txt`, and `14_logcat_errors_tail.txt`.
- **Evidence**:
  - `elish_diag_collector.zip!collect_elish_diag.ps1:456-468`:
    ```powershell
    $summary = @"
    ============================================================
    Elish HyperOS 4 Real-Device Diagnostic Summary (by DaShuoShu)
    Status        : $status
    Timestamp     : $Timestamp
    Serial        : $Serial
    Boot ID       : $(if ($bootIdValid) { $bootIdVal } else { 'INVALID/MISSING' })
    Root Probe    : $hasRoot (collector_uid=$collectorUid)
    Fatal Count   : $fatalCount
    OutputDir     : $OutDir
    ```
  - `elish_diag_collector.zip!collect_elish_diag.ps1:210-211,275-282` dumps raw `dumpsys batterystats --charged`, `dmesg`, and `logcat -d` directly into `$OUT`, which line `501` zips verbatim (`Compress-Archive`).
  - Note: `BUILD_VERIFY_REPORT.md:71` notes `0 路径泄露` referring to no hardcoded author paths inside the `.ps1` source code itself, NOT runtime PII scrubbing of the tester's own `$OutDir` / `$Serial` in generated logs.
- **Non-Invasive Remediation Recommendation (Closed in `v1.2.0` & `tools/collect_elish_diag.sh`)**:
  - **On-device primary tool**: Use [`tools/collect_elish_diag.sh`](../tools/collect_elish_diag.sh) (read-only POSIX `sh` with mandatory line-by-line PII auto-redaction before writing to disk).
  - **Windows PC tool (`v1.2.0`)**: Upgraded in `elish_diag_collector-v1.2.0.zip` (`SHA256SUMS.txt`: `4f727ecade0e058baa2e2f7dfcb00a758cb479a35b367354c27d6a9ec368108d`), which adds default-ON PII auto-redaction across all 19 `.txt` reports and `SUMMARY.txt` prior to disk save and ZIP compression, plus `18_crash_pstore_dropbox.txt` and interactive Root selection.

---

### `AUD-006` — SELinux Context (`chcon --reference`), Read-Write Bind-Mount & KernelSU Overlay Overlap

- **Severity**: `Medium`
- **Exact File Path**:
  - `elish_multiapp_volume.zip!post-fs-data.sh`
  - `elish_pogo_usb.zip!post-fs-data.sh`
  - `elish_multiapp_volume.zip!customize.sh`
  - `elish_power_ab.zip!customize.sh`
  - `elish_pogo_usb.zip!customize.sh`
- **Exact Line Numbers**: `elish_multiapp_volume.zip!post-fs-data.sh:36-44,57-71`, `elish_pogo_usb.zip!post-fs-data.sh:26-29,41-50`, `elish_multiapp_volume.zip!customize.sh:21-25`, `elish_power_ab.zip!customize.sh:21-24`, `elish_pogo_usb.zip!customize.sh:23-27`
- **Redline / Category**: Redline 4 — SELinux, Permissions & Mount Timing
- **Concrete Trigger Scenario**:
  1. **KernelSU overlay vs `post-fs-data.sh` bind-mount overlap**: Both `elish_multiapp_volume` and `elish_pogo_usb` place payloads inside `$MODDIR/system/product/...` while ALSO manually running `mount --bind` inside `post-fs-data.sh`. Because KernelSU's native `system/` mount stage runs *after* `post-fs-data.sh`, KernelSU attempts to overlay/magic-mount `$MODDIR/system/product/...` onto a `/product` hierarchy that already has an active manual bind-mount from `$MODDIR/system/product/...` (potentially creating duplicate mounts or unexpected shadowing depending on KernelSU's OverlayFS vs Magic Mount mode and `mi_ext` sub-overlay ordering).
  2. **`toybox chcon --reference` silent no-op**: Standard Android `toybox chcon` typically does not support GNU `--reference=`. Because both `post-fs-data.sh` scripts append `2>/dev/null || true`, any unsupported-flag error is silently swallowed, leaving the file unconditionally labeled `u:object_r:system_file:s0`. If `product_file_contexts` requires a distinct product SELinux context on a future ROM rebase, mismatches go unlogged.
  3. **Read-write `/data` mount exposed under read-only `/product`**: Neither `post-fs-data.sh` calls `mount -o bind,remount,ro "$TGT"` after `mount --bind`, leaving `/product/priv-app/MiSound` and `/product/etc/device_features/elish.xml` mounted `rw` (inheriting `/data`'s mount flags) rather than preserving `/product`'s read-only invariant.
  4. **Missing 6th SELinux context argument in `customize.sh`**: All three `customize.sh` scripts invoke 5-argument `set_perm_recursive "$MODPATH" 0 0 0755 0644` without specifying an explicit SELinux context.
- **Evidence**:
  - `elish_multiapp_volume.zip!post-fs-data.sh:40-44,62-68`:
    ```sh
      chcon -R u:object_r:system_file:s0 "$SRC_DIR" 2>&1
      chcon --reference="$TGT_DIR" "$SRC_DIR" 2>/dev/null || true
      if [ -f "$TGT_APK" ]; then
        chcon --reference="$TGT_APK" "$SRC_APK" 2>/dev/null || true
      fi
    ...
        MOUNT_OUT="$(mount --bind "$SRC_DIR" "$TGT_DIR" 2>&1)"
    ```
  - `elish_pogo_usb.zip!post-fs-data.sh:28-29,41`:
    ```sh
      chcon u:object_r:system_file:s0 "$SRC_XML" 2>&1
      chcon --reference="$TGT_XML" "$SRC_XML" 2>/dev/null || true
    ...
        MOUNT_OUT="$(mount --bind "$SRC_XML" "$TGT_XML" 2>&1)"
    ```
  - Note on `MiSound.apk` directory bind-mount safety: Binary inspection of `MiSound.apk` verified all 4 native libraries (`libeqcore.so`, `libmievent.so`, `libmp3lame.so`, `libnative-lib.so`) are stored uncompressed (`STORED`) inside the APK, so masking stock `/product/priv-app/MiSound/oat` via directory bind-mount does not break extracted `lib/` loading.
- **Non-Invasive Remediation Recommendation**:
  - In future module releases: (a) store manual bind-mount payloads outside `$MODDIR/system/` (e.g., `$MODDIR/payload/`) OR set `skip_mount` if solely relying on `post-fs-data.sh` bind-mount to avoid double-mounting with KernelSU's native overlay; (b) extract the target SELinux context explicitly via `ls -Zd "$TGT" | awk '{print $1}'` (validating `u:object_r:*:s0`) instead of silently ignoring `chcon --reference` failures; (c) attempt `mount -o bind,remount,ro "$TGT"` after bind-mounting and log its result.
  - Verify live `mount` table and `ls -laZ` contexts on hardware (Checklist Phases 2 & 3).

---

### `AUD-007` — Missing `uninstall.sh` & Full-ROM Co-Install Guard in `elish_multiapp_volume.zip`

- **Severity**: `Medium`
- **Exact File Path**:
  - `elish_multiapp_volume.zip` (archive root — absent `uninstall.sh`)
  - `elish_multiapp_volume.zip!customize.sh`
  - `elish_multiapp_volume.zip!post-fs-data.sh`
  - `elish_multiapp_volume.zip!service.sh`
  - `elish_multiapp_volume.zip!README.md`
- **Exact Line Numbers**: `elish_multiapp_volume.zip!customize.sh:1-29`, `elish_multiapp_volume.zip!post-fs-data.sh:7`, `elish_multiapp_volume.zip!service.sh:3,73`, `elish_multiapp_volume.zip!README.md:15`
- **Redline / Category**: Redline 4 — Uninstall Residue & Partial/Duplicate Install Safety
- **Concrete Trigger Scenario**:
  1. A user on stock D09 installs `elish_multiapp_volume.zip` (which sets `cmd appops set --user 0 com.miui.misound SYSTEM_ALERT_WINDOW allow` and writes `/data/local/tmp/elish_multiapp_volume*.log`) and later uninstalls the module. Because no `uninstall.sh` exists, both log files remain orphaned and the `SYSTEM_ALERT_WINDOW allow` AppOps entry remains applied to stock `com.miui.misound`.
  2. A user who already flashed the full ROM (which includes identical v1.3.0 `MiSound.apk` + `elish_dashuoshu_init`) accidentally installs `elish_multiapp_volume.zip` despite the warning in `elish_multiapp_volume.zip!README.md:15`. `customize.sh:1-29` does not check whether `/product/etc/init/elish_dashuoshu_init.rc` or the identical v1.3.0 APK SHA-256 is already present; KernelSU installs the redundant module, triggering duplicate overlay mount checks and a duplicate `ELISH_SOUNDFIELD_RESTORE` boot broadcast every boot.
- **Evidence**:
  - Archive inventory of `elish_multiapp_volume.zip`: contains only `customize.sh`, `module.prop`, `post-fs-data.sh`, `README.md`, `service.sh`, `system/product/priv-app/MiSound/MiSound.apk` (no `uninstall.sh`).
  - `elish_multiapp_volume.zip!customize.sh:6-10` only checks `ro.product.device` / `ro.product.vendor.device == elish` (no check for existing v1.3.0 APK or `elish_dashuoshu_init.rc`).
- **Non-Invasive Remediation Recommendation**:
  - Add `uninstall.sh` (`0755`, LF) to clean up `/data/local/tmp/elish_multiapp_volume_mount.log` and `/data/local/tmp/elish_multiapp_volume.log` (and document/optionally reset `SYSTEM_ALERT_WINDOW` to `default` only if reverting to stock non-v1.3.0 MiSound).
  - Add a non-destructive pre-flight warning (or abort with explanation) in `customize.sh` when `/product/etc/init/elish_dashuoshu_init.rc` exists and `/product/priv-app/MiSound/MiSound.apk` already matches SHA-256 `b0a4b29e7c29df5d525a744ec340cf266be5dc87bf9ed72f73db7ce21d9f3341`.

---

### `AUD-008` — Two Raw NUL Bytes Embedded in `BUILD_VERIFY_REPORT.md` (Line 53)

- **Severity**: `Medium`
- **Exact File Path**: `BUILD_VERIFY_REPORT.md`
- **Exact Line Numbers**: `BUILD_VERIFY_REPORT.md:53` (byte offsets `4053`–`4054` / `0x0FD5`–`0x0FD6`)
- **Redline / Category**: Redline 4 — Encoding & Text Integrity Defect
- **Concrete Trigger Scenario**: Any contributor or automated tool running `git diff`, `git show`, `grep`, text editors, or markdown linters against `BUILD_VERIFY_REPORT.md` fails or skips the file because Git and POSIX text tools classify files containing `0x00` bytes as binary.
- **Evidence**:
  - `git log --stat` for initial commit `beedbc3`:
    ```text
    BUILD_VERIFY_REPORT.md | Bin 0 -> 9430 bytes
    ```
  - Byte-level inspection of `BUILD_VERIFY_REPORT.md` at offsets `4053` and `4054`:
    ```text
    NUL at byte offset 4053 (0xfd5): context=b'm_sleep_default=deep\x00\x00`\xe3\x80\x82\n\n| \xe9\x95\x9c\xe5\x83\x8f\xe5\x90\x8d '
    ```
  - Decoded line 53 (with NULs shown visibly):
    ```markdown
    所有 4 枚 Boot Header v3 镜像**仅修改 cmdline 区域（偏移 `0x2C..0x62C`）内偏移 `62..67` 共 6 字节**：`mem_sleep_default=s2idle` → `mem_sleep_default=deep<NUL><NUL>`。
    ```
- **Non-Invasive Remediation Recommendation**:
  - In a dedicated maintenance PR (outside this read-only audit scope), replace the two literal `\x00\x00` bytes on line 53 with escaped literal text `` `mem_sleep_default=deep\0\0` `` (or `` `mem_sleep_default=deep<NUL><NUL>` ``) so `BUILD_VERIFY_REPORT.md` is valid UTF-8 text diffable by Git.

---

### `AUD-009` — Missing `.gitattributes` (`core.autocrlf` Checkout Hazard) & Nested Cloud Paths in `SHA256SUMS.txt`

- **Severity**: `Low`
- **Exact File Path**:
  - `SHA256SUMS.txt` (committed `main:SHA256SUMS.txt` + missing root `.gitattributes`)
- **Exact Line Numbers**: `SHA256SUMS.txt:1-12` (especially lines `9-12`)
- **Redline / Category**: Redline 4 — Line Endings & Checksum Verification Usability
- **Concrete Trigger Scenario**:
  1. **Nested cloud-pack paths mismatch flat GitHub Release downloads**: `SHA256SUMS.txt:9-12` records nested cloud-share paths (`02_独立KernelSU模块/elish_power_ab.zip`, `03_通用取证工具/elish_diag_collector.zip`). A user downloading the flat `.zip` files and `SHA256SUMS.txt` from GitHub Release `v1.0.0` and running `sha256sum -c SHA256SUMS.txt` gets `No such file or directory` unless they recreate those Chinese subdirectory names or match hashes by basename.
  2. **Windows `core.autocrlf=true` working-tree hazard (missing `.gitattributes`)**: Although the committed git blob `main:SHA256SUMS.txt` is strictly LF (`1,195` B, SHA-256 `c3fd1ac6...`, byte-identical to the GitHub Release `v1.0.0` asset), the repository has no `.gitattributes`. On Windows machines with Git's default `core.autocrlf=true`, `git checkout` converts `SHA256SUMS.txt` in the local working tree to CRLF (`1,207` B); copying that checked-out file directly to WSL/Linux/Android breaks `sha256sum -c` with trailing `\r` filename errors.
- **Evidence**:
  - `git ls-files --eol` confirms `i/lf w/crlf` for `SHA256SUMS.txt` and `README.md` in a Windows `core.autocrlf=true` checkout.
  - Committed `main:SHA256SUMS.txt` and Release `v1.0.0` `SHA256SUMS.txt` are both `1,195` B, `0 CRLF / 12 LF-only`, SHA-256 `c3fd1ac6be9f27ccb9e76c791a3e0fea6bd33d6c9c329e1e765f0c5e11bb1d4b`.
  - `SHA256SUMS.txt:9-12`:
    ```text
    668f7a26912e3796eee18886984c88c9f278726f9b646a02b3f9e41983313266  02_独立KernelSU模块/elish_multiapp_volume.zip
    ebd5580d61230f2d9f6b8eb66bf27aa08fcc670d3ed100c6c5c9447d871d9d67  02_独立KernelSU模块/elish_power_ab.zip
    4be4864a277f685f51031d1b827facaf2e1cc984b926c237ba3319984682da28  02_独立KernelSU模块/elish_pogo_usb.zip
    2ac38b852c7e4cfd2911e762f0a1d6ac4def45367fa13680c2d839bdc2574817  03_通用取证工具/elish_diag_collector.zip
    ```
- **Non-Invasive Remediation Recommendation**:
  - Add a `.gitattributes` in a future maintenance commit enforcing `eol=lf` for `*.md`, `*.sh`, `*.yml`, `*.xml`, and `SHA256SUMS.txt` (with `*.bat` / `*.ps1` explicitly `eol=crlf` if ever committed), and publish a flat-filename `SHA256SUMS_release.txt` (or document basename verification, as included in `docs/POST_HOLIDAY_DEVICE_TEST_CHECKLIST.md` Phase 0).

---

### `AUD-010` — `elish_power_ab` Shell Sourcing, Sysfs Stderr Redirection Bug & Premature `config.conf` Mutation

- **Severity**: `Medium`
- **Exact File Path**:
  - `elish_power_ab.zip!service.sh`
  - `elish_power_ab.zip!toggle_pogo.sh`
- **Exact Line Numbers**: `elish_power_ab.zip!service.sh:12-14,24,46,87`, `elish_power_ab.zip!toggle_pogo.sh:60,114,142-146`
- **Redline / Category**: Redline 4 — Fail-Closed Config Handling & Shell Redirection Correctness
- **Concrete Trigger Scenario**:
  1. **CRLF config breaks power policy silently**: A user edits `/data/adb/modules/elish_power_ab/config.conf` on Windows (introducing `\r\n`) and pushes it back to the tablet. Because `service.sh:13` executes `. "$CONF"` directly (also executing any shell metacharacters in the file), `ENABLE_DEEP_SLEEP` becomes `"1\r"` and `DISABLE_POGO_DAEMON` becomes `"1\r"`. At `service.sh:41` (`[ "$ENABLE_DEEP_SLEEP" = "1" ]`) and `service.sh:68` (`[ "$DISABLE_POGO_DAEMON" = "1" ]`), both comparisons evaluate **FALSE** — silently disabling deep sleep (`DISABLED_BY_CONFIG`) and leaving `pogo_kb_daemon` running (`KEEP_ENABLED`)!
  2. **Broken sysfs stderr redirection**: Both `service.sh:46` (`echo deep > /sys/power/mem_sleep 2>&1`) and `toggle_pogo.sh:114` (`echo "$TARGET" > /sys/power/mem_sleep 2>&1`) redirect fd 2 (`stderr`) **into `/sys/power/mem_sleep`** (because `> file 2>&1` dup2s fd 2 onto the already-redirected fd 1!), instead of logging stderr to `$LOG`. Additionally, the outer logging block in `service.sh:24-87` uses `} >> "$LOG"` without `2>&1`, dropping stderr from commands inside the block.
  3. **Premature config persistence on `deep-on` failure**: `toggle_pogo.sh:142-146` persists `ENABLE_DEEP_SLEEP=1` to `config.conf` *before* `do_deep_set deep` checks whether `pm_keep` is loaded; if `pm_keep` is missing, `toggle_pogo.sh` fails (`rc=1`) while having already mutated `config.conf`.
- **Evidence**:
  - `elish_power_ab.zip!service.sh:12-14,46,87`:
    ```sh
    if [ -f "$CONF" ]; then
      . "$CONF"
    fi
    ...
            echo deep > /sys/power/mem_sleep 2>&1
    ...
    } >> "$LOG"
    ```
  - `elish_power_ab.zip!toggle_pogo.sh:60,114,142-146`:
    ```sh
      [ -f "$CONF" ] && . "$CONF"
    ...
        echo "$TARGET" > /sys/power/mem_sleep 2>&1
    ...
      deep-on)
        set_conf_key ENABLE_DEEP_SLEEP 1
        log_msg "Updated config.conf: ENABLE_DEEP_SLEEP=1"
        do_deep_set deep
        ;;
    ```
- **Non-Invasive Remediation Recommendation**:
  - Parse `ENABLE_DEEP_SLEEP` and `DISABLE_POGO_DAEMON` with `sed`/`tr -d '\r'` and strict `case` validation (`0|1`) rather than `. "$CONF"`.
  - Replace `echo deep > /sys/power/mem_sleep 2>&1` with `ERR="$( (printf '%s\n' deep > /sys/power/mem_sleep) 2>&1 )"` and add `2>&1` to `} >> "$LOG" 2>&1`.
  - In `toggle_pogo.sh` `deep-on`, run `do_deep_set deep` (or pre-check `pm_keep`) *before* calling `set_conf_key ENABLE_DEEP_SLEEP 1`.

---

### `AUD-011` — Boot-Timeout Fallthrough, Volatile `/data/local/tmp` Trust Gate & Log Readability (`umask`)

- **Severity**: `Medium`
- **Exact File Path**:
  - `elish_multiapp_volume.zip!service.sh`
  - `elish_power_ab.zip!service.sh`
  - `elish_pogo_usb.zip!post-fs-data.sh`
  - `elish_pogo_usb.zip!service.sh`
- **Exact Line Numbers**: `elish_multiapp_volume.zip!service.sh:11-16,110`, `elish_power_ab.zip!service.sh:17-22,87`, `elish_pogo_usb.zip!post-fs-data.sh:5,15,19,62`, `elish_pogo_usb.zip!service.sh:5,10-15,25,39-44,76`
- **Redline / Category**: Redline 4 — Fail-Closed Timing & State File Placement
- **Concrete Trigger Scenario**:
  1. **120s boot-timeout fallthrough**: After a clean flash or ART dexopt rebuild taking >120 seconds, all three `service.sh` boot loops exit with `sys.boot_completed` still empty/`0` and proceed directly into `am broadcast`, `cmd appops`, `setprop`, and `start pogo_kb_daemon` before system services stabilize.
  2. **Volatile `/data/local/tmp` state gate in `elish_pogo_usb`**: `elish_pogo_usb.zip!post-fs-data.sh:5,19` records `boot_id=$BOOT_ID` in `/data/local/tmp/elish_pogo_usb_mount.log`, which `service.sh:5,25,39` treats as a hard trust gate (`verify_boot_id=FAIL` aborts keyboard enable). Because `/data/local/tmp` is world-writable by `shell` (UID 2000) and routinely purged by cleanup tools (the exact hazard `elish_multiapp_volume.zip!service.sh:7` warns about when placing `.appops_init_u0` inside `$MODDIR`), clearing `/data/local/tmp` during the 20s settle window causes Pogo initialization to fail closed erroneously (or allows UID 2000 to forge/corrupt the log file).
  3. **Uncontrolled log permissions**: None of the module scripts call `chmod 0644` on `/data/local/tmp/elish_*.log`. If root's `umask` during `post-fs-data`/`service` is `0077` or `0027`, non-root `adb shell cat /data/local/tmp/elish_multiapp_volume.log` (instructed in `elish_multiapp_volume.zip!README.md:19-20`) fails with `Permission denied`.
- **Evidence**:
  - `elish_pogo_usb.zip!service.sh:5,10-15,25,39`:
    ```sh
    MOUNT_LOG="/data/local/tmp/elish_pogo_usb_mount.log"
    ...
    while [ "$(getprop sys.boot_completed)" != "1" ] && [ "$i" -lt 60 ]; do
      sleep 2
      i=$((i + 1))
    done
    sleep 20
    ...
    [ -f "$MOUNT_LOG" ] && LOG_BOOT_ID="$(sed -n 's/^boot_id=//p' "$MOUNT_LOG" | head -n 1)"
    ...
      if [ -z "$CUR_BOOT_ID" ] || [ "$LOG_BOOT_ID" != "$CUR_BOOT_ID" ]; then
    ```
  - Compare `elish_multiapp_volume.zip!service.sh:7-8`:
    ```sh
    # Persistent marker inside module dir so clearing /data/local/tmp never resets user choice
    MARKER="$MODDIR/.appops_init_u0"
    ```
- **Non-Invasive Remediation Recommendation**:
  - In future module updates: (a) check `[ "$(getprop sys.boot_completed)" = "1" ]` after the wait loop and abort cleanly with a clear timeout log if unmet; (b) store `elish_pogo_usb`'s `boot_id` state marker inside root-only `$MODDIR/.last_mount_boot_id` (mode `0600`) while keeping human-readable logs in `/data/local/tmp`; (c) set `chmod 0644 "$LOG" 2>/dev/null` after writing diagnostic logs.

---

### `AUD-012` — `pogo_kb_daemon` Unconditional Beta Startup, `kill` Fallback Respawn Edge Case & `uninstall.sh` PID Check

- **Severity**: `Low`
- **Exact File Path**:
  - `elish_pogo_usb.zip!service.sh`
  - `elish_pogo_usb.zip!uninstall.sh`
  - `elish_power_ab.zip!service.sh`
  - `elish_power_ab.zip!toggle_pogo.sh`
- **Exact Line Numbers**: `elish_pogo_usb.zip!service.sh:53-66`, `elish_pogo_usb.zip!uninstall.sh:3-4`, `elish_power_ab.zip!service.sh:72-80`, `elish_power_ab.zip!toggle_pogo.sh:83-91`
- **Redline / Category**: Redline 1 & Redline 2 — `pogo_kb_daemon` Lifecycle
- **Concrete Trigger Scenario**:
  1. When `elish_pogo_usb` is installed, `service.sh:53-60` starts `pogo_kb_daemon` unconditionally on boot even if no magnetic keyboard is docked (`xiaomi_keyboard_conn_status` is not consulted), activating the upstream vendor 2s polling loop continuously (acceptable for opt-in Beta keyboard testing, but increases standby drain when keyboard is detached).
  2. In `elish_power_ab.zip!service.sh:73-79` and `toggle_pogo.sh:84-90`, if `stop pogo_kb_daemon` fails (e.g., SELinux/property issue) and the script falls back to `kill $PIDS`, `init` will immediately respawn a non-`oneshot` vendor service unless `init` received the `stop` state transition.
  3. `elish_pogo_usb.zip!uninstall.sh:3-4` calls `setprop persist.elish.pogo_kb.enable 0` and `stop pogo_kb_daemon` without verifying `pidof` or `init.svc.pogo_kb_daemon`, and in KernelSU `uninstall.sh` only executes upon the *next* reboot rather than immediately when tapped in the Manager UI.
- **Evidence**:
  - `elish_power_ab.zip!service.sh:72-80`:
    ```sh
      setprop persist.elish.pogo_kb.enable 0 2>/dev/null
      stop pogo_kb_daemon 2>/dev/null
      sleep 1
      PIDS="$(pidof pogo_kb_daemon 2>/dev/null)"
      if [ -n "$PIDS" ]; then
        kill $PIDS 2>/dev/null
        sleep 1
      fi
    ```
  - `elish_pogo_usb.zip!uninstall.sh:1-5`:
    ```sh
    #!/system/bin/sh
    # Reset Pogo daemon state cleanly when uninstalling elish_pogo_usb
    setprop persist.elish.pogo_kb.enable 0 2>/dev/null
    stop pogo_kb_daemon 2>/dev/null
    rm -f /data/local/tmp/elish_pogo_usb_mount.log /data/local/tmp/elish_pogo_usb.log 2>/dev/null
    ```
- **Non-Invasive Remediation Recommendation**:
  - Log `stop` exit code and `init.svc.pogo_kb_daemon` before any fallback `kill` in `elish_power_ab`.
  - Document clearly in `elish_pogo_usb` Beta guidance that reboot is required after clicking Remove in KernelSU Manager for `uninstall.sh` and `elish.xml` unmount to take effect, and measure docked vs undocked standby drain during post-holiday testing (Checklist Phase 2).

---

### `AUD-013` — `elish_diag_collector.zip` Root Temp-Path Hygiene, `INVALID` Misclassification & Stale Probes

- **Severity**: `Low`
- **Exact File Path**: `elish_diag_collector.zip!collect_elish_diag.ps1` (plus zip archive metadata)
- **Exact Line Numbers**: `elish_diag_collector.zip!collect_elish_diag.ps1:122-131,238-240,317,366,422-424,443-445`
- **Redline / Category**: Redline 4 — Diagnostic Tool Reliability & Hygiene
- **Concrete Trigger Scenario**:
  1. **Predictable root execution path**: Lines `122-123,128-130,317,366` push and execute `/data/local/tmp/_elish_collect.sh` and `rm -rf /data/local/tmp/_elish_diag_out` as `uid=0` inside shell-writable `/data/local/tmp` rather than using `mktemp -d`.
  2. **Broken-device captures labeled `INVALID`**: Lines `422-424,443-445` add `pm_keep_not_loaded` into `$fatalCount`, forcing `Status: INVALID` (exit code 4) on a device where `pm_keep_c29.ko` genuinely failed to load — conflating a *healthy diagnostic capture of a device defect* with a *broken capture*.
  3. **Nonexistent / missing probes**: Line `238` queries `elish.soundfield.applied` (not present anywhere in `MiSound.apk!classes.dex`), while omitting 4 real `MiSound.apk` keys (`amp_label`, `amp_map`, `amp_mode`, `gains`), `/sys/devices/platform/soc/a600000.ssusb/*`, `/sys/class/typec/*`, `/sys/class/power_supply/usb/*`, and `mount | grep -E 'MiSound|elish\.xml'`.
  4. **Archive permissions**: Zip external attributes are `0100777` (`collect_elish_diag.bat`) and `0100666` (`collect_elish_diag.ps1`, `README.txt`) — world-writable if extracted on POSIX systems.
- **Evidence**:
  - `elish_diag_collector.zip!collect_elish_diag.ps1:238-240`:
    ```sh
      for k in eq_preset eq_bands loudness loudness_gain bass_boost bass_level reverb reverb_preset volume dap_result applied; do
        echo "global elish.soundfield.$k=$(settings get global elish.soundfield.$k 2>&1)"
      done
    ```
  - `elish_diag_collector.zip!collect_elish_diag.ps1:422-424,443-445`:
    ```powershell
    if (-not $pmKeepValid) {
        $issues += "pm_keep_not_loaded"
    }
    ...
    $fatalCount = ($issues | Where-Object { $_ -match '^(...|pm_keep_not_loaded|...)' }).Count
    if ($fatalCount -gt 0 -or $missing.Count -ge 5) {
        $status = "INVALID"
    ```
- **Non-Invasive Remediation Recommendation**:
  - Use `tools/collect_elish_diag.sh` for comprehensive, PII-redacted, read-only diagnostics (which captures all 14 verified `elish.soundfield.*` keys without querying nonexistent `applied`, plus `a600000.ssusb`, `typec`, `power_supply/usb`, and `mount` state without creating temp scripts).
  - In a future `elish_diag_collector.zip` revision, separate *collection integrity status* from *device health warnings* (so `pm_keep_not_loaded` emits `HEALTH_WARN` while keeping capture `Status: VALID`), use `mktemp`, and normalize zip permissions to `0755`/`0644`.

---

### `AUD-014` — Cross-Document Accuracy Discrepancies Across Module READMEs vs Actual Scripts & DEX

- **Severity**: `Low`
- **Exact File Path**:
  - `elish_multiapp_volume.zip!README.md` vs `elish_multiapp_volume.zip!service.sh` & `MiSound.apk!classes.dex`
  - `elish_pogo_usb.zip!README.md` vs `elish_diag_collector.zip!collect_elish_diag.ps1`
  - `elish_power_ab.zip!README.md` vs `elish_power_ab.zip!service.sh`
- **Exact Line Numbers**: `elish_multiapp_volume.zip!README.md:11-12`, `elish_multiapp_volume.zip!service.sh:11-16,34-103`, `elish_pogo_usb.zip!README.md:16`, `elish_diag_collector.zip!collect_elish_diag.ps1:105-107`, `elish_power_ab.zip!README.md:8`, `elish_power_ab.zip!service.sh:37-43`
- **Redline / Category**: Redline 4 — Documentation Accuracy
- **Concrete Trigger Scenario**: Maintainers or testers relying on module READMEs expect behaviors or file paths that do not exist in `v1.0.0`, causing confusion during triage or device testing:
  1. `elish_multiapp_volume.zip!README.md:12` states `service.sh` retries `SYSTEM_ALERT_WINDOW` grant **"up to 5 times"** (`开机最多重试 5 次授予 SYSTEM_ALERT_WINDOW`), whereas actual `service.sh:34-103` performs **one single fail-closed pass** gated by `.appops_init_u0` (after polling `sys.boot_completed` up to 60×2s).
  2. `elish_multiapp_volume.zip!README.md:11` states `400 ms` debounce for both media playback edge and output-device changes, whereas `MiSound.apk!classes.dex` (`SoundFieldRestore`) actually uses `400 ms` (`onPlaybackChanged`, `requestCheck`), `500 ms` (`onDevicesChanged`), and `600 ms` (`init` -> `app_init`), with `2000 ms` cooldown in `runCheck`.
  3. `elish_pogo_usb.zip!README.md:16` instructs testers to submit `real_logs\<时间戳>\`, whereas `collect_elish_diag.ps1:105-107` actually writes `elish_logs_<时间戳>\` and `elish_logs_<时间戳>.zip`.
  4. `elish_power_ab.zip!README.md:8` states `ENABLE_DEEP_SLEEP=1` writes `deep` once `deep` is available, omitting the mandatory `pm_keep` (`/proc/modules`) load gate enforced in `service.sh:37-43` (accurately documented in root `README.md:71,125`).
- **Evidence**:
  - `elish_multiapp_volume.zip!README.md:12`:
    ```markdown
    4. **绕过 `mi_ext` 子 overlay**：`post-fs-data.sh` 目录级 `mount --bind` 覆盖 `/product/priv-app/MiSound`，`service.sh` 开机最多重试 5 次授予 `SYSTEM_ALERT_WINDOW` 并发送一次 `ELISH_SOUNDFIELD_RESTORE` 唤醒广播。
    ```
  - `elish_pogo_usb.zip!README.md:16`:
    ```markdown
    3. 电脑端双击运行 `collect_elish_diag.bat`，反馈生成的 `real_logs\<时间戳>\`；
    ```
  - `elish_power_ab.zip!README.md:8`:
    ```markdown
    - `ENABLE_DEEP_SLEEP=1`：开机完成延迟 15 秒后，确认 `deep` 可用即写入 `/sys/power/mem_sleep`；
    ```
- **Non-Invasive Remediation Recommendation**:
  - Align all three module `README.md` files with actual script/DEX implementation on the next module release (`v1.0.1` / `v1.3.1`).

---

### `AUD-015` — Undocumented `ELISH_SOUNDFIELD_RESTORE` Explicit-Component Mechanism, Exported Receiver & APK Version Metadata

- **Severity**: `Low`
- **Exact File Path**:
  - `elish_multiapp_volume.zip!service.sh`
  - `elish_multiapp_volume.zip!system/product/priv-app/MiSound/MiSound.apk` (`AndroidManifest.xml`, `classes.dex`, `META-INF/ELISHVOL.RSA`)
  - `elish_multiapp_volume.zip!module.prop`
- **Exact Line Numbers**: `elish_multiapp_volume.zip!service.sh:106`, `elish_multiapp_volume.zip!module.prop:3-4` (plus binary DEX/AXML inspection)
- **Redline / Category**: Redline 4 — MiSound Security & Maintainability
- **Concrete Trigger Scenario**:
  1. **Fragile implicit-vs-explicit broadcast contract**: `elish_multiapp_volume.zip!service.sh:106` sends `-a com.miui.misound.action.ELISH_SOUNDFIELD_RESTORE` with explicit component `-n com.miui.misound/.soundid.receiver.BTChangeStaticBroadCastReceiver`. Binary inspection proves `ELISH_SOUNDFIELD_RESTORE` appears **nowhere** in `AndroidManifest.xml` or `classes.dex`. It functions solely because `BTChangeStaticBroadCastReceiver` is `exported="true"` (`directBootAware="true"`) and its patched `onReceive(Context, Intent)` delegates to `onReceiveOrig()` then unconditionally calls `SoundFieldRestore.requestCheck(ctx, "receiver")`. If a future maintainer sends an implicit broadcast without `-n`, delivery silently fails.
  2. **Unpermissioned exported receiver**: Because `BTChangeStaticBroadCastReceiver` has `exported="true"` and no `android:permission`, any local app can wake `com.miui.misound` and trigger `SoundFieldRestore.requestCheck` (low impact; bounded by `COOLDOWN_MS=2000` and idempotent restore logic).
  3. **APK manifest `versionName` vs module version**: `AndroidManifest.xml` reports `versionCode=260917`, `versionName="16-4.0-4-20260917"`, `minSdkVersion=33`, `targetSdkVersion=36` (inherited from upstream base), signed with self-signed `META-INF/ELISHVOL.RSA` (`CN=ElishVolFix, OU=LocalPatch, O=Elish`). Testers inspecting `dumpsys package com.miui.misound` will NOT see `v1.3.0` (`v1.3.0` exists only in `module.prop:3` and docs); authentic verification requires checking APK SHA-256 `b0a4b29e...341`.
- **Evidence**:
  - `elish_multiapp_volume.zip!service.sh:106`:
    ```sh
      BC_OUT="$(am broadcast -n com.miui.misound/.soundid.receiver.BTChangeStaticBroadCastReceiver -a com.miui.misound.action.ELISH_SOUNDFIELD_RESTORE 2>&1)"
    ```
  - `MiSound.apk!classes.dex` (`BTChangeStaticBroadCastReceiver.onReceive`, `code_off=0x6384c0`):
    ```text
    invoke: Lcom/miui/misound/soundid/receiver/BTChangeStaticBroadCastReceiver;->onReceiveOrig(Landroid/content/Context;Landroid/content/Intent;)V
    const-string: 'receiver'
    invoke: Lcom/miui/misound/view/SoundFieldRestore;->requestCheck(Landroid/content/Context;Ljava/lang/String;)V
    ```
- **Non-Invasive Remediation Recommendation**:
  - Document in `elish_multiapp_volume` developer notes that `-n com.miui.misound/.soundid.receiver.BTChangeStaticBroadCastReceiver` is mandatory for wakeup delivery, and note `versionName=16-4.0-4-20260917` vs SHA-256 verification in `docs/POST_HOLIDAY_DEVICE_TEST_CHECKLIST.md` (Phase 3).

---

### `AUD-016` — `elish.xml` USB/IIC Flag Switch Confirmed; Inherited Upstream XML Quirks Noted

- **Severity**: `Info`
- **Exact File Path**: `elish_pogo_usb.zip!system/product/etc/device_features/elish.xml`
- **Exact Line Numbers**: `elish.xml:75,298,686,759-760`
- **Redline / Category**: Redline 3 — Device Feature Configuration Integrity
- **Concrete Trigger Scenario**: Well-formedness check (`xml.etree.ElementTree.fromstring`) passes cleanly, and the byte delta vs stock (`37,608 - 37,557 = +51` B, cf. `BUILD_VERIFY_REPORT.md:23`) matches `true`->`false` (`+1` B) on line 759 plus the inserted 50-byte line `<bool name="support_usb_keyboard">true</bool>\n` on line 760. Two inherited upstream anomalies are present (not introduced by this patch): duplicate `<bool name="support_high_resolution">true</bool>` at lines `75` and `298`, and a stray `$` character after the XML comment at line `686`.
- **Evidence**:
  - `elish_pogo_usb.zip!system/product/etc/device_features/elish.xml:75,298,686,759-760`:
    ```xml
    L 75:     <bool name="support_high_resolution">true</bool>
    L298:     <bool name="support_high_resolution">true</bool>
    L686:     <!--whether the device supports smart cover with small window-->$
    L759:     <bool name="support_iic_keyboard">false</bool>
    L760:     <bool name="support_usb_keyboard">true</bool>
    ```
- **Non-Invasive Remediation Recommendation**:
  - No immediate action needed (preserving minimal diff against upstream `elish.xml` is desirable); verify full `diff -u` against stock `/product/etc/device_features/elish.xml` on-device (Checklist Phase 2).

---

### `AUD-017` — Out-of-Tree Full Flash-Package Boundary (`UNVERIFIED-OUT-OF-TREE`)

- **Severity**: `Info`
- **Exact File Path**: `README.md:30-35,89-110`; `BUILD_VERIFY_REPORT.md:10-107`; `SHA256SUMS.txt:4-8`
- **Exact Line Numbers**: `README.md:30-35,89-90,100-110`, `BUILD_VERIFY_REPORT.md:14-24,30-47,53-60,77-107`, `SHA256SUMS.txt:4-8`
- **Redline / Category**: Audit Scope Boundary
- **Concrete Trigger Scenario**: Because `product_a/etc/init/elish_dashuoshu_init.rc` & `.sh`, `boot*.img`, and `super.img` (`vendor_a`/`pm_keep_c29.ko`, `product_a`) are hosted only on external cloud drives and excluded from git and GitHub Releases, static offline auditing cannot directly inspect their bytecode or script text (e.g., whether `elish_dashuoshu_init.sh` shares `AUD-003`'s missing SHA-256 check or `AUD-011`'s boot-timeout fallthrough, or how `elish_dashuoshu_init.rc` interacts with `persist.elish.pogo_kb.enable=1` after disabling `elish_pogo_usb`).
- **Evidence**:
  - `README.md:30-35` links only Google Drive, OneDrive, Baidu Pan, and Quark for `01_完整线刷包`.
  - `BUILD_VERIFY_REPORT.md:24` attests `etc/init/elish_dashuoshu_init.rc` / `.sh` permissions (`0644`/`0755`, `u:object_r:system_file:s0`, LF no BOM), and lines `46,53-60` attest `vendor_a` byte-identity and 6-byte `boot*.img` cmdline patching.
- **Non-Invasive Remediation Recommendation**:
  - Execute Phase 5 of `docs/POST_HOLIDAY_DEVICE_TEST_CHECKLIST.md` directly on the flashed tablet to read and audit `/product/etc/init/elish_dashuoshu_init.{rc,sh}`, `/proc/cmdline`, and `vendor_a`/`pm_keep_c29.ko`, and consider committing source copies of `elish_dashuoshu_init.rc` & `.sh` to the git repository in a future release for transparent public review.

---

## 5. Binary Verification Notes (`MiSound.apk` v1.3.0)

Direct binary parsing of `elish_multiapp_volume.zip!system/product/priv-app/MiSound/MiSound.apk` (`20,519,781` B, SHA-256 `b0a4b29e7c29df5d525a744ec340cf266be5dc87bf9ed72f73db7ce21d9f3341`) confirmed all claimed functional fixes in `README.md:86-90`:

1. **Overlay fallback (`ElishVolFix`)**: `classes.dex` contains log markers `INTERNAL_SYSTEM_WINDOW granted -> keep TYPE_VOLUME_OVERLAY(2020)` and `fallback TYPE_VOLUME_OVERLAY(2020) -> TYPE_APPLICATION_OVERLAY(2038)`.
2. **Vertical slider fix (`Lo/g`)**: Class `Lo/g;` confirmed `extends Landroid/widget/SeekBar;` with `onDraw(Canvas)` and `onTouchEvent(MotionEvent)`, while `Lcom/miui/misound/view/VerticalSeekBar;` remains intact for the 20-band EQ panel.
3. **Zero-polling `SoundFieldRestore`**: `Lcom/miui/misound/view/SoundFieldRestore;` registers `AudioManager.registerAudioPlaybackCallback` (`PlaybackCb`, 400 ms) and `AudioManager.registerAudioDeviceCallback` (`DeviceCb`, 500 ms) on `HandlerThread("ElishSoundRestore", 10)`, schedules initial restore at 600 ms only if `SoundFieldEngine.hasSavedConfig()` returns true, enforces 2000 ms cooldown via `SystemClock.elapsedRealtime()`, and delegates idempotent EQ writes to `DapEqBridge.applyIfNeeded([I)`.
4. **Actual `elish.soundfield.*` Settings Keys in DEX (14 keys)**: `amp_label`, `amp_map`, `amp_mode`, `bass_boost`, `bass_level`, `dap_result`, `eq_bands`, `eq_preset`, `gains`, `loudness`, `loudness_gain`, `reverb`, `reverb_preset`, `volume`.

---

## 6. Addendum: Task 4 Full-Partition Audit & On-Device Verification (`v1.2.1`, 2026-12-27)

- **Scope**: Cross-checked extracted ROM partitions against live read-only on-device probes on `elish` running HyperOS 4 (D09) with `elish_power_ab v1.0.1`.
- **Verified On-Device State**:
  - `xiaomi_keyboard_conn_status=0` (no magnetic keyboard docked).
  - Internal Pogo USB controller `a800000.ssusb`: `power/control=auto`, `runtime_status=suspended` (no wake-lock or standby regression).
  - Zero lingering `ampguard`, `pogo_kb`, or `kb_supervisor` background processes.
  - Sleep policy confirmed `mem_sleep=s2idle [deep]` with `pm_keep_c29.ko` loaded.
  - Bluetooth audio listening check normal.
- **Disposition**:
  - `kb_supervisor` and `MiSound` global DAP downgraded to **Monitor**; `vendor_a`, `pm_keep_c29.ko`, and `MiSound.apk` Smali remain completely untouched.
  - `AUD-001` (`GO - manual, one-shot, guarded` via `elish_otg_hdd_recover-v1.0.0-beta.zip`), `AUD-003` (**CLOSED** via `elish_multiapp_volume-v1.3.1.zip`), and `AUD-005` (**CLOSED** via `elish_diag_collector-v1.2.0.zip`) are aligned across all repository documentation and checksums.
