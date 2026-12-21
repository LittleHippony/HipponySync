# HipponySync 1.0 · 验证范围与限制

[返回下载页 · Downloads](README.md) · [SHA-256](https://github.com/LittleHippony/HipponySync/releases/download/v1.0/SHA256SUMS.txt) · [Windows 源码与验证记录 · Windows source and evidence](https://github.com/LittleHippony/HipponySync/releases/download/v1.0/HipponySync-1.0-Windows-source.zip)

**重要资料请保留独立副本。** 模型只覆盖指定的故障和假设。两个平台都没有进行真实断电测试。  
**Keep a separate backup of important files.** Each model checks specific assumptions about storage and failures. Neither platform was subjected to physical power cuts.

## macOS

| 检查项目 · Check | 结果 · Result |
| --- | --- |
| 文件操作、恢复和批量同步 · File changes, recovery and batches | 9 TLA+ models passed |
| 备份规则 · Backup policy | 42 Lean declarations checked |
| 面板尺寸 · Layout bounds | 9 Lean proofs and 120,000 resize operations in English and Simplified Chinese |
| 实现和回归 · Implementation and regression | 10 test groups passed |
| 安装包 · Installer | DMG integrity, read-only mount, test copy and ad hoc signature verified |
| 图解手册 · Illustrated guides | 27 pages and 54 internal links per language |

Mac 版与通过测试的构建使用相同的可执行代码。核对范围包括签名之前的程序字节、资源文件以及安装盘中的两本手册。应用未使用 Developer ID 签名，也未办理 Apple 公证。

The Mac package contains the tested application code. All executable bytes before the code signature and all app resources matched the tested build. Both PDFs inside the DMG matched the separate downloads. The app has an ad hoc signature and no Apple notarization.

## Windows

**Windows 版请仅在隔离环境中使用测试文件。** 两个架构的程序均在 Mac 上交叉编译，尚未在 Windows 上运行。卷刷新需要管理员权限。中断时可能需要依据恢复目录手动找回文件。

**Use disposable data on an isolated test machine.** Both architectures were built on macOS and have yet to run on Windows. Volume flushes require administrator privileges. An interruption may require manual recovery.

- **Crash model.** The revised TLA+ model explored all 304 distinct states in its finite configuration for adding, overwriting and keeping both versions under two storage profiles. No invariant violation was found. Three deliberately unsafe configurations produced counterexamples.
- **Host checks.** Go tests and the race detector passed on macOS, including 12 simulated flush failures, 5 sudden child process exits and 3 damaged preparation files. The test harness uses host file operations and simulated volume flushes.
- **Build checks.** Both x64 and ARM64 applications and test binaries cross-compiled. Rebuilding from the separately downloadable source ZIP reproduced both executables byte for byte.

The model covers one file at a time. It assumes an unchanged source, a single writer, a stable volume and successful flushes that persist both file data and directory changes. A batch can stop after earlier files have been committed. Device corruption, controller failures and human mistakes during recovery remain possible.

See `verification/REPORT.md` in the [Windows source ZIP](https://github.com/LittleHippony/HipponySync/releases/download/v1.0/HipponySync-1.0-Windows-source.zip) for the model, test evidence, reproduction commands and limitations. The Windows ZIP includes manual recovery instructions in `README.md`.

## 检查下载 · Check your download

从[校验清单](https://github.com/LittleHippony/HipponySync/releases/download/v1.0/SHA256SUMS.txt)中找到对应文件名，核对计算结果。若不一致，请停止安装。  
Compare the result with the matching filename in [SHA256SUMS.txt](https://github.com/LittleHippony/HipponySync/releases/download/v1.0/SHA256SUMS.txt). Stop if the values differ.

**macOS · Terminal**

```sh
cd ~/Downloads && shasum -a 256 HipponySync-1.0-macOS-arm64.dmg
```

**Windows · PowerShell**

```powershell
Get-FileHash -Algorithm SHA256 "$HOME\Downloads\HipponySync-1.0-Windows.zip"
```
