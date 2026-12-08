package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const adminBackendModule = "github.com/liujitcn/kratos-admin/backend"

// projectDependencyResolver 隔离远端版本查询，供生成流程与离线测试使用。
type projectDependencyResolver struct {
	backend  func() (backendDependency, error)
	frontend func(string) (string, error)
}

// backendDependency 表示选定的稳定版本及其本地缓存状态。
type backendDependency struct {
	version string
	cached  bool
}

// resolveBackendDependency 查询远端最新稳定发布版本，并检查该版本的本地缓存。
func resolveBackendDependency() (backendDependency, error) {
	return resolveBackendDependencyWithQuery(queryDependencyCommand)
}

// resolveBackendDependencyWithQuery 先确认远端最新版本，再检查本地是否已有对应依赖。
func resolveBackendDependencyWithQuery(query func(string, ...string) ([]byte, error)) (backendDependency, error) {
	projectProgress.Printf("检查远端 backend/v* tag（最多等待 20 秒）")
	output, err := query("git", "ls-remote", "--tags", "--refs", "https://github.com/liujitcn/kratos-admin.git", "backend/v*")
	if err != nil {
		return backendDependency{}, fmt.Errorf("无法确认远端最新 Backend 稳定版本: %w", err)
	}
	var version string
	version, err = latestBackendVersion(string(output))
	if err != nil {
		return backendDependency{}, err
	}
	var cacheDirectory []byte
	cacheDirectory, err = query("go", "env", "GOMODCACHE")
	if err != nil {
		return backendDependency{}, err
	}
	var cached bool
	cached, err = backendVersionCached(strings.TrimSpace(string(cacheDirectory)), version)
	return backendDependency{version: version, cached: cached}, err
}

// isStableBackendVersion 判断版本是否适用于无主版本后缀的 Backend 模块。
func isStableBackendVersion(version string) bool {
	return semver.IsValid(version) && semver.Canonical(version) == version && semver.Prerelease(version) == "" && (semver.Major(version) == "v0" || semver.Major(version) == "v1")
}

// resolveFrontendVersion 查询 npm latest 对应的精确版本，让 pnpm 按版本复用 CLI 缓存。
func resolveFrontendVersion(packageName string) (string, error) {
	projectProgress.Printf("检查 %s 的 npm latest 版本（最多等待 20 秒）", packageName)
	output, err := queryDependencyCommand("pnpm", "view", packageName, "dist-tags.latest", "--registry=https://registry.npmjs.org/", "--json")
	if err != nil {
		return "", err
	}
	var version string
	err = json.Unmarshal(output, &version)
	if err != nil {
		return "", fmt.Errorf("解析 %s 的 npm 版本失败: %w", packageName, err)
	}
	if !semver.IsValid("v"+version) || semver.Canonical("v"+version) != "v"+version {
		return "", fmt.Errorf("%s 返回无效的 npm 版本: %q", packageName, version)
	}
	return version, nil
}

// queryDependencyCommand 限时执行只读版本查询，避免版本比较本身无限等待。
func queryDependencyCommand(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, name, args...)
	command.Env = append(os.Environ(), "GOWORK=off", "GIT_TERMINAL_PROMPT=0")
	command.WaitDelay = time.Second
	output, err := command.CombinedOutput()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("查询 %s %s 超时: %w", name, strings.Join(args, " "), ctx.Err())
	}
	if err != nil {
		return nil, fmt.Errorf("查询 %s %s 失败: %w\n%s", name, strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return output, nil
}

// latestBackendVersion 按语义版本选取当前无主版本后缀模块可用的最新稳定 tag。
func latestBackendVersion(tags string) (string, error) {
	var latest string
	for line := range strings.SplitSeq(tags, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || !strings.HasPrefix(fields[1], "refs/tags/backend/") {
			continue
		}
		version := strings.TrimPrefix(fields[1], "refs/tags/backend/")
		// 排除预发布、非规范版本及需要 /v2 等模块后缀的发布。
		if !isStableBackendVersion(version) {
			continue
		}
		if latest == "" || semver.Compare(version, latest) > 0 {
			latest = version
		}
	}
	if latest == "" {
		return "", fmt.Errorf("远端没有可用的 Backend 稳定发布 tag")
	}
	return latest, nil
}

// backendVersionCached 检查指定版本的源码和下载缓存，避免把未完成下载视为缓存命中。
func backendVersionCached(cacheDirectory, version string) (bool, error) {
	download := filepath.Join(cacheDirectory, "cache", "download", adminBackendModule, "@v")
	for _, file := range []string{
		filepath.Join(cacheDirectory, adminBackendModule+"@"+version, "go.mod"),
		filepath.Join(download, version+".mod"),
		filepath.Join(download, version+".zip"),
		filepath.Join(download, version+".ziphash"),
	} {
		info, err := os.Stat(file)
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("检查 Backend 模块缓存 %s: %w", file, err)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return false, nil
		}
	}
	return true, nil
}
