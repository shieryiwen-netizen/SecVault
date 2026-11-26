package vault

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// CustomField 条目上的自定义字段（键值对，可标记为敏感一并掩码）。
type CustomField struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Secret bool   `json:"secret"`
}

// Entry 安全设备账号条目。固定字段 + 自定义字段。
type Entry struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`            // 设备名称
	URL             string        `json:"url"`             // URL / IP
	DeviceType      string        `json:"deviceType"`      // 设备类型（防火墙/交换机/堡垒机…）
	Username        string        `json:"username"`        // 账号
	Password        string        `json:"password"`        // 密码
	Group           string        `json:"group"`           // 分组
	Notes           string        `json:"notes"`           // 备注
	PasswordChanged string        `json:"passwordChanged"` // 密码修改日期 YYYY-MM-DD
	CustomFields    []CustomField `json:"customFields"`
}

func (e Entry) DisplayName() string {
	s := e.Name
	if s == "" {
		s = e.URL
	}
	return s
}

type AuditRec struct {
	Time   string `json:"time"`
	Action string `json:"action"`
	Detail string `json:"detail"`
}

type Settings struct {
	AutoLockMin       int `json:"autoLockMin"`       // 无操作自动锁定分钟数，0=不锁
	ClipboardClearSec int `json:"clipboardClearSec"` // 复制密码后剪贴板恢复秒数，0=不清
	HealthOldDays     int `json:"healthOldDays"`     // 体检：超过 N 天未改密码
}

func DefaultSettings() Settings {
	return Settings{AutoLockMin: 5, ClipboardClearSec: 30, HealthOldDays: 90}
}

// AuditAction 中文动作名（前端也可查表，这里保存原码）。
type vaultData struct {
	Entries  []Entry     `json:"entries"`
	Audit    []AuditRec  `json:"audit"`
	Settings Settings    `json:"settings"`
	Version  int         `json:"version"`
	SavedAt  string      `json:"savedAt"`
}

// Store 保险库内存状态与读写。
type Store struct {
	Path     string
	Entries  []Entry
	Audit    []AuditRec
	Settings Settings
}

func NewStore(path string) *Store {
	return &Store{Path: path, Settings: DefaultSettings()}
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func NowStr() string { return time.Now().Format("2006-01-02 15:04:05") }
func TodayStr() string { return time.Now().Format("2006-01-02") }

// NewEntry 构造新条目（自动生成 ID 与默认改密日期）。
func NewEntry() Entry {
	return Entry{ID: newID(), PasswordChanged: TodayStr()}
}

// CreateNew 用主密码创建全新保险库。
func (s *Store) CreateNew(password string) error {
	s.Entries = nil
	s.Audit = []AuditRec{{Time: NowStr(), Action: "create", Detail: "创建保险库"}}
	s.Settings = DefaultSettings()
	return s.save(password)
}

// Unlock 解密加载。
func (s *Store) Unlock(password string) error {
	plain, err := LoadVault(s.Path, password)
	if err != nil {
		return err
	}
	var d vaultData
	if err := json.Unmarshal(plain, &d); err != nil {
		return fmt.Errorf("数据损坏：%w", err)
	}
	if d.Entries == nil {
		d.Entries = []Entry{}
	}
	if d.Audit == nil {
		d.Audit = []AuditRec{}
	}
	if d.Settings == (Settings{}) {
		d.Settings = DefaultSettings()
	}
	s.Entries, s.Audit, s.Settings = d.Entries, d.Audit, d.Settings
	return nil
}

// Save 加密落盘（滚动保留 .bak）。
func (s *Store) Save(password string) error {
	if _, err := os.Stat(s.Path); err == nil {
		_ = copyFile(s.Path, s.Path+".bak")
	}
	return s.save(password)
}

func (s *Store) save(password string) error {
	raw, err := json.Marshal(vaultData{
		Entries: s.Entries, Audit: s.Audit, Settings: s.Settings,
		Version: FileVersion, SavedAt: NowStr(),
	})
	if err != nil {
		return err
	}
	return SaveVault(s.Path, password, raw)
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0600)
}

func (s *Store) Add(e Entry) Entry {
	if e.ID == "" {
		e.ID = newID()
	}
	if e.PasswordChanged == "" {
		e.PasswordChanged = TodayStr()
	}
	s.Entries = append(s.Entries, e)
	return e
}

func (s *Store) Update(e Entry) bool {
	for i := range s.Entries {
		if s.Entries[i].ID == e.ID {
			s.Entries[i] = e
			return true
		}
	}
	return false
}

func (s *Store) Delete(id string) bool {
	for i := range s.Entries {
		if s.Entries[i].ID == id {
			s.Entries = append(s.Entries[:i], s.Entries[i+1:]...)
			return true
		}
	}
	return false
}

// Search 全字段不区分大小写过滤（含自定义字段）。空关键字返回全部。
func (s *Store) Search(keyword string) []Entry {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	out := make([]Entry, 0, len(s.Entries))
	for _, e := range s.Entries {
		if kw == "" || entryMatches(e, kw) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		gi, gj := out[i].Group == "", out[j].Group == ""
		if gi != gj {
			return !gi
		}
		if out[i].Group != out[j].Group {
			return out[i].Group < out[j].Group
		}
		return out[i].DisplayName() < out[j].DisplayName()
	})
	return out
}

func entryMatches(e Entry, kw string) bool {
	fields := []string{e.Name, e.URL, e.DeviceType, e.Username, e.Group, e.Notes}
	for _, c := range e.CustomFields {
		fields = append(fields, c.Key, c.Value)
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), kw) {
			return true
		}
	}
	return false
}

func (s *Store) AuditLog(action, detail string) {
	s.Audit = append(s.Audit, AuditRec{Time: NowStr(), Action: action, Detail: detail})
	if len(s.Audit) > 2000 {
		s.Audit = s.Audit[len(s.Audit)-2000:]
	}
}

// Groups 返回去重分组名与计数（按数量降序）。
func (s *Store) Groups() []GroupInfo {
	m := map[string]int{}
	for _, e := range s.Entries {
		g := strings.TrimSpace(e.Group)
		m[g]++
	}
	out := make([]GroupInfo, 0, len(m))
	for g, n := range m {
		out = append(out, GroupInfo{Name: g, Count: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

type GroupInfo struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}
