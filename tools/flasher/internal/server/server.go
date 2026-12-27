package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"elish-flasher/internal/adbtools"
	"elish-flasher/internal/flasher"
	"elish-flasher/internal/manifest"
	"elish-flasher/internal/redact"
	"elish-flasher/internal/runner"
	"elish-flasher/internal/winapi"
)

const AppVersion = "v2.1.0"

// SSEEvent represents an event pushed to connected WebView2 UI clients.
type SSEEvent struct {
	Type    string `json:"type"` // log | progress | step | task_start | task_end | verify_item | state_hint
	Level   string `json:"level,omitempty"`
	Message string `json:"message,omitempty"`
	Time    string `json:"time,omitempty"`
	Percent int    `json:"percent,omitempty"`
	StepID  string `json:"stepId,omitempty"`
	Status  string `json:"status,omitempty"`
	Task    string `json:"task,omitempty"`
	Success *bool  `json:"success,omitempty"`
	Data    any    `json:"data,omitempty"`
}

// DeviceSummary merges Fastboot and ADB probes into a single status snapshot for the top bar.
type DeviceSummary struct {
	Mode        string                  `json:"mode"` // fastboot | fastbootd | adb | none
	Connected   bool                    `json:"connected"`
	Product     string                  `json:"product"`
	Unlocked    string                  `json:"unlocked"`
	CurrentSlot string                  `json:"currentSlot"`
	OSVersion   string                  `json:"osVersion"`
	Error       string                  `json:"error,omitempty"`
	Fastboot    flasher.FastbootDevice  `json:"fastboot"`
	ADB         adbtools.ADBDevice      `json:"adb"`
	Health      adbtools.HealthSnapshot `json:"health"`
}

// AppServer exposes the loopback HTTP JSON API + SSE log stream to WebView2.
type AppServer struct {
	token       string
	uiFS        fs.FS
	redactor    *redact.Redactor
	flashEngine *flasher.Engine
	adbMgr      *adbtools.Manager

	mu            sync.RWMutex
	pkg           *manifest.PackageInfo
	device        DeviceSummary
	taskRunning   bool
	taskName      string
	taskCancel    context.CancelFunc
	logLines      []string
	logFilePath   string
	ownerHwnd     uintptr

	subMu       sync.Mutex
	subscribers map[chan SSEEvent]struct{}

	httpSrv  *http.Server
	listener net.Listener
	baseURL  string
}

func NewAppServer(uiFS fs.FS, initialRoot string) (*AppServer, error) {
	tokBytes := make([]byte, 32)
	if _, err := rand.Read(tokBytes); err != nil {
		return nil, err
	}
	red := redact.New()
	osRunner := runner.NewOSRunner()

	s := &AppServer{
		token:       hex.EncodeToString(tokBytes),
		uiFS:        uiFS,
		redactor:    red,
		flashEngine: flasher.NewEngine(osRunner, red),
		adbMgr:      adbtools.NewManager(osRunner, red),
		subscribers: make(map[chan SSEEvent]struct{}),
	}

	pkg, _ := manifest.LoadPackage(initialRoot)
	s.pkg = pkg
	s.initLogFile()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s.listener = ln
	s.baseURL = "http://" + ln.Addr().String()

	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/assets/", s.handleAssets)
	mux.HandleFunc("/api/events", s.handleSSE)
	mux.HandleFunc("/api/state", s.auth(s.handleState))
	mux.HandleFunc("/api/package/select", s.auth(s.handleSelectPackage))
	mux.HandleFunc("/api/file/pick-boot", s.auth(s.handlePickBoot))
	mux.HandleFunc("/api/device/refresh", s.auth(s.handleRefreshDevice))
	mux.HandleFunc("/api/flash/full", s.auth(s.handleFullFlash))
	mux.HandleFunc("/api/flash/avb", s.auth(s.handleDisableAVB))
	mux.HandleFunc("/api/flash/boot", s.auth(s.handleSingleBoot))
	mux.HandleFunc("/api/flash/slot", s.auth(s.handleSetSlot))
	mux.HandleFunc("/api/device/reboot", s.auth(s.handleReboot))
	mux.HandleFunc("/api/adb/install-ksu", s.auth(s.handleInstallKSU))
	mux.HandleFunc("/api/adb/install-modules", s.auth(s.handleInstallModules))
	mux.HandleFunc("/api/adb/disable-pogo-usb", s.auth(s.handleDisablePogoUSB))
	mux.HandleFunc("/api/adb/health", s.auth(s.handleADBHealth))
	mux.HandleFunc("/api/verify/all", s.auth(s.handleVerifyAll))
	mux.HandleFunc("/api/diag/export", s.auth(s.handleExportDiag))
	mux.HandleFunc("/api/logs/open", s.auth(s.handleOpenLogs))
	mux.HandleFunc("/api/task/cancel", s.auth(s.handleCancelTask))

	s.httpSrv = &http.Server{Handler: mux}
	go func() {
		_ = s.httpSrv.Serve(ln)
	}()
	return s, nil
}

func (s *AppServer) BaseURL() string {
	return s.baseURL
}

func (s *AppServer) SetOwnerHWND(hwnd uintptr) {
	s.mu.Lock()
	s.ownerHwnd = hwnd
	s.mu.Unlock()
}

// Shutdown cancels any active task, closes the HTTP server, and runs adb kill-server if ADB was used.
func (s *AppServer) Shutdown() {
	s.mu.Lock()
	if s.taskCancel != nil {
		s.taskCancel()
	}
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if s.httpSrv != nil {
		_ = s.httpSrv.Shutdown(ctx)
	}
	s.adbMgr.Cleanup()
}

func (s *AppServer) initLogFile() {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := ""
	if s.pkg != nil && s.pkg.LogsDir != "" {
		dir = s.pkg.LogsDir
	} else {
		dir = filepath.Join(os.TempDir(), "elish_flasher_logs")
	}
	_ = os.MkdirAll(dir, 0o755)
	s.logFilePath = filepath.Join(dir, fmt.Sprintf("elish_flasher_%s.log", time.Now().Format("20060102_150405")))
}

func (s *AppServer) appendLog(level, msg string) {
	scrubbed := s.redactor.Scrub(msg)
	ts := time.Now().Format("15:04:05")
	line := fmt.Sprintf("[%s] [%s] %s", ts, level, scrubbed)

	s.mu.Lock()
	s.logLines = append(s.logLines, line)
	if len(s.logLines) > 3000 {
		s.logLines = s.logLines[len(s.logLines)-2500:]
	}
	lp := s.logFilePath
	s.mu.Unlock()

	if lp != "" {
		if f, err := os.OpenFile(lp, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
			_, _ = f.WriteString(line + "\n")
			_ = f.Close()
		}
	}

	s.broadcast(SSEEvent{
		Type:    "log",
		Level:   level,
		Message: scrubbed,
		Time:    ts,
	})
}

func (s *AppServer) broadcast(ev SSEEvent) {
	s.subMu.Lock()
	defer s.subMu.Unlock()
	for ch := range s.subscribers {
		select {
		case ch <- ev:
		default:
		}
	}
}

type serverEmitter struct {
	s *AppServer
}

func (e serverEmitter) Log(level, msg string) {
	e.s.appendLog(level, msg)
}

func (e serverEmitter) Progress(pct int, detail string) {
	e.s.broadcast(SSEEvent{Type: "progress", Percent: pct, Message: e.s.redactor.Scrub(detail)})
}

func (e serverEmitter) Step(id, status, detail string) {
	e.s.broadcast(SSEEvent{Type: "step", StepID: id, Status: status, Message: e.s.redactor.Scrub(detail)})
}

func (s *AppServer) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok := r.Header.Get("X-Elish-Token")
		if tok == "" {
			tok = r.URL.Query().Get("token")
		}
		if tok != s.token {
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "unauthorized"})
			return
		}
		next(w, r)
	}
}

func (s *AppServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}
	raw, err := fs.ReadFile(s.uiFS, "ui/index.html")
	if err != nil {
		http.Error(w, "missing ui/index.html", http.StatusInternalServerError)
		return
	}
	html := strings.Replace(string(raw), "__ELISH_SESSION_TOKEN__", s.token, 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(html))
}

func (s *AppServer) handleAssets(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/assets/")
	if rel == "" || strings.Contains(rel, "..") {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(s.uiFS, "ui/"+rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch {
	case strings.HasSuffix(rel, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case strings.HasSuffix(rel, ".js"):
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	case strings.HasSuffix(rel, ".svg"):
		w.Header().Set("Content-Type", "image/svg+xml")
	}
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (s *AppServer) handleSSE(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("token") != s.token {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan SSEEvent, 128)
	s.subMu.Lock()
	s.subscribers[ch] = struct{}{}
	s.subMu.Unlock()
	defer func() {
		s.subMu.Lock()
		delete(s.subscribers, ch)
		s.subMu.Unlock()
	}()

	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case ev := <-ch:
			b, _ := json.Marshal(ev)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
			flusher.Flush()
		}
	}
}

func (s *AppServer) handleState(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"appVersion":  AppVersion,
		"package":     s.pkg,
		"device":      s.device,
		"taskRunning": s.taskRunning,
		"taskName":    s.taskName,
		"logsDir":     filepath.Dir(s.logFilePath),
	})
}

func (s *AppServer) handleSelectPackage(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	selected := strings.TrimSpace(body.Path)
	if selected == "" {
		s.mu.RLock()
		hwnd := s.ownerHwnd
		s.mu.RUnlock()
		picked, err := winapi.PickFolder(hwnd, "请选择完整线刷包目录（含 资料与清单 文件夹）")
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if picked == "" {
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": true})
			return
		}
		selected = picked
	}

	pkg, err := manifest.LoadPackage(selected)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error(), "package": pkg})
		return
	}
	s.mu.Lock()
	s.pkg = pkg
	s.mu.Unlock()
	s.initLogFile()
	s.appendLog("OK", fmt.Sprintf("已加载线刷包: %s (%d 枚镜像, %d 个可选 Boot, %d 个模块)",
		pkg.PackageName, pkg.ImageCount, len(pkg.BootOptions), len(pkg.Modules)))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "package": pkg})
}

func (s *AppServer) handlePickBoot(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	hwnd := s.ownerHwnd
	s.mu.RUnlock()
	picked, err := winapi.PickImageFile(hwnd, "选择自定义 Boot 镜像 (*.img)")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if picked == "" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": true})
		return
	}
	bi := manifest.InspectBootImage(picked)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "boot": bi})
}

func (s *AppServer) handleRefreshDevice(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IncludeHealth bool `json:"includeHealth"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	s.mu.RLock()
	pkg := s.pkg
	s.mu.RUnlock()

	fbExe, adbExe := "", ""
	if pkg != nil {
		fbExe = pkg.FastbootPath
		adbExe = pkg.ADBPath
	}

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()

	summary := DeviceSummary{Mode: "none"}
	fb := s.flashEngine.ProbeFastboot(ctx, fbExe)
	summary.Fastboot = fb

	if fb.Connected {
		summary.Connected = true
		summary.Mode = fb.Mode
		summary.Product = fb.Product
		summary.Unlocked = fb.Unlocked
		summary.CurrentSlot = fb.CurrentSlot
		summary.Error = fb.Error
	} else if adbExe != "" {
		adbDev := s.adbMgr.ProbeADB(ctx, adbExe)
		summary.ADB = adbDev
		if adbDev.Connected {
			summary.Connected = true
			summary.Mode = "adb"
			if adbDev.Product != "" {
				summary.Product = adbDev.Product
			} else {
				summary.Product = adbDev.VendorDevice
			}
			summary.CurrentSlot = adbDev.CurrentSlot
			summary.OSVersion = adbDev.OSVersion
			summary.Error = adbDev.Error
			if body.IncludeHealth && adbDev.State == "device" {
				summary.Health = s.adbMgr.HealthSnapshot(ctx, adbExe)
			}
		}
	}

	s.mu.Lock()
	s.device = summary
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "device": summary})
}

func (s *AppServer) handleADBHealth(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	adbExe := ""
	if s.pkg != nil {
		adbExe = s.pkg.ADBPath
	}
	s.mu.RUnlock()

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	snap := s.adbMgr.HealthSnapshot(ctx, adbExe)
	s.mu.Lock()
	s.device.Health = snap
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": snap.Error == "", "health": snap, "error": snap.Error})
}

func (s *AppServer) startTask(name string, fn func(ctx context.Context, emit flasher.Emitter) (any, error)) error {
	s.mu.Lock()
	if s.taskRunning {
		cur := s.taskName
		s.mu.Unlock()
		return fmt.Errorf("已有任务正在运行中 (%s)，请等待完成或先停止", cur)
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.taskRunning = true
	s.taskName = name
	s.taskCancel = cancel
	s.mu.Unlock()

	s.broadcast(SSEEvent{Type: "task_start", Task: name})
	s.appendLog("INFO", "========== 开始任务: "+name+" ==========")

	go func() {
		defer func() {
			cancel()
			s.mu.Lock()
			s.taskRunning = false
			s.taskName = ""
			s.taskCancel = nil
			s.mu.Unlock()
		}()
		data, err := fn(ctx, serverEmitter{s: s})
		ok := (err == nil)
		msg := "任务执行成功"
		if err != nil {
			if errors.Is(err, context.Canceled) {
				msg = "任务已被用户手动终止"
				s.appendLog("WARN", msg)
			} else {
				msg = err.Error()
				s.appendLog("ERR", "任务失败: "+msg)
			}
		} else {
			s.appendLog("OK", "========== 任务完成: "+name+" ==========")
		}
		s.broadcast(SSEEvent{Type: "task_end", Task: name, Success: &ok, Message: s.redactor.Scrub(msg), Data: data})
	}()
	return nil
}

func (s *AppServer) handleFullFlash(w http.ResponseWriter, r *http.Request) {
	var opts flasher.FullFlashOptions
	if err := json.NewDecoder(r.Body).Decode(&opts); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "参数解析失败"})
		return
	}
	s.mu.RLock()
	pkg := s.pkg
	s.mu.RUnlock()

	err := s.startTask("一键完整线刷 (Slot A)", func(ctx context.Context, emit flasher.Emitter) (any, error) {
		return nil, s.flashEngine.FullFlash(ctx, pkg, opts, emit)
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleDisableAVB(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SlotMode string `json:"slotMode"`
		DryRun   bool   `json:"dryRun"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	s.mu.RLock()
	pkg := s.pkg
	s.mu.RUnlock()

	err := s.startTask("显式禁用 AVB ("+body.SlotMode+")", func(ctx context.Context, emit flasher.Emitter) (any, error) {
		return nil, s.flashEngine.DisableAVB(ctx, pkg, body.SlotMode, body.DryRun, emit)
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleSingleBoot(w http.ResponseWriter, r *http.Request) {
	var body struct {
		BootPath   string `json:"bootPath"`
		AutoReboot bool   `json:"autoReboot"`
		DryRun     bool   `json:"dryRun"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	s.mu.RLock()
	pkg := s.pkg
	s.mu.RUnlock()

	err := s.startTask("单槽升级 Boot", func(ctx context.Context, emit flasher.Emitter) (any, error) {
		return nil, s.flashEngine.SingleSlotBootFlash(ctx, pkg, body.BootPath, body.AutoReboot, body.DryRun, emit)
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleSetSlot(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slot   string `json:"slot"`
		DryRun bool   `json:"dryRun"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	s.mu.RLock()
	fbExe := ""
	if s.pkg != nil {
		fbExe = s.pkg.FastbootPath
	}
	s.mu.RUnlock()

	err := s.startTask("切换活动槽位 -> "+strings.ToUpper(body.Slot), func(ctx context.Context, emit flasher.Emitter) (any, error) {
		return nil, s.flashEngine.SetActiveSlot(ctx, fbExe, body.Slot, body.DryRun, emit)
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleReboot(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Target string `json:"target"`
		Via    string `json:"via"` // fastboot | adb | auto
		DryRun bool   `json:"dryRun"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	s.mu.RLock()
	pkg := s.pkg
	devMode := s.device.Mode
	s.mu.RUnlock()

	via := body.Via
	if via == "" || via == "auto" {
		if devMode == "adb" {
			via = "adb"
		} else {
			via = "fastboot"
		}
	}

	err := s.startTask("重启设备 ("+body.Target+")", func(ctx context.Context, emit flasher.Emitter) (any, error) {
		if via == "adb" {
			return nil, s.adbMgr.RebootADB(ctx, pkg.ADBPath, body.Target, body.DryRun, emit)
		}
		return nil, s.flashEngine.QuickReboot(ctx, pkg.FastbootPath, body.Target, body.DryRun, emit)
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleInstallKSU(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DryRun bool `json:"dryRun"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	s.mu.RLock()
	pkg := s.pkg
	s.mu.RUnlock()

	apkPath := ""
	adbExe := ""
	if pkg != nil {
		adbExe = pkg.ADBPath
		if pkg.KSUManagerAPK != nil {
			apkPath = pkg.KSUManagerAPK.Path
		}
	}

	err := s.startTask("安装官方 KernelSU Manager", func(ctx context.Context, emit flasher.Emitter) (any, error) {
		return nil, s.adbMgr.InstallKSUManager(ctx, adbExe, apkPath, body.DryRun, emit)
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleInstallModules(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ModuleIDs []string `json:"moduleIds"`
		DryRun    bool     `json:"dryRun"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	s.mu.RLock()
	pkg := s.pkg
	s.mu.RUnlock()

	adbExe := ""
	if pkg != nil {
		adbExe = pkg.ADBPath
	}

	err := s.startTask("安装所选 KernelSU 模块", func(ctx context.Context, emit flasher.Emitter) (any, error) {
		return s.adbMgr.InstallModules(ctx, adbExe, pkg, body.ModuleIDs, body.DryRun, emit)
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleDisablePogoUSB(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DryRun bool `json:"dryRun"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	s.mu.RLock()
	adbExe := ""
	if s.pkg != nil {
		adbExe = s.pkg.ADBPath
	}
	s.mu.RUnlock()

	err := s.startTask("禁用并标记卸载废弃模块 elish_pogo_usb", func(ctx context.Context, emit flasher.Emitter) (any, error) {
		return nil, s.adbMgr.DisableDeprecatedPogoUSB(ctx, adbExe, body.DryRun, emit)
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleVerifyAll(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	pkg := s.pkg
	s.mu.RUnlock()
	if pkg == nil || !pkg.Found {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "未加载有效线刷包"})
		return
	}

	err := s.startTask("全量镜像离线完整性校验", func(ctx context.Context, emit flasher.Emitter) (any, error) {
		total := len(pkg.Images)
		passed := 0
		failed := 0
		for i, im := range pkg.Images {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			pct := (i * 100) / maxInt(total, 1)
			emit.Progress(pct, fmt.Sprintf("校验中 (%d/%d): %s", i+1, total, im.Filename))

			status := "PASS"
			actualSHA := ""
			detail := "SHA-256 匹配"
			if !im.Exists {
				status = "MISSING"
				detail = "文件缺失"
				failed++
			} else {
				sha, _, herr := manifest.HashFileSHA256(im.Path, nil)
				actualSHA = sha
				if herr != nil {
					status = "ERROR"
					detail = herr.Error()
					failed++
				} else if !strings.EqualFold(sha, im.ExpectedSHA256) {
					status = "FAIL"
					detail = "SHA-256 不匹配"
					failed++
				} else {
					if im.BootInfo != nil && (!im.BootInfo.ValidMagic || !im.BootInfo.HasDeepSleep) {
						status = "WARN"
						detail = "SHA-256 匹配，但缺少 mem_sleep_default=deep"
					} else if im.AVBInfo != nil && (!im.AVBInfo.ValidMagic || !im.AVBInfo.Disabled) {
						status = "FAIL"
						detail = "AVB0 flags != 2"
						failed++
					} else {
						passed++
					}
				}
			}

			s.broadcast(SSEEvent{
				Type: "verify_item",
				Data: map[string]any{
					"filename":  im.Filename,
					"status":    status,
					"actualSha": actualSHA,
					"detail":    detail,
				},
			})
			if status == "PASS" {
				emit.Log("OK", fmt.Sprintf("[%d/%d] PASS %s", i+1, total, im.Filename))
			} else {
				emit.Log("ERR", fmt.Sprintf("[%d/%d] %s %s: %s", i+1, total, status, im.Filename, detail))
			}
		}

		if pkg.KSUManagerAPK != nil {
			if pkg.KSUManagerAPK.CertResult.OfficialKSUOK {
				emit.Log("OK", fmt.Sprintf("官方 KernelSU Manager APK v2 签名校验通过 (%s)", pkg.KSUManagerAPK.Filename))
			} else {
				failed++
				emit.Log("ERR", fmt.Sprintf("KernelSU Manager APK 签名校验失败: %s", pkg.KSUManagerAPK.CertResult.ErrorMessage))
			}
		}

		emit.Progress(100, fmt.Sprintf("校验完成: %d 通过 / %d 异常 (共 %d)", passed, failed, total))
		if failed > 0 {
			return map[string]int{"passed": passed, "failed": failed, "total": total},
				fmt.Errorf("有 %d 项校验未通过，请重新下载对应文件", failed)
		}
		return map[string]int{"passed": passed, "failed": failed, "total": total}, nil
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleExportDiag(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	pkg := s.pkg
	logDump := strings.Join(s.logLines, "\n")
	outDir := filepath.Dir(s.logFilePath)
	s.mu.RUnlock()

	adbExe := ""
	if pkg != nil {
		adbExe = pkg.ADBPath
	}

	err := s.startTask("导出 PII 脱敏只读诊断包", func(ctx context.Context, emit flasher.Emitter) (any, error) {
		p, err := s.adbMgr.ExportDiagnosticZIP(ctx, adbExe, outDir, logDump, emit)
		if err != nil {
			return nil, err
		}
		return map[string]string{"zipPath": s.redactor.Scrub(p)}, nil
	})
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleOpenLogs(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	dir := filepath.Dir(s.logFilePath)
	s.mu.RUnlock()
	_ = os.MkdirAll(dir, 0o755)
	if err := winapi.OpenFolderInExplorer(dir); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *AppServer) handleCancelTask(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	cancel := s.taskCancel
	running := s.taskRunning
	s.mu.Unlock()
	if !running || cancel == nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "当前无运行中的任务"})
		return
	}
	cancel()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
