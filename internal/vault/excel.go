package vault

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/simplifiedchinese"
)

// ---- 列名自动识别 ----

// 字段代码 → 常见列名（不区分大小写，先精确后包含匹配）
var headerAliases = map[string][]string{
	"name": {"设备名称", "名称", "设备", "设备名", "主机名", "主机", "系统名称",
		"设备别名", "标题", "资产名称", "name", "hostname", "host name", "device", "device name", "系统"},
	"url": {"url", "ip", "ip地址", "ip 地址", "地址", "管理地址", "管理ip", "域名",
		"登录地址", "访问地址", "host", "address", "服务器地址", "web地址", "设备url", "ipaddress"},
	"deviceType": {"设备类型", "类型", "协议", "协议类型", "服务类型", "应用类型", "系统类型",
		"类别", "type", "protocol", "device type", "device_type"},
	"username": {"账号", "账户", "用户名", "用户", "登录名", "登录账号",
		"用户账号", "管理账号", "username", "user", "login", "account"},
	"password": {"密码", "口令", "密码(明文)", "明文密码", "登录密码", "password", "pwd", "pass"},
	"group":    {"分组", "组", "组别", "部门", "区域", "所属", "归属", "分类", "group", "category"},
	"notes": {"备注", "说明", "描述", "用途", "注释", "notes", "note",
		"remark", "description", "comment"},
	"passwordChanged": {"密码修改日期", "修改日期", "改密日期", "更新日期", "修改时间",
		"最后修改", "更新时间", "改密时间", "changed", "modified"},
}

// FieldLabels 字段代码 → 中文标签（前端映射下拉用）。
var FieldLabels = map[string]string{
	"name": "设备名称", "url": "URL / IP", "deviceType": "设备类型",
	"username": "账号", "password": "密码", "group": "分组",
	"notes": "备注", "passwordChanged": "密码修改日期",
}

var fieldOrder = []string{"name", "url", "deviceType", "username", "password",
	"group", "notes", "passwordChanged"}

// AutoMap 自动把表头映射到字段代码。返回 {字段: 列下标}，未识别的字段不出现在结果里。
func AutoMap(headers []string) map[string]int {
	res := map[string]int{}
	used := map[int]bool{}
	norm := make([]string, len(headers))
	for i, h := range headers {
		norm[i] = strings.ToLower(strings.TrimSpace(h))
	}
	// 精确匹配优先
	for _, field := range fieldOrder {
		for i, h := range norm {
			if h == "" || used[i] {
				continue
			}
			for _, a := range headerAliases[field] {
				if h == a {
					res[field] = i
					used[i] = true
					goto next1
				}
			}
		}
	next1:
	}
	// 包含匹配兜底
	for _, field := range fieldOrder {
		if _, ok := res[field]; ok {
			continue
		}
		for i, h := range norm {
			if h == "" || used[i] {
				continue
			}
			for _, a := range headerAliases[field] {
				if strings.Contains(h, a) {
					res[field] = i
					used[i] = true
					goto next2
				}
			}
		}
	next2:
	}
	return res
}

// ---- 读取 ----

// ReadTable 读 xlsx/csv，返回 (表头, 数据行)。
func ReadTable(path string) ([]string, [][]string, error) {
	var header []string
	var body [][]string
	var err error
	switch strings.ToLower(filepath.Ext(path)) {
	case ".xlsx":
		header, body, err = readXlsx(path)
	case ".csv":
		header, body, err = readCsv(path)
	default:
		return nil, nil, errors.New("仅支持 .xlsx 与 .csv（老 .xls 请先在 Excel 中另存为 .xlsx）")
	}
	if err != nil {
		return nil, nil, err
	}
	if len(body) > MaxImportRows {
		return nil, nil, fmt.Errorf("表格数据超过 %d 行，请拆分后再导入", MaxImportRows)
	}
	return header, body, nil
}

func readXlsx(path string) ([]string, [][]string, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	sheet := f.GetSheetList()
	if len(sheet) == 0 {
		return nil, nil, errors.New("文件里没有工作表")
	}
	rows, err := f.GetRows(sheet[0])
	if err != nil {
		return nil, nil, err
	}
	// 去空行
	var data [][]string
	for _, r := range rows {
		if !rowAllEmpty(r) {
			data = append(data, r)
		}
	}
	if len(data) == 0 {
		return nil, nil, nil
	}
	header := data[0]
	body := data[1:]
	// 补齐行宽
	for i := range body {
		for len(body[i]) < len(header) {
			body[i] = append(body[i], "")
		}
	}
	return header, body, nil
}

func rowAllEmpty(r []string) bool {
	for _, c := range r {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func readCsv(path string) ([]string, [][]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	text := decodeText(raw)
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	var data [][]string
	for _, row := range rows {
		if !rowAllEmpty(row) {
			data = append(data, row)
		}
	}
	if len(data) == 0 {
		return nil, nil, nil
	}
	header := data[0]
	body := data[1:]
	for i := range body {
		for len(body[i]) < len(header) {
			body[i] = append(body[i], "")
		}
	}
	return header, body, nil
}

func decodeText(raw []byte) string {
	// 去 BOM
	if len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF {
		return string(raw[3:])
	}
	if utf8.Valid(raw) {
		return string(raw)
	}
	// 中文 Windows 导出的 CSV 常见 GBK
	if dec, err := simplifiedchinese.GBK.NewDecoder().Bytes(raw); err == nil {
		return string(dec)
	}
	return string(raw)
}

// ---- 条目转换 ----

// RowsToEntries 按映射把数据行转条目，跳过账号密码均空的行。
func RowsToEntries(headers []string, rows [][]string, mapping map[string]int) []Entry {
	out := make([]Entry, 0, len(rows))
	for _, row := range rows {
		get := func(field string) string {
			if idx, ok := mapping[field]; ok && idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
			return ""
		}
		u, p := get("username"), get("password")
		if u == "" && p == "" {
			continue
		}
		e := NewEntry()
		e.Name = get("name")
		e.URL = get("url")
		e.DeviceType = get("deviceType")
		e.Username = u
		e.Password = p
		e.Group = get("group")
		e.Notes = get("notes")
		e.PasswordChanged = get("passwordChanged")
		out = append(out, e)
	}
	return out
}

// ---- 导出 ----

var exportHeader = []string{"设备名称", "URL / IP", "设备类型", "账号", "密码", "分组", "备注", "密码修改日期"}

// MaxImportRows 单次导入行数上限，防止超大/恶意表格耗尽内存（DoS）。
const MaxImportRows = 100000

// sanitizeCSVCell 防公式注入（CWE-1236）：Excel 直接打开 CSV 时，会把以
// = + - @ 开头的单元格当公式执行（含 DDE 命令）。OWASP 标准做法是加
// 单引号前缀强制按文本处理。
func sanitizeCSVCell(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

// ExportEntries 把条目导出为明文 xlsx/csv（调用方必须先做过风险确认），返回条数。
func ExportEntries(path string, entries []Entry) (int, error) {
	rows := make([][]string, 0, len(entries)+1)
	rows = append(rows, exportHeader)
	for _, e := range entries {
		rows = append(rows, []string{e.Name, e.URL, e.DeviceType, e.Username,
			e.Password, e.Group, e.Notes, e.PasswordChanged})
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".csv":
		// 明文敏感文件，收紧权限（Windows 上为只读位之外的尽力而为）
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		if err != nil {
			return 0, err
		}
		defer f.Close()
		// utf-8 BOM，Excel 打开不乱码
		_, _ = f.Write([]byte{0xEF, 0xBB, 0xBF})
		w := csv.NewWriter(f)
		for _, row := range rows {
			safe := make([]string, len(row))
			for j, cell := range row {
				safe[j] = sanitizeCSVCell(cell)
			}
			if err := w.Write(safe); err != nil {
				return 0, err
			}
		}
		w.Flush()
		if err := w.Error(); err != nil {
			return 0, err
		}
	case ".xlsx":
		f := excelize.NewFile()
		defer f.Close()
		sheet := f.GetSheetName(0)
		for i, row := range rows {
			for j, v := range row {
				cell, _ := excelize.CoordinatesToCellName(j+1, i+1)
				// SetCellStr 强制文本类型；SetCellValue 会把 "=..." 当公式存入
				if err := f.SetCellStr(sheet, cell, v); err != nil {
					return 0, err
				}
			}
		}
		widths := map[string]float64{"A": 22, "B": 24, "C": 12, "D": 16, "E": 26, "F": 12, "G": 30, "H": 14}
		for col, w := range widths {
			if err := f.SetColWidth(sheet, col, col, w); err != nil {
				return 0, err
			}
		}
		if err := f.SaveAs(path); err != nil {
			return 0, err
		}
		_ = os.Chmod(path, 0600) // 尽力收紧权限
	default:
		return 0, fmt.Errorf("不支持的导出格式：%s（用 .xlsx 或 .csv）", ext)
	}
	return len(entries), nil
}
