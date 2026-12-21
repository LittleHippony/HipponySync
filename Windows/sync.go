package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const prefix = "HipponySync-Journal-Win-"

type Entry struct {
	Path, Action, Reason, Archive, SourceTime, BackupTime string
	Size                                                  int64
	src, dst                                              os.FileInfo
	sourceHash, backupHash                                string
}
type Plan struct {
	A, B, ID string
	Rows     []Entry
	dirs     map[string]os.FileInfo
	flush    func(string) error
}

func checkDir(path string, original os.FileInfo) error {
	f, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if !f.IsDir() || (special(f) && filepath.Dir(path) != path) || original != nil && !os.SameFile(original, f) {
		return fmt.Errorf("目录已改变或不受支持 %s", path)
	}
	return nil
}
func parents(path string, fn func(string) error) error {
	for {
		if e := fn(path); e != nil {
			return e
		}
		up := filepath.Dir(path)
		if up == path {
			return nil
		}
		path = up
	}
}
func (p *Plan) remember(path string) error {
	if e := checkDir(path, p.dirs[path]); e != nil {
		return e
	}
	f, e := os.Lstat(path)
	if e == nil {
		// Resolve lazy Windows file IDs while previewing.
		if !os.SameFile(f, f) {
			return fmt.Errorf("无法识别目录 %s", path)
		}
		p.dirs[path] = f
	}
	return e
}
func (p *Plan) validate(path string) error {
	return parents(filepath.Dir(path), func(d string) error {
		if p.dirs[d] == nil {
			return fmt.Errorf("未经预览的目录 %s", d)
		}
		return checkDir(d, p.dirs[d])
	})
}
func same(a, b os.FileInfo) bool {
	return a != nil && b != nil && os.SameFile(a, b) && a.Mode().IsRegular() && b.Mode().IsRegular() && !special(b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}
func digest(path string, expected os.FileInfo, out io.Writer) (string, error) {
	info, e := os.Lstat(path)
	if e != nil {
		return "", e
	}
	if !same(expected, info) {
		return "", fmt.Errorf("文件已改变 %s", path)
	}
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	before, e := f.Stat()
	if e != nil || !same(expected, before) {
		return "", fmt.Errorf("无法确认文件 %s", path)
	}
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(h, out), f)
	if e != nil {
		return "", e
	}
	after, e := f.Stat()
	if e != nil || n != expected.Size() || !same(expected, after) {
		return "", fmt.Errorf("读取期间文件已改变 %s", path)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func absent(path string) bool { _, e := os.Lstat(path); return os.IsNotExist(e) }
func (p *Plan) noPending() error {
	entries, e := os.ReadDir(p.B)
	if e != nil {
		return e
	}
	for _, f := range entries {
		if strings.HasPrefix(strings.ToLower(f.Name()), "hipponysync-journal-") {
			return fmt.Errorf("发现恢复目录 %s，请先检查并恢复文件", filepath.Join(p.B, f.Name()))
		}
	}
	return nil
}

// Always validate the destination again before using its volume as a fence.
func (p *Plan) barrier(phase string) error {
	if e := checkDir(p.B, p.dirs[p.B]); e != nil {
		return e
	}
	if e := p.flush(p.B); e != nil {
		return fmt.Errorf("%s · 无法确认磁盘写入，已停止同步。%w", phase, e)
	}
	return nil
}
func scan(a, b string) (*Plan, error) {
	p := &Plan{A: filepath.Clean(a), B: filepath.Clean(b), ID: token(), flush: flushVolume, dirs: map[string]os.FileInfo{}, Rows: []Entry{}}
	for _, root := range []string{p.A, p.B} {
		if !filepath.IsAbs(root) || !local(root) {
			return nil, fmt.Errorf("请使用本地磁盘的绝对路径")
		}
		if e := parents(root, p.remember); e != nil {
			return nil, e
		}
	}
	for _, pair := range [][2]string{{p.A, p.B}, {p.B, p.A}} {
		if e := parents(pair[0], func(path string) error {
			if os.SameFile(p.dirs[path], p.dirs[pair[1]]) {
				return fmt.Errorf("两个目录不能相同或互相包含")
			}
			return nil
		}); e != nil {
			return nil, e
		}
	}
	if e := p.noPending(); e != nil {
		return nil, e
	}
	reserved := map[string]bool{}
	e := filepath.WalkDir(p.A, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == p.A {
			return nil
		}
		rel, err := filepath.Rel(p.A, path)
		if err != nil {
			return err
		}
		key := strings.ToLower(rel)
		if reserved[key] {
			return fmt.Errorf("文件名冲突 %s", rel)
		}
		reserved[key] = true
		s, err := os.Lstat(path)
		if err != nil {
			return err
		}
		row := Entry{Path: rel, src: s, Size: s.Size(), SourceTime: s.ModTime().Format("2006-01-02 15:04:05.000")}
		skip := func(reason string) error {
			row.Action = "skip"
			row.Reason = reason
			p.Rows = append(p.Rows, row)
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		name := strings.ToLower(d.Name())
		if special(s) || strings.HasPrefix(name, "hipponysync-journal-") || name == "hipponysync-logs" || name == "$recycle.bin" || name == "system volume information" || name == ".ds_store" || strings.HasPrefix(name, "._") || name == "desktop.ini" || name == "thumbs.db" {
			return skip("系统文件或链接")
		}
		dest := filepath.Join(p.B, rel)
		t, err := os.Lstat(dest)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if t != nil && (special(t) || s.IsDir() != t.IsDir()) {
			return skip("目标类型冲突或链接")
		}
		if s.IsDir() {
			if err = p.remember(path); err != nil {
				return err
			}
			if t != nil {
				return p.remember(dest)
			}
			row.Action = "mkdir"
			row.Size = 0
		} else {
			row.Action = "add"
			if t != nil {
				row.dst = t
				row.BackupTime = t.ModTime().Format("2006-01-02 15:04:05.000")
				if t.ModTime().After(s.ModTime()) {
					return skip("备份较新")
				}
				if os.SameFile(s, t) {
					return skip("同一文件")
				}
				row.Action = "update"
			}
			row.sourceHash, err = digest(path, s, io.Discard)
			if err != nil {
				return err
			}
			if t != nil {
				row.backupHash, err = digest(dest, t, io.Discard)
				if err != nil {
					return err
				}
				if row.sourceHash == row.backupHash {
					return nil
				}
				if s.ModTime().Equal(t.ModTime()) {
					return skip("时间相同但内容不同")
				}
			}
		}
		p.Rows = append(p.Rows, row)
		return nil
	})
	if e != nil {
		return nil, e
	}
	for i := range p.Rows {
		r := &p.Rows[i]
		if r.Action != "update" {
			continue
		}
		for n := 1; n <= 10000; n++ {
			label := "old_"
			if n > 1 {
				label = fmt.Sprintf("old_%d_", n)
			}
			candidate := filepath.Join(filepath.Dir(r.Path), label+filepath.Base(r.Path))
			if !reserved[strings.ToLower(candidate)] && absent(filepath.Join(p.B, candidate)) {
				r.Archive = candidate
				reserved[strings.ToLower(candidate)] = true
				break
			}
		}
		if r.Archive == "" {
			return nil, fmt.Errorf("无法分配旧版本名称 %s", r.Path)
		}
	}
	return p, nil
}
func verify(path string, info os.FileInfo, hash string) error {
	if info == nil {
		var e error
		info, e = os.Lstat(path)
		if e != nil {
			return e
		}
	}
	got, e := digest(path, info, io.Discard)
	if e != nil {
		return e
	}
	if got != hash {
		return fmt.Errorf("校验失败 %s", path)
	}
	return nil
}
func stage(src, to string, info os.FileInfo, want string) error {
	f, e := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	h, e := digest(src, info, f)
	if e == nil {
		e = os.Chtimes(to, info.ModTime(), info.ModTime())
	}
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if h != want {
		return fmt.Errorf("预览后内容已改变 %s", src)
	}
	return verify(to, nil, want)
}
func (p *Plan) apply(keep map[string]bool) (int, error) {
	if e := p.noPending(); e != nil {
		return 0, e
	}
	if e := p.barrier("写入前检查"); e != nil {
		return 0, e
	}
	count := 0
	for _, r := range p.Rows {
		if r.Action == "skip" {
			continue
		}
		src, dst := filepath.Join(p.A, r.Path), filepath.Join(p.B, r.Path)
		if e := p.validate(src); e != nil {
			return count, e
		}
		if e := p.validate(dst); e != nil {
			return count, e
		}
		if r.Action == "mkdir" {
			if e := checkDir(src, r.src); e != nil {
				return count, e
			}
			if e := os.Mkdir(dst, 0755); e != nil {
				return count, e
			}
			if e := p.barrier("创建目录"); e != nil {
				return count, e
			}
			if e := p.remember(dst); e != nil {
				return count, e
			}
		} else {
			if e := p.transfer(r, src, dst, keep[r.Path]); e != nil {
				return count, e
			}
		}
		count++
	}
	return count, nil
}
func (p *Plan) transfer(r Entry, src, dst string, keep bool) (err error) {
	return p.install(r, src, dst, keep, moveExclusive)
}

func (p *Plan) install(r Entry, src, dst string, keep bool, move func(string, string) error) (err error) {
	archive := filepath.Join(p.B, r.Archive)
	if r.dst == nil && !absent(dst) || r.dst != nil && keep && !absent(archive) {
		return fmt.Errorf("目标已存在，请重新预览 %s", dst)
	}
	if r.dst != nil {
		if e := verify(dst, r.dst, r.backupHash); e != nil {
			return e
		}
	}
	// The same backup root has only one active file transaction.
	// A process killed here leaves a visible stop marker for the next scan.
	dir := filepath.Join(p.B, prefix+"active")
	e := os.Mkdir(dir, 0700)
	if e != nil {
		return e
	}
	defer func() {
		if err != nil && !absent(dir) {
			err = fmt.Errorf("%w · 已暂停，请检查恢复目录 %s", err, dir)
		}
	}()
	log, newPath, old, copyPath := filepath.Join(dir, "plan.json"), filepath.Join(dir, "new"), filepath.Join(dir, "original"), filepath.Join(dir, "backup")
	f, e := os.OpenFile(log, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	record, e := json.Marshal(map[string]any{"path": r.Path, "keep": keep, "archive": r.Archive, "newSHA256": r.sourceHash, "oldSHA256": r.backupHash})
	if e == nil {
		_, e = f.Write(record)
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if e = stage(src, newPath, r.src, r.sourceHash); e != nil {
		return e
	}
	if e = p.validate(dst); e != nil {
		return e
	}
	if r.dst != nil {
		if e = stage(dst, copyPath, r.dst, r.backupHash); e != nil {
			return e
		}
	}
	if e = p.barrier("保存恢复信息"); e != nil {
		return e
	}
	if e = p.validate(dst); e != nil {
		return e
	}
	// Reopen the prepared files before touching the original name.
	got, e := os.ReadFile(log)
	if e != nil {
		return e
	}
	if !bytes.Equal(got, record) {
		return fmt.Errorf("恢复记录校验失败")
	}
	if e = verify(newPath, nil, r.sourceHash); e != nil {
		return e
	}
	if e = p.validate(src); e != nil {
		return e
	}
	if e = verify(src, r.src, r.sourceHash); e != nil {
		return e
	}
	if r.dst != nil {
		if e = verify(copyPath, nil, r.backupHash); e != nil {
			return e
		}
		// Preserve an independent verified backup before moving the original.
		if e = verify(dst, r.dst, r.backupHash); e != nil {
			return e
		}
		if e = move(dst, old); e != nil {
			return e
		}
		if e = verify(old, nil, r.backupHash); e != nil {
			return e
		}
		if keep {
			if e = move(old, archive); e != nil {
				return e
			}
			old = archive
		}
	}
	if e = p.validate(dst); e != nil {
		return e
	}
	// Never replace a file that appeared after preview.
	if e = move(newPath, dst); e != nil {
		return e
	}
	// Confirm publication of both names before discarding either fallback.
	if e = p.barrier("提交新版本"); e != nil {
		return e
	}
	if e = verify(dst, nil, r.sourceHash); e != nil {
		return e
	}
	if r.dst != nil {
		if e = verify(old, nil, r.backupHash); e != nil {
			return e
		}
		if !keep {
			if e = os.Remove(old); e != nil {
				return e
			}
		}
		if e = verify(copyPath, nil, r.backupHash); e != nil {
			return e
		}
		if e = os.Remove(copyPath); e != nil {
			return e
		}
	}
	if e = os.Remove(log); e != nil {
		return e
	}
	if e = os.Remove(dir); e != nil {
		return e
	}
	return p.barrier("完成清理")
}
