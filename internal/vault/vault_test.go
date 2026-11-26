package vault

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/simplifiedchinese"
)

func gbkEncode(s string) ([]byte, error) {
	return simplifiedchinese.GBK.NewEncoder().Bytes([]byte(s))
}

func TestCryptoRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vault.enc")
	plain := []byte(`{"entries":[],"中文":"密码^&*123"}`)
	pw := "correct-horse-battery"
	if err := SaveVault(path, pw, plain); err != nil {
		t.Fatalf("保存失败: %v", err)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "entries") || strings.Contains(string(raw), "中文") {
		t.Fatal("密文文件不得包含明文")
	}
	got, err := LoadVault(path, pw)
	if err != nil || string(got) != string(plain) {
		t.Fatalf("解密还原失败: %v", err)
	}
	// 每次加密盐应不同
	SaveVault(path, pw, plain)
	raw2, _ := os.ReadFile(path)
	if string(raw) == string(raw2) {
		t.Fatal("两次加密产生相同密文（盐未随机化）")
	}
	if _, err := LoadVault(path, "wrong"); !errors.Is(err, ErrAuth) {
		t.Fatalf("错误密码应返回 ErrAuth, got: %v", err)
	}
	// 篡改检测：合法 base64 但密文内容被改（翻转最后一个字符）
	{
		var env map[string]any
		if err := json.Unmarshal(raw2, &env); err != nil {
			t.Fatal(err)
		}
		cts := env["ciphertext"].(string)
		last := cts[len(cts)-1]
		if last == 'A' {
			cts = cts[:len(cts)-1] + "B"
		} else {
			cts = cts[:len(cts)-1] + "A"
		}
		env["ciphertext"] = cts
		tampered, _ := json.Marshal(env)
		_ = os.WriteFile(path, tampered, 0600)
		if _, err := LoadVault(path, pw); !errors.Is(err, ErrAuth) {
			t.Fatalf("篡改文件应返回 ErrAuth, got: %v", err)
		}
		// base64 直接损坏也应归类为 ErrAuth（文件损坏）
		_ = os.WriteFile(path, []byte(strings.Replace(string(raw2), `"nonce":"`, `"nonce":"AA`, 1)), 0600)
		if _, err := LoadVault(path, pw); !errors.Is(err, ErrAuth) {
			t.Fatalf("损坏文件应返回 ErrAuth, got: %v", err)
		}
	}
}

func TestStoreLifecycle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vault.enc")
	pw := "master-pw-123"

	s := NewStore(path)
	if err := s.CreateNew(pw); err != nil {
		t.Fatalf("创建失败: %v", err)
	}
	s2 := NewStore(path)
	if err := s2.Unlock(pw); err != nil {
		t.Fatalf("解锁失败: %v", err)
	}
	if len(s2.Entries) != 0 {
		t.Fatal("新库应为空")
	}
	e1 := NewEntry()
	e1.Name, e1.URL, e1.Username, e1.Password, e1.Group = "核心防火墙", "10.1.1.1", "admin", "Tq#9xLm2vB", "网络设备"
	e1.CustomFields = []CustomField{{Key: "端口", Value: "8443"}}
	s2.Add(e1)
	e2 := NewEntry()
	e2.Name, e2.URL, e2.Username, e2.Password, e2.Group = "堡垒机", "10.1.1.2", "op", "Tq#9xLm2vB", "网络设备"
	s2.Add(e2)
	s2.AuditLog("create", "核心防火墙 / admin")
	if err := s2.Save(pw); err != nil {
		t.Fatalf("保存失败: %v", err)
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatal("应生成 .bak 备份")
	}
	s3 := NewStore(path)
	if err := s3.Unlock("bad-pw"); !errors.Is(err, ErrAuth) {
		t.Fatal("错误主密码解锁应失败")
	}
	s3 = NewStore(path)
	if err := s3.Unlock(pw); err != nil {
		t.Fatalf("重新解锁失败: %v", err)
	}
	if len(s3.Entries) != 2 || len(s3.Audit) < 2 {
		t.Fatalf("重开后数据不完整: entries=%d audit=%d", len(s3.Entries), len(s3.Audit))
	}
	if got := s3.Search("防火墙"); len(got) != 1 || got[0].Name != "核心防火墙" {
		t.Fatal("搜索失败")
	}
	if got := s3.Search("8443"); len(got) != 1 {
		t.Fatal("应能搜索自定义字段")
	}
	e1.Password = "NewPwd#99x"
	if !s3.Update(e1) {
		t.Fatal("更新失败")
	}
	if len(s3.Groups()) != 1 || s3.Groups()[0].Count != 2 {
		t.Fatalf("分组统计错误: %+v", s3.Groups())
	}
	if !s3.Delete(e2.ID) {
		t.Fatal("删除失败")
	}
}

func TestGeneratePassword(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		p, err := GeneratePassword(DefaultGenOptions())
		if err != nil {
			t.Fatalf("生成失败: %v", err)
		}
		if len(p) != 16 {
			t.Fatalf("长度错误: %s", p)
		}
		if seen[p] {
			t.Fatal("100 次生成出现重复")
		}
		seen[p] = true
	}
	p, _ := GeneratePassword(GenOptions{Length: 20, Upper: true, Lower: true, Digits: true, Symbols: true, ExcludeAmbiguous: true})
	for _, r := range ambiguous {
		if strings.ContainsRune(p, r) {
			t.Fatalf("应排除易混淆字符 %q: %s", string(r), p)
		}
	}
	p2, _ := GeneratePassword(GenOptions{Length: 10, Digits: true})
	if strings.TrimFunc(p2, isDigitCheck) != "" {
		t.Fatal("纯数字模式应全为数字: " + p2)
	}
	if _, err := GeneratePassword(GenOptions{Length: 10}); err == nil {
		t.Fatal("全不选应报错")
	}
	if Score := StrengthScore("admin123"); Score > 20 {
		t.Fatalf("弱口令得分应低: %d", Score)
	}
	if Score := StrengthScore("xK7$mQv2#pR9wZt4"); Score < 60 {
		t.Fatalf("强密码得分应高: %d", Score)
	}
}

func isDigitCheck(r rune) bool { return r >= '0' && r <= '9' }

func TestHealthCheck(t *testing.T) {
	old := TodayStr()
	entries := []Entry{
		{Name: "设备A", Username: "admin", Password: "admin123", PasswordChanged: old},
		{Name: "设备B", Username: "admin", Password: "admin123", PasswordChanged: old},
		{Name: "设备C", Username: "root", Password: "123456", PasswordChanged: old},
		{Name: "设备D", Username: "op", Password: "xK7$mQv2#pR9wZt4", PasswordChanged: "2020-01-01"},
	}
	rep := HealthCheck(entries, 90)
	if rep.Summary.Total != 4 {
		t.Fatalf("总数错误: %+v", rep.Summary)
	}
	if rep.Summary.High < 2 {
		t.Fatalf("应检测到重复+弱口令高危: %+v", rep.Summary)
	}
	foundOld := false
	for _, it := range rep.Items {
		if strings.Contains(it.Issue, "天未修改") {
			foundOld = true
		}
	}
	if !foundOld {
		t.Fatal("应检测到长期未改密码")
	}
}

func TestExcelImportExport(t *testing.T) {
	dir := t.TempDir()
	// 造一个带中文表头的 xlsx
	xlsx := filepath.Join(dir, "devices.xlsx")
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	headers := []string{"序号", "设备名称", "设备管理IP", "设备类型", "登录账号", "登录密码", "所属区域", "备注说明"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellStr(sheet, cell, h)
	}
	rows := [][]interface{}{
		{1, "核心路由", "192.168.1.1", "路由器", "admin", "Adm@2024#", "机房A", "出口路由"},
		{2, "汇聚交换", "192.168.1.2", "交换机", "admin", "Adm@2024#", "机房A", ""},
		{"", "", "", "", "", "", "", ""},
	}
	for r, row := range rows {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			f.SetCellValue(sheet, cell, v)
		}
	}
	if err := f.SaveAs(xlsx); err != nil {
		t.Fatalf("造测试文件失败: %v", err)
	}
	h, body, err := ReadTable(xlsx)
	if err != nil {
		t.Fatalf("读取失败: %v", err)
	}
	if len(h) != 8 || len(body) != 2 {
		t.Fatalf("行列数错误: %d 列 %d 行", len(h), len(body))
	}
	m := AutoMap(h)
	checks := map[string]string{
		"name": "设备名称", "url": "设备管理IP", "deviceType": "设备类型",
		"username": "登录账号", "password": "登录密码", "group": "所属区域", "notes": "备注说明",
	}
	for field, want := range checks {
		idx, ok := m[field]
		if !ok || h[idx] != want {
			t.Fatalf("自动映射 %s 失败: got %v", field, m)
		}
	}
	if _, ok := m["port"]; ok {
		t.Fatal("不存在 port 字段，不应映射")
	}
	entries := RowsToEntries(h, body, m)
	if len(entries) != 2 {
		t.Fatalf("空行应跳过，实得 %d", len(entries))
	}
	if entries[0].Name != "核心路由" || entries[0].URL != "192.168.1.1" || entries[0].Password != "Adm@2024#" {
		t.Fatalf("映射取值错误: %+v", entries[0])
	}
	if entries[0].PasswordChanged != "" && len(entries[0].PasswordChanged) < 8 {
		t.Fatalf("改密日期异常: %q", entries[0].PasswordChanged)
	}
	// 导出再读回
	out := filepath.Join(dir, "export.xlsx")
	n, err := ExportEntries(out, entries)
	if err != nil || n != 2 {
		t.Fatalf("导出失败: n=%d err=%v", n, err)
	}
	h2, body2, err := ReadTable(out)
	if err != nil || len(body2) != 2 || body2[0][0] != "核心路由" {
		t.Fatalf("导出读回失败: %v %d", err, len(body2))
	}
	m2 := AutoMap(h2)
	entries2 := RowsToEntries(h2, body2, m2)
	if len(entries2) != 2 || entries2[0].Password != "Adm@2024#" {
		t.Fatalf("导出往返数据不一致: %+v", entries2)
	}
}

func TestCsvGbk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "devices.csv")
	// GBK 编码内容: 设备名,IP地址,账号,密码
	gbkHeader, _ := gbkEncode("设备名,IP地址,账号,密码\n")
	gbkRow, _ := gbkEncode("测试设备,10.0.0.1,root,Root#123\n")
	if err := os.WriteFile(path, append(gbkHeader, gbkRow...), 0644); err != nil {
		t.Fatal(err)
	}
	h, body, err := ReadTable(path)
	if err != nil {
		t.Fatalf("GBK CSV 读取失败: %v", err)
	}
	if len(h) != 4 || h[0] != "设备名" {
		t.Fatalf("GBK 表头解码失败: %v", h)
	}
	m := AutoMap(h)
	entries := RowsToEntries(h, body, m)
	if len(entries) != 1 || entries[0].URL != "10.0.0.1" || entries[0].Password != "Root#123" {
		t.Fatalf("GBK CSV 导入错误: %+v %+v", m, entries)
	}
}

func TestDefaultDataPath(t *testing.T) {
	p := DefaultDataPath()
	if !strings.Contains(p, "SecVault") {
		t.Fatalf("数据路径应包含 SecVault: %s", p)
	}
	fmt.Println("数据文件位置:", p)
}
