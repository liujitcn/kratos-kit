package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// adaptFrontend 适配三端业务包名、初始化、检查和微信构建配置，移除目录占位文件和 npm 发布能力。
func adaptFrontend(root, businessModules string) error {
	modules := strings.Split(businessModules, ",")
	localPackage := regexp.MustCompile(`@local/[a-z][a-z0-9-]*`)
	publishTargets := regexp.MustCompile(`(?ms)^# ===== npm 发布 =====\n.*?^# ===== 帮助 =====`)
	publishPhony := regexp.MustCompile(` \\\n\tpublish[^\n]*\n`)
	publishOptions := regexp.MustCompile(`(?m)^(NPM_(REGISTRY|ACCESS|TAG|SKIP_GIT_CHECKS|PUBLISH_ENV)\b[^\n]*|\t@(echo|printf) [^\n]*(make publish|"NPM_(REGISTRY|ACCESS|TAG|SKIP_GIT_CHECKS)")[^\n]*)\n`)
	publishDocs := strings.NewReplacer(
		"independently publishable", "local",
		"publishable module source", "packaged module source",
		"npm publish directories", "local package directories",
		"which can be published to npm and composed into different hosts", "which can be composed into different hosts locally",
		", and npm publish settings", "",
		"for npm publishing", "for local packaging",
		"可以发布到 npm 后被不同宿主组合使用", "可以由本地宿主组合使用",
		"和 npm 发布配置", "",
		"npm 发布声明文件", "本地打包声明文件",
		"npm 发布目录", "本地打包目录",
	)
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if slices.Contains([]string{"node_modules", "dist", ".git"}, entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		// 三端 CLI 会为业务模块写入占位文件，保留目录供后续生成代码。
		if entry.Name() == ".gitkeep" || relative == "scripts/publish_packages.sh" {
			return os.Remove(path)
		}
		terminal, _, _ := strings.Cut(relative, "/")
		modulePackage := strings.HasPrefix(relative, terminal+"/packages/modules/") && strings.HasSuffix(relative, "/package.json") && strings.Count(relative, "/") == 4
		adminReadme := terminal == "admin" && entry.Name() == "README.md"
		if relative != "Makefile" && !modulePackage && !adminReadme && ((terminal != "uni-app" && terminal != "taro-app") || (entry.Name() != ".env.production-h5" && !slices.Contains([]string{".json", ".ts", ".mjs", ".md"}, filepath.Ext(path)))) {
			return nil
		}
		var raw []byte
		raw, err = os.ReadFile(path)
		if err != nil {
			return err
		}
		content := string(raw)
		if relative == "Makefile" {
			// 前端 CLI 的已发布版本仍会生成旧的发布入口。
			content = publishTargets.ReplaceAllString(content, "# ===== 帮助 =====")
			content = publishPhony.ReplaceAllString(content, "\n")
			content = publishOptions.ReplaceAllString(content, "")
			content = strings.ReplaceAll(content, "# ===== npm 发布参数 =====", "# ===== npm 打包参数 =====")
			content = strings.ReplaceAll(content, "NPM_PACK_DEST ?= dist/npm\n\n\n", "NPM_PACK_DEST ?= dist/npm\n\n")
			// Git 不跟踪空目录，移动端的包导出检查要求每个模块的 views 目录存在。
			content = strings.Replace(content, "\ninit:\n", `
init:
	@mkdir -p $(foreach module,$(BUSINESS_MODULES),uni-app/packages/modules/$(module)/src/views taro-app/packages/modules/$(module)/src/views)
`, 1)
		} else if terminal != "admin" {
			content = localPackage.ReplaceAllStringFunc(content, func(name string) string {
				moduleName := strings.TrimPrefix(name, "@local/")
				if slices.Contains(modules, moduleName) {
					return "@" + moduleName + "/" + terminal + "-module"
				}
				return name
			})
		}
		if adminReadme {
			content = publishDocs.Replace(content)
		}
		if modulePackage {
			// 保持 exports 中条件的原始顺序，避免 default 覆盖 types。
			var config map[string]json.RawMessage
			err = json.Unmarshal([]byte(content), &config)
			if err != nil {
				return err
			}
			config["private"] = json.RawMessage("true")
			delete(config, "publishConfig")
			var rawJSON []byte
			rawJSON, err = json.MarshalIndent(config, "", "  ")
			if err != nil {
				return err
			}
			content = string(rawJSON) + "\n"
		}
		switch relative {
		case "uni-app/scripts/check-package-exports.mjs", "taro-app/scripts/check-package-exports.mjs":
			// @local/system 改名后，已注册的包入口仍走 exports 校验，私有别名继续拦截。
			if slices.Contains(modules, "system") {
				content = strings.Replace(content, "if (specifier.startsWith('@system/') && !isWithin(sourceFile, systemRoot))", `if (
      specifier.startsWith('@system/') &&
      packages.get(specifier)?.packageRoot !== systemRoot &&
      !isWithin(sourceFile, systemRoot)
    )`, 1)
			}
		case "uni-app/.env.production-h5", "taro-app/.env.production-h5":
			content = strings.ReplaceAll(content, "VITE_APP_BASE_PATH=/app/", "VITE_APP_BASE_PATH=/"+terminal+"/")
		case "uni-app/apps/uni-app/vite.config.ts":
			content = strings.NewReplacer(
				// 即使后续才追加 system，也不能让官方源码别名截获本地业务包。
				"{ find: '@system', replacement: resolve(systemRoot, 'src') }", `{
          find: /^@system(?=\/|$)(?!\/uni-app-module(?:\/|$))/,
          replacement: resolve(systemRoot, 'src'),
        }`,
				// pnpm 将移动端依赖安装在宿主下，别名与页面生成器必须解析到同一份源码。
				"const coreRoot = resolve(workspaceRoot, 'node_modules/", "const appRoot = dirname(fileURLToPath(import.meta.url))\nconst coreRoot = resolve(appRoot, 'node_modules/",
				"const systemRoot = resolve(workspaceRoot, 'node_modules/", "const systemRoot = resolve(appRoot, 'node_modules/",
				"function resolveHttpsOptions(env, root)", "function resolveHttpsOptions(env: Record<string, string>, root: string)",
				"function resolveEnv(mode)", "function resolveEnv(mode: string)",
				"defineConfig(({ mode }) =>", "defineConfig(({ mode }: ConfigEnv): UserConfig =>",
				"mode === 'production-h5' ? '/app/'", "mode === 'production-h5' ? '/uni-app/'",
				"{ changeOrigin: true, target: devEnv.VITE_APP_API_URL, ...apiProxyOptions },\n        '/events'", "{\n          changeOrigin: true,\n          target: devEnv.VITE_APP_API_URL,\n          ...apiProxyOptions,\n        },\n        '/events'",
				"...(process.env.UNI_OUTPUT_DIR ? { outDir: process.env.UNI_OUTPUT_DIR, emptyOutDir: true } : {}),", "...(process.env.UNI_OUTPUT_DIR\n        ? { outDir: process.env.UNI_OUTPUT_DIR, emptyOutDir: true }\n        : {}),",
			).Replace(content)
		case "uni-app/apps/uni-app/vite-env.d.ts":
			if !strings.Contains(content, "declare module '*.uvue'") {
				content += "\ndeclare module '*.uvue' {\n  import type { DefineComponent } from 'vue'\n\n  const component: DefineComponent\n  export default component\n}\n"
			}
		case "taro-app/apps/taro-app/config/index.ts":
			// 旧模板也可启用 Taro 原生分包优化；Webpack 插件由匹配版本的 npm CLI 注册。
			if !strings.Contains(content, "optimizeMainPackage:") {
				content = strings.Replace(content, "    mini: {\n", "    mini: {\n      optimizeMainPackage: { enable: true },\n", 1)
			}
		case "uni-app/apps/uni-app/manifest.json", "taro-app/apps/taro-app/project.config.json":
			content, err = adaptWeixinSettings(relative, content)
			if err != nil {
				return err
			}
		case "uni-app/apps/uni-app/package.json", "uni-app/apps/uni-app/tsconfig.tsc.json":
			var config map[string]any
			err = json.Unmarshal([]byte(content), &config)
			if err != nil {
				return err
			}
			if strings.HasSuffix(relative, "/package.json") {
				dependencies, _ := config["devDependencies"].(map[string]any)
				if dependencies == nil {
					dependencies = make(map[string]any)
					config["devDependencies"] = dependencies
				}
				if _, exists := dependencies["@types/node"]; !exists {
					dependencies["@types/node"] = "^18.19.130"
				}
			} else {
				options, ok := config["compilerOptions"].(map[string]any)
				if !ok {
					return fmt.Errorf("%s 缺少 compilerOptions", relative)
				}
				types, _ := options["types"].([]any)
				if !slices.Contains(types, any("node")) {
					options["types"] = append(types, "node")
				}
			}
			var rawJSON []byte
			rawJSON, err = json.MarshalIndent(config, "", "  ")
			if err != nil {
				return err
			}
			content = string(rawJSON) + "\n"
		}
		if terminal == "uni-app" && strings.HasSuffix(relative, "/src/index.mjs") {
			for _, name := range modules {
				packageName := "@" + name + "/uni-app-module"
				content = strings.ReplaceAll(content, "defineKratosAppModule({ name: '"+packageName+"', pages: {}, views: {}, messages: LOCALE_MESSAGES })", "defineKratosAppModule({\n  name: '"+packageName+"',\n  pages: {},\n  views: {},\n  messages: LOCALE_MESSAGES,\n})")
			}
		}
		if content == string(raw) {
			return nil
		}
		return os.WriteFile(path, []byte(content), 0o644)
	})
}

// adaptWeixinSettings 补齐两端微信构建默认值，不覆盖脚手架显式设置或重排已完整的配置。
func adaptWeixinSettings(path, content string) (string, error) {
	var config map[string]any
	err := json.Unmarshal([]byte(content), &config)
	if err != nil {
		return "", fmt.Errorf("解析 %s: %w", path, err)
	}
	weixin := config
	changed := false
	if strings.HasSuffix(path, "/manifest.json") {
		weixin, _ = config["mp-weixin"].(map[string]any)
		if weixin == nil {
			return "", fmt.Errorf("%s 缺少 mp-weixin 配置", path)
		}
		if _, exists := weixin["lazyCodeLoading"]; !exists {
			weixin["lazyCodeLoading"] = "requiredComponents"
			changed = true
		}
	}
	if weixin == nil {
		return "", fmt.Errorf("%s 必须是微信项目配置对象", path)
	}
	setting, ok := weixin["setting"].(map[string]any)
	if !ok {
		if _, exists := weixin["setting"]; exists {
			return "", fmt.Errorf("%s 的 setting 必须是对象", path)
		}
		setting = make(map[string]any)
		weixin["setting"] = setting
	}
	for _, key := range []string{"minified", "minifyWXML", "minifyWXSS"} {
		if _, exists := setting[key]; !exists {
			setting[key] = true
			changed = true
		}
	}
	if !changed {
		return content, nil
	}
	var data []byte
	data, err = json.MarshalIndent(config, "", "  ")
	if err != nil {
		return "", fmt.Errorf("生成 %s: %w", path, err)
	}
	return string(data) + "\n", nil
}
