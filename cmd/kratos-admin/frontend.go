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

// adaptFrontend 修正独立前端 CLI 生成的包名、类型配置和发布脚本。
func adaptFrontend(root, businessModules string) error {
	modules := strings.Split(businessModules, ",")
	localPackage := regexp.MustCompile(`@local/[a-z][a-z0-9-]*`)
	publishDefault := regexp.MustCompile(`(?m)^  set -- \[\[\[range \.Modules\]\]\].*$`)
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
		terminal, _, _ := strings.Cut(relative, "/")
		if relative != "scripts/publish_packages.sh" && ((terminal != "uni-app" && terminal != "taro-app") || (entry.Name() != ".env.production-h5" && !slices.Contains([]string{".json", ".ts", ".mjs", ".md"}, filepath.Ext(path)))) {
			return nil
		}
		var raw []byte
		raw, err = os.ReadFile(path)
		if err != nil {
			return err
		}
		content := string(raw)
		if relative == "scripts/publish_packages.sh" {
			content = publishDefault.ReplaceAllStringFunc(content, func(string) string {
				return "  echo \"请指定待发布的业务模块目录（例如 make -C frontend publish-only）\" >&2\n  exit 1"
			})
		} else {
			content = localPackage.ReplaceAllStringFunc(content, func(name string) string {
				moduleName := strings.TrimPrefix(name, "@local/")
				if slices.Contains(modules, moduleName) {
					return "@" + moduleName + "/" + terminal + "-module"
				}
				return name
			})
		}
		switch relative {
		case "uni-app/.env.production-h5", "taro-app/.env.production-h5":
			content = strings.ReplaceAll(content, "VITE_APP_BASE_PATH=/app/", "VITE_APP_BASE_PATH=/"+terminal+"/")
		case "uni-app/apps/uni-app/vite.config.ts":
			content = strings.NewReplacer(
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
