package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAdaptFrontendDisablesPublish 验证生成项目移除发布入口并禁止业务包发布。
func TestAdaptFrontendDisablesPublish(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"Makefile": `.PHONY: package \
	publish publish-only publish-admin publish-uni-app publish-taro-app

# ===== npm 发布参数 =====

NPM_REGISTRY ?= https://registry.npmjs.org/
NPM_PACK_DEST ?= dist/npm
NPM_PUBLISH_ENV := NPM_REGISTRY="$(NPM_REGISTRY)"

# ===== npm 打包 =====

package:
	@echo pack

# ===== npm 发布 =====

publish:
	@$(MAKE) publish-only

# ===== 帮助 =====

help:
	@echo "  make publish"
	@printf "  %s\n" "NPM_REGISTRY"
`,
		"scripts/publish_packages.sh":                    "pnpm publish\n",
		"admin/packages/modules/manager/package.json":    `{"name":"@manager/admin-module","private":false,"publishConfig":{"access":"public"},"exports":{".":{"types":"./index.d.ts","default":"./index.ts"}}}`,
		"uni-app/packages/modules/manager/package.json":  `{"name":"@local/manager"}`,
		"taro-app/packages/modules/manager/package.json": `{"name":"@local/manager"}`,
	}
	for filename, content := range files {
		path := filepath.Join(root, filename)
		err := os.MkdirAll(filepath.Dir(path), 0o755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(path, []byte(content), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	err := adaptFrontend(root, "manager")
	if err != nil {
		t.Fatal(err)
	}
	var makefile []byte
	makefile, err = os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(makefile), "publish") || strings.Contains(string(makefile), "NPM_REGISTRY") || !strings.Contains(string(makefile), "package:") || !strings.Contains(string(makefile), "NPM_PACK_DEST") {
		t.Fatalf("前端 Makefile 发布入口未正确清理: %s", makefile)
	}
	_, err = os.Stat(filepath.Join(root, "scripts/publish_packages.sh"))
	if !os.IsNotExist(err) {
		t.Fatalf("发布脚本仍存在: %v", err)
	}
	for _, terminal := range []string{"admin", "uni-app", "taro-app"} {
		var content []byte
		content, err = os.ReadFile(filepath.Join(root, terminal, "packages/modules/manager/package.json"))
		if err != nil {
			t.Fatal(err)
		}
		var config map[string]any
		err = json.Unmarshal(content, &config)
		if err != nil {
			t.Fatal(err)
		}
		if terminal == "admin" && strings.Index(string(content), `"types"`) > strings.Index(string(content), `"default"`) {
			t.Fatalf("exports 条件顺序被改变: %s", content)
		}
		if config["private"] != true || config["publishConfig"] != nil || config["name"] != "@manager/"+terminal+"-module" {
			t.Fatalf("%s 业务包配置不正确: %s", terminal, content)
		}
	}
}
