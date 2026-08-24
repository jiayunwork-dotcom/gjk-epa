// Package cli 实现 gjk-epa 命令行入口：query 求解、rules 交叉验证、
// list 内置算例。所有非法输入（文件缺失、JSON 非法、多边形不合法、
// 迭代超限）都写入 stderr 并返回非零退出码。
package cli

import (
	"fmt"
	"io"
	"strings"
)

// Version 是 CLI 版本号。
const Version = "1.0.0"

// usage 是帮助文本。
const usage = `gjk-epa — 凸多边形间隙核算（GJK 分离距离 / EPA 穿透深度）

用法:
  gjk-epa query <file.json>     求解一对凸多边形的间隙
  gjk-epa rules <file.json>     运行三条交叉规则验证结果可信
  gjk-epa list                  列出内置算例
  gjk-epa version               打印版本
  gjk-epa help                  显示帮助

输入 JSON 格式:
  {
    "name": "clearance-rect",
    "body_a": { "vertices": [[-1,-1],[1,-1],[1,1],[-1,1]] },
    "body_b": { "vertices": [[3,-1],[5,-1],[5,1],[3,1]] }
  }

顶点须构成逆时针凸多边形（顶点数 ≥3、面积非零、凸性成立），
非凸、退化或顶点不足的输入会写入 stderr 并返回非零退出码。
`

// Run 是 CLI 主入口，返回进程退出码。
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}

	cmd := args[0]
	switch cmd {
	case "query":
		return runQuery(args[1:], stdout, stderr)
	case "rules":
		return runRules(args[1:], stdout, stderr)
	case "list":
		return runList(stdout, stderr)
	case "version":
		fmt.Fprintf(stdout, "gjk-epa %s\n", Version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "未知子命令: %q\n运行 gjk-epa help 查看用法\n", cmd)
		return 2
	}
}

// fail 把错误写入 stderr 并返回退出码 1。
func fail(stderr io.Writer, format string, args ...any) int {
	fmt.Fprintf(stderr, "错误: "+format+"\n", args...)
	return 1
}

// hasArgs 检查参数数量，不足时写用法错误。
func hasArgs(args []string, want int, what string, stderr io.Writer) (string, bool) {
	if len(args) < want {
		fmt.Fprintf(stderr, "用法: gjk-epa %s\n", what)
		return "", false
	}
	return strings.TrimSpace(args[0]), true
}
