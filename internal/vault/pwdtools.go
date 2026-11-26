package vault

import (
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"time"
)

const (
	upper   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lower   = "abcdefghijklmnopqrstuvwxyz"
	digits  = "0123456789"
	symbols = "!@#$%^&*()-_=+[]{};:,.?/"
	// 易混淆字符：0/O、1/l/I、S/5、B/8 等
	ambiguous = "0Oo1lI|`'\"Ss5Bb8"
)

// GenOptions 密码生成选项。
type GenOptions struct {
	Length           int  `json:"length"`
	Upper            bool `json:"upper"`
	Lower            bool `json:"lower"`
	Digits           bool `json:"digits"`
	Symbols          bool `json:"symbols"`
	ExcludeAmbiguous bool `json:"excludeAmbiguous"`
}

func DefaultGenOptions() GenOptions {
	return GenOptions{Length: 16, Upper: true, Lower: true, Digits: true, Symbols: true, ExcludeAmbiguous: true}
}

func randChar(pool string) byte {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(pool))))
	return pool[n.Int64()]
}

func GeneratePassword(o GenOptions) (string, error) {
	if o.Length < 4 {
		o.Length = 4
	}
	if o.Length > 128 {
		o.Length = 128
	}
	pools := []string{}
	if o.Upper {
		pools = append(pools, upper)
	}
	if o.Lower {
		pools = append(pools, lower)
	}
	if o.Digits {
		pools = append(pools, digits)
	}
	if o.Symbols {
		pools = append(pools, symbols)
	}
	if len(pools) == 0 {
		return "", fmt.Errorf("至少选择一种字符类型")
	}
	if o.ExcludeAmbiguous {
		filtered := pools[:0]
		for _, p := range pools {
			q := strings.Map(func(r rune) rune {
				if strings.ContainsRune(ambiguous, r) {
					return -1
				}
				return r
			}, p)
			if q != "" {
				filtered = append(filtered, q)
			}
		}
		pools = filtered
		if len(pools) == 0 {
			return "", fmt.Errorf("排除易混淆字符后无可用字符")
		}
	}
	all := strings.Join(pools, "")
	b := make([]byte, 0, o.Length)
	for _, p := range pools { // 每类至少一个
		b = append(b, randChar(p))
	}
	for len(b) < o.Length {
		b = append(b, randChar(all))
	}
	// Fisher-Yates 洗牌
	for i := len(b) - 1; i > 0; i-- {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		j := n.Int64()
		b[i], b[j] = b[j], b[i]
	}
	return string(b[:o.Length]), nil
}

// ---- 常见弱口令（运维场景） ----

var commonPasswords = map[string]bool{}

func init() {
	list := []string{
		"123456", "12345678", "123456789", "1234567890", "1234", "12345", "123",
		"password", "password1", "password123", "passwd", "passw0rd",
		"admin", "admin1", "admin12", "admin123", "admin1234", "admin888", "admin@123",
		"administrator", "root", "root123", "toor", "cisco", "cisco123",
		"huawei", "huawei123", "h3c", "h3c123", "ruijie", "ruijie123",
		"supervisor", "supervisor123", "guest", "guest123", "user", "user123",
		"test", "test123", "oracle", "oracle123", "mysql", "mysql123",
		"tomcat", "tomcat123", "weblogic", "weblogic123", "manager", "manager123",
		"sa", "sa123", "sa123456", "123qwe", "qwe123", "abc123", "abc123456",
		"1qaz2wsx", "1qaz@wsx", "1q2w3e4r", "1q2w3e", "qwerty", "qwerty123",
		"a123456", "a12345678", "111111", "222222", "333333",
		"666666", "888888", "999999", "000000", "112233", "121212", "654321",
		"p@ssw0rd", "p@ssword", "p@ss1234", "abcd1234", "abcd@1234",
		"iloveyou", "sunshine", "dragon", "monkey", "letmein",
		"welcome", "welcome1", "master", "master123", "changeme", "changeme1",
		"default", "system", "sysadmin", "operator",
		"admin@cisco", "huawei@123", "h3c@123", "ruijie@123",
		"weblogic@123", "tomcat@123", "oracle@123", "root@123",
	}
	for _, p := range list {
		commonPasswords[strings.ToLower(p)] = true
	}
}

var commonRoots = []string{"admin", "1234", "abcd", "qwer", "password", "passwd",
	"huawei", "cisco", "h3c", "ruijie", "root", "guest"}

func hasUpper(s string) bool { return strings.ContainsAny(s, upper) }
func hasLower(s string) bool { return strings.ContainsAny(s, lower) }
func hasDigit(s string) bool { return strings.ContainsAny(s, digits) }
func hasSymbol(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return !strings.ContainsRune(upper+lower+digits, r)
	})
}

func kindsCount(s string) int {
	n := 0
	if hasUpper(s) {
		n++
	}
	if hasLower(s) {
		n++
	}
	if hasDigit(s) {
		n++
	}
	if hasSymbol(s) {
		n++
	}
	return n
}

// PasswordIssues 返回该密码的问题列表（空切片 = 无问题）。
func PasswordIssues(pwd string) []string {
	var issues []string
	if pwd == "" {
		return []string{"密码为空"}
	}
	low := strings.ToLower(pwd)
	if commonPasswords[low] {
		issues = append(issues, "命中常见弱口令表")
	}
	for _, r := range commonRoots {
		if strings.HasPrefix(low, r) && len(pwd) <= 12 {
			issues = append(issues, "含常见词根（admin/1234/设备厂商名等）且较短")
			break
		}
	}
	if len(pwd) < 8 {
		issues = append(issues, "长度不足 8 位")
	}
	kinds := kindsCount(pwd)
	if kinds == 1 {
		issues = append(issues, "仅含一种字符类型（如纯数字/纯字母）")
	} else if kinds == 2 && len(pwd) < 10 {
		issues = append(issues, "仅两种字符类型且不足 10 位")
	}
	if hasDigit(pwd) && !hasUpper(pwd) && !hasLower(pwd) && !hasSymbol(pwd) {
		issues = append(issues, "纯数字密码")
	}
	if len(pwd) >= 6 && len(uniqueRunes(pwd)) <= 3 {
		issues = append(issues, "字符种类过少（大量重复）")
	}
	return issues
}

func uniqueRunes(s string) map[rune]bool {
	m := map[rune]bool{}
	for _, r := range s {
		m[r] = true
	}
	return m
}

// StrengthScore 0-100 粗略强度分：熵估计 + 弱口令惩罚。
func StrengthScore(pwd string) int {
	if pwd == "" {
		return 0
	}
	if commonPasswords[strings.ToLower(pwd)] {
		return 5
	}
	pool := 0
	if hasUpper(pwd) {
		pool += 26
	}
	if hasLower(pwd) {
		pool += 26
	}
	if hasDigit(pwd) {
		pool += 10
	}
	if hasSymbol(pwd) {
		pool += 32
	}
	if pool == 0 {
		pool = 1
	}
	ent := float64(len(pwd)) * math.Log2(float64(pool))
	score := int(ent / 1.2)
	if score > 100 {
		score = 100
	}
	score -= 15 * len(PasswordIssues(pwd))
	if score < 0 {
		score = 0
	}
	return score
}

func StrengthLabel(score int) string {
	switch {
	case score >= 60:
		return "强"
	case score >= 35:
		return "中"
	default:
		return "弱"
	}
}

// ---- 体检 ----

type IssueLevel string

const (
	LevelHigh IssueLevel = "high"
	LevelMid  IssueLevel = "mid"
	LevelLow  IssueLevel = "low"
)

type HealthItem struct {
	Level  IssueLevel `json:"level"`
	Entry  string     `json:"entry"`
	Issue  string     `json:"issue"`
	Advice string     `json:"advice"`
}

type HealthReport struct {
	Summary HealthSummary `json:"summary"`
	Items   []HealthItem  `json:"items"`
}

type HealthSummary struct {
	Total int `json:"total"`
	High  int `json:"high"`
	Mid   int `json:"mid"`
	Low   int `json:"low"`
	Clean int `json:"clean"`
}

// HealthCheck 扫描全部条目生成体检报告。
func HealthCheck(entries []Entry, oldDays int) HealthReport {
	var items []HealthItem
	// 重复密码分组
	byPwd := map[string][]Entry{}
	for _, e := range entries {
		if e.Password != "" {
			byPwd[e.Password] = append(byPwd[e.Password], e)
		}
	}
	for _, group := range byPwd {
		if len(group) >= 2 {
			names := make([]string, 0, len(group))
			for _, e := range group {
				names = append(names, fmt.Sprintf("%s(%s)", e.DisplayName(), e.Username))
			}
			items = append(items, HealthItem{
				Level:  LevelHigh,
				Entry:  fmt.Sprintf("%d 个条目", len(group)),
				Issue:  "密码重复：" + strings.Join(names, "、"),
				Advice: "一处泄露会波及全部设备，建议逐一改为不同密码",
			})
		}
	}
	today := time.Now()
	for _, e := range entries {
		name := e.DisplayName()
		if e.URL != "" {
			name += " @ " + e.URL
		}
		issues := PasswordIssues(e.Password)
		if len(issues) > 0 {
			lv := LevelMid
			for _, i := range issues {
				if i == "密码为空" || i == "命中常见弱口令表" || i == "纯数字密码" ||
					i == "长度不足 8 位" || i == "仅含一种字符类型（如纯数字/纯字母）" {
					lv = LevelHigh
					break
				}
			}
			items = append(items, HealthItem{
				Level: lv, Entry: name,
				Issue:  strings.Join(issues, "；"),
				Advice: "建议使用密码生成器更换强密码",
			})
		}
		if e.PasswordChanged != "" {
			if d, err := time.Parse("2006-01-02", e.PasswordChanged); err == nil {
				days := int(today.Sub(d).Hours() / 24)
				if days > oldDays {
					items = append(items, HealthItem{
						Level:  LevelLow,
						Entry:  name,
						Issue:  fmt.Sprintf("密码已 %d 天未修改（阈值 %d 天）", days, oldDays),
						Advice: "按运维规范定期轮换",
					})
				}
			}
		}
	}
	order := map[IssueLevel]int{LevelHigh: 0, LevelMid: 1, LevelLow: 2}
	sort.Slice(items, func(i, j int) bool { return order[items[i].Level] < order[items[j].Level] })
	sum := HealthSummary{Total: len(entries)}
	for _, it := range items {
		switch it.Level {
		case LevelHigh:
			sum.High++
		case LevelMid:
			sum.Mid++
		case LevelLow:
			sum.Low++
		}
	}
	sum.Clean = len(entries) - len(items)
	if sum.Clean < 0 {
		sum.Clean = 0
	}
	return HealthReport{Summary: sum, Items: items}
}
