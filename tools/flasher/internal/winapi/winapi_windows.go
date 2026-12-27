//go:build windows

package winapi

import (
	"errors"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	ole32    = windows.NewLazySystemDLL("ole32.dll")
	comdlg32 = windows.NewLazySystemDLL("comdlg32.dll")

	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procMessageBoxW                   = user32.NewProc("MessageBoxW")
	procSHBrowseForFolderW            = shell32.NewProc("SHBrowseForFolderW")
	procSHGetPathFromIDListW          = shell32.NewProc("SHGetPathFromIDListW")
	procShellExecuteW                 = shell32.NewProc("ShellExecuteW")
	procCoTaskMemFree                 = ole32.NewProc("CoTaskMemFree")
	procCoInitializeEx                = ole32.NewProc("CoInitializeEx")
	procGetOpenFileNameW              = comdlg32.NewProc("GetOpenFileNameW")
)

const (
	dpiAwarenessContextPerMonitorAwareV2 = ^uintptr(3) // (DPI_AWARENESS_CONTEXT)-4
	bifReturnOnlyFSDirs                  = 0x00000001
	bifNewDialogStyle                    = 0x00000040
	bifNoNewFolderButton                 = 0x00000200
	ofnFileMustExist                     = 0x00001000
	ofnPathMustExist                     = 0x00000800
	ofnNoChangeDir                       = 0x00000008
	mbOK                                 = 0x00000000
	mbIconError                          = 0x00000010
	swShowNormal                         = 1
)

type browseInfoW struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        unsafe.Pointer
	dwReserved        uint32
	flagsEx           uint32
}

// EnablePerMonitorV2DPI requests PerMonitorV2 scaling at process startup.
func EnablePerMonitorV2DPI() {
	if procSetProcessDpiAwarenessContext.Find() == nil {
		_, _, _ = procSetProcessDpiAwarenessContext.Call(dpiAwarenessContextPerMonitorAwareV2)
	}
}

// MessageBoxError displays a native Windows modal error dialog.
func MessageBoxError(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	_, _, _ = procMessageBoxW.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), mbOK|mbIconError)
}

// PickFolder opens the native Windows folder selection dialog.
func PickFolder(owner uintptr, title string) (string, error) {
	_, _, _ = procCoInitializeEx.Call(0, 0x2) // COINIT_APARTMENTTHREADED
	titlePtr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return "", err
	}
	display := make([]uint16, windows.MAX_PATH)
	bi := browseInfoW{
		hwndOwner:      owner,
		pszDisplayName: &display[0],
		lpszTitle:      titlePtr,
		ulFlags:        bifReturnOnlyFSDirs | bifNewDialogStyle | bifNoNewFolderButton,
	}
	pidl, _, _ := procSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return "", nil // user cancelled
	}
	defer procCoTaskMemFree.Call(pidl)

	pathBuf := make([]uint16, 4096)
	ret, _, _ := procSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&pathBuf[0])))
	if ret == 0 {
		return "", errors.New("无法解析所选文件夹路径")
	}
	return syscall.UTF16ToString(pathBuf), nil
}

// PickImageFile opens the native Windows file picker filtered for Android *.img images.
func PickImageFile(owner uintptr, title string) (string, error) {
	titlePtr, _ := syscall.UTF16PtrFromString(title)
	// Double-NUL-terminated filter: "Android Image (*.img)\0*.img\0All Files (*.*)\0*.*\0\0"
	filterStr := "Android Boot Image (*.img)\x00*.img\x00All Files (*.*)\x00*.*\x00\x00"
	filterUTF16 := make([]uint16, 0, len(filterStr)+2)
	for _, r := range filterStr {
		filterUTF16 = append(filterUTF16, uint16(r))
	}
	fileBuf := make([]uint16, 4096)
	ofn := openFileNameW{
		lStructSize: uint32(unsafe.Sizeof(openFileNameW{})),
		hwndOwner:   owner,
		lpstrFilter: &filterUTF16[0],
		lpstrFile:   &fileBuf[0],
		nMaxFile:    uint32(len(fileBuf)),
		lpstrTitle:  titlePtr,
		flags:       ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir,
	}
	ret, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if ret == 0 {
		return "", nil
	}
	return syscall.UTF16ToString(fileBuf), nil
}

// OpenFolderInExplorer opens a directory in Windows Explorer without flashing a console window.
func OpenFolderInExplorer(dir string) error {
	verb, _ := syscall.UTF16PtrFromString("open")
	pathPtr, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	r, _, _ := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(pathPtr)), 0, 0, swShowNormal)
	if r <= 32 {
		return errors.New("打开目录失败")
	}
	return nil
}
