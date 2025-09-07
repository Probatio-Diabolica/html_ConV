package options

import "flag"

type Config struct {
	InPath     string
	OutPath    string
	Title      string
	Standalone bool
	CSSHref    string
	UnsafeHTML bool
}

func Parse() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.InPath, "in", "", "Input Markdown file (default: stdin)")
	flag.StringVar(&cfg.OutPath, "out", "", "Output HTML file (default: stdout)")
	flag.StringVar(&cfg.Title, "title", "", "HTML document title (default: derived from input name)")
	flag.BoolVar(&cfg.Standalone, "standalone", true, "Wrap output in a minimal HTML5 document")
	flag.StringVar(&cfg.CSSHref, "css", "", "Optional CSS file/URL to <link> in the head (only if -standalone)")
	flag.BoolVar(&cfg.UnsafeHTML, "unsafe", false, "Allow raw HTML inside Markdown")

	flag.Parse()

	return cfg
}
