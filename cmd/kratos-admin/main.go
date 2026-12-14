package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const commandName = "kratos-admin"

// main 执行项目创建或业务模块追加命令。
func main() {
	err := run(os.Args[1:], os.Stdout)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run 分发项目创建和业务模块追加命令。
func run(args []string, output io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" ||
		((args[0] == "create" || args[0] == "add") && (args[len(args)-1] == "--help" || args[len(args)-1] == "-h")) {
		printHelp(output)
		return nil
	}
	if args[0] != "create" && args[0] != "add" {
		return fmt.Errorf("不支持的命令: %s", args[0])
	}
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("获取当前目录: %w", err)
	}
	if args[0] == "add" {
		if len(args) != 3 || args[1] != "module" || args[2] == "" {
			return fmt.Errorf("用法: %s add module <name[,name...]>", commandName)
		}
		err = addBusinessModules(cwd, strings.Split(args[2], ","), runProjectCommandInDirectory)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(output, "已添加业务模块: %s\n请运行 make -C frontend init CI=false 更新前端依赖和锁文件。\n", args[2])
		return err
	}
	if len(args) < 2 {
		return fmt.Errorf("%s", usageText())
	}

	flags := flag.NewFlagSet(commandName+" create", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	projectName := args[1]
	var modulePath string
	flags.StringVar(&modulePath, "module", "", "后端 Go module，默认使用仓库路径/backend 或 github.com/example/<project>/backend")
	var frontendModule string
	addModules := func(value string) error {
		if frontendModule != "" {
			frontendModule += ","
		}
		frontendModule += value
		return nil
	}
	flags.Func("frontend-module", "业务模块名，默认 system；支持逗号分隔或重复指定", addModules)
	flags.Func("modules", "业务模块名，默认 system；支持逗号分隔或重复指定", addModules)
	err = flags.Parse(args[2:])
	if err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("create 只接受项目名、--module、--modules 和 --frontend-module 参数")
	}

	var target string
	target, err = createProjectWithOptions(
		projectOptions{
			projectName:    projectName,
			modulePath:     modulePath,
			frontendModule: frontendModule,
		},
		cwd,
		initializeProject,
	)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "已创建完整项目: %s\n", target)
	return err
}

// printHelp 说明项目创建、业务模块追加及管理端内置模块。
func printHelp(output io.Writer) {
	_, _ = fmt.Fprintf(output, `%s
      %s add module <name[,name...]>

创建项目默认使用 system，Go module 默认使用仓库路径/backend。
在已有项目根目录追加模块，保留原有模块顺序。管理端默认加载 rag 和 bi。

示例:
  %s create shop-admin
  cd shop-admin
  %s add module order
  %s add module product,order-item
`, usageText(), commandName, commandName, commandName, commandName)
}

// usageText 返回项目创建命令的简短用法。
func usageText() string {
	return "用法: " + commandName + " create <project|repository-path> [--module <go-module>] [--modules <name[,name...]>]"
}
