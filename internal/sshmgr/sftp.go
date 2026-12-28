package sshmgr

import (
	"errors"
	"io"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/sftp"
)

type FileEntry struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"`
	Size    int64     `json:"size"`
	Mode    string    `json:"mode"`
	ModeOct string    `json:"modeOct"`
	ModTime time.Time `json:"modTime"`
	IsDir   bool      `json:"isDir"`
	IsLink  bool      `json:"isLink"`
}

func (s *Session) getSFTP() (*sftp.Client, error) {
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed || s.dial == nil || s.dial.Client == nil {
		return nil, errors.New("ssh session is closed")
	}
	s.sftpMu.Lock()
	defer s.sftpMu.Unlock()
	if s.sftpCli != nil {
		return s.sftpCli, nil
	}
	cli, err := sftp.NewClient(s.dial.Client)
	if err != nil {
		return nil, err
	}
	s.sftpCli = cli
	return cli, nil
}

func (s *Session) SFTPHome() (string, error) {
	cli, err := s.getSFTP()
	if err != nil {
		return "", err
	}
	return cli.Getwd()
}

func (s *Session) SFTPList(dir string) (string, []FileEntry, error) {
	cli, err := s.getSFTP()
	if err != nil {
		return "", nil, err
	}
	if strings.TrimSpace(dir) == "" || dir == "~" {
		if wd, werr := cli.Getwd(); werr == nil {
			dir = wd
		} else {
			dir = "/"
		}
	}
	dir = path.Clean(dir)
	infos, err := cli.ReadDir(dir)
	if err != nil {
		return dir, nil, err
	}
	entries := make([]FileEntry, 0, len(infos))
	for _, info := range infos {
		isLink := info.Mode()&os.ModeSymlink != 0
		isDir := info.IsDir()
		fullPath := path.Join(dir, info.Name())
		if isLink {
			if st, serr := cli.Stat(fullPath); serr == nil && st.IsDir() {
				isDir = true
			}
		}
		entries = append(entries, FileEntry{
			Name:    info.Name(),
			Path:    fullPath,
			Size:    info.Size(),
			Mode:    info.Mode().String(),
			ModeOct: fmtModeOctal(info.Mode()),
			ModTime: info.ModTime(),
			IsDir:   isDir,
			IsLink:  isLink,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return dir, entries, nil
}

func fmtModeOctal(m os.FileMode) string {
	return strconv.FormatUint(uint64(m.Perm()), 8)
}

func (s *Session) SFTPMkdir(dir string) error {
	cli, err := s.getSFTP()
	if err != nil {
		return err
	}
	return cli.MkdirAll(path.Clean(dir))
}

func (s *Session) SFTPRename(oldPath, newPath string) error {
	cli, err := s.getSFTP()
	if err != nil {
		return err
	}
	return cli.Rename(path.Clean(oldPath), path.Clean(newPath))
}

func (s *Session) SFTPChmod(target string, mode uint32) error {
	cli, err := s.getSFTP()
	if err != nil {
		return err
	}
	return cli.Chmod(path.Clean(target), os.FileMode(mode))
}

func (s *Session) SFTPRemove(target string, recursive bool) error {
	cli, err := s.getSFTP()
	if err != nil {
		return err
	}
	target = path.Clean(target)
	if target == "/" || target == "." {
		return errors.New("refusing to remove root directory")
	}
	info, err := cli.Lstat(target)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return cli.Remove(target)
	}
	if !recursive {
		return cli.RemoveDirectory(target)
	}
	return removeDirRecursive(cli, target)
}

func removeDirRecursive(cli *sftp.Client, dir string) error {
	entries, err := cli.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		child := path.Join(dir, e.Name())
		if e.IsDir() && (e.Mode()&os.ModeSymlink == 0) {
			if err := removeDirRecursive(cli, child); err != nil {
				return err
			}
		} else {
			if err := cli.Remove(child); err != nil {
				return err
			}
		}
	}
	return cli.RemoveDirectory(dir)
}

func (s *Session) SFTPReadText(filePath string, maxBytes int64) (string, int64, error) {
	cli, err := s.getSFTP()
	if err != nil {
		return "", 0, err
	}
	if maxBytes <= 0 {
		maxBytes = 2 * 1024 * 1024
	}
	cleanPath := path.Clean(filePath)
	info, err := cli.Stat(cleanPath)
	if err != nil {
		return "", 0, err
	}
	if info.IsDir() {
		return "", 0, errors.New("cannot read directory as text")
	}
	if info.Size() > maxBytes {
		return "", info.Size(), errors.New("file too large for inline editor")
	}
	f, err := cli.Open(cleanPath)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return "", 0, err
	}
	return string(data), int64(len(data)), nil
}

func (s *Session) SFTPWriteText(filePath, content string) error {
	cli, err := s.getSFTP()
	if err != nil {
		return err
	}
	f, err := cli.OpenFile(path.Clean(filePath), os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.WriteString(f, content)
	return err
}

func (s *Session) SFTPOpenDownload(filePath string) (*sftp.File, os.FileInfo, error) {
	cli, err := s.getSFTP()
	if err != nil {
		return nil, nil, err
	}
	cleanPath := path.Clean(filePath)
	info, err := cli.Stat(cleanPath)
	if err != nil {
		return nil, nil, err
	}
	if info.IsDir() {
		return nil, nil, errors.New("cannot download directory directly")
	}
	f, err := cli.Open(cleanPath)
	if err != nil {
		return nil, nil, err
	}
	return f, info, nil
}

func (s *Session) SFTPUpload(remotePath string, r io.Reader) (int64, error) {
	cli, err := s.getSFTP()
	if err != nil {
		return 0, err
	}
	f, err := cli.OpenFile(path.Clean(remotePath), os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return io.Copy(f, r)
}
