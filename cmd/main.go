package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/go-genshin-impact-tools/uigf/v4"
)

const (
	APP_NAME    = "go-uigf-merge"
	APP_VERSION = "v1.0"
)

func main() {
	log.SetFlags(0)
	var (
		outputFile string
		inputFiles []string
		err        error
	)
	flag.StringVar(&outputFile, "o", "out/out.json", "output file name")
	flag.Parse()

	if flag.NArg() == 0 {
		log.Println("no input files provided, scanning current directory for .json files (depth 1)")
		inputFiles, err = filepath.Glob("./*.json")

		if err != nil {
			log.Printf("failed to scan current directory for .json files: %v", err)
		} else if len(inputFiles) == 0 {
			log.Println("no .json files found in current directory; please provide input files via arguments or place .json files here")
		}
	} else {
		inputFiles = flag.Args()
	}

	us := []*v4.UIGF{}
	for _, name := range inputFiles {
		data, err := os.ReadFile(name)
		if err != nil {
			log.Fatal(err.Error())
		}

		var u v4.UIGF
		err = v4.Unmarshal(data, &u)
		if err != nil {
			log.Fatalf("invalid json file, name=%s: %v", name, err.Error())
		}
		us = append(us, &u)
		log.Printf("---\n%s", u.String())
	}

	_ = os.MkdirAll(filepath.Dir(outputFile), 0766)

	merged, err := v4.Merge(us...)
	if err != nil {
		log.Fatal(err.Error())
	}
	f, err := os.OpenFile(outputFile, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer f.Close()

	merged.Info.ExportTimestamp = int(time.Now().Unix())
	merged.Info.ExportApp = APP_NAME
	merged.Info.ExportAppVersion = APP_VERSION
	data, err := v4.MarshalIndent(merged, "", " ")
	if err != nil {
		log.Fatal(err.Error())
	}
	fmt.Fprintln(f, string(data))

	log.Printf("=== Merged output written to \"%s\" ===", outputFile)
	log.Printf("\n%s", merged.String())
}
