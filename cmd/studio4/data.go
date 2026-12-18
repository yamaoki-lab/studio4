package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// 最初の本番リリースでは実験用データを移行せず, 別のディレクトリ名を使用する.
const dataDirName = "studio4-experimental"

func resolveDataDir(path string) (string, error) {
	if path == "" {
		var err error
		path, err = defaultDataDir(runtime.GOOS)
		if err != nil {
			return "", err
		}
	}
	return filepath.Abs(path)
}

func defaultDataDir(goos string) (string, error) {
	var base string
	switch goos {
	case "windows":
		base = os.Getenv("LOCALAPPDATA")
		if base == "" {
			return "", fmt.Errorf("LOCALAPPDATA が設定されていません")
		}
	case "darwin", "linux":
		if goos == "linux" {
			base = os.Getenv("XDG_DATA_HOME")
		}
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			if goos == "darwin" {
				base = filepath.Join(home, "Library", "Application Support")
			} else {
				base = filepath.Join(home, ".local", "share")
			}
		}
	default:
		return "", fmt.Errorf("%s 用の既定のデータディレクトリがありません (-data を指定してください)", goos)
	}
	return filepath.Join(base, dataDirName), nil
}
