<p align="center"><img src="HipponySync.png" alt="" width="92" height="92"></p>

<h1 align="center">HipponySync 2.0</h1>

<p align="center">先预览，再备份。工作盘删除的文件，备份盘继续保留。<br>
Review each change before copying. Files you delete from your working folder stay in your backup.</p>

<p align="center"><strong><a href="https://github.com/LittleHippony/HipponySync/releases/download/v2.0/HipponySync-2.0-macOS-arm64.dmg">下载 Mac 安装包 · Download for Mac</a></strong><br>
Apple silicon &nbsp;·&nbsp; macOS 14+ &nbsp;·&nbsp; 15.9 MiB &nbsp;·&nbsp; 简体中文 / English</p>

<p align="center"><a href="https://github.com/LittleHippony/HipponySync/releases/download/v2.0/HipponySync-2.0-User-Guide-zh-CN.pdf">中文图解手册</a> &nbsp;·&nbsp; <a href="https://github.com/LittleHippony/HipponySync/releases/download/v2.0/HipponySync-2.0-User-Guide-en.pdf">Illustrated Mac guide</a> &nbsp;·&nbsp; <a href="#windows">Windows</a> &nbsp;·&nbsp; <a href="https://github.com/LittleHippony/HipponySync/releases/tag/v2.0">全部下载 · All downloads</a></p>

![在 Mac 上预览两组同步操作 · Reviewing changes for two folder pairs on Mac](FolderPairs.png)

## Mac 快速上手

1. **安装。** 打开 DMG，把 HipponySync 拖到「应用程序」。安装盘内附中英文 PDF。应用采用本地临时签名，未经 Apple 公证，首次打开可能被拦截。请先核对[校验值](https://github.com/LittleHippony/HipponySync/releases/download/v2.0/HipponySync-2.0-macOS-arm64.dmg.sha256)并阅读 [Apple 安全指引](https://support.apple.com/zh-cn/102445)。
2. **选择方向。** 工作文件夹为 **A**，备份文件夹为 **B**。可以给常用的组合命名，在左栏管理，也可以在「所有同步对」中一次勾选多组。
3. **比较并预览。** 只新增 B 缺少的文件，或用 A 中较新的同路径文件更新 B。默认「覆盖」会替换旧版。若要保留旧版，逐项选「保留两份」，例如旧的 `报告.docx` 会另存为 `old_报告.docx`。
4. **确认并核对。** 核对路径、数量和操作后确认。各组分别记录上次运行时间，日志保存在各自的 `B/HipponySync-Logs/`。若 exFAT 更新中断，请按手册检查恢复日志。

左下角 **English / 中文** 可切换语言。按 **⌘⌥L** 打开「布局」，也可以直接拖动面板和表格列的边界。双击边界还原该处大小，按 **⌘⌥0** 还原主窗口布局。

## Mac quick start

1. **Install.** Open the DMG and drag HipponySync to **Applications**. Both illustrated guides are included. The app is ad hoc signed and has no Apple notarization. macOS may block the first launch. Check the [DMG checksum](https://github.com/LittleHippony/HipponySync/releases/download/v2.0/HipponySync-2.0-macOS-arm64.dmg.sha256) and review [Apple’s guidance](https://support.apple.com/en-us/102445).
2. **Choose the direction.** Set **A** to your working folder and **B** to your backup folder. Save named pairs in the sidebar, or select several under **All Folder Pairs**.
3. **Compare & Preview.** HipponySync adds missing files and offers updates only when the file in A is newer. **Overwrite** replaces the previous copy by default. Select **Keep Both** on any update to save the previous copy alongside the new one, for example as `old_report.docx`.
4. **Confirm and review.** Check the paths and operations before confirming. Each pair has its own last-run time and a log in `B/HipponySync-Logs/`. If an exFAT update is interrupted, follow the recovery steps in the guide before resuming.

Change the language with **English / 中文** in the sidebar. Open **Layout** with **⌘⌥L**, or drag panel edges and column boundaries. Double-click an edge to reset it, or press **⌘⌥0** to restore the main layout.

## Windows

**[下载 Windows 版 · Windows x64 + ARM64](https://github.com/LittleHippony/HipponySync/releases/download/v2.0/HipponySync-2.0-Windows.zip)** · [Windows 源码及测试 · Source and tests](https://github.com/LittleHippony/HipponySync/releases/download/v2.0/HipponySync-2.0-Windows-source.zip)

Windows 版为中文界面，单次处理一组文件夹。解压后，Intel 或 AMD 电脑选择 `HipponySync-amd64.exe`，Windows on ARM 选择 `HipponySync-arm64.exe`。程序在默认浏览器中打开本机界面。

> **请仅在隔离环境中使用测试副本。** Windows 程序未经签名，尚未在 Windows 上运行验证，也未做真实断电测试。写入 NTFS 或 exFAT 备份盘需要管理员权限。若中断，请保留恢复目录，按照压缩包内的 README 手动核对。
>
> **Use disposable files on an isolated test machine.** These unsigned builds have been cross-compiled and have yet to run on Windows. Physical power loss is untested. Syncing to NTFS or exFAT requires administrator privileges. Keep the journal after an interruption and follow the recovery instructions in the ZIP.

The Windows app opens a local Chinese interface in your default browser and handles one pair at a time. Extract the ZIP and choose `HipponySync-amd64.exe` for Intel or AMD, or `HipponySync-arm64.exe` for Windows on ARM.

## 校验与安全 · Verification and safety

[全部文件校验值 · SHA-256 checksums](https://github.com/LittleHippony/HipponySync/releases/download/v2.0/SHA256SUMS.txt) · [验证范围与限制 · Test coverage and limits](Verification.md)

请另存一份重要资料。若某个磁盘正等待数据恢复，请勿将其选为备份盘 B。  
Keep an independent copy of important files. Never choose a drive awaiting data recovery as B.

将 DMG 和对应的 [.sha256 文件](https://github.com/LittleHippony/HipponySync/releases/download/v2.0/HipponySync-2.0-macOS-arm64.dmg.sha256)放在「下载」文件夹，然后运行以下命令。结果应为 `OK`。  
Save the DMG and its [.sha256 file](https://github.com/LittleHippony/HipponySync/releases/download/v2.0/HipponySync-2.0-macOS-arm64.dmg.sha256) in Downloads. In Terminal, run the following command and look for `OK`.

```sh
cd ~/Downloads && shasum -a 256 -c HipponySync-2.0-macOS-arm64.dmg.sha256
```
