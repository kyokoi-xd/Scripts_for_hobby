package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Порядок важен: длинные/специфичные — раньше коротких.
var abbreviations = []string{"P1Doks", "HYMO", "GO"}

const defaultRoot = `C:\Users\ahahahah\Desktop\vs\GOProject\Scripts_for_hobby\GoogleDrive-Downloader-LMU\downloads`

type abbrPattern struct {
	name string
	re   *regexp.Regexp
}

func main() {
	root := flag.String("root", defaultRoot, "корневая папка (по умолчанию — путь к downloads)")
	apply := flag.Bool("apply", false, "реально перемещать файлы (по умолчанию — dry-run)")
	verbose := flag.Bool("v", false, "печатать каждую посещённую папку")
	deleteDupes := flag.Bool("delete-dupes", false, "если в целевой папке уже есть файл с таким именем — удалить исходный")
	flag.Parse()

	fmt.Printf("Root: %s\n", *root)
	info, err := os.Stat(*root)
	if err != nil {
		log.Fatalf("не могу открыть root: %v", err)
	}
	if !info.IsDir() {
		log.Fatalf("root не папка: %s", *root)
	}
	if *apply {
		fmt.Println("Режим: APPLY (файлы будут перемещены)")
	} else {
		fmt.Println("Режим: DRY-RUN (только показать, добавь -apply для перемещения)")
	}
	fmt.Println()

	patterns := make([]abbrPattern, len(abbreviations))
	for i, ab := range abbreviations {
		patterns[i] = abbrPattern{
			name: ab,
			re: regexp.MustCompile(
				`(?i)(^|[^A-Za-z0-9])` + regexp.QuoteMeta(ab) + `\d*([^A-Za-z0-9]|$)`,
			),
		}
	}

	moved, skipped, dry, deleted, dirsSeen, filesSeen := 0, 0, 0, 0, 0, 0

	err = filepath.WalkDir(*root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			log.Printf("walk error at %s: %v", path, walkErr)
			return nil
		}
		if d.IsDir() {
			dirsSeen++
			if *verbose {
				fmt.Printf("DIR:  %s\n", path)
			}
			return nil
		}
		filesSeen++
		name := d.Name()
		parentDir := filepath.Dir(path)
		parentName := filepath.Base(parentDir)

		// Уже разложено? (родительская папка — это одна из аббревиатур)
		for _, ab := range abbreviations {
			if strings.EqualFold(parentName, ab) {
				if *verbose {
					fmt.Printf("SKIP (already in %s): %s\n", ab, path)
				}
				return nil
			}
		}

		abbr := matchAbbr(name, patterns)
		if abbr == "" {
			fmt.Printf("SKIP (no match): %s\n", path)
			skipped++
			return nil
		}

		dstDir := filepath.Join(parentDir, abbr)
		dst := filepath.Join(dstDir, name)

		// Проверяем, есть ли уже файл в целевой папке — работает и в dry-run.
		exists := false
		if _, err := os.Stat(dst); err == nil {
			exists = true
		}

		// === Дубликат ===
		if exists {
			if !*deleteDupes {
				fmt.Printf("SKIP (exists): %s\n", dst)
				skipped++
				return nil
			}
			if !*apply {
				fmt.Printf("[DRY] DELETE-DUPE: %s (уже есть в %s)\n", path, dstDir)
				dry++
				return nil
			}
			if err := os.Remove(path); err != nil {
				log.Printf("delete dupe %s: %v", path, err)
				return nil
			}
			fmt.Printf("DELETED-DUPE: %s (уже есть в %s)\n", path, dstDir)
			deleted++
			return nil
		}

		// === Новый файл — перемещение ===
		if !*apply {
			// fmt.Printf("[DRY] %s -> %s\n", path, dst)
			dry++
			return nil
		}
		if err := os.MkdirAll(dstDir, 0o755); err != nil {
			log.Printf("mkdir %s: %v", dstDir, err)
			return nil
		}
		if err := os.Rename(path, dst); err != nil {
			log.Printf("move %s: %v", path, err)
			return nil
		}
		fmt.Printf("MOVED: %s -> %s\n", path, dst)
		moved++
		return nil
	})
	if err != nil {
		log.Fatalf("walk: %v", err)
	}

	fmt.Printf("\nГотово. dirs_seen=%d, files_seen=%d, moved=%d, deleted=%d, skipped=%d, dry=%d\n",
		dirsSeen, filesSeen, moved, deleted, skipped, dry)
}

func matchAbbr(name string, patterns []abbrPattern) string {
	for _, p := range patterns {
		if p.re.MatchString(name) {
			return p.name
		}
	}
	return ""
}
