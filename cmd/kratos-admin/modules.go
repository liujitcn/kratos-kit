package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// 管理端额外加载的官方模块，顺序与 Admin 默认宿主一致。
var adminAdditionalModules = []string{"rag", "bi"}

// parseBusinessModules 校验模块清单，只返回需要生成本地骨架的业务模块。
func parseBusinessModules(value string) ([]string, error) {
	var modules []string
	if value != "" {
		modules = strings.Split(value, ",")
	}
	pattern := regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	seen := make(map[string]bool)
	for _, name := range modules {
		if !pattern.MatchString(name) || name == "core" {
			return nil, fmt.Errorf("无效的业务模块名 %q：使用小写字母、数字或连字符，不能使用 core", name)
		}
		if seen[name] {
			return nil, fmt.Errorf("业务模块名重复: %s", name)
		}
		seen[name] = true
	}
	// 同名本地模块会遮蔽官方包；只指定内置模块时仍需一个本地业务入口。
	modules = slices.DeleteFunc(modules, func(name string) bool {
		return slices.Contains(adminAdditionalModules, name)
	})
	if len(modules) == 0 {
		return []string{"system"}, nil
	}
	return modules, nil
}
