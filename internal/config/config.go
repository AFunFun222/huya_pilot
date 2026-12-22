package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"take_it_easy/internal/constant"
	"take_it_easy/internal/errs"
)

type Service struct {
	Name    string   `yaml:"name" json:"name"`
	Group   string   `yaml:"group" json:"group"`
	Aliases []string `yaml:"aliases" json:"aliases"`
}

type Config struct {
	Bind                 string            `yaml:"bind" json:"bind"`
	Port                 int               `yaml:"port" json:"port"`
	DataDir              string            `yaml:"data_dir" json:"data_dir"`
	CodeDir              string            `yaml:"code_dir" json:"code_dir"`
	ClaudeBin            string            `yaml:"claude_bin" json:"claude_bin"`
	IDECommand           string            `yaml:"ide_command" json:"ide_command"`
	BranchPrefix         string            `yaml:"branch_prefix" json:"branch_prefix"`
	Concurrency          int               `yaml:"concurrency" json:"concurrency"`
	StepTimeoutMinutes   int               `yaml:"step_timeout_minutes" json:"step_timeout_minutes"`
	TestTimeoutMinutes   int               `yaml:"test_timeout_minutes" json:"test_timeout_minutes"`
	CloneURLTemplate     string            `yaml:"clone_url_template" json:"clone_url_template"`
	RepoGroupURL         string            `yaml:"repo_group_url" json:"repo_group_url"`
	DefaultTestBranch    string            `yaml:"default_test_branch" json:"default_test_branch"`
	AutoResolveConflicts bool              `yaml:"auto_resolve_conflicts" json:"auto_resolve_conflicts"`
	ConfirmEveryStep     bool              `yaml:"confirm_every_step" json:"confirm_every_step"`
	ServiceSearchGroups  []string          `yaml:"service_search_groups" json:"service_search_groups"`
	LocalSearchRoots     []string          `yaml:"local_search_roots" json:"local_search_roots"`
	GitLabAPIURL         string            `yaml:"gitlab_api_url" json:"gitlab_api_url"`
	GitLabToken          string            `yaml:"gitlab_token" json:"-"`
	NotifyWebhook        string            `yaml:"notify_webhook" json:"-"`
	BranchTargets        map[string]string `yaml:"branch_targets" json:"branch_targets"`
	CommonServices       []string          `yaml:"common_services" json:"common_services"`
	Services             []Service         `yaml:"services" json:"services"`
}

func Default(dataDir string) *Config {
	return &Config{
		Bind:                 constant.DefaultBind,
		Port:                 constant.DefaultPort,
		DataDir:              dataDir,
		CodeDir:              constant.DefaultCodeDir,
		ClaudeBin:            "claude",
		BranchPrefix:         constant.DefaultBranchPrefix,
		Concurrency:          constant.DefaultConcurrency,
		StepTimeoutMinutes:   constant.DefaultStepTimeoutMinutes,
		TestTimeoutMinutes:   constant.DefaultTestTimeoutMinutes,
		CloneURLTemplate:     constant.DefaultCloneURLTemplate,
		RepoGroupURL:         constant.DefaultRepoGroupURL,
		DefaultTestBranch:    constant.DefaultTestBranch,
		AutoResolveConflicts: true,
		ConfirmEveryStep:     true,
		LocalSearchRoots:     []string{"~/goCode", "~/GolandProjects", "~/workspace"},
		GitLabAPIURL:         constant.DefaultGitLabAPIURL,
		BranchTargets: map[string]string{
			constant.StoreServiceName: constant.DefaultStoreTestBranch,
		},
		CommonServices: append([]string(nil), constant.DefaultCommonServices...),
		Services: []Service{
			{Name: "acommunity_store_svr", Group: "community/server", Aliases: []string{"store", "商城"}},
			{Name: "coupon_svr", Group: "server/GoServer", Aliases: []string{"coupon", "优惠券"}},
		},
	}
}

// Load resolves the data directory, then reads config.yaml from it when present.
func Load(flagDataDir, flagConfig string) (*Config, error) {
	dataDir, err := ResolveDataDir(flagDataDir)
	if err != nil {
		return nil, err
	}
	cfg := Default(dataDir)
	cfg.DataDir = dataDir
	path := flagConfig
	if path == "" {
		path = filepath.Join(dataDir, "config.yaml")
	}
	path = ExpandHome(path)
	raw, readErr := os.ReadFile(path)
	if readErr == nil {
		if err := yaml.Unmarshal(raw, cfg); err != nil {
			return nil, errs.Newf(errs.CodeInvalidParam, "解析配置文件失败: %v", err)
		}
	} else if !os.IsNotExist(readErr) {
		return nil, errs.Newf(errs.CodeInternal, "读取配置文件失败: %v", readErr)
	}
	cfg.DataDir = dataDir
	cfg.normalize()
	if err := cfg.ensureDirs(); err != nil {
		return nil, err
	}
	if _, statErr := os.Stat(path); os.IsNotExist(statErr) {
		if err := cfg.writeDefault(path); err != nil {
			return nil, errs.Newf(errs.CodeInternal, "写入默认配置失败: %v", err)
		}
	}
	return cfg, nil
}

func ResolveDataDir(v string) (string, error) {
	if strings.TrimSpace(v) == "" {
		v = constant.DefaultDataDir
	}
	v = ExpandHome(v)
	abs, err := filepath.Abs(v)
	if err != nil {
		return "", errs.Newf(errs.CodeInvalidParam, "数据目录非法: %v", err)
	}
	return abs, nil
}

func ExpandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			if p == "~" {
				return home
			}
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func (c *Config) normalize() {
	if c.Bind == "" {
		c.Bind = constant.DefaultBind
	}
	if c.Port <= 0 {
		c.Port = constant.DefaultPort
	}
	if strings.TrimSpace(c.CodeDir) == "" {
		c.CodeDir = constant.DefaultCodeDir
	}
	c.CodeDir = ExpandHome(c.CodeDir)
	if abs, err := filepath.Abs(c.CodeDir); err == nil {
		c.CodeDir = abs
	}
	if c.BranchPrefix == "" {
		c.BranchPrefix = constant.DefaultBranchPrefix
	}
	if c.Concurrency <= 0 {
		c.Concurrency = constant.DefaultConcurrency
	}
	if c.StepTimeoutMinutes <= 0 {
		c.StepTimeoutMinutes = constant.DefaultStepTimeoutMinutes
	}
	if c.TestTimeoutMinutes <= 0 {
		c.TestTimeoutMinutes = constant.DefaultTestTimeoutMinutes
	}
	if c.CloneURLTemplate == "" {
		c.CloneURLTemplate = constant.DefaultCloneURLTemplate
	}
	if c.RepoGroupURL == "" {
		c.RepoGroupURL = constant.DefaultRepoGroupURL
	}
	if c.DefaultTestBranch == "" {
		c.DefaultTestBranch = constant.DefaultTestBranch
	}
	if c.ClaudeBin == "" {
		c.ClaudeBin = "claude"
	}
	if c.BranchTargets == nil {
		c.BranchTargets = map[string]string{}
	}
	if _, ok := c.BranchTargets[constant.StoreServiceName]; !ok {
		c.BranchTargets[constant.StoreServiceName] = constant.DefaultStoreTestBranch
	}
	if len(c.ServiceSearchGroups) == 0 {
		seen := map[string]bool{}
		for _, svc := range c.Services {
			if svc.Group == "" || seen[svc.Group] {
				continue
			}
			seen[svc.Group] = true
			c.ServiceSearchGroups = append(c.ServiceSearchGroups, svc.Group)
		}
	}
	if len(c.LocalSearchRoots) == 0 {
		c.LocalSearchRoots = []string{"~/goCode", "~/GolandProjects", "~/workspace"}
	}
	if c.GitLabAPIURL == "" {
		c.GitLabAPIURL = constant.DefaultGitLabAPIURL
	}
	if c.GitLabToken == "" {
		c.GitLabToken = os.Getenv("GITLAB_TOKEN")
	}
	c.NotifyWebhook = strings.TrimSpace(c.NotifyWebhook)
	if c.NotifyWebhook == "" {
		c.NotifyWebhook = strings.TrimSpace(os.Getenv("NOTIFY_WEBHOOK"))
	}
}

func (c *Config) ensureDirs() error {
	for _, dir := range []string{c.DataDir, c.CodeDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return errs.Newf(errs.CodeInternal, "创建目录失败: %v", err)
		}
	}
	return nil
}

func (c *Config) writeDefault(path string) error {
	raw, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

// CodeRoot returns the fixed root directory for per-requirement code checkouts.
func (c *Config) CodeRoot() string {
	return c.CodeDir
}

func (c *Config) DBPath() string {
	return filepath.Join(c.DataDir, constant.AppName+".db")
}

func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Bind, c.Port)
}

func (c *Config) ServiceByName(name string) (Service, bool) {
	for _, s := range c.Services {
		if s.Name == name {
			return s, true
		}
	}
	return Service{}, false
}

func (c *Config) ServiceNames() []string {
	names := make([]string, 0, len(c.Services))
	for _, s := range c.Services {
		names = append(names, s.Name)
	}
	return names
}

func (c *Config) CloneURL(s Service) string {
	path := s.Name
	if s.Group != "" {
		path = s.Group + "/" + s.Name
	}
	return fmt.Sprintf(c.CloneURLTemplate, path)
}

func (c *Config) CloneURLByName(name string) string {
	if s, ok := c.ServiceByName(name); ok {
		return c.CloneURL(s)
	}
	return fmt.Sprintf(c.CloneURLTemplate, name)
}

// LookupCloneURL returns a configured URL only for known catalog services.
func (c *Config) LookupCloneURL(name string) (string, bool) {
	s, ok := c.ServiceByName(name)
	if !ok {
		return "", false
	}
	return c.CloneURL(s), true
}

func (c *Config) TargetBranch(service string) string {
	if v, ok := c.BranchTargets[service]; ok && v != "" {
		return v
	}
	return c.DefaultTestBranch
}
