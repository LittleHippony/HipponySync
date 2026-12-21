package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func special(f os.FileInfo) bool {
	a := f.Sys().(*syscall.Win32FileAttributeData).FileAttributes
	return a&(syscall.FILE_ATTRIBUTE_REPARSE_POINT|syscall.FILE_ATTRIBUTE_SYSTEM|0x1000) != 0 || !(f.IsDir() || f.Mode().IsRegular())
}
func local(p string) bool {
	v := filepath.VolumeName(p)
	if len(v) != 2 || v[1] != ':' || strings.Contains(p[2:], ":") {
		return false
	}
	ptr, e := syscall.UTF16PtrFromString(v + "\\")
	if e != nil {
		return false
	}
	t, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(ptr)))
	return t == 2 || t == 3
}
func moveExclusive(from, to string) error {
	a, e := syscall.UTF16PtrFromString(from)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(to)
	if e != nil {
		return e
	}
	return syscall.MoveFile(a, b)
}
func command(name string, args ...string) *exec.Cmd {
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", name), args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}
func launch(url string) error {
	return command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}
func pick() (string, error) {
	out, e := command("WindowsPowerShell/v1.0/powershell.exe", "-NoProfile", "-STA", "-Command",
		"[Console]::OutputEncoding=[Text.Encoding]::UTF8; Add-Type -AssemblyName System.Windows.Forms; $d=New-Object System.Windows.Forms.FolderBrowserDialog; $d.ShowNewFolderButton=$false; if($d.ShowDialog() -eq 'OK'){[Console]::Write($d.SelectedPath)}").Output()
	return strings.TrimPrefix(string(out), "\uFEFF"), e
}

// Open a volume only for flushing. Never write sectors or lock/dismount a drive.
// A mounted subdirectory or junction is rejected by the path checks in scan.
func flushVolume(root string) error {
	if !local(root) {
		return fmt.Errorf("仅支持本地磁盘")
	}
	drive := filepath.VolumeName(root)
	mount, e := syscall.UTF16PtrFromString(drive + "\\")
	if e != nil {
		return e
	}
	kernel := syscall.NewLazyDLL("kernel32.dll")
	var name [64]uint16
	ok, _, e := kernel.NewProc("GetVolumeInformationW").Call(uintptr(unsafe.Pointer(mount)), 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
	if ok == 0 {
		return e
	}
	fs := syscall.UTF16ToString(name[:])
	if !strings.EqualFold(fs, "NTFS") && !strings.EqualFold(fs, "exFAT") {
		return fmt.Errorf("备份磁盘须为 NTFS 或 exFAT，当前为 %s", fs)
	}
	var guid [128]uint16
	ok, _, e = kernel.NewProc("GetVolumeNameForVolumeMountPointW").Call(uintptr(unsafe.Pointer(mount)), uintptr(unsafe.Pointer(&guid[0])), uintptr(len(guid)))
	if ok == 0 {
		return e
	}
	device, e := syscall.UTF16PtrFromString(strings.TrimSuffix(syscall.UTF16ToString(guid[:]), "\\"))
	if e != nil {
		return e
	}
	h, e := syscall.CreateFile(device, syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if e != nil {
		return fmt.Errorf("无法打开卷进行刷新，请确认具有管理员权限。%w", e)
	}
	defer syscall.CloseHandle(h)
	return syscall.FlushFileBuffers(h)
}
