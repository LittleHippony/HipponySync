# HipponySync 2.0 for Windows

**Windows testing status.** Sync requires Windows administrator privileges for [volume flushing](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-flushfilebuffers). The app does not request elevation automatically. Use an isolated test machine and trusted folders only. The Windows binaries have been cross-compiled and have not been run on Windows. See [verification results and limitations](verification/REPORT.md).

A local, one-way backup utility with a Chinese interface. Test on disposable folders first. The Windows app has its own engine and journal format. It does not import Mac folder pairs, run batch jobs or automatically repair interrupted transactions.

## 使用方法

1. 此版本只支持 NTFS 和 exFAT 备份盘。同步时需要管理员权限刷新卷，无法确认写入时会停止。请只在隔离测试环境中运行。

   在 Intel 或 AMD 的 64 位 Windows 电脑上打开 HipponySync-amd64.exe。Windows on ARM 电脑使用 HipponySync-arm64.exe。此版本没有数字签名。
2. 程序在默认浏览器中打开本机界面。选择两个已存在且互不包含的本地文件夹。若系统禁用了 PowerShell 文件选择器，请直接键入完整路径。
3. 点击「预览操作」。只添加缺少的文件和目录，只用 A 中较新的内容更新 B。时间相同但内容不同会跳过。B 独有的文件不会删除。文件比较会读取完整内容，较大目录可能需要较长时间。
4. 默认「覆盖」会在新内容通过校验后移除已替换的旧版本。选择「保留两份」会将旧文件保存为 old_文件名。遇到重名依次使用 old_2_、old_3_ 等。筛选仅影响显示，确认时执行所有预览操作。
5. 等待完成后点击「退出应用」。浏览器关闭且应用空闲约 15 分钟后服务会退出。

## Recovery and limitations

Keep an independent backup. Use ordinary local files with a single writer. Close documents and other sync tools before preview. Avoid cloud placeholders, redirected drives, long paths, encrypted files and folders controlled by untrusted software. The app copies file bytes and modification time. ACLs, alternate streams and extended metadata are outside its scope. Timestamp rounding can affect comparisons on removable drives. Use test copies on NTFS and exFAT before relying on either. No guarantee against power loss, storage failure or concurrent changes.

Each file transaction exclusively creates a temporary HipponySync-Journal-Win-active folder at B's root. The app flushes a plan, stages data, checks SHA-256 and makes a verified backup before moving an existing file. Installation refuses to overwrite a newly occupied path. A failed operation can leave the destination name absent. Earlier completed files stay committed. A pending journal at B's root blocks another preview.

If interrupted, stop writing to the drive. Copy the entire journal and any current destination and archive to independent storage. Read plan.json for the relative path and expected hashes. Compare with Get-FileHash -Algorithm SHA256 in PowerShell. The new file holds staged source data. The backup and original files may hold the previous data. Only trust matching copies. Preserve every different version under a unique name. Restore from a verified copy, then move the reviewed journal outside the backup root. Never discard the only copy of a file. Mac journals require separate review.

## Development

Go 1.25+ with standard library only. Windows PowerShell commands

    go test -v ./...
    go vet ./...
    go build -trimpath -buildvcs=false -ldflags="-s -w -H=windowsgui" -o HipponySync.exe .

The executable binds a random loopback port. No external web assets or cloud account are required. Keep the session URL private. Non-Windows builds provide an engine test harness with different file move semantics. Test Windows binaries on disposable data before use, including cancellation, conflicting names, unplugged drives and interrupted overwrites.
