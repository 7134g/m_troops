package main

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/mholt/archives"
)

func archiverRar(fileName, dir, password string) error {
	rar := archives.Rar{
		Name:     fileName,
		Password: password,
	}
	return rar.Extract(context.Background(), nil, func(_ context.Context, info archives.FileInfo) error {
		fpath := filepath.Join(dir, filepath.FromSlash(info.NameInArchive))
		if info.IsDir() {
			return os.MkdirAll(fpath, os.ModePerm)
		}

		if err := os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
			return err
		}

		in, err := info.Open()
		if err != nil {
			return err
		}
		defer in.Close()

		out, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			return err
		}
		defer out.Close()

		_, err = io.Copy(out, in)
		return err
	})
}
