//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func dataDocumentDirectories() []string {
	paths := []string{}
	if path, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0); err == nil {
		paths = append(paths, path)
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, "Documents"))
	}
	return paths
}
func dataFileCreatedAt(info os.FileInfo) time.Time {
	if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, data.CreationTime.Nanoseconds())
	}
	return info.ModTime()
}
func dataReparsePoint(info os.FileInfo) bool {
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && data.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}
func waitForDataProfile(root string) error {
	return waitForWebViewProfileRelease(filepath.Join(root, "webview2"), 15*time.Second)
}

// IFileDialog, with FOS_PICKFOLDERS and FOS_FORCEFILESYSTEM. This dialog is
// invoked only by the user's directory-selection button, on its own STA.
func chooseDataFolder() (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := procLogCleanupCoInitializeEx.Call(0, coinitApartmentThreaded)
	if hresultFailed(hr) {
		return "", fmt.Errorf("无法初始化文件夹选择：0x%08x", uint32(hr))
	}
	defer procLogCleanupCoUninitialize.Call()
	clsid := windows.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde, Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
	iid := windows.GUID{Data1: 0x42f85136, Data2: 0xdb7e, Data3: 0x439c, Data4: [8]byte{0x85, 0xf1, 0xe4, 0x07, 0x5d, 0x13, 0x5f, 0xc8}}
	var dialog uintptr
	hr, _, _ = procLogCleanupCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsid)), 0, clsctxInprocServer, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&dialog)))
	if hresultFailed(hr) || dialog == 0 {
		return "", fmt.Errorf("无法打开文件夹选择：0x%08x", uint32(hr))
	}
	defer comRelease(dialog)
	var options uint32
	if hr = comCall(dialog, 10, uintptr(unsafe.Pointer(&options))); hresultFailed(hr) {
		return "", fmt.Errorf("读取文件夹选项失败：0x%08x", uint32(hr))
	}
	if hr = comCall(dialog, 9, uintptr(options|0x20|0x40|0x8)); hresultFailed(hr) {
		return "", fmt.Errorf("设置文件夹选项失败：0x%08x", uint32(hr))
	}
	hr = comCall(dialog, 3, mainWindowHandle.Load())
	if uint32(hr) == 0x800704c7 {
		return "", nil
	}
	if hresultFailed(hr) {
		return "", fmt.Errorf("文件夹选择失败：0x%08x", uint32(hr))
	}
	var item uintptr
	if hr = comCall(dialog, 20, uintptr(unsafe.Pointer(&item))); hresultFailed(hr) || item == 0 {
		return "", fmt.Errorf("读取所选文件夹失败：0x%08x", uint32(hr))
	}
	defer comRelease(item)
	var path *uint16
	if hr = comCall(item, 5, 0x80058000, uintptr(unsafe.Pointer(&path))); hresultFailed(hr) || path == nil {
		return "", fmt.Errorf("读取文件夹路径失败：0x%08x", uint32(hr))
	}
	defer logCleanupOle32.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(path)))
	return windows.UTF16PtrToString(path), nil
}
