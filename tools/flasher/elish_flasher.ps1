#Requires -Version 5.1
<#
.SYNOPSIS
    Xiaomi Pad 5 Pro (elish) HyperOS 4 (D09) Open-Source Manifest-Driven Flasher v1.1.0

.DESCRIPTION
    Zero-dependency Windows PowerShell 5.1 drop-in replacement for elish刷机工具.exe.
    Highlights:
      1) Fixes Slot-B AVB mismatch: switches active slot to 'a' first, verifies current-slot == a,
         and explicitly flashes vbmeta_a + vbmeta_system_a with --disable-verity --disable-verification.
         Never executes unslotted "fastboot flash vbmeta" or "fastboot flash vbmeta_system".
      2) Eliminates hardcoded boot_ksu_v331.img: dynamically discovers all boot*.img entries from
         package_manifest.json / image_hashes.json / images\.
      3) Hardens native fastboot.exe / adb.exe execution via System.Diagnostics.Process so normal
         stderr output never raises fatal NativeCommandError under PS 5.1.
      4) Mode 2 (Post-Boot One-Click Setup Wizard): installs official KernelSU Manager v3.3.2 and
         guides Pogo magnetic keyboard users to install pogo_kb_fix-v1.0.1.zip (with automatic
         deprecation cleanup of elish_pogo_usb and guaranteed adb kill-server cleanup).
#>
[CmdletBinding()]
param(
    [ValidateSet('', 'full', 'postboot', 'boot', 'avb', 'verify')]
    [string]$Action = '',
    [string]$BootImage = '',
    [switch]$WipeData,
    [ValidateSet('', 'a', 'both', 'active')]
    [string]$AvbSlot = '',
    [ValidateSet('ask', 'yes', 'no')]
    [string]$PogoKbFix = 'ask',
    [ValidateSet('ask', 'yes', 'no')]
    [string]$AutoReboot = 'ask',
    [string]$FastbootPath = '',
    [string]$AdbPath = '',
    [string]$PackageDir = '',
    [switch]$SkipFirmware,
    [switch]$NoReboot,
    [switch]$DryRun,
    [switch]$Yes,
    [int]$WaitSeconds = 10
)

$ErrorActionPreference = 'Stop'

# Ensure UTF-8 console output for clean Chinese rendering in Windows PowerShell 5.1
try {
    [Console]::OutputEncoding = [System.Text.Encoding]::UTF8
    [Console]::InputEncoding = [System.Text.Encoding]::UTF8
} catch {}

$script:Version = 'v1.1.0'
$script:DetectedSerial = ''
$script:LogFile = ''
$script:FastbootExe = ''
$script:AdbExe = ''
$script:ExpectedPogoFixSha256 = '7333863893bc60e6fc97e5fa63e616dd8acf10378e1d2e7f1f048a3057c1b060'
$script:ExpectedKsuApkSha256 = '6ec8cf9be90b88328e9298702b43be42c1d12f8843c34dddf8de6bee38115790'

# Exact audited firmware partition sequence (18 images -> 35 fastboot flash commands:
# 17 A/B dual-slot _a/_b + unslotted cust; matches stock OS3.0.304 & D09 flash_all.ps1).
$script:FirmwareTable = @(
    @{ Image = 'abl.img';         Partitions = @('abl_a', 'abl_b') },
    @{ Image = 'aop.img';         Partitions = @('aop_a', 'aop_b') },
    @{ Image = 'bluetooth.img';   Partitions = @('bluetooth_a', 'bluetooth_b') },
    @{ Image = 'cmnlib.img';      Partitions = @('cmnlib_a', 'cmnlib_b') },
    @{ Image = 'cmnlib64.img';    Partitions = @('cmnlib64_a', 'cmnlib64_b') },
    @{ Image = 'cust.img';        Partitions = @('cust') },
    @{ Image = 'devcfg.img';      Partitions = @('devcfg_a', 'devcfg_b') },
    @{ Image = 'dsp.img';         Partitions = @('dsp_a', 'dsp_b') },
    @{ Image = 'featenabler.img'; Partitions = @('featenabler_a', 'featenabler_b') },
    @{ Image = 'hyp.img';         Partitions = @('hyp_a', 'hyp_b') },
    @{ Image = 'imagefv.img';     Partitions = @('imagefv_a', 'imagefv_b') },
    @{ Image = 'keymaster.img';   Partitions = @('keymaster_a', 'keymaster_b') },
    @{ Image = 'modem.img';       Partitions = @('modem_a', 'modem_b') },
    @{ Image = 'qupfw.img';       Partitions = @('qupfw_a', 'qupfw_b') },
    @{ Image = 'tz.img';          Partitions = @('tz_a', 'tz_b') },
    @{ Image = 'uefisecapp.img';  Partitions = @('uefisecapp_a', 'uefisecapp_b') },
    @{ Image = 'xbl.img';         Partitions = @('xbl_a', 'xbl_b') },
    @{ Image = 'xbl_config.img';  Partitions = @('xbl_config_a', 'xbl_config_b') }
)

function Protect-LogText {
    param([string]$Text)
    if ([string]::IsNullOrEmpty($Text)) { return '' }
    $s = $Text
    if (-not [string]::IsNullOrEmpty($env:USERPROFILE)) {
        $s = [regex]::Replace($s, [regex]::Escape($env:USERPROFILE), '<REDACTED_HOME>', 'IgnoreCase')
    }
    if (-not [string]::IsNullOrEmpty($env:USERNAME)) {
        $s = [regex]::Replace($s, [regex]::Escape($env:USERNAME), '<REDACTED_USER>', 'IgnoreCase')
    }
    if (-not [string]::IsNullOrEmpty($script:DetectedSerial) -and $script:DetectedSerial -ne 'DRYRUN_DEVICE') {
        $s = [regex]::Replace($s, [regex]::Escape($script:DetectedSerial), '<REDACTED_SERIAL>', 'IgnoreCase')
    }
    return $s
}

function Write-Log {
    param(
        [string]$Message,
        [string]$Level = 'INFO'
    )
    $ts = Get-Date -Format 'HH:mm:ss'
    $safeMsg = Protect-LogText $Message
    $line = '[{0}][{1}] {2}' -f $ts, $Level, $safeMsg
    $color = switch ($Level) {
        'ERROR' { [ConsoleColor]::Red }
        'WARN'  { [ConsoleColor]::Yellow }
        'OK'    { [ConsoleColor]::Green }
        'DRY'   { [ConsoleColor]::Cyan }
        'STEP'  { [ConsoleColor]::Cyan }
        default { [ConsoleColor]::Gray }
    }
    Write-Host $line -ForegroundColor $color
    if (-not [string]::IsNullOrEmpty($script:LogFile)) {
        try {
            Add-Content -LiteralPath $script:LogFile -Value $line -Encoding UTF8 -ErrorAction SilentlyContinue
        } catch {}
    }
}

function Fail-Hard {
    param([string]$Reason)
    Write-Log $Reason 'ERROR'
    exit 1
}

function Format-NativeArg {
    param([string]$Arg)
    if ($null -eq $Arg) { return '""' }
    if ($Arg.Length -eq 0) { return '""' }
    if ($Arg -notmatch '[\s"&|<>^()]') { return $Arg }
    # Escape backslashes preceding a double quote, then escape embedded double quotes
    $escaped = [regex]::Replace($Arg, '(\\*)"', '$1$1\"')
    $escaped = [regex]::Replace($escaped, '(\\+)$', '$1$1')
    return '"' + $escaped + '"'
}

function Invoke-NativeProcess {
    param(
        [string]$ExePath,
        [string[]]$ArgsList
    )
    $argParts = New-Object 'System.Collections.Generic.List[string]'
    foreach ($a in $ArgsList) {
        $argParts.Add((Format-NativeArg $a))
    }
    $argString = $argParts -join ' '

    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $ext = [System.IO.Path]::GetExtension($ExePath).ToLowerInvariant()
    if ($ext -eq '.cmd' -or $ext -eq '.bat') {
        $psi.FileName = 'cmd.exe'
        $psi.Arguments = '/d /c ""' + $ExePath + '" ' + $argString + '"'
    } else {
        $psi.FileName = $ExePath
        $psi.Arguments = $argString
    }
    $psi.UseShellExecute = $false
    $psi.CreateNoWindow = $true
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $psi.StandardOutputEncoding = [System.Text.Encoding]::UTF8
    $psi.StandardErrorEncoding = [System.Text.Encoding]::UTF8

    $proc = New-Object System.Diagnostics.Process
    $proc.StartInfo = $psi
    try {
        [void]$proc.Start()
        $tOut = $proc.StandardOutput.ReadToEndAsync()
        $tErr = $proc.StandardError.ReadToEndAsync()
        $proc.WaitForExit()
        $stdoutText = $tOut.GetAwaiter().GetResult()
        $stderrText = $tErr.GetAwaiter().GetResult()
        $ec = $proc.ExitCode
    } finally {
        try { $proc.Dispose() } catch {}
    }

    $allLines = New-Object 'System.Collections.Generic.List[string]'
    foreach ($block in @($stdoutText, $stderrText)) {
        if (-not [string]::IsNullOrEmpty($block)) {
            foreach ($ln in ($block -split "\r?\n")) {
                if (-not [string]::IsNullOrEmpty($ln)) {
                    $allLines.Add($ln)
                }
            }
        }
    }

    return @{
        ExitCode = $ec
        StdOut   = $stdoutText
        StdErr   = $stderrText
        Lines    = $allLines.ToArray()
    }
}

function Resolve-PackageLayout {
    param([string]$BaseDir)
    if ([string]::IsNullOrEmpty($BaseDir)) {
        $BaseDir = $PSScriptRoot
    }
    $BaseDir = [System.IO.Path]::GetFullPath($BaseDir)

    $dataSub = Join-Path $BaseDir '资料与清单'
    if (Test-Path -LiteralPath $dataSub -PathType Container) {
        $dataDir = $dataSub
    } elseif (Test-Path -LiteralPath (Join-Path $BaseDir 'image_hashes.json')) {
        $dataDir = $BaseDir
    } else {
        Fail-Hard ("未找到 '资料与清单' 目录或 image_hashes.json。请将 elish_flasher.bat 与 elish_flasher.ps1 放入「完整线刷包」目录内。")
    }

    $imgDir = Join-Path $dataDir 'images'
    $hashesPath = Join-Path $dataDir 'image_hashes.json'
    $manifestPath = Join-Path $dataDir 'package_manifest.json'
    $logDir = Join-Path $dataDir 'logs'
    $toolsDir = Join-Path $dataDir 'platform-tools'

    if (-not (Test-Path -LiteralPath $imgDir -PathType Container)) {
        Fail-Hard "未找到镜像目录: $imgDir"
    }
    if (-not (Test-Path -LiteralPath $hashesPath -PathType Leaf)) {
        Fail-Hard "未找到校验清单: $hashesPath"
    }

    if (-not (Test-Path -LiteralPath $logDir -PathType Container)) {
        try { New-Item -ItemType Directory -Path $logDir -Force | Out-Null } catch {}
    }
    $script:LogFile = Join-Path $logDir ('elish_flasher_{0}.log' -f (Get-Date -Format 'yyyyMMdd_HHmmss'))

    return @{
        RootDir      = $BaseDir
        DataDir      = $dataDir
        ImagesDir    = $imgDir
        HashesPath   = $hashesPath
        ManifestPath = $manifestPath
        LogDir       = $logDir
        ToolsDir     = $toolsDir
    }
}

function Resolve-ToolBinary {
    param(
        [string]$ToolName,
        [string]$ExplicitPath,
        [string]$ToolsDir
    )
    if (-not [string]::IsNullOrEmpty($ExplicitPath)) {
        if (-not (Test-Path -LiteralPath $ExplicitPath -PathType Leaf)) {
            Fail-Hard ("指定的 {0} 路径不存在: {1}" -f $ToolName, $ExplicitPath)
        }
        return [System.IO.Path]::GetFullPath($ExplicitPath)
    }
    foreach ($ext in @('.exe', '.cmd', '.bat')) {
        $cand = Join-Path $ToolsDir ($ToolName + $ext)
        if (Test-Path -LiteralPath $cand -PathType Leaf) {
            return $cand
        }
    }
    $cmd = Get-Command $ToolName -ErrorAction SilentlyContinue
    if ($null -ne $cmd -and -not [string]::IsNullOrEmpty($cmd.Source)) {
        return $cmd.Source
    }
    Fail-Hard ("未找到 {0}.exe（已检查 platform-tools\ 与系统 PATH）。" -f $ToolName)
}

function Load-JsonFile {
    param([string]$Path)
    $raw = [System.IO.File]::ReadAllText($Path, [System.Text.Encoding]::UTF8)
    return ($raw | ConvertFrom-Json)
}

function Get-ImageHashMap {
    param($HashesObj)
    $map = @{}
    if ($null -eq $HashesObj -or $null -eq $HashesObj.images) {
        Fail-Hard "image_hashes.json 格式无效：缺少 images 字段。"
    }
    foreach ($prop in $HashesObj.images.PSObject.Properties) {
        $name = [string]$prop.Name
        $val = $prop.Value
        $sha = ([string]$val.sha256).Trim().ToLowerInvariant()
        $sz = [int64]$val.size
        $note = ''
        if ($null -ne $val.PSObject.Properties['note']) {
            $note = [string]$val.note
        }
        $map[$name] = @{
            Name   = $name
            Sha256 = $sha
            Size   = $sz
            Note   = $note
        }
    }
    return $map
}

function Get-AvailableBootImages {
    param([hashtable]$Layout, [hashtable]$HashMap, $ManifestObj)
    $found = New-Object 'System.Collections.Generic.List[hashtable]'
    $seen = @{}

    $manifestNotes = @{}
    if ($null -ne $ManifestObj -and $null -ne $ManifestObj.images) {
        foreach ($entry in $ManifestObj.images) {
            $fn = ([string]$entry.file) -replace '^images[/\\]', ''
            if (-not [string]::IsNullOrEmpty($fn)) {
                $manifestNotes[$fn] = [string]$entry.partition
            }
        }
    }

    $diskBoots = @(Get-ChildItem -LiteralPath $Layout.ImagesDir -Filter 'boot*.img' -File -ErrorAction SilentlyContinue |
        Sort-Object Name)

    $orderedNames = New-Object 'System.Collections.Generic.List[string]'
    foreach ($f in $diskBoots) {
        if ($f.Name -ieq 'boot.img') { $orderedNames.Add($f.Name) }
    }
    foreach ($f in $diskBoots) {
        if ($f.Name -ine 'boot.img') { $orderedNames.Add($f.Name) }
    }

    foreach ($bn in $orderedNames) {
        if ($seen.ContainsKey($bn.ToLowerInvariant())) { continue }
        $seen[$bn.ToLowerInvariant()] = $true
        $fullPath = Join-Path $Layout.ImagesDir $bn
        $desc = ''
        if ($manifestNotes.ContainsKey($bn) -and -not [string]::IsNullOrEmpty($manifestNotes[$bn])) {
            $desc = $manifestNotes[$bn]
        } elseif ($HashMap.ContainsKey($bn) -and -not [string]::IsNullOrEmpty($HashMap[$bn].Note)) {
            $desc = $HashMap[$bn].Note
        } else {
            switch -Regex ($bn) {
                '^boot\.img$' { $desc = '默认启动镜像（含 TWRP）' }
                'normal'      { $desc = '日常直进系统内核（无 Recovery）' }
                'skyward'     { $desc = 'Skyward 第三方 Recovery' }
                'ksu'         { $desc = 'KernelSU LKM 启动镜像（非 GKI 专用）' }
                default       { $desc = '自定义 / 扩展 boot 镜像' }
            }
        }
        if ($desc.Length -gt 72) { $desc = $desc.Substring(0, 69) + '...' }
        $found.Add(@{
            Name        = $bn
            Path        = $fullPath
            Description = $desc
            InHashes    = $HashMap.ContainsKey($bn)
        })
    }
    return ,($found.ToArray())
}

function Test-FileSha256 {
    param(
        [string]$FilePath,
        [string]$ExpectedSha256,
        [int64]$ExpectedSize = -1,
        [string]$Label = ''
    )
    if ([string]::IsNullOrEmpty($Label)) { $Label = [System.IO.Path]::GetFileName($FilePath) }
    if (-not (Test-Path -LiteralPath $FilePath -PathType Leaf)) {
        Write-Log ("校验失败 [{0}]: 文件缺失 ({1})" -f $Label, $FilePath) 'ERROR'
        return $false
    }
    $actualSize = (Get-Item -LiteralPath $FilePath).Length
    if ($ExpectedSize -ge 0 -and $actualSize -ne $ExpectedSize) {
        Write-Log ("校验失败 [{0}]: 大小不符 (期望 {1} B, 实际 {2} B)" -f $Label, $ExpectedSize, $actualSize) 'ERROR'
        return $false
    }
    $actualSha = (Get-FileHash -Algorithm SHA256 -LiteralPath $FilePath).Hash.ToLowerInvariant()
    $expLower = $ExpectedSha256.Trim().ToLowerInvariant()
    if ($actualSha -ne $expLower) {
        Write-Log ("校验失败 [{0}]: SHA-256 不匹配`n  期望: {1}`n  实际: {2}" -f $Label, $expLower, $actualSha) 'ERROR'
        return $false
    }
    Write-Log ("SHA-256 PASS [{0}] ({1:N0} B)" -f $Label, $actualSize) 'OK'
    return $true
}

function Test-VbmetaDisabledHeader {
    param([string]$FilePath)
    $name = [System.IO.Path]::GetFileName($FilePath)
    if (-not (Test-Path -LiteralPath $FilePath -PathType Leaf)) {
        Write-Log ("AVB0 校验失败 [{0}]: 文件不存在" -f $name) 'ERROR'
        return $false
    }
    $fs = [System.IO.File]::OpenRead($FilePath)
    try {
        if ($fs.Length -lt 0x7c) {
            Write-Log ("AVB0 校验失败 [{0}]: 文件过小 ({1} B)" -f $name, $fs.Length) 'ERROR'
            return $false
        }
        $buf = New-Object byte[] 0x7c
        [void]$fs.Read($buf, 0, 0x7c)
        $magic = [System.Text.Encoding]::ASCII.GetString($buf, 0, 4)
        $flags = ([int]$buf[0x78] -shl 24) -bor ([int]$buf[0x79] -shl 16) -bor ([int]$buf[0x7a] -shl 8) -bor ([int]$buf[0x7b])
        if ($magic -ne 'AVB0' -or $flags -ne 2) {
            Write-Log ("AVB0 校验失败 [{0}]: magic='{1}', flags={2} (必须为 AVB0 且 flags=2 VERIFICATION_DISABLED)" -f $name, $magic, $flags) 'ERROR'
            return $false
        }
        Write-Log ("AVB0 HEADER PASS [{0}]: magic=AVB0 flags=2 (VERIFICATION_DISABLED)" -f $name) 'OK'
        return $true
    } finally {
        $fs.Close()
    }
}

function Test-BootImageHeaderV3DeepSleep {
    param([string]$FilePath)
    $name = [System.IO.Path]::GetFileName($FilePath)
    if (-not (Test-Path -LiteralPath $FilePath -PathType Leaf)) {
        Write-Log ("Boot Header 校验失败 [{0}]: 文件不存在" -f $name) 'ERROR'
        return $false
    }
    $fs = [System.IO.File]::OpenRead($FilePath)
    try {
        if ($fs.Length -lt 0x62c) {
            Write-Log ("Boot Header 校验失败 [{0}]: 文件过小 ({1} B < 1580 B)" -f $name, $fs.Length) 'ERROR'
            return $false
        }
        $buf = New-Object byte[] 0x62c
        [void]$fs.Read($buf, 0, 0x62c)
        $magic = [System.Text.Encoding]::ASCII.GetString($buf, 0, 8)
        if ($magic -ne 'ANDROID!') {
            Write-Log ("Boot Header 校验失败 [{0}]: 无效魔数 '{1}' (期望 ANDROID!)" -f $name, $magic) 'ERROR'
            return $false
        }
        $hdrVer = [System.BitConverter]::ToUInt32($buf, 0x28)
        if ($hdrVer -ne 3 -and $hdrVer -ne 4) {
            Write-Log ("Boot Header 校验失败 [{0}]: header_version={1} (期望 Android Boot Header v3/v4)" -f $name, $hdrVer) 'ERROR'
            return $false
        }
        $cmdEnd = 0x2c
        while ($cmdEnd -lt 0x62c -and $buf[$cmdEnd] -ne 0) {
            $cmdEnd++
        }
        $cmdline = [System.Text.Encoding]::ASCII.GetString($buf, 0x2c, ($cmdEnd - 0x2c))
        if ($cmdline -notmatch '(^|\s)mem_sleep_default=deep(\s|$)') {
            Write-Log ("Boot Header 校验失败 [{0}]: cmdline 缺少 mem_sleep_default=deep（疑似旧版 D08 / s2idle boot，已拦截以防待机回归）`n  cmdline='{1}'" -f $name, $cmdline) 'ERROR'
            return $false
        }
        Write-Log ("BOOT HEADER v{0} PASS [{1}]: magic=ANDROID! cmdline 含 mem_sleep_default=deep" -f $hdrVer, $name) 'OK'
        return $true
    } finally {
        $fs.Close()
    }
}

# ------------------------ FASTBOOT HELPERS ------------------------
function Invoke-FastbootWrite {
    param(
        [Parameter(ValueFromRemainingArguments = $true)]
        [string[]]$FbArgs
    )
    # Hard safety invariant: NEVER allow unslotted "flash vbmeta" or "flash vbmeta_system"
    for ($i = 0; $i -lt ($FbArgs.Count - 1); $i++) {
        if ($FbArgs[$i] -ieq 'flash') {
            $part = $FbArgs[$i + 1]
            if ($part -ieq 'vbmeta' -or $part -ieq 'vbmeta_system') {
                Fail-Hard ("安全红线拦截：禁止执行无槽位命令 'fastboot flash {0}'！必须显式指定 _a 或 _b。" -f $part)
            }
        }
    }

    $cmdDisplay = 'fastboot ' + ($FbArgs -join ' ')
    Write-Log ('CMD: ' + $cmdDisplay)
    if ($DryRun) {
        Write-Log 'DRYRUN: 跳过实际写入命令' 'DRY'
        return
    }
    $res = Invoke-NativeProcess -ExePath $script:FastbootExe -ArgsList $FbArgs
    foreach ($ln in $res.Lines) {
        if (-not [string]::IsNullOrWhiteSpace($ln)) {
            Write-Log ('  ' + $ln.Trim())
        }
    }
    if ($res.ExitCode -ne 0) {
        Fail-Hard ("命令执行失败 (exit={0}): {1} -> 立即中止，不执行后续切槽/擦除/重启。" -f $res.ExitCode, $cmdDisplay)
    }
    Write-Log '  -> OK' 'OK'
}

function Get-FastbootDevices {
    $res = Invoke-NativeProcess -ExePath $script:FastbootExe -ArgsList @('devices')
    $devs = @()
    foreach ($ln in $res.Lines) {
        if ($ln -match '^\s*(\S+)\s+fastboot\s*$') {
            $devs += $Matches[1]
        }
    }
    return ,$devs
}

function Get-FastbootVar {
    param([string]$VarName)
    $res = Invoke-NativeProcess -ExePath $script:FastbootExe -ArgsList @('getvar', $VarName)
    foreach ($ln in $res.Lines) {
        if ($ln -match ('(?i)^\s*' + [regex]::Escape($VarName) + ':\s*(\S*)\s*$')) {
            return $Matches[1].Trim()
        }
    }
    return ''
}

function Normalize-Slot {
    param([string]$RawSlot)
    $s = $RawSlot.Trim().ToLowerInvariant() -replace '^_', ''
    if ($s -eq 'a' -or $s -eq 'b') { return $s }
    return ''
}

function Assert-DevicePreFlight {
    Write-Log '执行设备刷前安全门禁检查 (single device / product=elish / unlocked=yes / bootloader)...' 'STEP'
    $devs = @()
    $deadline = (Get-Date).AddSeconds([Math]::Max(1, $WaitSeconds))
    while ($true) {
        $devs = Get-FastbootDevices
        if ($devs.Count -ge 1) { break }
        if ((Get-Date) -ge $deadline) { break }
        Start-Sleep -Seconds 1
    }
    if ($devs.Count -eq 0) {
        Fail-Hard '未检测到 Fastboot 设备。请将平板进入 Bootloader（关机后长按 音量下 + 电源键）并检查数据线/驱动。'
    }
    if ($devs.Count -gt 1) {
        Fail-Hard ("检测到 {0} 台 Fastboot 设备，为防误刷请仅连接一台设备。" -f $devs.Count)
    }
    $script:DetectedSerial = $devs[0]
    Write-Log '检测到 1 台 Fastboot 设备 (<REDACTED_SERIAL>)' 'OK'

    $product = Get-FastbootVar 'product'
    $unlocked = Get-FastbootVar 'unlocked'
    $userspace = Get-FastbootVar 'is-userspace'
    $rawSlot = Get-FastbootVar 'current-slot'
    $slot = Normalize-Slot $rawSlot

    Write-Log ("设备属性: product='{0}' | unlocked='{1}' | is-userspace='{2}' | current-slot='{3}'" -f $product, $unlocked, $userspace, $slot)

    if ($product -ine 'elish') {
        Fail-Hard ("机型校验失败：期望 'elish'，实际 '{0}'。已中止，未写入任何分区。" -f $product)
    }
    if ($userspace -ieq 'yes') {
        Fail-Hard "当前处于 fastbootd (userspace) 模式。D09 完整线刷与 Boot/AVB 操作必须在 Bootloader 模式下执行，请先重启至 Bootloader。"
    }
    if ($unlocked -ine 'yes') {
        Fail-Hard ("Bootloader 解锁状态校验失败：期望 unlocked='yes'，实际 '{0}'。已中止，未写入任何分区。" -f $unlocked)
    }
    if ([string]::IsNullOrEmpty($slot)) {
        Fail-Hard ("无法识别当前槽位 current-slot='{0}'（期望 a 或 b）。已中止。" -f $rawSlot)
    }
    Write-Log ("设备安全门禁通过: elish / unlocked=yes / bootloader / 初始槽位={0}" -f $slot) 'OK'
    return @{
        Serial      = $script:DetectedSerial
        Product     = $product
        Unlocked    = $unlocked
        CurrentSlot = $slot
    }
}

# ------------------------ ADB HELPERS (MODE 2) ------------------------
function Invoke-Adb {
    param([string[]]$AdbArgs)
    return (Invoke-NativeProcess -ExePath $script:AdbExe -ArgsList $AdbArgs)
}

function Invoke-AdbKillServer {
    if (-not [string]::IsNullOrEmpty($script:AdbExe) -and (Test-Path -LiteralPath $script:AdbExe -PathType Leaf)) {
        try {
            Write-Log '清理 ADB 服务进程: adb kill-server'
            [void](Invoke-NativeProcess -ExePath $script:AdbExe -ArgsList @('kill-server'))
        } catch {}
    }
}

function Find-BundledPogoFixZip {
    param([hashtable]$Layout)
    $cands = @(
        (Join-Path $Layout.DataDir 'extras\modules\pogo_kb_fix-v1.0.1.zip'),
        (Join-Path (Split-Path -Parent $Layout.RootDir) '独立KernelSU模块\pogo_kb_fix-v1.0.1.zip'),
        (Join-Path $Layout.RootDir '独立KernelSU模块\pogo_kb_fix-v1.0.1.zip')
    )
    foreach ($c in $cands) {
        if (Test-Path -LiteralPath $c -PathType Leaf) { return $c }
    }
    return ''
}

function Find-BundledKsuApk {
    param([hashtable]$Layout)
    $cands = @(
        (Join-Path $Layout.RootDir 'KernelSU_v3.3.2_附加\KernelSU_v3.3.2_32767-release.apk'),
        (Join-Path (Split-Path -Parent $Layout.DataDir) 'KernelSU_v3.3.2_附加\KernelSU_v3.3.2_32767-release.apk')
    )
    foreach ($c in $cands) {
        if (Test-Path -LiteralPath $c -PathType Leaf) { return $c }
    }
    return ''
}

function Test-AdbShellRoot {
    $r = Invoke-Adb -AdbArgs @('shell', 'su -c id')
    if ($r.ExitCode -eq 0 -and (($r.Lines -join ' ') -match 'uid=0')) {
        return $true
    }
    return $false
}

function Invoke-PostBootWizard {
    param([hashtable]$Layout)
    Write-Log '==== 模式 2：开机后一键收尾（装 KSU v3.3.2 管理器 + 原装磁吸键盘修复向导） ====' 'STEP'

    $script:PostBootExitCode = 0
    try {
        # Step 0: ADB device pre-flight
        Write-Log '检查 ADB 设备连接与机型校验...' 'STEP'
        $devRes = Invoke-Adb -AdbArgs @('devices')
        $authDevs = @()
        $unauthDevs = @()
        foreach ($ln in $devRes.Lines) {
            if ($ln -match '^\s*(\S+)\s+device\s*$') {
                $authDevs += $Matches[1]
            } elseif ($ln -match '^\s*(\S+)\s+unauthorized\s*$') {
                $unauthDevs += $Matches[1]
            }
        }
        if ($authDevs.Count -ne 1) {
            if ($authDevs.Count -gt 1) {
                Write-Log ("检测到 {0} 台已授权 ADB 设备，请仅连接一台小米平板 5 Pro。" -f $authDevs.Count) 'ERROR'
            } elseif ($unauthDevs.Count -ge 1) {
                Write-Log '检测到未授权 ADB 设备：请在平板屏幕弹出的“允许 USB 调试”窗口中勾选“一律允许”并点击确定，然后重试。' 'ERROR'
            } else {
                Write-Host ''
                Write-Host '  未检测到已授权的 ADB 设备。请按以下步骤开启 USB 调试后重试：' -ForegroundColor Yellow
                Write-Host '    1) 平板进入系统 → 打开「设置」→「我的设备」→「全部参数与信息」'
                Write-Host '    2) 连续点击「OS 版本」7 次，提示已进入开发者模式'
                Write-Host '    3) 返回「设置」→「更多设置」→「开发者选项」→ 开启「USB 调试」'
                Write-Host '    4) 连接电脑并在平板弹窗中点击「允许」后重新运行模式 2'
                Write-Log 'ADB 预检失败：未检测到已授权设备。' 'ERROR'
            }
            $script:PostBootExitCode = 1
            return
        }

        $script:DetectedSerial = $authDevs[0]
        Write-Log '检测到 1 台已授权 ADB 设备 (<REDACTED_SERIAL>)' 'OK'

        $devSys = ((Invoke-Adb -AdbArgs @('shell', 'getprop ro.product.device')).Lines -join '').Trim()
        $devVnd = ((Invoke-Adb -AdbArgs @('shell', 'getprop ro.product.vendor.device')).Lines -join '').Trim()
        Write-Log ("设备代号检查: ro.product.device='{0}', ro.product.vendor.device='{1}'" -f $devSys, $devVnd)
        if ($devSys -ine 'elish' -and $devVnd -ine 'elish') {
            Write-Log ("机型校验失败：期望 'elish'，实际 sys='{0}' vendor='{1}'。已中止，未安装任何应用或模块。" -f $devSys, $devVnd) 'ERROR'
            $script:PostBootExitCode = 1
            return
        }
        Write-Log 'ADB 机型门禁通过: elish' 'OK'

        # Step A: Install Official KernelSU Manager v3.3.2
        Write-Log '步骤 A：安装官方 KernelSU Manager v3.3.2...' 'STEP'
        $ksuApk = Find-BundledKsuApk -Layout $Layout
        if ([string]::IsNullOrEmpty($ksuApk)) {
            Write-Log '未找到 KernelSU_v3.3.2_附加\KernelSU_v3.3.2_32767-release.apk，中止。' 'ERROR'
            $script:PostBootExitCode = 1
            return
        }
        $apkLen = (Get-Item -LiteralPath $ksuApk).Length
        if ($apkLen -le 0) {
            Write-Log ("KernelSU APK 文件为空: {0}" -f $ksuApk) 'ERROR'
            $script:PostBootExitCode = 1
            return
        }
        Write-Log ("安装 APK: {0} ({1:N0} B)" -f [System.IO.Path]::GetFileName($ksuApk), $apkLen)
        if ($DryRun) {
            Write-Log 'DRYRUN: 跳过 adb install -r' 'DRY'
        } else {
            $insRes = Invoke-Adb -AdbArgs @('install', '-r', $ksuApk)
            foreach ($ln in $insRes.Lines) { Write-Log ('  ' + $ln.Trim()) }
            if ($insRes.ExitCode -ne 0) {
                Write-Log ("安装 KernelSU Manager 失败 (exit={0})。" -f $insRes.ExitCode) 'ERROR'
                $script:PostBootExitCode = 1
                return
            }
            Write-Log 'KernelSU Manager v3.3.2 安装/更新成功。' 'OK'
            Write-Log '重要提醒：4.19 非 GKI 内核严禁在 KernelSU Manager 内点击“更新内核”！' 'WARN'
        }

        # Step B: One-Question Pogo Magnetic Keyboard Wizard
        Write-Log '步骤 B：原装磁吸键盘修复向导（pogo_kb_fix-v1.0.1.zip）...' 'STEP'
        $wantPogo = $false
        if ($PogoKbFix -eq 'yes') {
            $wantPogo = $true
        } elseif ($PogoKbFix -eq 'no') {
            $wantPogo = $false
        } else {
            Write-Host ''
            Write-Host '  你是否使用小米原装磁吸键盘？[Y = 自动安装 pogo_kb_fix 修复模块 / N = 无键盘，不安装以保持极致省电]' -ForegroundColor Cyan
            $ans = (Read-Host '  请输入 Y 或 N（直接回车默认 N）').Trim()
            if ($ans -ieq 'Y' -or $ans -ieq 'yes') { $wantPogo = $true }
        }

        if ($wantPogo) {
            $pogoZip = Find-BundledPogoFixZip -Layout $Layout
            if ([string]::IsNullOrEmpty($pogoZip)) {
                Write-Log '未找到内置模块 pogo_kb_fix-v1.0.1.zip，已中止。' 'ERROR'
                $script:PostBootExitCode = 1
                return
            }
            if (-not (Test-FileSha256 -FilePath $pogoZip -ExpectedSha256 $script:ExpectedPogoFixSha256 -Label 'pogo_kb_fix-v1.0.1.zip')) {
                Write-Log 'pogo_kb_fix-v1.0.1.zip SHA-256 校验失败，已中止。' 'ERROR'
                $script:PostBootExitCode = 1
                return
            }

            $rootReady = Test-AdbShellRoot
            if (-not $rootReady -and -not $Yes -and $PogoKbFix -eq 'ask') {
                Write-Host ''
                Write-Host '  当前尚未授予 ADB Shell Root 权限。' -ForegroundColor Yellow
                Write-Host '  你可以现在打开平板上的 KernelSU Manager →「超级用户」→ 允许 Shell Root，然后输入 R 立即自动安装；'
                Write-Host '  或直接回车自动把模块推送到平板 Download/elish_v1.2_模块/ 手动安装。'
                $retry = (Read-Host '  输入 R 重试自动安装，或直接回车走推送兜底').Trim()
                if ($retry -ieq 'R') {
                    $rootReady = Test-AdbShellRoot
                }
            }

            if ($rootReady) {
                Write-Log '检测到 ADB Shell Root 已就绪 -> 执行全自动安装路径 (Path 1)' 'OK'
                if (-not $DryRun) {
                    # Automatically disable & mark remove on deprecated elish_pogo_usb if present
                    $depCmd = "su -c 'if [ -d /data/adb/modules/elish_pogo_usb ]; then touch /data/adb/modules/elish_pogo_usb/disable /data/adb/modules/elish_pogo_usb/remove; echo DISABLED_ELISH_POGO_USB; fi'"
                    $depRes = Invoke-Adb -AdbArgs @('shell', $depCmd)
                    if (($depRes.Lines -join ' ') -match 'DISABLED_ELISH_POGO_USB') {
                        Write-Log '检测到已废弃模块 elish_pogo_usb，已自动写入 disable 与 remove 标记以防 KeyboardAuthHelper 软重启循环！' 'WARN'
                    }

                    $pushRes = Invoke-Adb -AdbArgs @('push', $pogoZip, '/data/local/tmp/pogo_kb_fix-v1.0.1.zip')
                    if ($pushRes.ExitCode -ne 0) {
                        Write-Log ("推送模块到 /data/local/tmp 失败 (exit={0})。" -f $pushRes.ExitCode) 'ERROR'
                        $script:PostBootExitCode = 1
                        return
                    }

                    $instCmd = "su -c 'if command -v ksud >/dev/null 2>&1; then ksud module install /data/local/tmp/pogo_kb_fix-v1.0.1.zip; elif [ -x /data/adb/ksud ]; then /data/adb/ksud module install /data/local/tmp/pogo_kb_fix-v1.0.1.zip; else exit 127; fi'"
                    $modRes = Invoke-Adb -AdbArgs @('shell', $instCmd)
                    foreach ($ln in $modRes.Lines) { Write-Log ('  ' + $ln.Trim()) }

                    # Always clean up /data/local/tmp/pogo_kb_fix-v1.0.1.zip
                    [void](Invoke-Adb -AdbArgs @('shell', 'rm -f /data/local/tmp/pogo_kb_fix-v1.0.1.zip'))

                    if ($modRes.ExitCode -ne 0) {
                        Write-Log ("ksud 自动安装返回非零 (exit={0})，请打开 KernelSU Manager 手动更新 ksud 后重试。" -f $modRes.ExitCode) 'ERROR'
                        $script:PostBootExitCode = 1
                        return
                    }
                    Write-Log 'pogo_kb_fix-v1.0.1.zip 已通过 ksud 自动安装完成！' 'OK'

                    # Read-only 1-line baseline check
                    $chkRes = Invoke-Adb -AdbArgs @('shell', "su -c 'cat /sys/power/mem_sleep; lsmod | grep -iE pm_keep\|kernelsu || true'")
                    Write-Log ('只读基线核验: ' + (($chkRes.Lines | ForEach-Object { $_.Trim() }) -join ' | '))

                    # Optional 1-click reboot
                    $doRb = $false
                    if ($AutoReboot -eq 'yes') {
                        $doRb = $true
                    } elseif ($AutoReboot -eq 'ask' -and -not $Yes) {
                        $rbAns = (Read-Host '  安装完成！是否立即执行 adb reboot 重启生效？[Y/n]').Trim()
                        if ([string]::IsNullOrEmpty($rbAns) -or $rbAns -ieq 'Y' -or $rbAns -ieq 'yes') { $doRb = $true }
                    }
                    if ($doRb) {
                        Write-Log '执行重启: adb reboot' 'STEP'
                        [void](Invoke-Adb -AdbArgs @('reboot'))
                    }
                }
            } else {
                Write-Log '未检测到 ADB Shell Root -> 执行傻瓜推送兜底路径 (Path 2)' 'WARN'
                if (-not $DryRun) {
                    $mkRes = Invoke-Adb -AdbArgs @('shell', 'mkdir -p /sdcard/Download/elish_v1.2_模块')
                    if ($mkRes.ExitCode -ne 0) {
                        Write-Log ("创建平板目录失败 (exit={0})。" -f $mkRes.ExitCode) 'ERROR'
                        $script:PostBootExitCode = 1
                        return
                    }
                    $pushSd = Invoke-Adb -AdbArgs @('push', $pogoZip, '/sdcard/Download/elish_v1.2_模块/pogo_kb_fix-v1.0.1.zip')
                    if ($pushSd.ExitCode -ne 0) {
                        Write-Log ("推送模块至 /sdcard/Download/elish_v1.2_模块/ 失败 (exit={0})。" -f $pushSd.ExitCode) 'ERROR'
                        $script:PostBootExitCode = 1
                        return
                    }
                }
                Write-Host ''
                Write-Host '  ================ 模块已推送至平板（3 步手动收尾） ================' -ForegroundColor Green
                Write-Host '  1) 打开平板上的 KernelSU Manager → 点击「模块」→「安装」→ 选择：'
                Write-Host '     Download/elish_v1.2_模块/pogo_kb_fix-v1.0.1.zip'
                Write-Host '  2) 若此前装过旧版 elish_pogo_usb，请务必先禁用并卸载它（防止软重启循环）'
                Write-Host '  3) 点击重启平板一次即可生效（严禁点击“更新内核”）'
                Write-Host '  ==================================================================' -ForegroundColor Green
                Write-Log '已推送 pogo_kb_fix-v1.0.1.zip 至 /sdcard/Download/elish_v1.2_模块/。' 'OK'
            }
        } else {
            Write-Log '已选择无磁吸键盘：跳过 pogo_kb_fix 安装，以保持 a800000.ssusb 深度挂起与极致待机功耗。' 'OK'
            if (-not $DryRun -and (Test-AdbShellRoot)) {
                $chkDep = Invoke-Adb -AdbArgs @('shell', "su -c 'if [ -d /data/adb/modules/elish_pogo_usb ] && [ ! -f /data/adb/modules/elish_pogo_usb/disable ] && [ ! -f /data/adb/modules/elish_pogo_usb/remove ]; then echo ACTIVE_OLD_POGO_USB; fi'")
                if (($chkDep.Lines -join ' ') -match 'ACTIVE_OLD_POGO_USB') {
                    Write-Log '警告：检测到已废弃模块 elish_pogo_usb 仍处于启用态！建议立即禁用/卸载以防软重启循环。' 'WARN'
                    if (-not $Yes) {
                        $rmAns = (Read-Host '  是否现在自动禁用并标记卸载 elish_pogo_usb？[Y/n]').Trim()
                        if ([string]::IsNullOrEmpty($rmAns) -or $rmAns -ieq 'Y') {
                            [void](Invoke-Adb -AdbArgs @('shell', "su -c 'touch /data/adb/modules/elish_pogo_usb/disable /data/adb/modules/elish_pogo_usb/remove'"))
                            Write-Log '已禁用并标记卸载 elish_pogo_usb，重启后生效。' 'OK'
                        }
                    }
                }
            }
        }

        Write-Log '==== 模式 2：开机后一键收尾流程结束 ====' 'OK'
    } finally {
        Invoke-AdbKillServer
    }
}

# ------------------------ MODE 5: OFFLINE VERIFY ------------------------
function Invoke-VerifyAllOffline {
    param([hashtable]$Layout, [hashtable]$HashMap)
    Write-Log '==== 模式 5：离线校验全部镜像与内置模块（无需连接平板） ====' 'STEP'
    $passCount = 0
    $failCount = 0
    $rows = @()

    foreach ($imgName in ($HashMap.Keys | Sort-Object)) {
        $meta = $HashMap[$imgName]
        $path = Join-Path $Layout.ImagesDir $imgName
        $ok = Test-FileSha256 -FilePath $path -ExpectedSha256 $meta.Sha256 -ExpectedSize $meta.Size -Label $imgName
        if ($ok -and ($imgName -ieq 'vbmeta_disabled.img' -or $imgName -ieq 'vbmeta_system_disabled.img')) {
            $ok = Test-VbmetaDisabledHeader -FilePath $path
        }
        if ($ok -and $imgName -match '^boot.*\.img$') {
            $ok = Test-BootImageHeaderV3DeepSleep -FilePath $path
        }
        if ($ok) { $passCount++ } else { $failCount++ }
        $rows += [pscustomobject]@{
            Item   = $imgName
            Size   = $meta.Size
            Status = $(if ($ok) { 'PASS' } else { 'FAIL' })
        }
    }

    # Also verify bundled pogo_kb_fix-v1.0.1.zip if present in extras\modules
    $pogoExtra = Join-Path $Layout.DataDir 'extras\modules\pogo_kb_fix-v1.0.1.zip'
    if (Test-Path -LiteralPath $pogoExtra -PathType Leaf) {
        $pok = Test-FileSha256 -FilePath $pogoExtra -ExpectedSha256 $script:ExpectedPogoFixSha256 -Label 'extras/modules/pogo_kb_fix-v1.0.1.zip'
        if ($pok) { $passCount++ } else { $failCount++ }
        $rows += [pscustomobject]@{
            Item   = 'extras/modules/pogo_kb_fix-v1.0.1.zip'
            Size   = (Get-Item -LiteralPath $pogoExtra).Length
            Status = $(if ($pok) { 'PASS' } else { 'FAIL' })
        }
    }

    Write-Host ''
    $rows | Format-Table -AutoSize | Out-Host
    Write-Log ("离线校验汇总: PASS={0}, FAIL={1}, TOTAL={2}" -f $passCount, $failCount, ($passCount + $failCount)) $(if ($failCount -eq 0) { 'OK' } else { 'ERROR' })
    if ($failCount -gt 0) { exit 1 }
    exit 0
}

# ------------------------ MODE 4: STANDALONE AVB ------------------------
function Invoke-StandaloneAvb {
    param([hashtable]$Layout, [hashtable]$HashMap)
    Write-Log '==== 模式 4：单独禁用 AVB（显式指定槽位，杜绝 B 槽错配） ====' 'STEP'

    $vbImg = Join-Path $Layout.ImagesDir 'vbmeta_disabled.img'
    $vbSysImg = Join-Path $Layout.ImagesDir 'vbmeta_system_disabled.img'

    foreach ($fn in @('vbmeta_disabled.img', 'vbmeta_system_disabled.img')) {
        if (-not $HashMap.ContainsKey($fn)) { Fail-Hard "image_hashes.json 缺少 $fn 校验条目。" }
        $meta = $HashMap[$fn]
        if (-not (Test-FileSha256 -FilePath (Join-Path $Layout.ImagesDir $fn) -ExpectedSha256 $meta.Sha256 -ExpectedSize $meta.Size -Label $fn)) {
            Fail-Hard "vbmeta 镜像校验未通过，已中止。"
        }
    }
    if (-not (Test-VbmetaDisabledHeader -FilePath $vbImg)) { Fail-Hard 'vbmeta_disabled.img AVB0 头部校验失败。' }
    if (-not (Test-VbmetaDisabledHeader -FilePath $vbSysImg)) { Fail-Hard 'vbmeta_system_disabled.img AVB0 头部校验失败。' }

    $dev = Assert-DevicePreFlight
    $active = $dev.CurrentSlot

    $target = $AvbSlot.ToLowerInvariant()
    if ([string]::IsNullOrEmpty($target)) {
        Write-Host ''
        Write-Host ("  当前设备活动槽位: Slot {0}" -f $active.ToUpperInvariant()) -ForegroundColor Cyan
        Write-Host '  请选择要禁用 AVB 的目标槽位:' -ForegroundColor White
        Write-Host '    [1] Slot A (vbmeta_a + vbmeta_system_a，D09 线刷包推荐)'
        Write-Host '    [2] Slot A 与 Slot B 双槽 (vbmeta_a/b + vbmeta_system_a/b)'
        Write-Host ("    [3] 仅当前活动槽位 (显式指定 vbmeta_{0} + vbmeta_system_{0})" -f $active)
        Write-Host '    [0] 取消'
        $pick = (Read-Host '  请输入编号 [1/2/3/0]').Trim()
        switch ($pick) {
            '1' { $target = 'a' }
            '2' { $target = 'both' }
            '3' { $target = 'active' }
            default { Write-Log '用户取消操作，未写入任何分区。' 'WARN'; exit 0 }
        }
    }

    $slots = switch ($target) {
        'a'      { @('a') }
        'both'   { @('a', 'b') }
        'active' { @($active) }
        default  { Fail-Hard "无效的 AvbSlot 参数: $target" }
    }

    if (-not $Yes -and -not $DryRun) {
        $confirm = (Read-Host ("  确认对槽位 [{0}] 禁用 AVB？输入 YES 继续，其它取消" -f ($slots -join ', '))).Trim()
        if ($confirm -cne 'YES') {
            Write-Log '用户未输入 YES，已取消操作。' 'WARN'
            exit 0
        }
    }

    foreach ($sl in $slots) {
        Invoke-FastbootWrite '--disable-verity' '--disable-verification' 'flash' ("vbmeta_{0}" -f $sl) $vbImg
        Invoke-FastbootWrite '--disable-verity' '--disable-verification' 'flash' ("vbmeta_system_{0}" -f $sl) $vbSysImg
    }
    Write-Log ("独立禁用 AVB 完成（显式目标槽位: {0}）。设备保持在 Bootloader。" -f ($slots -join ', ')) 'OK'
    exit 0
}

# ------------------------ MODE 3: SINGLE-SLOT BOOT UPGRADE ------------------------
function Invoke-SingleSlotBootUpgrade {
    param([hashtable]$Layout, [hashtable]$HashMap, $ManifestObj)
    Write-Log '==== 模式 3：老用户无损单刷升级 Boot（保留数据，自动识别当前槽位） ====' 'STEP'

    $boots = Get-AvailableBootImages -Layout $Layout -HashMap $HashMap -ManifestObj $ManifestObj
    $selectedPath = ''
    $selectedName = ''

    if (-not [string]::IsNullOrEmpty($BootImage)) {
        if (Test-Path -LiteralPath $BootImage -PathType Leaf) {
            $selectedPath = [System.IO.Path]::GetFullPath($BootImage)
            $selectedName = [System.IO.Path]::GetFileName($selectedPath)
        } else {
            $cand = Join-Path $Layout.ImagesDir $BootImage
            if (Test-Path -LiteralPath $cand -PathType Leaf) {
                $selectedPath = $cand
                $selectedName = [System.IO.Path]::GetFileName($cand)
            } else {
                Fail-Hard "未找到指定的 Boot 镜像: $BootImage"
            }
        }
    } else {
        Write-Host ''
        Write-Host '  可用的 Boot 镜像（自动扫描 images\）:' -ForegroundColor White
        for ($i = 0; $i -lt $boots.Count; $i++) {
            Write-Host ("    [{0}] {1,-24} - {2}" -f ($i + 1), $boots[$i].Name, $boots[$i].Description)
        }
        Write-Host '    [C] 手动输入自定义 boot .img 路径'
        Write-Host '    [0] 取消'
        $pick = (Read-Host '  请选择编号或 C').Trim()
        if ($pick -eq '0' -or [string]::IsNullOrEmpty($pick)) {
            Write-Log '用户取消操作。' 'WARN'
            exit 0
        } elseif ($pick -ieq 'C') {
            $custom = (Read-Host '  请输入 boot .img 完整路径').Trim().Trim('"')
            if (-not (Test-Path -LiteralPath $custom -PathType Leaf)) {
                Fail-Hard "自定义路径不存在: $custom"
            }
            $selectedPath = [System.IO.Path]::GetFullPath($custom)
            $selectedName = [System.IO.Path]::GetFileName($selectedPath)
        } else {
            $idx = 0
            if (-not [int]::TryParse($pick, [ref]$idx) -or $idx -lt 1 -or $idx -gt $boots.Count) {
                Fail-Hard "无效选择: $pick"
            }
            $selectedPath = $boots[$idx - 1].Path
            $selectedName = $boots[$idx - 1].Name
        }
    }

    Write-Log ("已选择 Boot 镜像: {0}" -f $selectedName)

    if ($HashMap.ContainsKey($selectedName)) {
        $meta = $HashMap[$selectedName]
        if (-not (Test-FileSha256 -FilePath $selectedPath -ExpectedSha256 $meta.Sha256 -ExpectedSize $meta.Size -Label $selectedName)) {
            Fail-Hard "Boot 镜像 SHA-256 校验失败，已中止（未写入设备）。"
        }
    } else {
        Write-Log ("提示: {0} 不在 image_hashes.json 中，将执行 Boot Header v3 强制安全校验。" -f $selectedName) 'WARN'
    }

    if (-not (Test-BootImageHeaderV3DeepSleep -FilePath $selectedPath)) {
        Fail-Hard "Boot Header v3 安全门禁拦截：拒绝刷入不含 mem_sleep_default=deep 的启动镜像！"
    }

    $dev = Assert-DevicePreFlight
    $targetPart = 'boot_' + $dev.CurrentSlot

    if (-not $Yes -and -not $DryRun) {
        $confirm = (Read-Host ("  确认仅向当前活动槽位 {0} 刷入 {1}（不清除数据）？输入 YES 继续" -f $targetPart, $selectedName)).Trim()
        if ($confirm -cne 'YES') {
            Write-Log '用户取消单槽 Boot 升级。' 'WARN'
            exit 0
        }
    }

    Invoke-FastbootWrite 'flash' $targetPart $selectedPath
    if (-not $NoReboot) {
        Invoke-FastbootWrite 'reboot'
    }
    Write-Log ("单槽 Boot 升级完成（仅刷写 {0} <- {1}，未清数据）。" -f $targetPart, $selectedName) 'OK'
    exit 0
}

# ------------------------ MODE 1: FULL FLASH TO SLOT A ------------------------
function Invoke-FullFlashSlotA {
    param([hashtable]$Layout, [hashtable]$HashMap, $ManifestObj)
    Write-Log '==== 模式 1：一键完整线刷至 Slot A（自动切 A 槽 + 显式禁用 AVB + 全量校验） ====' 'STEP'

    $boots = Get-AvailableBootImages -Layout $Layout -HashMap $HashMap -ManifestObj $ManifestObj
    if ($boots.Count -eq 0) {
        Fail-Hard "在 images\ 目录中未发现任何 boot*.img 镜像。"
    }

    $selectedBootName = ''
    $selectedBootPath = ''
    if (-not [string]::IsNullOrEmpty($BootImage)) {
        $cand = Join-Path $Layout.ImagesDir $BootImage
        if (Test-Path -LiteralPath $cand -PathType Leaf) {
            $selectedBootName = [System.IO.Path]::GetFileName($cand)
            $selectedBootPath = $cand
        } elseif (Test-Path -LiteralPath $BootImage -PathType Leaf) {
            $selectedBootPath = [System.IO.Path]::GetFullPath($BootImage)
            $selectedBootName = [System.IO.Path]::GetFileName($selectedBootPath)
        } else {
            Fail-Hard "未找到指定的 Boot 镜像: $BootImage"
        }
    } elseif ($Yes) {
        $selectedBootName = $boots[0].Name
        $selectedBootPath = $boots[0].Path
    } else {
        Write-Host ''
        Write-Host '  请选择要刷入 boot_a 的启动镜像（动态扫描，无硬编码文件名）:' -ForegroundColor White
        for ($i = 0; $i -lt $boots.Count; $i++) {
            Write-Host ("    [{0}] {1,-24} - {2}" -f ($i + 1), $boots[$i].Name, $boots[$i].Description)
        }
        $pick = (Read-Host '  请输入编号（直接回车默认选 [1]）').Trim()
        if ([string]::IsNullOrEmpty($pick)) { $pick = '1' }
        $idx = 0
        if (-not [int]::TryParse($pick, [ref]$idx) -or $idx -lt 1 -or $idx -gt $boots.Count) {
            Fail-Hard "无效的 Boot 选择: $pick"
        }
        $selectedBootName = $boots[$idx - 1].Name
        $selectedBootPath = $boots[$idx - 1].Path
    }
    Write-Log ("已选定 boot_a 目标镜像: {0}" -f $selectedBootName)

    $doWipe = [bool]$WipeData
    if (-not $Yes -and -not $WipeData -and [string]::IsNullOrEmpty($Action)) {
        Write-Host ''
        Write-Host '  是否执行双清（擦除 userdata + metadata）？跨版本刷入强烈建议双清。' -ForegroundColor Yellow
        $wAns = (Read-Host '  输入 W 选择双清，直接回车选择保留数据').Trim()
        if ($wAns -ieq 'W' -or $wAns -ieq 'Y') { $doWipe = $true }
    }

    # Step A: Full SHA-256 verification BEFORE touching the device
    Write-Log '步骤 A：刷前全量镜像 SHA-256 与头部安全校验（未通过绝不操作设备）...' 'STEP'
    $requiredImages = New-Object 'System.Collections.Generic.List[string]'
    $requiredImages.Add('vbmeta_disabled.img')
    $requiredImages.Add('vbmeta_system_disabled.img')
    if (-not $SkipFirmware) {
        foreach ($fw in $script:FirmwareTable) {
            $requiredImages.Add($fw.Image)
        }
    }
    $requiredImages.Add($selectedBootName)
    $requiredImages.Add('vendor_boot.img')
    $requiredImages.Add('dtbo.img')
    $requiredImages.Add('super.img')

    foreach ($fn in $requiredImages) {
        $p = if ($fn -eq $selectedBootName) { $selectedBootPath } else { Join-Path $Layout.ImagesDir $fn }
        if (-not $HashMap.ContainsKey($fn)) {
            Fail-Hard "image_hashes.json 缺少必需镜像的哈希定义: $fn（拒绝盲刷）。"
        }
        $meta = $HashMap[$fn]
        if (-not (Test-FileSha256 -FilePath $p -ExpectedSha256 $meta.Sha256 -ExpectedSize $meta.Size -Label $fn)) {
            Fail-Hard "镜像完整性校验失败 ($fn) -> 立即中止，设备未做任何改动。"
        }
    }

    $vbImg = Join-Path $Layout.ImagesDir 'vbmeta_disabled.img'
    $vbSysImg = Join-Path $Layout.ImagesDir 'vbmeta_system_disabled.img'
    if (-not (Test-VbmetaDisabledHeader -FilePath $vbImg)) { Fail-Hard 'vbmeta_disabled.img AVB0 头部校验失败。' }
    if (-not (Test-VbmetaDisabledHeader -FilePath $vbSysImg)) { Fail-Hard 'vbmeta_system_disabled.img AVB0 头部校验失败。' }
    if (-not (Test-BootImageHeaderV3DeepSleep -FilePath $selectedBootPath)) {
        Fail-Hard "选定的 Boot 镜像 ($selectedBootName) 未通过 Boot Header v3 mem_sleep_default=deep 校验。"
    }

    # Step B: Hardware pre-flight gates
    Write-Log '步骤 B：连接并校验设备状态...' 'STEP'
    $dev = Assert-DevicePreFlight
    Write-Log ("初始活动槽位记录: current-slot={0}" -f $dev.CurrentSlot)

    if (-not $Yes -and -not $DryRun) {
        Write-Host ''
        Write-Host '  ================ 刷前最终确认 ================' -ForegroundColor Yellow
        Write-Host ("  目标设备 : elish (初始槽位 {0} -> 强制切换至槽位 A)" -f $dev.CurrentSlot.ToUpperInvariant())
        Write-Host ("  Boot镜像 : {0} -> boot_a" -f $selectedBootName)
        Write-Host ("  固件刷写 : {0}" -f $(if ($SkipFirmware) { '跳过 (-SkipFirmware)' } else { '18 枚固件 (35 条命令, a+b 双槽 + cust)' }))
        Write-Host ("  清除数据 : {0}" -f $(if ($doWipe) { '是 (将擦除 userdata + metadata，不可恢复！)' } else { '否 (保留用户数据)' }))
        Write-Host '  ==============================================' -ForegroundColor Yellow
        $promptMsg = if ($doWipe) { '  已选双清！请输入大写 YES 确认擦除数据并开始刷机' } else { '  请输入大写 YES 确认开始刷机（其它键取消）' }
        $ans = (Read-Host $promptMsg).Trim()
        if ($ans -cne 'YES') {
            Write-Log '用户未输入 YES，已取消刷机（未写入任何分区）。' 'WARN'
            exit 0
        }
    }

    # Step C: Switch active slot to A FIRST, then verify current-slot == a
    Write-Log '步骤 C：先切换到 Slot A 并复核 current-slot == a（彻底根治 Slot-B AVB 错槽）...' 'STEP'
    Invoke-FastbootWrite 'set_active' 'a'
    if (-not $DryRun) {
        $slotAfter = Normalize-Slot (Get-FastbootVar 'current-slot')
        if ($slotAfter -ne 'a') {
            Fail-Hard ("槽位切换校验失败：执行 set_active a 后 current-slot 仍为 '{0}'！已中止，拒绝写入分区。" -f $slotAfter)
        }
        Write-Log '槽位切换校验通过: current-slot=a' 'OK'
    }

    # Step D: Explicitly disable AVB on Slot A (NEVER unslotted flash vbmeta!)
    Write-Log '步骤 D：显式关闭 Slot A 的 AVB（vbmeta_a + vbmeta_system_a）...' 'STEP'
    Invoke-FastbootWrite '--disable-verity' '--disable-verification' 'flash' 'vbmeta_a' $vbImg
    Invoke-FastbootWrite '--disable-verity' '--disable-verification' 'flash' 'vbmeta_system_a' $vbSysImg

    # Step E: Audited firmware partitions (18 images, 35 commands)
    if ($SkipFirmware) {
        Write-Log '步骤 E：已指定 -SkipFirmware，跳过 18 枚底层固件刷写。' 'WARN'
    } else {
        Write-Log '步骤 E：刷写 18 枚底层固件（17 个 A/B 双槽 + cust，共 35 条命令）...' 'STEP'
        foreach ($fw in $script:FirmwareTable) {
            $fwPath = Join-Path $Layout.ImagesDir $fw.Image
            foreach ($part in $fw.Partitions) {
                Invoke-FastbootWrite 'flash' $part $fwPath
            }
        }
    }

    # Step F: Core Slot-A images + super
    Write-Log '步骤 F：刷写核心 Slot-A 镜像（boot_a / vendor_boot_a / dtbo_a）与 super...' 'STEP'
    Invoke-FastbootWrite 'flash' 'boot_a' $selectedBootPath
    Invoke-FastbootWrite 'flash' 'vendor_boot_a' (Join-Path $Layout.ImagesDir 'vendor_boot.img')
    Invoke-FastbootWrite 'flash' 'dtbo_a' (Join-Path $Layout.ImagesDir 'dtbo.img')
    Invoke-FastbootWrite 'flash' 'super' (Join-Path $Layout.ImagesDir 'super.img')

    # Step G: Re-confirm active slot A
    Write-Log '步骤 G：再次确认激活槽位 A...' 'STEP'
    Invoke-FastbootWrite 'set_active' 'a'

    # Step H: Clean-flash wipe ONLY if selected and confirmed
    if ($doWipe) {
        Write-Log '步骤 H：执行双清（erase userdata + erase metadata）...' 'STEP'
        Invoke-FastbootWrite 'erase' 'userdata'
        Invoke-FastbootWrite 'erase' 'metadata'
    } else {
        Write-Log '步骤 H：保留用户数据（未执行 userdata / metadata 擦除）。'
    }

    # Step I: Reboot
    if (-not $NoReboot) {
        $doReboot = $true
        if (-not $Yes -and -not $DryRun) {
            $rb = (Read-Host '  全部刷写完成！是否立即重启设备？[Y/n]').Trim()
            if ($rb -ieq 'n' -or $rb -ieq 'no') { $doReboot = $false }
        }
        if ($doReboot) {
            Write-Log '步骤 I：重启设备...' 'STEP'
            Invoke-FastbootWrite 'reboot'
        } else {
            Write-Log '步骤 I：按用户选择保持在 Bootloader，未自动重启。'
        }
    }

    Write-Log '==== 完整线刷至 Slot A 全部完成！开机进入系统后可再次运行本工具选择 [2] 完成一键收尾 ====' 'OK'
    exit 0
}

# ======================== MAIN ENTRY ========================
$layout = Resolve-PackageLayout -BaseDir $PackageDir
$hashesObj = Load-JsonFile -Path $layout.HashesPath
$hashMap = Get-ImageHashMap -HashesObj $hashesObj
$manifestObj = $null
if (Test-Path -LiteralPath $layout.ManifestPath -PathType Leaf) {
    $manifestObj = Load-JsonFile -Path $layout.ManifestPath
}

Write-Host ''
Write-Host '======================================================================' -ForegroundColor Cyan
Write-Host ("  Xiaomi Pad 5 Pro (elish) HyperOS 4 (D09) 开源线刷工具 {0}" -f $script:Version) -ForegroundColor White
Write-Host '  纯 PowerShell 5.1 零依赖 · 根治 B 槽 AVB 错槽 · 开机后一键收尾向导' -ForegroundColor DarkGray
Write-Host '======================================================================' -ForegroundColor Cyan
Write-Log ("启动 elish_flasher {0} | 包名: {1}" -f $script:Version, [string]$hashesObj.package)

if ([string]::IsNullOrEmpty($Action)) {
    Write-Host ''
    Write-Host '  请选择操作模式:' -ForegroundColor White
    Write-Host '    [1] 一键完整线刷（自动切 A 槽 + 禁用 AVB + 刷机，A/B 槽通用）'
    Write-Host '    [2] 开机后一键收尾（装 KSU v3.3.2 管理器 + 原装磁吸键盘修复，傻瓜向导）'
    Write-Host '    [3] 老用户无损单刷升级 Boot（保留数据，自动识别当前槽位）'
    Write-Host '    [4] 单独禁用 AVB（显式选 A 槽 / 双槽，杜绝 B 槽错配）'
    Write-Host '    [5] 离线校验全部镜像与模块（无需连平板）'
    Write-Host '    [0] 退出'
    Write-Host ''
    $choice = (Read-Host '  请输入编号 [1-5 / 0]').Trim()
    switch ($choice) {
        '1' { $Action = 'full' }
        '2' { $Action = 'postboot' }
        '3' { $Action = 'boot' }
        '4' { $Action = 'avb' }
        '5' { $Action = 'verify' }
        default { Write-Log '用户退出。'; exit 0 }
    }
}

if ($Action -in @('full', 'boot', 'avb')) {
    $script:FastbootExe = Resolve-ToolBinary -ToolName 'fastboot' -ExplicitPath $FastbootPath -ToolsDir $layout.ToolsDir
    Write-Log ("Fastboot 工具: {0}" -f $script:FastbootExe)
} elseif ($Action -eq 'postboot') {
    $script:AdbExe = Resolve-ToolBinary -ToolName 'adb' -ExplicitPath $AdbPath -ToolsDir $layout.ToolsDir
    Write-Log ("ADB 工具: {0}" -f $script:AdbExe)
}

switch ($Action) {
    'full'     { Invoke-FullFlashSlotA -Layout $layout -HashMap $hashMap -ManifestObj $manifestObj }
    'postboot' { Invoke-PostBootWizard -Layout $layout; exit $script:PostBootExitCode }
    'boot'     { Invoke-SingleSlotBootUpgrade -Layout $layout -HashMap $hashMap -ManifestObj $manifestObj }
    'avb'      { Invoke-StandaloneAvb -Layout $layout -HashMap $hashMap }
    'verify'   { Invoke-VerifyAllOffline -Layout $layout -HashMap $hashMap }
    default    { Fail-Hard "未知 Action: $Action" }
}
