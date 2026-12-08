package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
)

func parseLogLevel(value string) (slog.Level, error) {
	switch strings.ToLower(value) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("invalid log level %q: expected debug, info, warn, or error", value)
	}
}

func main() {
	ip := flag.String("lip", "127.0.0.1", "gateway listen IP")
	port := flag.Int("lport", 3306, "gateway listen port")
	path := flag.String("config", "config.yaml", "gateway YAML configuration")
	logLevel := flag.String("log-level", "info", "minimum log level: debug, info, warn, or error")
	flag.Parse()

	lvl, err := parseLogLevel(*logLevel)
	if err != nil {
		slog.Error("invalid -log-level", "err", err)
		os.Exit(1)
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl})))

	gw, err := loadGateway(*path)
	if err != nil {
		slog.Error("loading gateway configuration failed", "path", *path, "err", err)
		os.Exit(1)
	}
	l, err := net.Listen("tcp", net.JoinHostPort(*ip, strconv.Itoa(*port)))
	if err != nil {
		slog.Error("listening failed", "err", err)
		os.Exit(1)
	}
	defer l.Close()
	slog.Info("MySQL gateway listening", "addr", l.Addr(), "log_level", lvl.String())
	for {
		c, err := l.Accept()
		if err != nil {
			slog.Error("accepting client failed", "err", err)
			os.Exit(1)
		}
		go gw.serve(c)
	}
}
