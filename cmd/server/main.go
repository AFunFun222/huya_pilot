package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"take_it_easy/internal/claude"
	"take_it_easy/internal/config"
	"take_it_easy/internal/events"
	"take_it_easy/internal/flow"
	"take_it_easy/internal/gitx"
	"take_it_easy/internal/guard"
	"take_it_easy/internal/handler"
	"take_it_easy/internal/server"
	"take_it_easy/internal/store"
	"take_it_easy/internal/suggest"
)

const httpReadHeaderTimeout = 10 * time.Second

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "guard-hook" {
		runGuardHook(args[1:])
		return
	}
	if len(args) > 0 && args[0] == "serve" {
		args = args[1:]
	}
	runServer(args)
}

func runGuardHook(args []string) {
	fs := flag.NewFlagSet("guard-hook", flag.ContinueOnError)
	workspace := fs.String("workspace", "", "workspace path")
	if err := fs.Parse(args); err != nil {
		os.Exit(0)
	}
	if err := guard.HandleHook(*workspace, os.Stdin, os.Stdout); err != nil {
		log.Printf("guard hook: %v", err)
		os.Exit(1)
	}
}

func runServer(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	port := fs.Int("port", 0, "listen port")
	dataDir := fs.String("data-dir", "", "data directory")
	configPath := fs.String("config", "", "config file")
	_ = fs.Parse(args)
	cfg, err := config.Load(*dataDir, *configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	if *port > 0 {
		cfg.Port = *port
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer st.Close()
	if n, err := st.RecoverInterrupted(context.Background()); err != nil {
		log.Printf("恢复中断步骤失败: %v", err)
	} else if n > 0 {
		log.Printf("检测到 %d 个中断的执行步骤，已标记为失败", n)
	}
	hub := events.New()
	engine := flow.New(cfg, st, claude.New(cfg.ClaudeBin), gitx.New(), hub)
	deps := &handler.Deps{
		Store:     st,
		Engine:    engine,
		Config:    cfg,
		Hub:       hub,
		Suggester: suggest.New(cfg, st),
	}
	srv := server.New(deps)
	httpServer := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           srv.Routes(),
		ReadHeaderTimeout: httpReadHeaderTimeout,
	}
	log.Printf("Take It Easy 已启动：http://%s（数据目录：%s）", cfg.Addr(), cfg.DataDir)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("服务退出: %v", err)
	}
}
