# `elish刷机工具.exe` & Legacy Flash Scripts — Forensic Audit Report

- **Audit Target**: `elish_os4_D09_大硕鼠_v1.1_完整线刷包.7z` (`完整线刷包\elish刷机工具.exe` + `完整线刷包\资料与清单\*`)
- **Audit Method**: 100% read-only static inspection using Python 3 stdlib PE + Go 1.20+ `.gopclntab` parser, WSL `objdump -d` disassembly, embedded WebView2 HTML extraction, and PowerShell script / JSON manifest analysis. **`elish刷机工具.exe` was never executed**, and zero large partition `.img` files were extracted.
- **Target Device**: Xiaomi Pad 5 Pro Wi-Fi (`elish` / `M2105K81AC`, A/B partitioned, non-GKI kernel `4.19.325`).

---

## 1. Root Cause Analysis of Legacy Defects

### Defect 1: Slot-B AVB Mismatch Bug (Why Slot-B Devices Fail to Boot)

Two distinct root causes were confirmed across the legacy flash suite:

1. **Unslotted `vbmeta` / `vbmeta_system` in `资料与清单\disable_vbmeta.ps1` (`DISABLE_VBMETA.bat`)**:
   - Lines `285–320` execute:
     ```powershell
     fastboot flash vbmeta images\vbmeta_disabled.img
     fastboot flash vbmeta_system images\vbmeta_system_disabled.img
     ```
   - Fallback to `vbmeta_a` / `vbmeta_b` only triggers if `fastboot flash vbmeta` returns a non-zero exit code.
   - **Failure Mechanism on Slot-B Devices**: On an A/B `elish` device currently active on **Slot B** (`current-slot=b`), Android `fastboot` implicitly resolves unslotted `vbmeta` → **`vbmeta_b`** and `vbmeta_system` → **`vbmeta_system_b`**, returning exit code `0`. Consequently, **`vbmeta_a` and `vbmeta_system_a` remain untouched with stock AVB verification ENABLED**.
   - When `flash_all.ps1` / `FLASH.bat` subsequently skips `vbmeta`, flashes `boot_a`, `vendor_boot_a`, `dtbo_a`, and `super`, and executes `fastboot set_active a`, the bootloader boots Slot A against the still-enforcing `vbmeta_a`, causing AVB verification failure / bootloop.

2. **Cross-Slot AVB Caching & Late `set_active a` in `elish刷机工具.exe` (Go + WebView2 Binary)**:
   - Disassembly of `elish-flasher/internal/flasher.(*Engine).execute` (`0x1401a8220..0x1401ab380`) and `(*Engine).flashDisabledVbmeta` (`0x1401ac8e0..0x1401ad100`) shows:
     * When a device is probed while booted on Slot B (e.g., via ADB `ro.boot.vbmeta.*` properties), AVB status is evaluated from the *running* slot without pinning to Slot A (`_a`). If Slot B reports AVB disabled, `(*Engine).execute` logs `已检测到 AVB 处于关闭状态，无需重复刷入` and **skips `flashDisabledVbmeta` completely**, leaving `vbmeta_a` enforcing when `set_active a` runs at the end.
     * Even when `flashDisabledVbmeta` runs, it invokes raw `fastboot flash vbmeta_a ...` / `vbmeta_b` / fallback unslotted `vbmeta` and `vbmeta_system_a` / `vbmeta_system_b` / fallback unslotted `vbmeta_system` **without** `--disable-verity --disable-verification`, and **before** switching the active slot (`set_active a` is only called at `0x1401aae52`, after `super.img`).

### Defect 2: Hardcoded `boot_ksu_v331.img` Filename & UI Label

Static disassembly and embedded WebView2 HTML extraction from `elish刷机工具.exe` confirm `boot_ksu_v331.img` is hardcoded in 5 locations across both Go backend and frontend:
- `elish-flasher/internal/pkgcfg.Discover` (`0x1401a3461`): hardcoded lookup for `boot_ksu_v331.img` (`ksu_v331_elish_lkm`).
- `elish-flasher/internal/flasher.Options.resolveBootKey` (`0x1401a5f45`, `0x1401a5f75`): hardcoded switch returning `boot_ksu_v331.img`.
- `elish-flasher/internal/flasher.BuildInitialSteps` (`0x1401a63fa..0x1401a6414`) & `(*Engine).runPipeline` (`0x1401a77e4..0x1401a77fe`): hardcoded label `boot_ksu_v331.img (KernelSU v3.3.1)`.
- Embedded HTML (`0x3dcb20..0x3e48aa`): `<span class="boot-choice-title">KernelSU v3.3.1</span><span class="boot-choice-file">boot_ksu_v331.img</span>`.

This forced the `v1.1` ROM bundle to store D09 KernelSU `v3.3.2` LKM under the misleading legacy filename `boot_ksu_v331.img` ("Option A").

---

## 2. Exact Audited Flash Sequence (Original vs Fixed)

- **Fastboot Mode**: Entire flash executes in **bootloader fastboot** (`is-userspace == no`). **Zero `fastbootd` / `reboot fastboot` transitions** exist in either `flash_all.ps1` or `elish刷机工具.exe` (both explicitly abort if `is-userspace == yes`).
- **Wipe Commands**: `fastboot erase userdata` followed by `fastboot erase metadata` (not `fastboot -w`).

### Original Full-Flash Partition Order (Verified Identical in `flash_all.ps1` & `elish刷机工具.exe`)

| Stage | Partition Target(s) | Image Filename | Slot Policy | Commands |
| :--- | :--- | :--- | :--- | ---: |
| Firmware 1 | `abl_a`, `abl_b` | `abl.img` | A/B dual-slot | 2 |
| Firmware 2 | `aop_a`, `aop_b` | `aop.img` | A/B dual-slot | 2 |
| Firmware 3 | `bluetooth_a`, `bluetooth_b` | `bluetooth.img` | A/B dual-slot | 2 |
| Firmware 4 | `cmnlib_a`, `cmnlib_b` | `cmnlib.img` | A/B dual-slot | 2 |
| Firmware 5 | `cmnlib64_a`, `cmnlib64_b` | `cmnlib64.img` | A/B dual-slot | 2 |
| Firmware 6 | `cust` | `cust.img` | Unslotted | 1 |
| Firmware 7 | `devcfg_a`, `devcfg_b` | `devcfg.img` | A/B dual-slot | 2 |
| Firmware 8 | `dsp_a`, `dsp_b` | `dsp.img` | A/B dual-slot | 2 |
| Firmware 9 | `featenabler_a`, `featenabler_b` | `featenabler.img` | A/B dual-slot | 2 |
| Firmware 10 | `hyp_a`, `hyp_b` | `hyp.img` | A/B dual-slot | 2 |
| Firmware 11 | `imagefv_a`, `imagefv_b` | `imagefv.img` | A/B dual-slot | 2 |
| Firmware 12 | `keymaster_a`, `keymaster_b` | `keymaster.img` | A/B dual-slot | 2 |
| Firmware 13 | `modem_a`, `modem_b` | `modem.img` | A/B dual-slot | 2 |
| Firmware 14 | `qupfw_a`, `qupfw_b` | `qupfw.img` | A/B dual-slot | 2 |
| Firmware 15 | `tz_a`, `tz_b` | `tz.img` | A/B dual-slot | 2 |
| Firmware 16 | `uefisecapp_a`, `uefisecapp_b` | `uefisecapp.img` | A/B dual-slot | 2 |
| Firmware 17 | `xbl_a`, `xbl_b` | `xbl.img` | A/B dual-slot | 2 |
| Firmware 18 | `xbl_config_a`, `xbl_config_b` | `xbl_config.img` | A/B dual-slot | 2 |
| Core Boot | `boot_a` | Selected `boot*.img` (`boot.img` default) | Slot A explicit | 1 |
| Core Vendor Boot | `vendor_boot_a` | `vendor_boot.img` | Slot A explicit | 1 |
| Core DTBO | `dtbo_a` | `dtbo.img` | Slot A explicit | 1 |
| Dynamic Super | `super` | `super.img` | Unslotted | 1 |
| Activate Slot | `set_active a` | — | Slot A explicit | 1 |
| Reboot | `reboot` | — | Optional | 1 |

### Fixed Full-Flash Sequence in `elish_flasher.ps1`

1. **Pre-Flight Gates**: Verify all required image SHA-256 hashes against `image_hashes.json`, AVB0 header (`magic == AVB0`, `flags@0x78 == 2`) on `vbmeta_disabled.img` and `vbmeta_system_disabled.img`, and Boot Image Header v3 (`ANDROID!` magic + `mem_sleep_default=deep` cmdline) on selected boot image. Confirm exactly 1 fastboot device, `product == elish`, `unlocked == yes`, `is-userspace != yes`, and log initial `current-slot`.
2. **Pre-Switch to Slot A**: Execute `fastboot set_active a`, then re-query `fastboot getvar current-slot` and assert `current-slot == a` before writing any partition.
3. **Explicit Slot-A AVB Disable (Zero Unslotted `vbmeta`)**:
   - `fastboot --disable-verity --disable-verification flash vbmeta_a <images\vbmeta_disabled.img>`
   - `fastboot --disable-verity --disable-verification flash vbmeta_system_a <images\vbmeta_system_disabled.img>`
4. **Firmware & Core Flash**: Flash all 18 firmware images (35 commands, identical order to audited table above, optional `-SkipFirmware`), then `boot_a`, `vendor_boot_a`, `dtbo_a`, and `super`.
5. **Re-Confirm Slot A**: Execute `fastboot set_active a`.
6. **Optional Clean-Flash Wipe**: Only if Clean Flash was selected and explicitly confirmed (`YES`), execute `fastboot erase userdata` and `fastboot erase metadata`.
7. **Reboot**: Execute `fastboot reboot` (unless disabled).

---

## 3. Audited Manifest Schemas (`image_hashes.json` & `package_manifest.json`)

### `资料与清单\image_hashes.json`
- **Format**: JSON object (`UTF-8`, no BOM).
- **Top-level keys**: `package` (string), `note` (string), `generated` (ISO date), `images` (map of `<filename>` → `{ "sha256": "<64-hex>", "size": <int64>, "note"?: "<string>" }`, 27 entries), `extras` (map), `partitions` (map of 6 logical partitions inside `super.img`), plus historical metadata blocks.

### `资料与清单\package_manifest.json`
- **Format**: JSON object (`UTF-8`, no BOM).
- **Top-level keys**: `package`, `current_node`, `generated`, `target_device`, `port_base`, `entry`, `based_on`, `node_description`, `device_acceptance`, `changes_in_this_build`, `images` (array of 27 objects: `{ "partition": "<string>", "file": "images/<name>", "size": <int64>, "sha256": "<64-hex>", "origin": "<string>" }`), `scripts`, `updates`, `dashuoshu_v1_0`.

### Complete 27-Image Inventory (Cross-Checked 27/27 Exact Match Between Both Manifests)

| # | Filename | Target Partition(s) | Size (Bytes) | SHA-256 |
| ---: | :--- | :--- | ---: | :--- |
| 1 | `boot.img` | `boot_a` (TWRP default) | `101,490,688` | `d63207b1de42f07020ee52cbdf16dcfbe7255a0f2770a2decc235e1519b0e363` |
| 2 | `vendor_boot.img` | `vendor_boot_a` | `552,960` | `d397f0bf71231efc1aa244134f28555bcc01ca33dccff0527813770aef2ae0cd` |
| 3 | `dtbo.img` | `dtbo_a` | `997,562` | `4defadc6b0db24286b8c5b55a9e33796029ef8d2ce2dde561755acd5f1ab18bf` |
| 4 | `super.img` | `super` | `8,415,232,908` | `385f4925d9ffcca3de00634c1532fc84977eaa2726aa73810a04cd2142f22d5f` |
| 5 | `boot_normal.img` | `boot_a` (Normal kernel) | `101,478,400` | `bbe41bc1962daaebf8d4b9a3aaa4b164227b91f9152323b9b7b25182f9bd2e72` |
| 6 | `boot_skyward.img` | `boot_a` (Skyward recovery) | `101,478,400` | `2f3cf9638670ede939d2bd3da22335d73ad720d67b36ee66d68c646ca7e67413` |
| 7 | `boot_ksu_v331.img` | `boot_a` (KSU v3.3.2 LKM, legacy name) | `104,194,048` | `76ef7e4007425ef12248a046d8e1ef835a1153d22ea03adec0cba565a401113f` |
| 8 | `vbmeta_disabled.img` | `vbmeta_a` (`AVB0 flags=2`) | `8,192` | `c71cd81c068c19a8a73518be0d9517dd88843669bf546469aa42272d55040b7e` |
| 9 | `vbmeta_system_disabled.img` | `vbmeta_system_a` (`AVB0 flags=2`) | `4,096` | `cb3bd01ef49fbfac49942101b227011ea9ffc26927496acb72ed803037db892d` |
| 10 | `abl.img` | `abl_a`, `abl_b` | `208,896` | `53e95850b306178b46f96abe68ca0f64952a3f43abffffc3218425a1527fbe8c` |
| 11 | `aop.img` | `aop_a`, `aop_b` | `204,800` | `481cc30ee8cdcaa3f1a9ab5c6377d2ea86bca8e4f5ff3777c213e42347a03054` |
| 12 | `bluetooth.img` | `bluetooth_a`, `bluetooth_b` | `421,888` | `4bf65e4cdd71e805ded1b82a41b29ae254ddcce201f65e34d59e42e6488529c1` |
| 13 | `cmnlib.img` | `cmnlib_a`, `cmnlib_b` | `397,312` | `69a8c64590fdfb3c93b1095224dffbd4d619c30f32903a1674adba1ba0db203d` |
| 14 | `cmnlib64.img` | `cmnlib64_a`, `cmnlib64_b` | `516,096` | `edd888b8cbe7552ade4ca0d71e18c4f86a66d71a5c10e7379fef7fbd5b65feac` |
| 15 | `cust.img` | `cust` | `364,544` | `dca5a6cb896a86a1d1819d191d654f82c1844d64e52dc1e1cba0951b2edb6186` |
| 16 | `devcfg.img` | `devcfg_a`, `devcfg_b` | `57,344` | `8faa26ba22eef498aa9b083352d0bfd63cf44ba62bfa32d17bd3bc1761409457` |
| 17 | `dsp.img` | `dsp_a`, `dsp_b` | `67,108,864` | `ad87cad498de7992803941869fa0db29afc9f824946dea351694a66618979ae7` |
| 18 | `featenabler.img` | `featenabler_a`, `featenabler_b` | `90,112` | `fb5a746db6db927eed22206240aa4caa88f7c46f751e4f0f72b85fff7fe68f6a` |
| 19 | `hyp.img` | `hyp_a`, `hyp_b` | `446,464` | `7604e8ba8f3d4967f6588d7220160e6ad6c2a9e07707c872c8f5082117ea5f40` |
| 20 | `imagefv.img` | `imagefv_a`, `imagefv_b` | `2,097,152` | `4b354ee876cb2518da70f94cafad6deff5ceeddf1891199860c3669fd6e7cf0e` |
| 21 | `keymaster.img` | `keymaster_a`, `keymaster_b` | `282,624` | `da056b663f55e15e7bceaed8f4951a1d54662e2e73686aac3198b6d5bc1df3d3` |
| 22 | `modem.img` | `modem_a`, `modem_b` | `271,101,952` | `b9f9774b76f3ed134946444bc7d8db3566e89fca22601525d2e980f58b5cf085` |
| 23 | `qupfw.img` | `qupfw_a`, `qupfw_b` | `57,344` | `d94fe1d73581910380be1bdd1e952a9ff124c6eb0c7deb08ea92645b592e2168` |
| 24 | `tz.img` | `tz_a`, `tz_b` | `3,190,784` | `785e94fea556000f377a83ee78b4a15329ba541e3e59fba4f89302d4463b1f38` |
| 25 | `uefisecapp.img` | `uefisecapp_a`, `uefisecapp_b` | `126,976` | `5e177be2a4071583416cd4dba24818f369f04e0dd6e67bab80a97d343da79d9e` |
| 26 | `xbl.img` | `xbl_a`, `xbl_b` | `3,579,904` | `9a3a3bb92e6cf478b227f70dd1bd140fde32982994a6c34a07bd314ea0acb72f` |
| 27 | `xbl_config.img` | `xbl_config_a`, `xbl_config_b` | `102,400` | `f290260d3c38c9c93db5790c6550846871f5c3dbc1607433af52c1cd19e184bd` |
