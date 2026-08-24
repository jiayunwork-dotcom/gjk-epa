package rule

import (
	"testing"

	"gjk-epa/internal/samples"
)

func TestSeparationTranslateRule(t *testing.T) {
	a, b := samples.ClearanceRect()
	rep, err := Evaluate(a, b)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	for _, c := range rep.Results {
		if !c.Pass {
			t.Fatalf("规则 %s 不通过: %s", c.Name, c.Detail)
		}
	}
	if !rep.AllPass {
		t.Fatalf("全部规则应通过")
	}
}

func TestGlobalInvarianceRule(t *testing.T) {
	a, b := samples.SeparatedTriangles()
	rep, err := Evaluate(a, b)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range rep.Results {
		if c.Name == "global-translate-invariance" {
			found = true
			if !c.Pass {
				t.Fatalf("整体平移不变规则失败: %s", c.Detail)
			}
		}
	}
	if !found {
		t.Fatalf("未找到整体平移不变规则")
	}
}

func TestOverlapDepthRule(t *testing.T) {
	a, b := samples.OverlapRects(0.5)
	rep, err := Evaluate(a, b)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range rep.Results {
		if c.Name == "overlap-depth-rule" {
			found = true
			if !c.Pass {
				t.Fatalf("重叠深度规则失败: %s", c.Detail)
			}
			if c.Expected < 0 || c.Actual < 0 {
				t.Fatalf("深度应为非负，期望 %v 实际 %v", c.Expected, c.Actual)
			}
		}
	}
	if !found {
		t.Fatalf("未找到重叠深度规则")
	}
}

func TestSeparationShiftHelper(t *testing.T) {
	a, b := samples.ClearanceRect()
	shift, err := SeparationShift(a, b, 0.4)
	if err != nil {
		t.Fatal(err)
	}
	if shift.IsZero(0) {
		t.Fatalf("分离平移量不应为零")
	}
	moved := samples.Push(b, shift)
	rep, err := Evaluate(a, moved)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.AllPass {
		t.Fatalf("平移后规则应全过")
	}
}

func TestPenetrationMTV(t *testing.T) {
	a, b := samples.OverlapRects(0.4)
	mtv, err := PenetrationMTV(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if mtv.IsZero(0) {
		t.Fatalf("穿透时 MTV 不应为零")
	}
	moved := samples.Push(b, mtv)
	rep, err := Evaluate(a, moved)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.AllPass {
		t.Fatalf("推离后规则应全过")
	}
}

func TestEvaluateRejectsConcave(t *testing.T) {
	a := samples.NotchShape()
	b, _ := samples.ClearanceRect()
	_, err := Evaluate(a, b)
	if err == nil {
		t.Fatalf("非凸输入应被拒绝")
	}
}
