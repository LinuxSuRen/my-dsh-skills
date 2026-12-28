package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"time"

	skills "github.com/linuxsuren/my-dsh-skills"
	"github.com/linuxsuren/my-dsh-skills/internal/dashboard"
	"github.com/spf13/cobra"
)

// maxPortDrift is how many ports the dashboard probes past --port when
// the configured port is already occupied.
const maxPortDrift = 20

type dashboardOptions struct {
	host       string
	port       int
	strictPort bool
	open       bool
	dirs       []string
}

func newDashboardCmd() *cobra.Command {
	opts := &dashboardOptions{}
	cmd := &cobra.Command{
		Use:   "dashboard",
		Short: "Start a local web dashboard to browse and toggle skills",
		Long: "Start a local web dashboard for the skills found in every known skill " +
			"directory. The dashboard lists and filters skills, and disables a skill by " +
			"moving its directory into the matching \"<directory>.disabled\" backup directory.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runDashboard(cmd.Context(), *opts)
		},
	}
	cmd.Flags().StringVar(&opts.host, "host", "127.0.0.1", "listen host; keep the loopback default unless the network exposure is intentional")
	cmd.Flags().IntVar(&opts.port, "port", 8090, "listen port; when busy the next free port is used unless --strict-port is set")
	cmd.Flags().BoolVar(&opts.strictPort, "strict-port", false, "fail instead of drifting to the next free port")
	cmd.Flags().BoolVar(&opts.open, "open", true, "open the dashboard in the browser once it is ready")
	cmd.Flags().StringSliceVar(&opts.dirs, "dir", nil, "extra skill directory to browse (repeatable)")
	return cmd
}

func runDashboard(ctx context.Context, opts dashboardOptions) error {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve home directory: %w", err)
	}
	sources, err := dashboard.DefaultSources(home, opts.dirs)
	if err != nil {
		return err
	}
	if !isLoopbackHost(opts.host) {
		logger.Warn("dashboard API has no authentication; exposing it beyond loopback is unsafe", "host", opts.host)
	}

	store := dashboard.NewStore(sources, skills.FS(), logger)
	handler := dashboard.NewHandler(store, skills.WebAssets(), logger)

	drift := 0
	if !opts.strictPort {
		drift = maxPortDrift
	}
	listener, port, drifted, err := listenWithDrift(opts.host, opts.port, drift)
	if err != nil {
		return err
	}
	if drifted {
		logger.Warn("configured port is busy, using the next free port",
			"from", opts.port, "to", port)
	}
	targetURL := fmt.Sprintf("http://%s", net.JoinHostPort(displayHost(opts.host), strconv.Itoa(port)))

	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() {
		serveError := server.Serve(listener)
		if serveError != nil && !errors.Is(serveError, http.ErrServerClosed) {
			serveErr <- serveError
		}
		close(serveErr)
	}()

	fmt.Printf("技能面板已启动：%s\n", targetURL)
	fmt.Println("按 Ctrl+C 退出。")
	if opts.open {
		go openDashboard(targetURL, logger)
	}

	select {
	case serveError := <-serveErr:
		if serveError != nil {
			return fmt.Errorf("dashboard server: %w", serveError)
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown dashboard: %w", err)
	}
	if serveError := <-serveErr; serveError != nil {
		return fmt.Errorf("dashboard server: %w", serveError)
	}
	fmt.Println("技能面板已停止。")
	return nil
}

// listenWithDrift listens on startPort, or on the next free port when
// it is occupied. With maxDrift 0 the configured port is mandatory.
func listenWithDrift(host string, startPort, maxDrift int) (net.Listener, int, bool, error) {
	if startPort < 1 || startPort > 65535 {
		return nil, 0, false, fmt.Errorf("端口 %d 无效，请使用 1-65535 之间的端口", startPort)
	}
	for offset := 0; offset <= maxDrift; offset++ {
		port := startPort + offset
		if port > 65535 {
			break
		}
		address := net.JoinHostPort(host, strconv.Itoa(port))
		listener, err := net.Listen("tcp", address)
		if err == nil {
			return listener, port, offset > 0, nil
		}
		if !isAddrInUse(err) {
			return nil, 0, false, fmt.Errorf("无法监听 %s，请检查地址配置", address)
		}
	}
	if maxDrift == 0 {
		return nil, 0, false, fmt.Errorf("端口 %d 已被占用，可用 --port 指定其他端口，或用 lsof -i :%d 排查占用进程", startPort, startPort)
	}
	return nil, 0, false, fmt.Errorf("端口 %d-%d 均已被占用，可用 --port 指定其他端口，或用 lsof -i :%d 排查占用进程",
		startPort, startPort+maxDrift, startPort)
}

func isAddrInUse(err error) bool {
	return errors.Is(err, errAddrInUse)
}

func displayHost(host string) string {
	switch host {
	case "", "0.0.0.0", "::", "[::]":
		return "127.0.0.1"
	default:
		return host
	}
}

func isLoopbackHost(host string) bool {
	if host == "" || host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// openDashboard waits until the server accepts connections and then
// opens the dashboard in the default browser. Failures are warnings
// only: the server keeps running.
func openDashboard(targetURL string, logger *slog.Logger) {
	if runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		logger.Info("skip opening the browser: no graphical display detected")
		return
	}
	parsed, err := url.Parse(targetURL)
	if err != nil {
		logger.Warn("skip opening the browser: invalid dashboard URL", "error", err)
		return
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		conn, dialErr := net.DialTimeout("tcp", parsed.Host, 200*time.Millisecond)
		if dialErr == nil {
			_ = conn.Close()
			break
		}
		if time.Now().After(deadline) {
			logger.Warn("skip opening the browser: dashboard is not reachable", "url", targetURL)
			return
		}
		time.Sleep(100 * time.Millisecond)
	}

	var command *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		command = exec.Command("open", targetURL)
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL)
	default:
		command = exec.Command("xdg-open", targetURL)
	}
	if err := command.Start(); err != nil {
		logger.Warn("open dashboard in browser", "error", err)
		return
	}
	if err := command.Wait(); err != nil {
		logger.Warn("open dashboard in browser", "error", err)
	}
}
