package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

// addBusinessModules 从当前宿主读取模块顺序，比较两份同版本脚手架，只合并新增模块所需的变更。
func addBusinessModules(directory string, names []string, runner projectCommandRunner) (err error) {
	for _, name := range names {
		if slices.Contains(adminAdditionalModules, name) || name == "kratos-admin" || token.IsKeyword(projectPackageName(name)) {
			return fmt.Errorf("不能使用保留的业务模块名 %q", name)
		}
	}
	var root *os.Root
	root, err = os.OpenRoot(directory)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	var goMod []byte
	goMod, err = root.ReadFile("backend/go.mod")
	if err != nil {
		return fmt.Errorf("请在 kratos-admin 项目根目录执行: %w", err)
	}
	modulePath := modfile.ModulePath(goMod)
	if modulePath == "" {
		return fmt.Errorf("backend/go.mod 缺少 Go module 路径")
	}
	var makefile []byte
	makefile, err = root.ReadFile("frontend/Makefile")
	if err != nil {
		return fmt.Errorf("读取前端模块清单: %w", err)
	}
	matches := regexp.MustCompile(`(?m)^BUSINESS_MODULES[ \t]*:=[ \t]*(.*)$`).FindAllSubmatch(makefile, -1)
	if len(matches) != 1 || len(bytes.Fields(matches[0][1])) == 0 {
		return fmt.Errorf("无法从 frontend/Makefile 确认唯一的 BUSINESS_MODULES 清单")
	}
	current := strings.Fields(string(matches[0][1]))
	all := slices.Concat(current, names)
	var modules []string
	modules, err = parseBusinessModules(strings.Join(all, ","))
	if err != nil {
		return err
	}
	if !slices.Equal(all, modules) {
		return fmt.Errorf("frontend/Makefile 的 BUSINESS_MODULES 必须是空格分隔的本地业务模块")
	}
	var additions []string
	for _, name := range names {
		for _, parent := range []string{"backend/api/proto", "backend/internal/biz", "backend/internal/server", "backend/internal/service"} {
			additions = append(additions, filepath.Join(parent, name))
		}
		for _, cli := range frontendCLIs {
			additions = append(additions, "backend/api/buf."+cli.name+"."+name+".typescript.gen.yaml", filepath.Join("frontend", cli.name, "packages/modules", name))
		}
	}
	for _, path := range additions {
		_, err = root.Lstat(path)
		if err == nil {
			return fmt.Errorf("目标已存在，拒绝覆盖: %s", path)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}

	var versions map[string]string
	versions, err = frontendVersions(root, current, names)
	if err != nil {
		return err
	}
	var temp string
	temp, err = os.MkdirTemp(directory, ".kratos-add-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	initialize := func(target, list string) error {
		return initializeFrontend(target, list, runner, func(pkg string) (string, error) { return versions[pkg], nil })
	}
	var stages [2]string
	for i, list := range [][]string{current, all} {
		parent := filepath.Join(temp, []string{"before", "after"}[i])
		err = os.Mkdir(parent, 0o755)
		if err != nil {
			return err
		}
		stages[i], err = createProjectWithOptions(projectOptions{
			projectName: filepath.Base(directory), modulePath: modulePath, frontendModule: strings.Join(list, ","),
		}, parent, initialize)
		if err != nil {
			return err
		}
		err = runner(stages[i], "backend", "gofmt", "-w", "internal")
		if err != nil {
			return err
		}
	}
	var changes []moduleChange
	changes, err = mergeModuleRegistrations(root, stages[0], stages[1])
	if err != nil {
		return err
	}
	return applyModuleChanges(root, stages[1], additions, changes, runner)
}

// frontendVersions 校验宿主的工作区依赖，并按各端原有版本选择生成器。
func frontendVersions(root *os.Root, current, names []string) (map[string]string, error) {
	// 宿主的 core 依赖由同版本的前端 CLI 写入，追加模块时不升级项目依赖。
	versions := make(map[string]string)
	for _, cli := range frontendCLIs {
		path := filepath.Join("frontend", cli.name, "apps", cli.name, "package.json")
		raw, err := root.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var host struct {
			Dependencies map[string]string `json:"dependencies"`
		}
		err = json.Unmarshal(raw, &host)
		if err != nil {
			return nil, fmt.Errorf("解析 %s: %w", path, err)
		}
		for _, name := range current {
			if host.Dependencies["@"+name+"/"+cli.name+"-module"] != "workspace:*" {
				return nil, fmt.Errorf("%s 与 BUSINESS_MODULES 不一致，缺少本地模块 %s", path, name)
			}
		}
		for _, name := range names {
			if _, exists := host.Dependencies["@"+name+"/"+cli.name+"-module"]; exists {
				return nil, fmt.Errorf("%s 已声明模块 %s", path, name)
			}
		}
		core := strings.TrimSuffix(cli.packageName, "-cli") + "-core"
		version := strings.TrimPrefix(host.Dependencies[core], "^")
		if !semver.IsValid("v"+version) || semver.Canonical("v"+version) != "v"+version {
			return nil, fmt.Errorf("无法从 %s 确认 %s 版本", path, core)
		}
		versions[cli.packageName] = version
	}
	return versions, nil
}

// moduleChange 保留注册文件的原始内容，供写入前复核与失败回滚。
type moduleChange struct {
	path          string
	before, after []byte
}

// mergeModuleRegistrations 只合并脚手架管理的注册入口，冲突时不写入项目。
func mergeModuleRegistrations(root *os.Root, before, after string) ([]moduleChange, error) {
	paths := []string{
		"backend/internal/biz/init.go", "backend/internal/service/init.go", "backend/internal/server/init.go", "backend/internal/module/module.go",
		"frontend/Makefile", "frontend/admin/package.json", "frontend/admin/tsconfig.json",
		"frontend/admin/apps/admin/src/module-manifest.ts", "frontend/uni-app/apps/uni-app/module-manifest.ts",
		"frontend/taro-app/apps/taro-app/src/module-manifest.ts", "frontend/taro-app/apps/taro-app/config/index.ts",
		"frontend/uni-app/scripts/check-package-exports.mjs", "frontend/taro-app/scripts/check-package-exports.mjs",
		"README.md", "frontend/admin/README.md", "frontend/admin/apps/admin/README.md", "frontend/uni-app/README.md", "frontend/taro-app/README.md",
	}
	for _, cli := range frontendCLIs {
		paths = append(paths, filepath.Join("frontend", cli.name, "apps", cli.name, "package.json"))
	}
	var changes []moduleChange
	for _, path := range paths {
		base, err := os.ReadFile(filepath.Join(before, path))
		if err != nil {
			return nil, err
		}
		var next []byte
		next, err = os.ReadFile(filepath.Join(after, path))
		if err != nil {
			return nil, err
		}
		if bytes.Equal(base, next) {
			continue
		}
		var original []byte
		original, err = root.ReadFile(path)
		// 已改写或移除的说明文档由项目自行维护。
		if strings.HasSuffix(path, "README.md") && (errors.Is(err, os.ErrNotExist) || err == nil && !bytes.Equal(original, base)) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if strings.HasSuffix(path, "/init.go") && !bytes.Equal(original, base) {
			// 项目格式化会去掉冗余包别名，先让两份临时模板沿用宿主的导入方式。
			base, next = alignProviderImports(original, base, next)
			if !bytes.Equal(original, base) {
				err = os.WriteFile(filepath.Join(before, path), base, 0o644)
				if err != nil {
					return nil, err
				}
				err = os.WriteFile(filepath.Join(after, path), next, 0o644)
				if err != nil {
					return nil, err
				}
			}
		}
		if !bytes.Equal(original, base) {
			next, err = exec.Command("git", "merge-file", "-p", filepath.Join(root.Name(), path), filepath.Join(before, path), filepath.Join(after, path)).Output()
			if err != nil {
				return nil, fmt.Errorf("无法自动合并 %s，请检查本地注册内容: %w", path, err)
			}
		}
		if strings.HasSuffix(path, ".json") && !json.Valid(next) {
			return nil, fmt.Errorf("合并后 JSON 无效: %s", path)
		}
		changes = append(changes, moduleChange{path: path, before: original, after: next})
	}
	return changes, nil
}

// alignProviderImports 仅在宿主已直接导入同一路径时替换模板的业务包别名，保留其他注册差异用于冲突检测。
func alignProviderImports(original, base, next []byte) ([]byte, []byte) {
	imports := regexp.MustCompile(`(?m)^\t(business[0-9]+) ("[^"\n]+/internal/(?:biz|server|service)/([a-z0-9-]+)")$`)
	for _, match := range imports.FindAllSubmatch(base, -1) {
		plain := "\t" + string(match[2])
		if !bytes.Contains(original, []byte("\n"+plain+"\n")) {
			continue
		}
		replace := strings.NewReplacer(string(match[0]), plain, string(match[1])+".ProviderSet", projectPackageName(string(match[3]))+".ProviderSet")
		base = []byte(replace.Replace(string(base)))
		next = []byte(replace.Replace(string(next)))
	}
	return base, next
}

// applyModuleChanges 安装新增骨架和注册变更，Wire 成功后才替换原生成文件。
func applyModuleChanges(root *os.Root, stage string, additions []string, changes []moduleChange, runner projectCommandRunner) (err error) {
	var source string
	source, err = filepath.Rel(root.Name(), stage)
	if err != nil {
		return err
	}
	var createdDirs, installed []string
	var written []moduleChange
	defer func() {
		if err == nil {
			return
		}
		for _, change := range slices.Backward(written) {
			err = errors.Join(err, root.WriteFile(change.path, change.before, 0o644))
		}
		for _, path := range slices.Backward(installed) {
			err = errors.Join(err, root.Rename(path, filepath.Join(source, path)))
		}
		// 只删除本次创建且仍为空的父目录，保留并发写入的文件。
		for _, dir := range slices.Backward(createdDirs) {
			err = errors.Join(err, root.Remove(dir))
		}
	}()
	for _, path := range additions {
		// Git 不跟踪空目录，首次检出可能没有 api/proto。
		dir := filepath.Dir(path)
		err = root.Mkdir(dir, 0o755)
		if err == nil {
			createdDirs = append(createdDirs, dir)
		} else if !errors.Is(err, os.ErrExist) {
			return err
		}
		_, err = root.Lstat(path)
		if err == nil {
			return fmt.Errorf("目标已存在，拒绝覆盖: %s", path)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		err = root.Rename(filepath.Join(source, path), path)
		if err != nil {
			return err
		}
		installed = append(installed, path)
	}
	for _, change := range changes {
		var current []byte
		current, err = root.ReadFile(change.path)
		if err != nil {
			return err
		}
		if !bytes.Equal(current, change.before) {
			return fmt.Errorf("注册文件已变化，停止写入: %s", change.path)
		}
		written = append(written, change)
		err = root.WriteFile(change.path, change.after, 0o644)
		if err != nil {
			return err
		}
	}
	// BuildModules 对外签名保持不变，仅需重新生成业务模块的内部注入器。
	const wireDir = "backend/internal/module"
	var prefix string
	prefix, err = filepath.Rel(wireDir, source)
	if err != nil {
		return err
	}
	err = runner(root.Name(), wireDir, "go", "run", "github.com/google/wire/cmd/wire@v0.7.0", "gen", "-output_file_prefix="+prefix+string(filepath.Separator), ".")
	if err != nil {
		return err
	}
	return root.Rename(filepath.Join(source, "wire_gen.go"), wireDir+"/wire_gen.go")
}
