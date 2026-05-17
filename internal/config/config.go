package config

import (
	"flag"
	"fmt"
	"strings"
	"time"
)

type Config struct {
	Host            string
	PortsExpression string
	Concurrency     int
	Timeout         time.Duration
	ShowClosed      bool
	HelpRequested   bool
}

func Parse(args []string) (Config, error) {
	cfg := Config{
		PortsExpression: "1-1024",
		Concurrency:     100,
		Timeout:         1 * time.Second,
	}

	fs := flag.NewFlagSet("portscan", flag.ContinueOnError)
	fs.SetOutput(&silentBuffer{})

	fs.StringVar(&cfg.Host, "host", "", "taranacak host (zorunlu)")
	fs.StringVar(&cfg.PortsExpression, "p", cfg.PortsExpression, "port araligi (orn: 22, 1-1024, 22,80,443)")
	fs.IntVar(&cfg.Concurrency, "c", cfg.Concurrency, "esit anli baglanti sayisi")
	fs.DurationVar(&cfg.Timeout, "t", cfg.Timeout, "her port icin timeout")
	fs.BoolVar(&cfg.ShowClosed, "all", false, "kapali portlari da goster")
	fs.BoolVar(&cfg.HelpRequested, "h", false, "yardim")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if cfg.HelpRequested {
		return cfg, nil
	}
	if cfg.Host == "" {
		return Config{}, fmt.Errorf("--host zorunlu")
	}
	if cfg.Concurrency <= 0 {
		return Config{}, fmt.Errorf("concurrency pozitif olmali")
	}
	if cfg.Timeout <= 0 {
		return Config{}, fmt.Errorf("timeout pozitif olmali")
	}
	return cfg, nil
}

func Usage() string {
	return strings.TrimSpace(`
portscan - basit tcp port tarayicisi

kullanim:
  portscan --host HOST [-p RANGE] [-c N] [-t DUR]

secenekler:
  --host HOST   taranacak host (zorunlu)
  -p RANGE      port araligi (varsayilan 1-1024)
                ornekler: 22, 1-1024, 22,80,443, 1-100,8080
  -c N          esit anli baglanti sayisi (varsayilan 100)
  -t DUR        her port icin timeout (varsayilan 1s)
  --all         kapali portlari da goster
  -h            yardim

uyari: sadece sahip oldugunuz veya izniniz olan hostlari tarayin.
`)
}

type silentBuffer struct{}

func (silentBuffer) Write(p []byte) (int, error) { return len(p), nil }
