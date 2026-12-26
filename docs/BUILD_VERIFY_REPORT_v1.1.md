# D09 v1.1 离线校验报告

整合修复作者：大硕鼠。基于 elish OS4.0.6.13.XLZCNXM.D09 node9。

## D09 v1.1 · 2026-12-27

**Option A：原版刷机工具固定使用 boot_ksu_v331.img，界面仍显示 v3.3.1。请保留文件名。实际为 D09 KernelSU v3.3.2 LKM，默认 boot.img 不变。** D09 内核、TWRP 和 mem_sleep_default=deep 保持不变。其余 26 枚镜像和原版刷机工具均沿用 v1.0。

> 4.19 非 GKI 设备启用 KernelSU 时必须使用本包已审查的 D09 专用 LKM 镜像。安装官方 KernelSU Manager v3.3.2，打开一次以更新 /data/adb/ksud，然后重启一次。严禁点击管理器内的“更新内核”（Update Kernel）。

KernelSU 适配致谢：justistab3-bot/elish-ksu-v331-lkm（v3.3.2-elish-4.19.325）。

- boot_ksu_v331.img · 104,194,048 B · SHA-256 76ef7e4007425ef12248a046d8e1ef835a1153d22ea03adec0cba565a401113f
- KernelSU_v3.3.2_附加/KernelSU_v3.3.2_32767-release.apk · 14,877,611 B · SHA-256 6ec8cf9be90b88328e9298702b43be42c1d12f8843c34dddf8de6bee38115790

### 独立发布文件

线刷压缩包只含「完整线刷包」。以下四个模块与取证工具分开提供，按需选用。系统内置 MiSound 仍为 v1.3.0。

| 文件 | 用途 |
| --- | --- |
| elish_multiapp_volume-v1.3.1.zip | 多应用音量与音效恢复 |
| elish_power_ab-v1.0.1.zip | 深度休眠与 Pogo 开关 |
| elish_otg_hdd_recover-v1.0.0-beta.zip | OTG 硬盘恢复测试版 |
| elish_pogo_usb.zip | 原装磁吸键盘测试版 |
| elish_diag_collector-v1.2.0.zip | 通用取证工具 |

[发布校验清单](../SHA256SUMS.txt) · 线刷压缩包 7,340,114,388 字节，7z 完整性测试通过。

```text
0b4d3f607534dd6c9678faf40387223f9d25a4fa84ea79f1bccb12da1be85761  elish_os4_D09_大硕鼠_v1.1_完整线刷包.7z
```

---

沿用 v1.0 的 super.img，未重新构建逻辑分区。未连接设备。APK ZIP CRC 通过，v2 首证书 827 B，SHA-256 c371061b19d8c7d7d6133c6a9bafe198fa944e50c1b31c9d8daa8d7f1fc2d2d6。

内核 SHA-256 3a24c4b2a421a4b882acf8c37dd67f60410b0ed42018333c3772db16eec2021c。

## 模块与工具 SHA-256

- elish_multiapp_volume-v1.3.1.zip  772a5403351a39ced901a4c1c9ae41c5d8aba8969f9e20f428c0d0d31680c11a
- elish_power_ab-v1.0.1.zip  cad065eedccc1524a8110df54792587646206209d039a48f4168729b8652d83b
- elish_otg_hdd_recover-v1.0.0-beta.zip  ec1478b3bc826a191ffa3112d6740a29d1e48a210fea821ad9efbe6c0bf49f4a
- elish_pogo_usb.zip  4be4864a277f685f51031d1b827facaf2e1cc984b926c237ba3319984682da28
- elish_diag_collector-v1.2.0.zip  4f727ecade0e058baa2e2f7dfcb00a758cb479a35b367354c27d6a9ec368108d

## 线刷镜像

| 文件 | 字节 | SHA-256 |
| --- | ---: | --- |
| abl.img | 208896 | 53e95850b306178b46f96abe68ca0f64952a3f43abffffc3218425a1527fbe8c |
| aop.img | 204800 | 481cc30ee8cdcaa3f1a9ab5c6377d2ea86bca8e4f5ff3777c213e42347a03054 |
| bluetooth.img | 421888 | 4bf65e4cdd71e805ded1b82a41b29ae254ddcce201f65e34d59e42e6488529c1 |
| boot.img | 101490688 | d63207b1de42f07020ee52cbdf16dcfbe7255a0f2770a2decc235e1519b0e363 |
| boot_ksu_v331.img | 104194048 | 76ef7e4007425ef12248a046d8e1ef835a1153d22ea03adec0cba565a401113f |
| boot_normal.img | 101478400 | bbe41bc1962daaebf8d4b9a3aaa4b164227b91f9152323b9b7b25182f9bd2e72 |
| boot_skyward.img | 101478400 | 2f3cf9638670ede939d2bd3da22335d73ad720d67b36ee66d68c646ca7e67413 |
| cmnlib.img | 397312 | 69a8c64590fdfb3c93b1095224dffbd4d619c30f32903a1674adba1ba0db203d |
| cmnlib64.img | 516096 | edd888b8cbe7552ade4ca0d71e18c4f86a66d71a5c10e7379fef7fbd5b65feac |
| cust.img | 364544 | dca5a6cb896a86a1d1819d191d654f82c1844d64e52dc1e1cba0951b2edb6186 |
| devcfg.img | 57344 | 8faa26ba22eef498aa9b083352d0bfd63cf44ba62bfa32d17bd3bc1761409457 |
| dsp.img | 67108864 | ad87cad498de7992803941869fa0db29afc9f824946dea351694a66618979ae7 |
| dtbo.img | 997562 | 4defadc6b0db24286b8c5b55a9e33796029ef8d2ce2dde561755acd5f1ab18bf |
| featenabler.img | 90112 | fb5a746db6db927eed22206240aa4caa88f7c46f751e4f0f72b85fff7fe68f6a |
| hyp.img | 446464 | 7604e8ba8f3d4967f6588d7220160e6ad6c2a9e07707c872c8f5082117ea5f40 |
| imagefv.img | 2097152 | 4b354ee876cb2518da70f94cafad6deff5ceeddf1891199860c3669fd6e7cf0e |
| keymaster.img | 282624 | da056b663f55e15e7bceaed8f4951a1d54662e2e73686aac3198b6d5bc1df3d3 |
| modem.img | 271101952 | b9f9774b76f3ed134946444bc7d8db3566e89fca22601525d2e980f58b5cf085 |
| qupfw.img | 57344 | d94fe1d73581910380be1bdd1e952a9ff124c6eb0c7deb08ea92645b592e2168 |
| super.img | 8415232908 | 385f4925d9ffcca3de00634c1532fc84977eaa2726aa73810a04cd2142f22d5f |
| tz.img | 3190784 | 785e94fea556000f377a83ee78b4a15329ba541e3e59fba4f89302d4463b1f38 |
| uefisecapp.img | 126976 | 5e177be2a4071583416cd4dba24818f369f04e0dd6e67bab80a97d343da79d9e |
| vbmeta_disabled.img | 8192 | c71cd81c068c19a8a73518be0d9517dd88843669bf546469aa42272d55040b7e |
| vbmeta_system_disabled.img | 4096 | cb3bd01ef49fbfac49942101b227011ea9ffc26927496acb72ed803037db892d |
| vendor_boot.img | 552960 | d397f0bf71231efc1aa244134f28555bcc01ca33dccff0527813770aef2ae0cd |
| xbl.img | 3579904 | 9a3a3bb92e6cf478b227f70dd1bd140fde32982994a6c34a07bd314ea0acb72f |
| xbl_config.img | 102400 | f290260d3c38c9c93db5790c6550846871f5c3dbc1607433af52c1cd19e184bd |
