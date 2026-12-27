package main

import (
	"fmt"
	"os"
	"path/filepath"

	webview2 "github.com/jchv/go-webview2"

	"elish-flasher/internal/manifest"
	"elish-flasher/internal/server"
	"elish-flasher/internal/winapi"
)

func main() {
	winapi.EnablePerMonitorV2DPI()

	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	cwd, _ := os.Getwd()

	pkgRoot := manifest.DiscoverPackageRoot(exeDir, cwd)
	srv, err := server.NewAppServer(uiFS, pkgRoot)
	if err != nil {
		winapi.MessageBoxError("elish 开源刷机工具启动失败", fmt.Sprintf("本地服务初始化失败：%v", err))
		os.Exit(1)
	}
	defer srv.Shutdown()

	cacheBase, err := os.UserCacheDir()
	if err != nil || cacheBase == "" {
		cacheBase = os.TempDir()
	}
	dataPath := filepath.Join(cacheBase, "elish_flasher_go", "webview2")
	_ = os.MkdirAll(dataPath, 0o755)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		DataPath:  dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  "小米平板 5 Pro (elish) HyperOS 4 D09 开源刷机工具 " + server.AppVersion,
			Width:  1160,
			Height: 760,
			IconId: 2,
			Center: true,
		},
	})
	if w == nil {
		winapi.MessageBoxError(
			"缺少 Microsoft Edge WebView2 运行时",
			"本程序依赖 Windows 内置的 Microsoft Edge WebView2 Runtime。\n请确保 Windows 10/11 已安装 Evergreen WebView2 Runtime 后重新启动。",
		)
		os.Exit(1)
	}
	defer w.Destroy()

	srv.SetOwnerHWND(uintptr(w.Window()))
	w.SetSize(1040, 680, webview2.HintMin)
	w.SetSize(1160, 760, webview2.HintNone)
	w.Navigate(srv.BaseURL() + "/")
	w.Run()
}
