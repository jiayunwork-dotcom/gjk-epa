package cli

import (
	"bytes"
	"strings"
	"testing"

	"gjk-epa/internal/geom"
	"gjk-epa/internal/gjk"
)

func runCLI(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestQueryCommandOutput(t *testing.T) {
	code, out, errb := runCLI("query", "../../example/clearance-rect.json")
	if code != 0 {
		t.Fatalf("退出码 = %d, stderr = %s", code, errb)
	}
	for _, want := range []string{"contact: separated", "distance: 2", "normal: 1.000000"} {
		if !strings.Contains(out, want) {
			t.Fatalf("输出缺少 %q：\n%s", want, out)
		}
	}
	if errb != "" {
		t.Fatalf("stderr 应为空，实际 %q", errb)
	}
}

func TestQueryInvalidInput(t *testing.T) {
	code, _, errb := runCLI("query", "no-such-file.json")
	if code == 0 {
		t.Fatalf("文件不存在应返回非零退出码")
	}
	if errb == "" {
		t.Fatalf("非法输入应有 stderr 输出")
	}
}

func TestQueryNonConvexInput(t *testing.T) {
	raw := `{"body_a":{"vertices":[[0,0],[3,0],[3,3],[2,3],[2,1],[1,1],[1,3],[0,3]]},
		"body_b":{"vertices":[[5,0],[6,0],[6,1],[5,1]]}}`
	path := writeTempJSON(t, raw)
	defer removeTemp(path)

	code, _, errb := runCLI("query", path)
	if code == 0 {
		t.Fatalf("非凸输入应返回非零退出码")
	}
	if !strings.Contains(errb, "not convex") && !strings.Contains(errb, "凸") {
		t.Fatalf("stderr 应提及凸性错误，实际 %q", errb)
	}
}

func TestRulesCommand(t *testing.T) {
	code, out, errb := runCLI("rules", "../../example/clearance-rect.json")
	if code != 0 {
		t.Fatalf("退出码 = %d, stderr = %s", code, errb)
	}
	if !strings.Contains(out, "all cross rules PASS") {
		t.Fatalf("rules 输出应包含 PASS：\n%s", out)
	}
}

func TestUnknownCommand(t *testing.T) {
	code, _, errb := runCLI("simulate")
	if code == 0 {
		t.Fatalf("未知子命令应返回非零")
	}
	if !strings.Contains(errb, "未知子命令") {
		t.Fatalf("stderr 应提示未知子命令，实际 %q", errb)
	}
}

func TestFormatContact(t *testing.T) {
	sep := gjk.Separated(2.0, geom.Vector2{X: 1}, geom.Vector2{X: 1, Y: 0},
		geom.Vector2{X: 3, Y: 0}, geom.Vector2{X: -2}, 3)
	sText := FormatContact(sep.ToContact())
	if !strings.Contains(sText, "separated") || !strings.Contains(sText, "gap=+2") {
		t.Fatalf("分离视图文本错误: %s", sText)
	}
	pen := gjk.Penetrating(0.5, geom.Vector2{X: 1}, geom.Vector2{X: 1, Y: 0},
		geom.Vector2{X: 0.5, Y: 0}, 2, 4)
	pText := FormatContact(pen.ToContact())
	if !strings.Contains(pText, "penetrating") || !strings.Contains(pText, "gap=-0") {
		t.Fatalf("穿透视图文本错误: %s", pText)
	}
	mtvText := FormatMTV(pen.ToContact())
	if !strings.Contains(mtvText, "0.500000 0.000000") {
		t.Fatalf("MTV 文本错误: %s", mtvText)
	}
}
