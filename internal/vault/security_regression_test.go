package vault

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// TestExportFormulaInjectionDefenses 安全回归测试（CWE-1236 公式注入）：
// 1) xlsx 导出必须把以 = 开头的内容存为文本（不得存成公式）
// 2) CSV 导出必须给危险字符加单引号前缀（Excel 打开时按文本处理，防 DDE 执行）
func TestExportFormulaInjectionDefenses(t *testing.T) {
	dir := t.TempDir()
	payload := "=cmd|'/c calc'!A1"
	plus := "+SUM(1,2)"
	entries := []Entry{{
		ID: "poc1", Name: payload, URL: "10.0.0.1", Username: "admin",
		Password: payload, Group: plus, Notes: "@SUM(1)", PasswordChanged: "2026-01-01",
	}}

	// --- xlsx：必须存为字符串，公式字段为空 ---
	x := filepath.Join(dir, "poc.xlsx")
	if _, err := ExportEntries(x, entries); err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenFile(x)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sheet := f.GetSheetName(0)
	for _, cell := range []string{"A2", "E2"} {
		formula, _ := f.GetCellFormula(sheet, cell)
		value, _ := f.GetCellValue(sheet, cell)
		if formula != "" {
			t.Fatalf("xlsx %s 被存成了公式 %q", cell, formula)
		}
		if value != payload {
			t.Fatalf("xlsx %s 内容应原样保留为文本, got %q", cell, value)
		}
	}

	// --- CSV：危险前缀必须被转义 ---
	c := filepath.Join(dir, "poc.csv")
	if _, err := ExportEntries(c, entries); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(c)
	content := string(raw)
	for _, dangerous := range []string{"\n=cmd", ",=cmd", ",+SUM", ",@SUM"} {
		if strings.Contains(content, dangerous) {
			t.Fatalf("CSV 存在未转义的危险单元格前缀: %q", dangerous)
		}
	}
	if !strings.Contains(content, "'=cmd|'/c calc'!A1") {
		t.Fatalf("CSV 危险单元格应有单引号前缀")
	}
	// 正常内容不得被改动
	if !strings.Contains(content, "10.0.0.1") || !strings.Contains(content, "admin") {
		t.Fatal("正常单元格内容被误改")
	}
}

// TestImportRowCap 安全回归测试：超过 MaxImportRows 行的表格必须被拒绝（防 DoS）。
func TestImportRowCap(t *testing.T) {
	dir := t.TempDir()
	c := filepath.Join(dir, "big.csv")
	f, err := os.OpenFile(c, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("设备名称,账号,密码\n")
	row := "设备,admin,pw\n"
	n := MaxImportRows + 10
	buf := make([]byte, 0, n*len(row))
	for i := 0; i < n; i++ {
		buf = append(buf, row...)
	}
	f.Write(buf)
	f.Close()
	if _, _, err := ReadTable(c); err == nil {
		t.Fatal("超过行数上限的表格应被拒绝")
	}
}
