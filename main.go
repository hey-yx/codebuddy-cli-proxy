package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"workbuddy2api-pure/internal/buildinfo"
	"workbuddy2api-pure/internal/config"
	"workbuddy2api-pure/internal/protocol"
	"workbuddy2api-pure/internal/proxy"
	"workbuddy2api-pure/internal/server"
	"workbuddy2api-pure/internal/store"
	"workbuddy2api-pure/internal/updater"
	"workbuddy2api-pure/web"
)

func main() {
	addrFlag := flag.String("addr", "", "listen address (default 127.0.0.1:8790)")
	dataDirFlag := flag.String("data-dir", "", "data directory (default ./data)")
	webDirFlag := flag.String("web-dir", "", "serve static web files from directory instead of embedded assets")
	versionFlag := flag.Bool("version", false, "print version information and exit")
	versionShortFlag := flag.Bool("v", false, "print version information and exit (shorthand)")
	flag.Parse()

	if *versionFlag || *versionShortFlag {
		fmt.Println(buildinfo.Current().String())
		return
	}

	updater.CleanupBackup("")

	dataDir := strings.TrimSpace(*dataDirFlag)
	if dataDir == "" {
		dataDir = config.Env("WBP_DATA_DIR", "CCP_DATA_DIR")
	}
	if dataDir == "" {
		dataDir = "./data"
	}

	cfg, created, err := config.Load(dataDir)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}
	pool, err := store.NewPool(dataDir, cfg)
	if err != nil {
		log.Fatalf("load account pool failed: %v", err)
	}

	bridge, bErr := proxy.StartNodeBridge()
	if bErr != nil {
		log.Printf("node TLS bridge unavailable (%v), falling back to Go net/http", bErr)
	} else {
		pool.SetNodeBridge(bridge)
	}

	presenceCtx, presenceCancel := context.WithCancel(context.Background())
	defer presenceCancel()
	if config.Env("WBP_DISABLE_PRESENCE", "CCP_DISABLE_PRESENCE") != "1" {
		pool.StartPresence(presenceCtx)
	}

	restartCh := make(chan string, 1)
	upd := updater.NewManager(updater.Options{
		Config:  cfg,
		DataDir: dataDir,
		RestartFunc: func(exePath string) error {
			select {
			case restartCh <- exePath:
				return nil
			default:
				return updater.ErrBusy
			}
		},
	})
	upd.StartBackground(presenceCtx)

	snap := cfg.Snapshot()
	listenAddr := strings.TrimSpace(*addrFlag)
	if listenAddr == "" {
		if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
			listenAddr = ":" + port
		} else {
			listenAddr = snap.ListenAddr
		}
	}

	var webFS fs.FS = web.Files
	webDir := strings.TrimSpace(*webDirFlag)
	if webDir == "" {
		webDir = config.Env("WBP_WEB_DIR", "CCP_WEB_DIR")
	}
	if webDir != "" {
		info, err := os.Stat(webDir)
		if err != nil || !info.IsDir() {
			log.Fatalf("invalid --web-dir %q: must be an existing directory", webDir)
		}
		webFS = os.DirFS(webDir)
	}

	srv := server.New(cfg, pool, webFS)
	srv.SetUpdater(upd)
	srv.EnableSessionPersistence(filepath.Join(dataDir, "sessions.json"))
	srv.EnableRequestLogPersistence(filepath.Join(dataDir, "requests.json"))
	httpSrv := &http.Server{
		Addr:              listenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("workbuddy2api-pure v%s (WorkBuddy Desktop + CodeBuddy CLI %s)", server.Version, protocol.CLIVersion)
		log.Printf("transport : %s (node=%s)", pool.TransportMode(), pool.NodeVersion())
		log.Printf("dashboard : http://%s/", displayHost(listenAddr))
		log.Printf("openai api: http://%s/v1", displayHost(listenAddr))
		log.Printf("data dir  : %s (%d accounts)", dataDir, len(pool.Views()))
		if webDir != "" {
			log.Printf("web dir   : %s (live from disk)", webDir)
		}
		if created && snap.PanelPasswordDefault {
			log.Printf("initial panel password: admin (change it in console)")
		}
		if created && len(snap.APIKeys) > 0 {
			log.Printf("initial api key: %s", snap.APIKeys[0].Key)
		}
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	var restartExe string
	select {
	case <-sigCh:
	case restartExe = <-restartCh:
	}

	presenceCancel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	if bridge != nil {
		bridge.Close()
	}

	if restartExe != "" {
		log.Printf("restarting with updated binary: %s", restartExe)
		if err := updater.ExecRestart(restartExe, os.Args, os.Environ()); err != nil {
			log.Fatalf("exec restart failed: %v", err)
		}
	}
}

func displayHost(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "127.0.0.1" + addr
	}
	return addr
}
