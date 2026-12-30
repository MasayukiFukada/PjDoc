package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/MasayukiFukada/PjDoc/internal/features/show_version"
	"github.com/MasayukiFukada/PjDoc/internal/features/watch_changes"
	"github.com/MasayukiFukada/PjDoc/internal/shared/pathfilter"
	sharedweb "github.com/MasayukiFukada/PjDoc/internal/shared/web"
)

const (
	defaultHost          = "127.0.0.1"
	defaultWatchInterval = 1 * time.Second
	shutdownTimeout      = 5 * time.Second
)

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
}

func main() {
	host := flag.String("host", defaultHost, "Host address to bind to (use 0.0.0.0 to expose on LAN)")
	port := flag.Int("port", 18080, "Port to listen on")
	dir := flag.String("dir", ".", "Root directory to serve Markdown files from")
	openBrowser := flag.Bool("open", true, "Automatically open browser")
	plantumlServer := flag.String("plantuml-server", "https://kroki.io", "PlantUML / Kroki server URL endpoint for diagram rendering")
	showVersion := flag.Bool("version", false, "Show version information")
	showVersionShort := flag.Bool("v", false, "Show version information")
	flag.Parse()

	if *showVersion || *showVersionShort {
		fmt.Println(show_version.GetInfo())
		os.Exit(0)
	}

	absDir, err := filepath.Abs(*dir)
	if err != nil {
		log.Fatalf("Failed to resolve absolute path: %v", err)
	}

	broadcaster := watch_changes.NewBroadcaster()

	watchCtx, watchCancel := context.WithCancel(context.Background())
	// 定期的にファイルの更新・追加・削除を走査して変更検知 (Hot Reload) を行います
	go watchFileChanges(watchCtx, absDir, broadcaster, defaultWatchInterval)

	cfg := sharedweb.ServerConfig{
		RootDir:        absDir,
		Port:           *port,
		PlantUMLServer: *plantumlServer,
		Broadcaster:    broadcaster,
	}

	serverMux, err := sharedweb.NewServer(cfg, sharedweb.EmbeddedAssets)
	if err != nil {
		log.Fatalf("Failed to initialize server: %v", err)
	}

	addr := net.JoinHostPort(*host, strconv.Itoa(*port))
	server := newHTTPServer(addr, serverMux)

	go func() {
		displayHost := *host
		if displayHost == "" || displayHost == "0.0.0.0" || displayHost == "::" {
			displayHost = "localhost"
		}
		url := fmt.Sprintf("http://%s", net.JoinHostPort(displayHost, strconv.Itoa(*port)))
		fmt.Printf("📌 %s\n", show_version.GetInfo())
		fmt.Printf("🚀 PjDoc server starting on %s (bind: %s)\n", url, addr)
		fmt.Printf("📂 Serving Markdown documents from: %s\n", absDir)

		if *openBrowser {
			openURL(url)
		}

		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// シグナルハンドリングによるグレースフルシャットダウン処理
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down PjDoc server gracefully...")
	watchCancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}
}

func watchFileChanges(ctx context.Context, rootDir string, broadcaster *watch_changes.Broadcaster, interval time.Duration) {
	lastSnapshot := snapshotMarkdownFiles(rootDir)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			current := snapshotMarkdownFiles(rootDir)
			if !snapshotsEqual(lastSnapshot, current) {
				broadcaster.NotifyReload()
				lastSnapshot = current
			}
		}
	}
}

func snapshotMarkdownFiles(rootDir string) map[string]time.Time {
	snapshot := make(map[string]time.Time)

	_ = filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if path != rootDir && pathfilter.IsExcludedName(info.Name()) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if pathfilter.IsMarkdownFile(info.Name()) {
			snapshot[path] = info.ModTime()
		}
		return nil
	})

	return snapshot
}

func snapshotsEqual(a, b map[string]time.Time) bool {
	if len(a) != len(b) {
		return false
	}
	for path, modTimeA := range a {
		modTimeB, ok := b[path]
		if !ok || !modTimeA.Equal(modTimeB) {
			return false
		}
	}
	return true
}

func openURL(url string) {
	var err error
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	}
	if err != nil {
		fmt.Printf("Failed to automatically open browser: %v\n", err)
	}
}
