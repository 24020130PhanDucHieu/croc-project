package datasets

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
)

const (
	manyFilesMin = 4 << 10
	manyFilesMax = 44 << 10
)

// generateManyFiles writes manyfiles-<size>/ under dir: text files of 4-44 KiB
// spread over four subfolders until size bytes are used. The sizes come from a
// fixed seed, so the same size always gives the same folder layout.
func generateManyFiles(dir string, size int64) (string, error) {
	root := filepath.Join(dir, fmt.Sprintf("%s-%d", ManyFiles, size))
	r := rand.New(rand.NewPCG(7, 11))
	for i, left := 0, size; left > 0; i++ {
		n := int64(manyFilesMin + r.IntN(manyFilesMax-manyFilesMin))
		if n > left || left-n < manyFilesMin {
			n = left
		}
		sub := filepath.Join(root, fmt.Sprintf("part%d", i%4))
		if err := os.MkdirAll(sub, 0o755); err != nil {
			return "", err
		}
		if err := writeSmallFile(filepath.Join(sub, fmt.Sprintf("f%04d.txt", i)), n); err != nil {
			os.RemoveAll(root)
			return "", err
		}
		left -= n
	}
	return root, nil
}

func writeSmallFile(path string, n int64) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	err = writeText(w, n)
	if err == nil {
		err = w.Flush()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
