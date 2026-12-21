# HipponySync 1.0 for Windows

Start with the [verification report](REPORT.md) for the failure traces, fixes and test instructions. The [crash model](Crash.tla) checks one file at a time. Use [Crash.cfg](Crash.cfg) for the revised protocol. The [test log](results.txt) and [source checksums](source.sha256) identify the tested inputs.

The checks assume successful flushes reach stable storage. The two Windows executables were cross-compiled on macOS. Neither native Windows tests nor physical power-cut tests have been performed. Use disposable data on an isolated test machine. An interruption can require [manual recovery](../README.md#recovery-and-limitations).

## 中文说明

[验证报告](REPORT.md)记录了旧协议的反例、修复方法和复现步骤。模型假设刷新成功后数据已经持久化。此版本尚未在 Windows 上运行，也未做真实断电测试。请仅在隔离环境中使用测试副本。中断后可能需要手动恢复。
