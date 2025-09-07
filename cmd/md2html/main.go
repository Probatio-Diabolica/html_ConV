package main

import (
	"html/converter"
	"html/options"
	"io"
	"log"
	"os"
)

func main() {
	cfg := options.Parse()

	//reading
	var in io.Reader = os.Stdin
	if cfg.InPath != "" {
		f, err := os.Open(cfg.InPath)
		if err != nil {
			log.Fatalf("open input: %v", err)
		}

		defer f.Close()
		in = f
	}

	src, err := io.ReadAll(in)

	if err != nil {
		log.Fatalf("read input: %v", err)
	}

	//conversion
	c := converter.New(cfg.UnsafeHTML)
	outBytes, err := c.Convert(src, cfg.Standalone, cfg.Title, cfg.CSSHref, cfg.InPath)

	if err != nil {
		log.Fatalf("convert markdown: %v", err)
	}

	if cfg.OutPath == "" {
		if _, err := os.Stdout.Write(outBytes); err != nil {
			log.Fatalf("write stdout: %v", err)
		}
	} else {
		if err := os.WriteFile(cfg.OutPath, outBytes, 0o644); err != nil {
			log.Fatalf("write file: %v", err)
		}
	}

}
