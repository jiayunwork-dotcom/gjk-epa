// gjk-epa 是一个凸多边形间隙核算工具：用 GJK 求两凸体最近距离，
// 穿透时切换 EPA 求最小穿透深度。入口仅做命令行接线，
// 全部求解逻辑在 internal/。
package main

import (
	"os"

	"gjk-epa/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
