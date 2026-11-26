package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"

	"securityvault/internal/vault"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 暴露给前端（window.go.main.App.*）的全部方法。
type App struct {
	ctx      context.Context
	mu       sync.Mutex
	store    *vault.Store
	masterPW string
}

func NewApp() *App {
	return &App{store: vault.NewStore(vault.DefaultDataPath())}
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// ---------- 锁定状态 ----------

func (a *App) requireUnlocked() error {
	if a.masterPW == "" {
		return fmt.Errorf("保险库未解锁")
	}
	return nil
}

func (a *App) VaultExists() bool { return vault.VaultExists(a.store.Path) }

func (a *App) DataPath() string { return a.store.Path }

func (a *App) CreateVault(password string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(password) < 8 {
		return fmt.Errorf("主密码至少 8 位")
	}
	if err := a.store.CreateNew(password); err != nil {
		return err
	}
	a.masterPW = password
	return nil
}

func (a *App) Unlock(password string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.store.Unlock(password); err != nil {
		return err
	}
	a.masterPW = password
	a.store.AuditLog("unlock", "")
	_ = a.store.Save(password)
	return nil
}

func (a *App) Lock() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.masterPW == "" {
		return
	}
	a.store.AuditLog("lock", "")
	_ = a.store.Save(a.masterPW)
	a.masterPW = ""
}

func (a *App) IsLocked() bool { return a.masterPW == "" }

// AuditUserAction 记录复制/查看类审计事件（白名单校验，防前端乱写）。
func (a *App) AuditUserAction(action, detail string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return err
	}
	switch action {
	case "copy_pwd", "copy_user", "reveal":
	default:
		return fmt.Errorf("不允许的审计动作")
	}
	a.store.AuditLog(action, detail)
	return a.persist()
}

// persist 保存当前状态（须已解锁）。
func (a *App) persist() error {
	if a.masterPW == "" {
		return fmt.Errorf("保险库未解锁")
	}
	return a.store.Save(a.masterPW)
}

// ---------- 条目 ----------

func (a *App) GetEntries() ([]vault.Entry, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return nil, err
	}
	return a.store.Search(""), nil
}

func (a *App) SaveEntry(e vault.Entry, isNew bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return err
	}
	if strings.TrimSpace(e.Name) == "" {
		return fmt.Errorf("设备名称必填")
	}
	if strings.TrimSpace(e.Username) == "" {
		return fmt.Errorf("账号必填")
	}
	if isNew {
		added := a.store.Add(e)
		a.store.AuditLog("create", added.DisplayName()+" / "+added.Username)
	} else {
		if !a.store.Update(e) {
			return fmt.Errorf("条目不存在或已删除")
		}
		a.store.AuditLog("edit", e.DisplayName()+" / "+e.Username)
	}
	return a.persist()
}

func (a *App) DeleteEntry(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return err
	}
	// 找到条目用于审计
	var target *vault.Entry
	for i := range a.store.Entries {
		if a.store.Entries[i].ID == id {
			target = &a.store.Entries[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("条目不存在")
	}
	a.store.Delete(id)
	a.store.AuditLog("delete", target.DisplayName()+" / "+target.Username)
	return a.persist()
}

func (a *App) GetGroups() ([]vault.GroupInfo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return nil, err
	}
	return a.store.Groups(), nil
}

func (a *App) GetAudit() ([]vault.AuditRec, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return nil, err
	}
	out := make([]vault.AuditRec, len(a.store.Audit))
	copy(out, a.store.Audit)
	return out, nil
}

func (a *App) GetSettings() (vault.Settings, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return vault.Settings{}, err
	}
	return a.store.Settings, nil
}

func (a *App) SaveSettings(s vault.Settings) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return err
	}
	if s.AutoLockMin < 0 || s.AutoLockMin > 120 {
		s.AutoLockMin = 5
	}
	if s.ClipboardClearSec < 0 || s.ClipboardClearSec > 300 {
		s.ClipboardClearSec = 30
	}
	if s.HealthOldDays < 30 || s.HealthOldDays > 730 {
		s.HealthOldDays = 90
	}
	a.store.Settings = s
	return a.persist()
}

// ---------- 工具 ----------

func (a *App) GeneratePassword(o vault.GenOptions) (string, error) {
	return vault.GeneratePassword(o)
}

func (a *App) Strength(pwd string) (int, string) {
	score := vault.StrengthScore(pwd)
	return score, vault.StrengthLabel(score)
}

func (a *App) HealthReport() (vault.HealthReport, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return vault.HealthReport{}, err
	}
	rep := vault.HealthCheck(a.store.Entries, a.store.Settings.HealthOldDays)
	a.store.AuditLog("health", fmt.Sprintf("高危%d 中危%d 提醒%d",
		rep.Summary.High, rep.Summary.Mid, rep.Summary.Low))
	_ = a.persist()
	return rep, nil
}

// ---------- 导入导出 ----------

func (a *App) ChooseImportFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择要导入的表格",
		Filters: []runtime.FileFilter{
			{DisplayName: "Excel / CSV", Pattern: "*.xlsx;*.csv"},
		},
	})
}

type ImportPreview struct {
	Headers []string       `json:"headers"`
	Rows    [][]string     `json:"rows"`
	Mapping map[string]int `json:"mapping"`
	Total   int            `json:"total"`
}

func (a *App) PreviewImport(path string) (*ImportPreview, error) {
	headers, rows, err := vault.ReadTable(path)
	if err != nil {
		return nil, err
	}
	if len(headers) == 0 {
		return nil, fmt.Errorf("文件为空或没有表头")
	}
	return &ImportPreview{
		Headers: headers,
		Rows:    rows,
		Mapping: vault.AutoMap(headers),
		Total:   len(rows),
	}, nil
}

func (a *App) DoImport(path string, mapping map[string]int) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return 0, err
	}
	if _, ok := mapping["username"]; !ok {
		if _, ok2 := mapping["password"]; !ok2 {
			return 0, fmt.Errorf("至少要映射「账号」或「密码」其中一列")
		}
	}
	headers, rows, err := vault.ReadTable(path)
	if err != nil {
		return 0, err
	}
	entries := vault.RowsToEntries(headers, rows, mapping)
	if len(entries) == 0 {
		return 0, fmt.Errorf("没有可导入的行（账号、密码均为空的行会跳过）")
	}
	for _, e := range entries {
		a.store.Add(e)
	}
	a.store.AuditLog("import", fmt.Sprintf("导入 %d 条 ← %s", len(entries), path))
	if err := a.persist(); err != nil {
		return 0, err
	}
	return len(entries), nil
}

func (a *App) ChooseExportFile() (string, error) {
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "导出到（明文文件，务必妥善保管）",
		DefaultFilename: "设备账号导出.xlsx",
		Filters: []runtime.FileFilter{
			{DisplayName: "Excel", Pattern: "*.xlsx"},
			{DisplayName: "CSV", Pattern: "*.csv"},
		},
	})
}

// ClipboardCopyText 写入剪贴板并返回原内容（供倒计时后恢复，防密码残留）。
func (a *App) ClipboardCopyText(text string) (string, error) {
	old, err := runtime.ClipboardGetText(a.ctx)
	if err != nil {
		old = ""
	}
	if err := runtime.ClipboardSetText(a.ctx, text); err != nil {
		return "", err
	}
	return old, nil
}

// ClipboardGetText 读取当前剪贴板内容。
func (a *App) ClipboardGetText() (string, error) {
	return runtime.ClipboardGetText(a.ctx)
}

// ClipboardRestore 直接设置剪贴板内容（用于倒计时结束后恢复）。
func (a *App) ClipboardRestore(text string) error {
	return runtime.ClipboardSetText(a.ctx, text)
}

func (a *App) DoExport(path string) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.requireUnlocked(); err != nil {
		return 0, err
	}
	if len(a.store.Entries) == 0 {
		return 0, fmt.Errorf("保险库为空，无可导出内容")
	}
	n, err := vault.ExportEntries(path, a.store.Entries)
	if err != nil {
		return 0, err
	}
	a.store.AuditLog("export", fmt.Sprintf("导出 %d 条 → %s", n, path))
	_ = a.persist()
	return n, nil
}

// OpenDataFolder 打开数据所在文件夹。
func (a *App) OpenDataFolder() error {
	idx := strings.LastIndexAny(a.store.Path, `\/`)
	if idx <= 0 {
		return fmt.Errorf("无法定位数据目录")
	}
	dir := a.store.Path[:idx]
	return exec.Command("explorer", dir).Start()
}
