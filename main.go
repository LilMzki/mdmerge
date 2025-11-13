package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func isBinary(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return true
	}
	defer f.Close()

	buf := make([]byte, 8000)
	n, _ := f.Read(buf)

	return bytes.IndexByte(buf[:n], 0) != -1
}

func main() {
	outputFile := "combined.md"

	out, err := os.Create(outputFile)
	if err != nil {
		fmt.Println("failed to create output file:", err)
		return
	}
	defer out.Close()

	writer := bufio.NewWriter(out)

	err = filepath.Walk(".", func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return nil // スキップ
		}

		if info.IsDir() {
			return nil
		}

		// 出力ファイル自身は無視
		if info.Name() == outputFile {
			return nil
		}

		// バイナリファイルは無視
		if isBinary(path) {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		ext := filepath.Ext(path)
		if len(ext) > 1 {
			ext = ext[1:] // .json → json
		}

		// Markdown 出力
		section := fmt.Sprintf(
			"## ./%s\n\n```%s\n%s\n```\n\n",
			path,
			ext,
			strings.TrimRight(string(data), "\n"),
		)

		_, err = writer.WriteString(section)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	writer.Flush()

	fmt.Printf("Done! Output written to %s\n", outputFile)
}
