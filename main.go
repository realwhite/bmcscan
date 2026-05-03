package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/malfunkt/iprange"
	"github.com/schollz/progressbar/v3"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	var ipRange, username, password string
	var workersCount int

	flag.StringVar(&ipRange, "ips", "", "IP range to scan")
	flag.StringVar(&username, "username", "", "Username")
	flag.StringVar(&password, "password", "", "Password")

	flag.IntVar(&workersCount, "workers", 1, "Number of workers")

	flag.Parse()

	ranges, err := iprange.Parse(ipRange)
	if err != nil {
		logger.Error("failed to parse ip range", "err", err)
		os.Exit(1)
	}

	ips := ranges.Expand()
	logger.Info("IP counts", "count", len(ips))
	logger.Info("Workers counts", "workers", workersCount)

	result := make([]*Server, len(ips))
	for i, ip := range ips {
		result[i] = &Server{IP: ip, Credentials: Credentials{Username: username, Password: password}}
	}

	progressChan := make(chan struct{})

	go func() {
		defer close(progressChan)
		bar := progressbar.Default(int64(len(result)), "scan servers")
		count := 0
		for {
			if count >= len(result) {
				break
			}
			<-progressChan
			bar.Add(1)
			count++
		}

		bar.Finish()

	}()

	checker := NewChecker()

	scanner := NewScanner(checker, progressChan)
	err = scanner.Scan(context.TODO(), workersCount, result)
	if err != nil {
		logger.Error("scan failed", "err", err)
		os.Exit(1)
	}

	<-progressChan
	time.Sleep(1 * time.Second)

	printer := NewPrinter()
	printer.Render(result)

}
