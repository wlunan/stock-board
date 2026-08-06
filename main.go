package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"
	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	pCreateWindowExW     = user32.NewProc("CreateWindowExW")
	pDefWindowProcW      = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pDispatchMessageW    = user32.NewProc("DispatchMessageW")
	pGetMessageW         = user32.NewProc("GetMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pRegisterClassExW    = user32.NewProc("RegisterClassExW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pUpdateWindow        = user32.NewProc("UpdateWindow")
	pSetLayeredWindow    = user32.NewProc("SetLayeredWindowAttributes")
	pGetClientRect       = user32.NewProc("GetClientRect")
	pFillRect            = user32.NewProc("FillRect")
	pInvalidateRect      = user32.NewProc("InvalidateRect")
	pGetWindowRect       = user32.NewProc("GetWindowRect")
	pReleaseCapture      = user32.NewProc("ReleaseCapture")
	pSendMessageW        = user32.NewProc("SendMessageW")
	pPostMessageW        = user32.NewProc("PostMessageW")
	pBeginPaint          = user32.NewProc("BeginPaint")
	pEndPaint            = user32.NewProc("EndPaint")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenuW         = user32.NewProc("AppendMenuW")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pSetWindowLongW      = user32.NewProc("SetWindowLongW")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pScreenToClient      = user32.NewProc("ScreenToClient")
	pExtTextOutW         = gdi32.NewProc("ExtTextOutW")
	pMessageBoxW         = user32.NewProc("MessageBoxW")
	pGetWindowTextW      = user32.NewProc("GetWindowTextW")
	pSetWindowTextW      = user32.NewProc("SetWindowTextW")
	pEnableWindow        = user32.NewProc("EnableWindow")
	pIsDlgButtonChecked  = user32.NewProc("IsDlgButtonChecked")
	pSetFocus            = user32.NewProc("SetFocus")
	pGetDlgItem          = user32.NewProc("GetDlgItem")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pSendMessageA        = user32.NewProc("SendMessageA")
	pMultiByteToWideChar = kernel32.NewProc("MultiByteToWideChar")

	// 全局快捷键
	pRegisterHotKey   = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey = user32.NewProc("UnregisterHotKey")

	pSetBkMode        = gdi32.NewProc("SetBkMode")
	pSetTextColor     = gdi32.NewProc("SetTextColor")
	pCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	pCreateFontW      = gdi32.NewProc("CreateFontW")
	pSelectObject     = gdi32.NewProc("SelectObject")
	pDeleteObject     = gdi32.NewProc("DeleteObject")

	// 系统托盘
	pShellNotifyIcon  = shell32.NewProc("Shell_NotifyIconW")
	pLoadIconW        = user32.NewProc("LoadIconW")

	// 剪贴板操作
	pOpenClipboard    = user32.NewProc("OpenClipboard")
	pCloseClipboard   = user32.NewProc("CloseClipboard")
	pEmptyClipboard   = user32.NewProc("EmptyClipboard")
	pSetClipboardData = user32.NewProc("SetClipboardData")
	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
)

const (
	WS_EX_LAYERED     = 0x00080000
	WS_EX_TOPMOST     = 0x00000008
	WS_EX_TOOLWINDOW  = 0x00000080
	WS_EX_TRANSPARENT = 0x00000020
	WS_POPUP         = 0x80000000
	WS_VISIBLE       = 0x10000000
	WS_THICKFRAME    = 0x00040000
	SW_SHOW          = 5
	LWA_ALPHA        = 0x00000002
	WM_PAINT         = 0x000F
	WM_NCCALCSIZE    = 0x0083
	WM_DESTROY       = 0x0002
	WM_EXITSIZEMOVE  = 0x0232
	WM_LBUTTONDOWN   = 0x0201
	WM_LBUTTONDBLCLK = 0x0203
	WM_RBUTTONDOWN   = 0x0204
	WM_NCLBUTTONDOWN = 0x00A1
	WM_NCHITTEST     = 0x0084
	WM_SETCURSOR     = 0x0020
	WM_COMMAND       = 0x0111
	WM_USER          = 0x0400
	HTCAPTION        = 2
	HTLEFT           = 10
	HTRIGHT          = 11
	HTTOP            = 12
	HTTOPLEFT        = 13
	HTTOPRIGHT       = 14
	HTBOTTOM         = 15
	HTBOTTOMLEFT     = 16
	HTBOTTOMRIGHT    = 17
	TRANSPARENT      = 1
	FW_NORMAL        = 400
	TPM_RIGHTBUTTON  = 0x0002
	TPM_BOTTOMALIGN  = 0x0020
	MF_STRING        = 0x00000000
	MF_SEPARATOR     = 0x00000800
	WM_REFRESH_DONE  = WM_USER + 1
	WM_HOTKEY        = 0x0312
	HOTKEY_TOGGLE_ID      = 1
	HOTKEY_PASSTHROUGH_ID = 2
	MENU_TOPMOST     = 40001
	MENU_OPACITY_UP  = 40002
	MENU_OPACITY_DOWN= 40003
	MENU_OPACITY_SET = 40011
	MENU_REFRESH     = 40004
	MENU_SETTINGS    = 40005
	MENU_ABOUT       = 40006
	MENU_EXIT        = 40007
	MENU_SCALE_UP    = 40008
	MENU_SCALE_DOWN  = 40009
	MENU_COLOR_MODE = 40010
	MENU_FONT_SIZE  = 40012
	MENU_TRAY_SHOW  = 40020
	MENU_TRAY_EXIT  = 40021
	MENU_AUTO_START    = 40022
	MENU_CLICKTHROUGH  = 40023
	MENU_ADD_STOCK     = 40024
	MENU_COPY_CLIPBOARD = 40025

	// 剪贴板常量
	CF_UNICODETEXT = 13
	GMEM_MOVEABLE  = 0x0002

	SWP_NOSIZE      = 0x0001
	SWP_NOMOVE      = 0x0002
	SWP_NOZORDER    = 0x0004
	SWP_SHOWWINDOW  = 0x0040
	ETO_OPAQUE       = 0x0002
	CP936            = 936

	// 系统托盘常量
	WM_TRAYICON      = WM_USER + 2
	NIM_ADD          = 0x00000000
	NIM_MODIFY       = 0x00000001
	NIM_DELETE       = 0x00000002
	NIF_MESSAGE      = 0x00000001
	NIF_ICON         = 0x00000002
	NIF_TIP          = 0x00000004
	NIF_INFO         = 0x00000010 // 气泡通知标志
	SW_HIDE          = 0
	SW_RESTORE       = 9
	IDI_APPLICATION  = 32512
	NIIF_INFO        = 0x00000001 // 信息图标
	NIIF_WARNING     = 0x00000002 // 警告图标
	NIIF_ERROR       = 0x00000003 // 错误图标

	// 搜索对话框控件 ID
	SEARCH_EDIT     = 3001
	SEARCH_LIST     = 3002
	SEARCH_BTN_ADD  = 3003
	SEARCH_BTN_CANCEL = 3004
	SEARCH_BTN_SEARCH = 3005
)

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     windows.Handle
	HIcon         windows.Handle
	HCursor       windows.Handle
	HbrBackground windows.Handle
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       windows.Handle
}

type MSG struct {
	HWnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

type RECT struct {
	Left, Top, Right, Bottom int32
}

type POINT struct {
	X, Y int32
}

type PAINTSTRUCT struct {
	Hdc         windows.Handle
	Erase       int32
	RcPaint     RECT
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}

type StockItem struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	AlertUpPct  float64 `json:"alert_up_pct,omitempty"`  // 涨幅预警阈值（百分比），如 3.0 表示涨幅超过 3% 时触发
	AlertDownPct float64 `json:"alert_down_pct,omitempty"` // 跌幅预警阈值（百分比），如 -3.0 表示跌幅超过 3% 时触发
}

// StockSearchResult 股票搜索结果
type StockSearchResult struct {
	Code string // 股票代码，如 sh600000
	Name string // 股票名称，如 浦发银行
}

type StockData struct {
	Name      string
	Price     float64
	Change    float64
	ChangePct float64
}

// NOTIFYICONDATA 系统托盘图标数据结构
type NOTIFYICONDATA struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         [16]byte
	HBalloonIcon     uintptr
}

type Config struct {
	Stocks          []StockItem `json:"stocks"`
	TopMost         bool        `json:"top_most"`
	Opacity         int         `json:"opacity"`
	PosX            int         `json:"pos_x"`
	PosY            int         `json:"pos_y"`
	Width           int         `json:"width"`
	Height          int         `json:"height"`
	ColorMode       string      `json:"color_mode"`       // "red_up"=涨红跌绿(默认), "green_up"=涨绿跌红
	RefreshInterval int         `json:"refresh_interval"` // 刷新间隔（秒），默认 30
	FontSize        int         `json:"font_size"`        // 字体大小，默认 18
	SkipNonTradingHours *bool   `json:"skip_non_trading_hours,omitempty"` // true=非交易时段不刷新(默认), false=始终刷新
	HotkeyToggle        string  `json:"hotkey_toggle,omitempty"`          // 显示/隐藏快捷键，默认 "Ctrl+Shift+H"
	HotkeyPassthrough   string  `json:"hotkey_passthrough,omitempty"`    // 鼠标穿透快捷键，默认 "Ctrl+Shift+T"
	ClickThrough        bool    `json:"click_through,omitempty"`         // 鼠标穿透模式
	AutoStart           bool    `json:"auto_start,omitempty"`            // 开机自启动
}

var (
	hwnd       windows.Handle
	stockData  []StockData
	stockMu    sync.RWMutex
	config     Config
	configMu   sync.RWMutex // 保护 config 读写
	configPath string
	httpClient = &http.Client{Timeout: 8 * time.Second}
	refreshMu  sync.Mutex
	appDone    = make(chan struct{})
	stopOnce   sync.Once
	configMTime time.Time // config 文件最后修改时间，用于热加载
	lastFetchOK bool      // 最近一次行情获取是否成功
	windowHidden bool    // 窗口是否隐藏到托盘

	// 价格预警状态跟踪：key=股票代码, value=true 表示已触发过预警
	alertTriggered map[string]bool
	alertMu        sync.Mutex // 保护 alertTriggered 的并发访问

	// GDI 字体对象（全局缓存，避免每次 WM_PAINT 重建）
	currentFont     uintptr // 当前使用的字体句柄
	currentFontSize int      // 当前字体大小
	fontMu          sync.Mutex // 保护字体对象的并发访问

	// 数据源（主源: 新浪, 备用源: 腾讯）
	primarySource   DataSource = &SinaDataSource{}
	fallbackSource  DataSource = &TencentDataSource{Client: httpClient}
)

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func u16s(s string) []uint16 {
	p, _ := syscall.UTF16FromString(s)
	return p
}

func drawStr(hdc uintptr, x, y int32, s string) {
	p := u16s(s)
	pExtTextOutW.Call(hdc, uintptr(x), uintptr(y), 0, 0, uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)-1), 0)
}

func rgb(r, g, b byte) uint32 {
	return uint32(r) | uint32(g)<<8 | uint32(b)<<16
}

// initFont 创建或重建字体对象。线程安全，可在字体大小变更时调用。
func initFont(fontSize int) {
	fontMu.Lock()
	defer fontMu.Unlock()
	if currentFont != 0 {
		pDeleteObject.Call(currentFont)
	}
	currentFont, _, _ = pCreateFontW.Call(uintptr(fontSize), 0, 0, 0, FW_NORMAL, 0, 0, 0,
		1, 0, 0, 0, 0, uintptr(unsafe.Pointer(u16("SimSun"))))
	currentFontSize = fontSize
}

// getFont 获取当前字体句柄（线程安全）
func getFont() (uintptr, int) {
	fontMu.Lock()
	defer fontMu.Unlock()
	return currentFont, currentFontSize
}

// releaseFont 释放字体对象，在窗口销毁时调用
func releaseFont() {
	fontMu.Lock()
	defer fontMu.Unlock()
	if currentFont != 0 {
		pDeleteObject.Call(currentFont)
		currentFont = 0
	}
}

// parseHotkey 将字符串如 "Ctrl+Shift+H" 解析为 modifier 和 vk 值
// 返回 (MOD_CONTROL|MOD_SHIFT, 'H', true) 或 (0, 0, false)
func parseHotkey(s string) (mod uint32, vk uint32, ok bool) {
	if s == "" {
		return 0, 0, false
	}
	parts := strings.Split(strings.ToLower(s), "+")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		switch p {
		case "ctrl", "control":
			mod |= 0x0002 // MOD_CONTROL
		case "shift":
			mod |= 0x0004 // MOD_SHIFT
		case "alt":
			mod |= 0x0001 // MOD_ALT
		case "win":
			mod |= 0x0008 // MOD_WIN
		default:
			if len(p) == 1 {
				vk = uint32(strings.ToUpper(p)[0])
			} else {
				return 0, 0, false
			}
		}
	}
	if mod == 0 || vk == 0 {
		return 0, 0, false
	}
	return mod, vk, true
}

// registerGlobalHotkey 注册全局快捷键
func registerGlobalHotkey(hwnd uintptr, hotkeyStr string) {
	mod, vk, ok := parseHotkey(hotkeyStr)
	if !ok {
		return
	}
	pRegisterHotKey.Call(hwnd, HOTKEY_TOGGLE_ID, uintptr(mod), uintptr(vk))
}

// unregisterGlobalHotkey 注销全局快捷键
func unregisterGlobalHotkey(hwnd uintptr) {
	pUnregisterHotKey.Call(hwnd, HOTKEY_TOGGLE_ID)
}

// registerPassthroughHotkey 注册穿透模式快捷键
func registerPassthroughHotkey(hwnd uintptr, hotkeyStr string) {
	mod, vk, ok := parseHotkey(hotkeyStr)
	if !ok {
		return
	}
	pRegisterHotKey.Call(hwnd, HOTKEY_PASSTHROUGH_ID, uintptr(mod), uintptr(vk))
}

// unregisterPassthroughHotkey 注销穿透模式快捷键
func unregisterPassthroughHotkey(hwnd uintptr) {
	pUnregisterHotKey.Call(hwnd, HOTKEY_PASSTHROUGH_ID)
}

func getConfigPath() string {
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), "config.json")
}

func calcSize(stocks int, fontSize int) (int, int) {
	if fontSize < 10 {
		fontSize = 18
	}
	lineH := fontSize + 4 // 每行高度 = 字体 + 间距
	w := 10 + fontSize*14 + 80 // 名称列 + 涨跌幅列 + 余量
	h := 10 + stocks*lineH + 24
	return w, h
}

func defaultConfig() Config {
	stocks := []StockItem{
		{Code: "sh000001", Name: "上证指数"},
		{Code: "sz399001", Name: "深证成指"},
		{Code: "sh000300", Name: "沪深300"},
		{Code: "hf_XAU", Name: "伦敦金"},
	}
	w, h := calcSize(len(stocks), 18)
	return Config{
		Stocks:          stocks,
		TopMost:         true,
		Opacity:         220,
		PosX:            100,
		PosY:            100,
		Width:           w,
		Height:          h,
		RefreshInterval: 30,
		FontSize:        18,
	}
}

func loadConfig() {
	configPath = getConfigPath()
	data, err := os.ReadFile(configPath)
	if err != nil {
		configMu.Lock()
		config = defaultConfig()
		configMu.Unlock()
		saveConfig()
		return
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil || len(cfg.Stocks) == 0 {
		configMu.Lock()
		config = defaultConfig()
		configMu.Unlock()
		saveConfig()
		return
	}
	if cfg.Opacity == 0 {
		cfg.Opacity = 220
	}
	if cfg.ColorMode == "" {
		cfg.ColorMode = "red_up"
	}
	if cfg.Width == 0 || cfg.Height == 0 {
		cfg.Width, cfg.Height = calcSize(len(cfg.Stocks), cfg.FontSize)
	}
	if cfg.RefreshInterval < 1 {
		cfg.RefreshInterval = 30
	}
	if cfg.FontSize < 10 {
		cfg.FontSize = 18
	}
	if cfg.SkipNonTradingHours == nil {
		v := true
		cfg.SkipNonTradingHours = &v
	}
	configMu.Lock()
	config = cfg
	configMu.Unlock()
	// 记录文件修改时间
	if fi, err := os.Stat(configPath); err == nil {
		configMTime = fi.ModTime()
	}
}

func saveConfig() {
	configMu.RLock()
	data, _ := json.MarshalIndent(config, "", "  ")
	configMu.RUnlock()
	os.WriteFile(configPath, data, 0644)
}

func decodeSinaBody(body []byte) string {
	if utf8.Valid(body) {
		return string(body)
	}
	if len(body) == 0 {
		return ""
	}
	n, _, _ := pMultiByteToWideChar.Call(CP936, 0, uintptr(unsafe.Pointer(&body[0])), uintptr(len(body)), 0, 0)
	if n == 0 {
		return string(body)
	}
	buf := make([]uint16, n)
	pMultiByteToWideChar.Call(CP936, 0, uintptr(unsafe.Pointer(&body[0])), uintptr(len(body)), uintptr(unsafe.Pointer(&buf[0])), n)
	return syscall.UTF16ToString(buf)
}

func isAShareTradingTime() bool {
	configMu.RLock()
	skip := config.SkipNonTradingHours
	configMu.RUnlock()
	if skip == nil || !*skip {
		return true
	}
	now := time.Now()
	wd := now.Weekday()
	if wd == time.Saturday || wd == time.Sunday {
		return false
	}
	if isHoliday(now) {
		return false
	}
	h, m := now.Hour(), now.Minute()
	min := h*60 + m
	return (min >= 9*60+30 && min < 11*60+30) || (min >= 13*60 && min < 15*60)
}

func isHKTradingTime() bool {
	configMu.RLock()
	skip := config.SkipNonTradingHours
	configMu.RUnlock()
	if skip == nil || !*skip {
		return true
	}
	now := time.Now()
	wd := now.Weekday()
	if wd == time.Saturday || wd == time.Sunday {
		return false
	}
	if isHoliday(now) {
		return false
	}
	h, m := now.Hour(), now.Minute()
	min := h*60 + m
	return (min >= 9*60+30 && min < 12*60) || (min >= 13*60 && min < 16*60)
}

// isMarketClosed 判断当前是否为休市时段（周末或节假日），用于 UI 显示"休市"状态。
// 当 skip_non_trading_hours=false（始终刷新）时仍可能返回 true，表示虽然在刷新但市场已收盘。
func isMarketClosed() bool {
	now := time.Now()
	wd := now.Weekday()
	if wd == time.Saturday || wd == time.Sunday {
		return true
	}
	return isHoliday(now)
}

// fetchWithRetry 执行 HTTP 请求，支持指数退避重试。
// totalTimeout 限制所有尝试的总耗时；返回的 Response.Body 由调用方负责关闭。
func fetchWithRetry(reqFunc func() (*http.Response, error), maxRetries int, totalTimeout time.Duration) (*http.Response, error) {
	var lastErr error
	deadline := time.Now().Add(totalTimeout)
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// 指数退避: 1s, 2s, 4s...
			delay := time.Duration(1<<uint(attempt-1)) * time.Second
			if time.Now().Add(delay).After(deadline) {
				break
			}
			time.Sleep(delay)
		}
		resp, err := reqFunc()
		if err != nil {
			lastErr = err
			continue // 网络超时、连接失败等，重试
		}
		if resp.StatusCode == http.StatusOK {
			return resp, nil // 成功，由调用方读取并关闭 Body
		}
		resp.Body.Close()
		lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			return nil, lastErr // 客户端错误不重试
		}
		// 5xx 服务端错误继续重试
	}
	return nil, fmt.Errorf("after %d retries: %w", maxRetries, lastErr)
}

func fetchSinaData(codes []string) map[string]StockData {
	result := make(map[string]StockData)
	if len(codes) == 0 {
		return result
	}
	url := fmt.Sprintf("https://hq.sinajs.cn/list=%s", strings.Join(codes, ","))
	reqFunc := func() (*http.Response, error) {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Referer", "https://finance.sina.com.cn")
		req.Header.Set("User-Agent", "Mozilla/5.0")
		return httpClient.Do(req)
	}
	resp, err := fetchWithRetry(reqFunc, 2, 15*time.Second)
	if err != nil {
		return result
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return result
	}
	re := regexp.MustCompile(`var hq_str_(\w+)="(.+)"`)
	for _, line := range strings.Split(decodeSinaBody(body), "\n") {
		matches := re.FindStringSubmatch(strings.TrimSpace(line))
		if len(matches) < 3 {
			continue
		}
		code := matches[1]
		fields := strings.Split(matches[2], ",")
		if strings.HasPrefix(code, "fx_s") && len(fields) >= 8 {
			buy, _ := strconv.ParseFloat(fields[1], 64)
			sell, _ := strconv.ParseFloat(fields[2], 64)
			price := (buy + sell) / 2
			prev, _ := strconv.ParseFloat(fields[3], 64)
			pct := 0.0
			if prev > 0 {
				pct = ((price - prev) / prev) * 100
			}
			result[code] = StockData{Name: fields[0], Price: price, Change: price - prev, ChangePct: pct}
		} else if strings.HasPrefix(code, "hf_") && len(fields) >= 14 {
			// hf_ 返回格式: [0]现价 [1]空 [2]买价 [3]卖价 [4]最高 [5]最低
			//   [6]时间 [7]开盘 [8]昨收 [9]成交量 [10]持仓 ... [13]名称
			// 涨跌额和涨跌幅需用现价与昨收自行计算
			price, _ := strconv.ParseFloat(fields[0], 64)
			prev, _ := strconv.ParseFloat(fields[8], 64)
			change := price - prev
			pct := 0.0
			if prev > 0 {
				pct = (change / prev) * 100
			}
			result[code] = StockData{Price: price, Change: change, ChangePct: pct}
		} else if len(fields) >= 32 {
			price, _ := strconv.ParseFloat(fields[3], 64)
			prev, _ := strconv.ParseFloat(fields[2], 64)
			change := price - prev
			pct := 0.0
			if prev > 0 {
				pct = (change / prev) * 100
			}
			result[code] = StockData{Name: fields[0], Price: price, Change: change, ChangePct: pct}
		}
	}
	return result
}

func refreshData() {
	if !refreshMu.TryLock() {
		return
	}
	defer refreshMu.Unlock()

	// 复制 config 快照，避免并发访问
	configMu.RLock()
	stocks := config.Stocks
	configMu.RUnlock()

	var aShareCodes []string
	var hkCodes []string
	nameMap := make(map[string]string)
	for _, s := range stocks {
		switch {
		case strings.HasPrefix(s.Code, "rt_hk"):
			hkCodes = append(hkCodes, s.Code)
			nameMap[s.Code] = s.Name
		default:
			aShareCodes = append(aShareCodes, s.Code)
			nameMap[s.Code] = s.Name
		}
	}

	fetchAShare := len(aShareCodes) > 0 && isAShareTradingTime()
	fetchHK := len(hkCodes) > 0 && isHKTradingTime()
	if !fetchAShare && !fetchHK {
		return
	}

	var data map[string]StockData
	data = make(map[string]StockData)
	if fetchAShare {
		for k, v := range fetchWithFallback(primarySource, fallbackSource, aShareCodes) {
			data[k] = v
		}
	}
	if fetchHK {
		for k, v := range fetchWithFallback(primarySource, fallbackSource, hkCodes) {
			data[k] = v
		}
	}
	if len(data) == 0 {
		return
	}

	// 保留已有数据，仅更新本次成功获取的品种
	stockMu.RLock()
	existing := make([]StockData, len(stockData))
	copy(existing, stockData)
	stockMu.RUnlock()

	// 以已有数据为基础，确保 stocks 长度一致
	newStocks := make([]StockData, len(stocks))
	for i := range stocks {
		if i < len(existing) {
			newStocks[i] = existing[i]
		}
	}

	for i, s := range stocks {
		switch {
		case strings.HasPrefix(s.Code, "rt_hk"):
			if fetchHK {
				if sd, ok := data[s.Code]; ok {
					if sd.Name == "" {
						sd.Name = nameMap[s.Code]
					}
					newStocks[i] = sd
				}
			}
		default:
			if fetchAShare {
				if sd, ok := data[s.Code]; ok {
					if sd.Name == "" {
						sd.Name = nameMap[s.Code]
					}
					newStocks[i] = sd
				}
			}
		}
	}
	stockMu.Lock()
	stockData = newStocks
	lastFetchOK = len(data) > 0
	stockMu.Unlock()

	// 检查价格预警
	checkAlerts(stocks, newStocks)
	select {
	case <-appDone:
		return
	default:
	}
	if hwnd != 0 {
		pPostMessageW.Call(uintptr(hwnd), WM_REFRESH_DONE, 0, 0)
	}
}

// checkAlerts 检查价格预警阈值，触发时显示托盘气泡通知。
// 支防重复触发：同一阈值触发后标记为已触发，价格回归阈值内后重置。
func checkAlerts(stocks []StockItem, newStocks []StockData) {
	alertMu.Lock()
	defer alertMu.Unlock()

	for i, s := range stocks {
		if i >= len(newStocks) {
			continue
		}
		sd := newStocks[i]
		if sd.ChangePct == 0 {
			continue // 无涨跌幅数据，跳过
		}

		key := s.Code
		triggered := alertTriggered[key]

		// 检查涨幅预警
		if s.AlertUpPct > 0 && sd.ChangePct >= s.AlertUpPct {
			if !triggered {
				alertTriggered[key] = true
				title := fmt.Sprintf("涨幅预警: %s", sd.Name)
				msg := fmt.Sprintf("当前涨幅 %.2f%%，已超过阈值 %.2f%%", sd.ChangePct, s.AlertUpPct)
				go showTrayNotification(title, msg, NIIF_INFO)
			}
		} else if s.AlertDownPct < 0 && sd.ChangePct <= s.AlertDownPct {
			// 检查跌幅预警
			if !triggered {
				alertTriggered[key] = true
				title := fmt.Sprintf("跌幅预警: %s", sd.Name)
				msg := fmt.Sprintf("当前跌幅 %.2f%%，已超过阈值 %.2f%%", sd.ChangePct, s.AlertDownPct)
				go showTrayNotification(title, msg, NIIF_WARNING)
			}
		} else {
			// 价格回归阈值内，重置已触发状态
			if triggered {
				alertTriggered[key] = false
			}
		}
	}
}

// reloadConfigIfChanged 检测 config.json 是否被外部修改，是则重新加载。
// 合并策略：文件中的字段与内存中的字段逐个合并，避免任一方覆盖另一方的修改。
// - 运行时状态字段（pos_x, pos_y, width, height）始终使用内存中的值（来自窗口实际状态）
// - 配置字段（stocks, opacity, color_mode, font_size 等）两者都可能被修改，取非零值优先
func reloadConfigIfChanged() bool {
	fi, err := os.Stat(configPath)
	if err != nil {
		return false
	}
	if !fi.ModTime().After(configMTime) {
		return false
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		return false
	}
	var fileCfg Config
	if err := json.Unmarshal(data, &fileCfg); err != nil || len(fileCfg.Stocks) == 0 {
		return false
	}
	configMu.Lock()
	// 运行时状态字段：始终使用内存中的值（窗口实际位置和大小）
	fileCfg.PosX = config.PosX
	fileCfg.PosY = config.PosY
	fileCfg.Width = config.Width
	fileCfg.Height = config.Height
	// 配置字段：文件有值用文件的，文件无值保留内存的
	if fileCfg.Opacity == 0 {
		fileCfg.Opacity = config.Opacity
	}
	if fileCfg.ColorMode == "" {
		fileCfg.ColorMode = config.ColorMode
	}
	if fileCfg.FontSize == 0 {
		fileCfg.FontSize = config.FontSize
	}
	if fileCfg.RefreshInterval == 0 {
		fileCfg.RefreshInterval = config.RefreshInterval
	}
	if !fileCfg.TopMost && config.TopMost {
		fileCfg.TopMost = config.TopMost
	}
	if fileCfg.SkipNonTradingHours == nil {
		if config.SkipNonTradingHours != nil {
			fileCfg.SkipNonTradingHours = config.SkipNonTradingHours
		} else {
			v := true
			fileCfg.SkipNonTradingHours = &v
		}
	}
	if fileCfg.HotkeyPassthrough == "" {
		fileCfg.HotkeyPassthrough = config.HotkeyPassthrough
	}
	config = fileCfg
	configMu.Unlock()
	configMTime = fi.ModTime()
	// 更新窗口样式（透明度、置顶等）和大小
	updateWindowStyle()
	configMu.RLock()
	w, h := config.Width, config.Height
	newFontSize := config.FontSize
	configMu.RUnlock()
	pSetWindowPos.Call(uintptr(hwnd), 0, 0, 0, uintptr(w), uintptr(h), SWP_NOMOVE|SWP_NOZORDER|SWP_SHOWWINDOW)
	// 字体大小变更时重建字体
	fontMu.Lock()
	needFontRebuild := currentFontSize != newFontSize
	fontMu.Unlock()
	if needFontRebuild {
		initFont(newFontSize)
		pInvalidateRect.Call(uintptr(hwnd), 0, 1)
	}
	return true
}

func dataWorker() {
	refreshData()
	for {
		configMu.RLock()
		interval := time.Duration(config.RefreshInterval) * time.Second
		configMu.RUnlock()
		if interval < time.Second {
			interval = 5 * time.Second
		}
		timer := time.NewTimer(interval)
		select {
		case <-timer.C:
			reloadConfigIfChanged() // 每轮先检查配置变更
			refreshData()
		case <-appDone:
			timer.Stop()
			return
		}
	}
}

func updateWindowStyle() {
	configMu.RLock()
	topMost := config.TopMost
	opacity := config.Opacity
	clickThrough := config.ClickThrough
	configMu.RUnlock()
	exStyle := WS_EX_LAYERED | WS_EX_TOOLWINDOW
	if topMost {
		exStyle |= WS_EX_TOPMOST
	}
	if clickThrough {
		exStyle |= WS_EX_TRANSPARENT
	}
	pSetWindowLongW.Call(uintptr(hwnd), uintptr(^uintptr(19)), uintptr(exStyle))
	pSetLayeredWindow.Call(uintptr(hwnd), 0, uintptr(opacity), LWA_ALPHA)
	// 用 SetWindowPos 实际改变 Z 序（仅改 style 不会生效）
	hwndInsertAfter := ^uintptr(1) // HWND_NOTOPMOST
	if topMost {
		hwndInsertAfter = ^uintptr(0) // HWND_TOPMOST
	}
	pSetWindowPos.Call(uintptr(hwnd), hwndInsertAfter, 0, 0, 0, 0, 0x0003) // SWP_NOMOVE|SWP_NOSIZE
	pInvalidateRect.Call(uintptr(hwnd), 0, 1)
}

// inputOpacity 弹出输入框让用户输入透明度值，返回 -1 表示取消
func inputOpacity(parent windows.Handle) int {
	const (
		dlgW, dlgH = 280, 150
		editID     = 1001
		okID       = 1002
		cancelID   = 1003
	)
	// 用 channel 传递结果
	resultCh := make(chan int, 1)

	className := u16("StockBoardDlg")
	hInst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)

	var wc WNDCLASSEXW
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	wc.LpfnWndProc = windows.NewCallback(func(dlg windows.Handle, msg uint32, wParam, lParam uintptr) uintptr {
		switch msg {
		case 0x0111: // WM_COMMAND
			switch uint32(wParam) & 0xFFFF {
			case okID:
				hEdit, _, _ := pGetDlgItem.Call(uintptr(dlg), editID)
				var buf [16]uint16
				pGetWindowTextW.Call(hEdit, uintptr(unsafe.Pointer(&buf[0])), 16)
				s := syscall.UTF16ToString(buf[:])
				val, err := strconv.Atoi(strings.TrimSpace(s))
				if err == nil && val >= 0 && val <= 255 {
					resultCh <- val
					pDestroyWindow.Call(uintptr(dlg))
					return 0
				}
				pMessageBoxW.Call(uintptr(dlg),
					uintptr(unsafe.Pointer(u16("请输入 0-255 的整数"))),
					uintptr(unsafe.Pointer(u16("提示"))), 0)
			case cancelID:
				resultCh <- -1
				pDestroyWindow.Call(uintptr(dlg))
			}
		case 0x0002: // WM_DESTROY
			pPostQuitMessage.Call(0)
			return 0
		case 0x0102: // WM_CHAR — 仅允许数字、退格、回车、ESC
			if wParam != 8 && wParam != 13 && wParam != 27 && (wParam < '0' || wParam > '9') {
				return 0
			}
			ret, _, _ := pDefWindowProcW.Call(uintptr(dlg), uintptr(msg), wParam, lParam)
			return ret
		}
		ret, _, _ := pDefWindowProcW.Call(uintptr(dlg), uintptr(msg), wParam, lParam)
		return ret
	})
	wc.HInstance = windows.Handle(hInst)
	wc.LpszClassName = className
	wc.HbrBackground = windows.Handle(15 + 1) // COLOR_BTNFACE+1
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	// 居中计算
	var prc RECT
	pGetWindowRect.Call(uintptr(parent), uintptr(unsafe.Pointer(&prc)))
	dx := (prc.Right - prc.Left - dlgW) / 2
	dy := (prc.Bottom - prc.Top - dlgH) / 2

	dlgRet, _, _ := pCreateWindowExW.Call(
		0x00010000, // WS_EX_CONTROLPARENT
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("设置透明度"))),
		0x90C80000, // WS_POPUP | WS_VISIBLE | WS_CAPTION | WS_SYSMENU
		uintptr(prc.Left+dx), uintptr(prc.Top+dy), dlgW, dlgH,
		uintptr(parent), 0, hInst, 0)
	dlg := dlgRet

	// 提示文字
	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))),
		uintptr(unsafe.Pointer(u16("透明度 (0=全透明, 255=不透明):"))),
		0x50000000, 10, 10, 230, 20, dlg, 0, hInst, 0)

	// 输入框
	configMu.RLock()
	opacityVal := config.Opacity
	configMu.RUnlock()
	editHwnd, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("EDIT"))),
		uintptr(unsafe.Pointer(u16(fmt.Sprintf("%d", opacityVal)))),
		0x50810080, // WS_CHILD|WS_VISIBLE|WS_BORDER|ES_NUMBER|ES_AUTOHSCROLL
		10, 35, 230, 24, dlg, uintptr(editID), hInst, 0)
	// 全选文本
	pSendMessageW.Call(editHwnd, 0x00B1, 0, 0x7FFFFFFF) // EM_SETSEL

	// 按钮
	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))),
		uintptr(unsafe.Pointer(u16("确定"))),
		0x50010000, 50, 75, 80, 30, dlg, uintptr(okID), hInst, 0)
	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))),
		uintptr(unsafe.Pointer(u16("取消"))),
		0x50010000, 150, 75, 80, 30, dlg, uintptr(cancelID), hInst, 0)

	pShowWindow.Call(dlg, SW_SHOW)
	pUpdateWindow.Call(dlg)

	// 消息循环
	var msg MSG
	for {
		ret, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	select {
	case v := <-resultCh:
		return v
	default:
		return -1
	}
}

// inputFontSize 弹出输入框让用户输入字体大小
func inputFontSize(parent windows.Handle) int {
	const (
		dlgW, dlgH = 280, 150
		editID     = 2001
		okID       = 2002
		cancelID   = 2003
	)
	resultCh := make(chan int, 1)

	className := u16("StockBoardFontDlg")
	hInst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)

	var wc WNDCLASSEXW
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	wc.LpfnWndProc = windows.NewCallback(func(dlg windows.Handle, msg uint32, wParam, lParam uintptr) uintptr {
		switch msg {
		case 0x0111: // WM_COMMAND
			switch uint32(wParam) & 0xFFFF {
			case okID:
				hEdit, _, _ := pGetDlgItem.Call(uintptr(dlg), editID)
				var buf [16]uint16
				pGetWindowTextW.Call(hEdit, uintptr(unsafe.Pointer(&buf[0])), 16)
				s := syscall.UTF16ToString(buf[:])
				val, err := strconv.Atoi(strings.TrimSpace(s))
				if err == nil && val >= 10 && val <= 48 {
					resultCh <- val
					pDestroyWindow.Call(uintptr(dlg))
					return 0
				}
				pMessageBoxW.Call(uintptr(dlg),
					uintptr(unsafe.Pointer(u16("请输入 10-48 的整数"))),
					uintptr(unsafe.Pointer(u16("提示"))), 0)
			case cancelID:
				resultCh <- -1
				pDestroyWindow.Call(uintptr(dlg))
			}
		case 0x0002: // WM_DESTROY
			pPostQuitMessage.Call(0)
			return 0
		case 0x0102: // WM_CHAR — 仅允许数字、退格、回车、ESC
			if wParam != 8 && wParam != 13 && wParam != 27 && (wParam < '0' || wParam > '9') {
				return 0
			}
			ret, _, _ := pDefWindowProcW.Call(uintptr(dlg), uintptr(msg), wParam, lParam)
			return ret
		}
		ret, _, _ := pDefWindowProcW.Call(uintptr(dlg), uintptr(msg), wParam, lParam)
		return ret
	})
	wc.HInstance = windows.Handle(hInst)
	wc.LpszClassName = className
	wc.HbrBackground = windows.Handle(15 + 1)
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	var prc RECT
	pGetWindowRect.Call(uintptr(parent), uintptr(unsafe.Pointer(&prc)))
	dx := (prc.Right - prc.Left - dlgW) / 2
	dy := (prc.Bottom - prc.Top - dlgH) / 2

	dlgRet, _, _ := pCreateWindowExW.Call(
		0x00010000,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("设置字体大小"))),
		0x90C80000,
		uintptr(prc.Left+dx), uintptr(prc.Top+dy), dlgW, dlgH,
		uintptr(parent), 0, hInst, 0)
	dlg := dlgRet

	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))),
		uintptr(unsafe.Pointer(u16("字体大小 (10-48，默认 18):"))),
		0x50000000, 10, 10, 230, 20, dlg, 0, hInst, 0)

	configMu.RLock()
	fontSizeVal := config.FontSize
	configMu.RUnlock()
	editHwnd, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("EDIT"))),
		uintptr(unsafe.Pointer(u16(fmt.Sprintf("%d", fontSizeVal)))),
		0x50810080,
		10, 35, 230, 24, dlg, uintptr(editID), hInst, 0)
	pSendMessageW.Call(editHwnd, 0x00B1, 0, 0x7FFFFFFF)

	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))),
		uintptr(unsafe.Pointer(u16("确定"))),
		0x50010000, 50, 75, 80, 30, dlg, uintptr(okID), hInst, 0)
	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))),
		uintptr(unsafe.Pointer(u16("取消"))),
		0x50010000, 150, 75, 80, 30, dlg, uintptr(cancelID), hInst, 0)

	pShowWindow.Call(dlg, SW_SHOW)
	pUpdateWindow.Call(dlg)

	var msg MSG
	for {
		ret, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	select {
	case v := <-resultCh:
		return v
	default:
		return -1
	}
}

// searchStockDialog 弹出搜索对话框，让用户搜索并添加股票
// 返回用户选择的股票代码，如果取消则返回空字符串
func searchStockDialog(parent windows.Handle) string {
	const (
		dlgW, dlgH = 400, 350
	)
	resultCh := make(chan string, 1)

	className := u16("StockBoardSearchDlg")
	hInst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)

	// 搜索结果列表（全局变量，用于回调中访问）
	var searchResults []StockSearchResult
	var selectedIdx int = -1

	var wc WNDCLASSEXW
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	wc.LpfnWndProc = windows.NewCallback(func(dlg windows.Handle, msg uint32, wParam, lParam uintptr) uintptr {
		switch msg {
		case 0x0111: // WM_COMMAND
			ctrlID := uint32(wParam) & 0xFFFF
			notifyCode := (uint32(wParam) >> 16) & 0xFFFF
			switch ctrlID {
			case SEARCH_BTN_SEARCH:
				// 获取搜索关键词
				hEdit, _, _ := pGetDlgItem.Call(uintptr(dlg), SEARCH_EDIT)
				var buf [64]uint16
				pGetWindowTextW.Call(hEdit, uintptr(unsafe.Pointer(&buf[0])), 64)
				keyword := syscall.UTF16ToString(buf[:])
				keyword = strings.TrimSpace(keyword)
				if keyword == "" {
					return 0
				}
				// 执行搜索
				searchResults = searchStocks(keyword)
				selectedIdx = -1
				// 更新列表框
				hList, _, _ := pGetDlgItem.Call(uintptr(dlg), SEARCH_LIST)
				// 清空列表
				pSendMessageW.Call(hList, 0x0184, 0, 0) // LB_RESETCONTENT
				// 添加搜索结果
				for _, s := range searchResults {
					itemText := fmt.Sprintf("%s - %s", s.Code, s.Name)
					pSendMessageW.Call(hList, 0x0180, 0, uintptr(unsafe.Pointer(u16(itemText)))) // LB_ADDSTRING
				}
			case SEARCH_BTN_ADD:
				if selectedIdx >= 0 && selectedIdx < len(searchResults) {
					resultCh <- searchResults[selectedIdx].Code
					pDestroyWindow.Call(uintptr(dlg))
				}
			case SEARCH_BTN_CANCEL:
				resultCh <- ""
				pDestroyWindow.Call(uintptr(dlg))
			case SEARCH_LIST:
				if notifyCode == 1 { // LBN_SELCHANGE
					hList, _, _ := pGetDlgItem.Call(uintptr(dlg), SEARCH_LIST)
					curSel, _, _ := pSendMessageW.Call(hList, 0x0188, 0, 0) // LB_GETCURSEL
					selectedIdx = int(curSel)
				} else if notifyCode == 2 { // LBN_DBLCLK
					// 双击直接添加
					hList, _, _ := pGetDlgItem.Call(uintptr(dlg), SEARCH_LIST)
					curSel, _, _ := pSendMessageW.Call(hList, 0x0188, 0, 0) // LB_GETCURSEL
					idx := int(curSel)
					if idx >= 0 && idx < len(searchResults) {
						resultCh <- searchResults[idx].Code
						pDestroyWindow.Call(uintptr(dlg))
					}
				}
			}
		case 0x0100: // WM_KEYDOWN
			if wParam == 13 { // Enter键
				// 触发搜索
				hEdit, _, _ := pGetDlgItem.Call(uintptr(dlg), SEARCH_EDIT)
				var buf [64]uint16
				pGetWindowTextW.Call(hEdit, uintptr(unsafe.Pointer(&buf[0])), 64)
				keyword := syscall.UTF16ToString(buf[:])
				keyword = strings.TrimSpace(keyword)
				if keyword == "" {
					return 0
				}
				searchResults = searchStocks(keyword)
				selectedIdx = -1
				hList, _, _ := pGetDlgItem.Call(uintptr(dlg), SEARCH_LIST)
				pSendMessageW.Call(hList, 0x0184, 0, 0) // LB_RESETCONTENT
				for _, s := range searchResults {
					itemText := fmt.Sprintf("%s - %s", s.Code, s.Name)
					pSendMessageW.Call(hList, 0x0180, 0, uintptr(unsafe.Pointer(u16(itemText)))) // LB_ADDSTRING
				}
				return 0
			}
		case 0x0002: // WM_DESTROY
			pPostQuitMessage.Call(0)
			return 0
		}
		ret, _, _ := pDefWindowProcW.Call(uintptr(dlg), uintptr(msg), wParam, lParam)
		return ret
	})
	wc.HInstance = windows.Handle(hInst)
	wc.LpszClassName = className
	wc.HbrBackground = windows.Handle(15 + 1)
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	// 居中计算
	var prc RECT
	pGetWindowRect.Call(uintptr(parent), uintptr(unsafe.Pointer(&prc)))
	dx := (prc.Right - prc.Left - dlgW) / 2
	dy := (prc.Bottom - prc.Top - dlgH) / 2

	dlgRet, _, _ := pCreateWindowExW.Call(
		0x00010000,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("添加股票"))),
		0x90C80000,
		uintptr(prc.Left+dx), uintptr(prc.Top+dy), dlgW, dlgH,
		uintptr(parent), 0, hInst, 0)
	dlg := dlgRet

	// 提示文字
	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))),
		uintptr(unsafe.Pointer(u16("输入股票代码或名称搜索:"))),
		0x50000000, 10, 10, 200, 20, dlg, 0, hInst, 0)

	// 搜索输入框
	editHwnd, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("EDIT"))),
		0,
		0x50810000, // WS_CHILD|WS_VISIBLE|WS_BORDER|ES_AUTOHSCROLL
		10, 35, 280, 24, dlg, uintptr(SEARCH_EDIT), hInst, 0)

	// 搜索按钮
	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))),
		uintptr(unsafe.Pointer(u16("搜索"))),
		0x50010000, 300, 35, 80, 24, dlg, uintptr(SEARCH_BTN_SEARCH), hInst, 0)

	// 结果列表框
	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("LISTBOX"))),
		0,
		0x50810001, // WS_CHILD|WS_VISIBLE|WS_BORDER|WS_VSCROLL|LBS_NOTIFY
		10, 65, 370, 200, dlg, uintptr(SEARCH_LIST), hInst, 0)

	// 添加按钮
	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))),
		uintptr(unsafe.Pointer(u16("添加"))),
		0x50010000, 120, 280, 80, 30, dlg, uintptr(SEARCH_BTN_ADD), hInst, 0)

	// 取消按钮
	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))),
		uintptr(unsafe.Pointer(u16("取消"))),
		0x50010000, 220, 280, 80, 30, dlg, uintptr(SEARCH_BTN_CANCEL), hInst, 0)

	// 设置焦点到搜索框
	pSetFocus.Call(editHwnd)

	pShowWindow.Call(dlg, SW_SHOW)
	pUpdateWindow.Call(dlg)

	// 消息循环
	var msg MSG
	for {
		ret, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	select {
	case v := <-resultCh:
		return v
	default:
		return ""
	}
}

// addStock 添加股票到配置
func addStock(code string) bool {
	if code == "" {
		return false
	}
	configMu.RLock()
	stocks := config.Stocks
	configMu.RUnlock()

	// 检查是否已存在
	for _, s := range stocks {
		if s.Code == code {
			return false // 已存在
		}
	}

	// 获取股票名称（通过搜索结果或使用代码作为名称）
	name := code
	// 尝试从搜索结果获取名称
	searchResults := searchStocks(code)
	for _, r := range searchResults {
		if r.Code == code {
			name = r.Name
			break
		}
	}

	// 添加到配置
	configMu.Lock()
	config.Stocks = append(config.Stocks, StockItem{Code: code, Name: name})
	configMu.Unlock()

	// 重新计算窗口大小
	configMu.RLock()
	w, h := calcSize(len(config.Stocks), config.FontSize)
	configMu.RUnlock()
	configMu.Lock()
	config.Width = w
	config.Height = h
	configMu.Unlock()

	pSetWindowPos.Call(uintptr(hwnd), 0, 0, 0, uintptr(w), uintptr(h), SWP_NOMOVE|SWP_NOZORDER|SWP_SHOWWINDOW)
	saveConfig()
	return true
}

func showMenu() {
	configMu.RLock()
	topMost := config.TopMost
	colorMode := config.ColorMode
	clickThrough := config.ClickThrough
	configMu.RUnlock()
	menu, _, _ := pCreatePopupMenu.Call()
	topText := "\u7f6e\u9876: \u5173"
	if topMost {
		topText = "\u7f6e\u9876: \u5f00"
	}
	pAppendMenuW.Call(menu, MF_STRING, MENU_TOPMOST, uintptr(unsafe.Pointer(u16(topText))))
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	// \u9f20\u6807\u7a7f\u900f\u6a21\u5f0f\u5f00\u5173
	clickThroughText := "\u9f20\u6807\u7a7f\u900f: \u5173"
	if clickThrough {
		clickThroughText = "\u9f20\u6807\u7a7f\u900f: \u5f00"
	}
	pAppendMenuW.Call(menu, MF_STRING, MENU_CLICKTHROUGH, uintptr(unsafe.Pointer(u16(clickThroughText))))
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	pAppendMenuW.Call(menu, MF_STRING, MENU_OPACITY_SET, uintptr(unsafe.Pointer(u16("\u900f\u660e\u5ea6..."))))
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	pAppendMenuW.Call(menu, MF_STRING, MENU_SCALE_UP, uintptr(unsafe.Pointer(u16("\u653e\u5927"))))
	pAppendMenuW.Call(menu, MF_STRING, MENU_SCALE_DOWN, uintptr(unsafe.Pointer(u16("\u7f29\u5c0f"))))
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	colorText := "\u6da8\u8dcc\u989c\u8272: \u6da8\u7ea2\u8dcc\u7eff"
	if colorMode == "green_up" {
		colorText = "\u6da8\u8dcc\u989c\u8272: \u6da8\u7eff\u8dcc\u7ea2"
	}
	pAppendMenuW.Call(menu, MF_STRING, MENU_COLOR_MODE, uintptr(unsafe.Pointer(u16(colorText))))
	pAppendMenuW.Call(menu, MF_STRING, MENU_FONT_SIZE, uintptr(unsafe.Pointer(u16("\u5b57\u4f53\u5927\u5c0f..."))))
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	pAppendMenuW.Call(menu, MF_STRING, MENU_REFRESH, uintptr(unsafe.Pointer(u16("\u5237\u65b0"))))
	pAppendMenuW.Call(menu, MF_STRING, MENU_SETTINGS, uintptr(unsafe.Pointer(u16("\u7f16\u8f91\u80a1\u7968..."))))
	pAppendMenuW.Call(menu, MF_STRING, MENU_ADD_STOCK, uintptr(unsafe.Pointer(u16("\u6dfb\u52a0\u80a1\u7968..."))))
	pAppendMenuW.Call(menu, MF_STRING, MENU_COPY_CLIPBOARD, uintptr(unsafe.Pointer(u16("\u590d\u5236\u884c\u60c5\u5230\u526a\u8d34\u677f"))))
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	// \u663e\u793a\u5168\u5c40\u5feb\u6377\u952e\u63d0\u793a
	hotkeyStr := "Ctrl+Shift+H"
	if config.HotkeyToggle != "" {
		hotkeyStr = config.HotkeyToggle
	}
	hotkeyLabel := fmt.Sprintf("\u5feb\u6377\u952e: %s (\u663e\u793a/\u9690\u85cf)", hotkeyStr)
	pAppendMenuW.Call(menu, 0x00000003, 0, uintptr(unsafe.Pointer(u16(hotkeyLabel)))) // MF_GRAYED|MF_STRING
	// \u663e\u793a\u7a7f\u900f\u5feb\u6377\u952e\u63d0\u793a
	passthroughStr := "Ctrl+Shift+T"
	if config.HotkeyPassthrough != "" {
		passthroughStr = config.HotkeyPassthrough
	}
	passthroughLabel := fmt.Sprintf("\u5feb\u6377\u952e: %s (\u7a7f\u900f\u5207\u6362)", passthroughStr)
	pAppendMenuW.Call(menu, 0x00000003, 0, uintptr(unsafe.Pointer(u16(passthroughLabel)))) // MF_GRAYED|MF_STRING
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	// \u5f00\u673a\u81ea\u542f\u52a8\u5f00\u5173
	autoStartText := "\u5f00\u673a\u81ea\u542f\u52a8: \u5173"
	if config.AutoStart {
		autoStartText = "\u5f00\u673a\u81ea\u542f\u52a8: \u5f00"
	}
	pAppendMenuW.Call(menu, MF_STRING, MENU_AUTO_START, uintptr(unsafe.Pointer(u16(autoStartText))))
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	pAppendMenuW.Call(menu, MF_STRING, MENU_TRAY_SHOW, uintptr(unsafe.Pointer(u16("\u6700\u5c0f\u5316\u5230\u6258\u76d8"))))
	pAppendMenuW.Call(menu, MF_STRING, MENU_ABOUT, uintptr(unsafe.Pointer(u16("\u5173\u4e8e"))))
	pAppendMenuW.Call(menu, MF_STRING, MENU_EXIT, uintptr(unsafe.Pointer(u16("\u9000\u51fa"))))
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(uintptr(hwnd))
	pTrackPopupMenu.Call(menu, TPM_RIGHTBUTTON|TPM_BOTTOMALIGN, uintptr(pt.X), uintptr(pt.Y), 0, uintptr(hwnd), 0)
	pDestroyMenu.Call(menu)
}

func openSettings() {
	shell32.NewProc("ShellExecuteW").Call(0,
		uintptr(unsafe.Pointer(u16("open"))),
		uintptr(unsafe.Pointer(u16("notepad.exe"))),
		uintptr(unsafe.Pointer(u16(configPath))), 0, SW_SHOW)
}

// openStockURL 根据股票代码打开对应网页
func openStockURL(code string) {
	var url string
	switch {
	case strings.HasPrefix(code, "sh") || strings.HasPrefix(code, "sz"):
		url = fmt.Sprintf("https://finance.sina.com.cn/realstock/company/%s/nc.shtml", code)
	case strings.HasPrefix(code, "hf_"):
		url = fmt.Sprintf("https://finance.sina.com.cn/futures/quotes/%s.shtml", code)
	case code == "gold_rmb":
		url = "https://finance.sina.com.cn/gold/"
	default:
		url = "https://finance.sina.com.cn"
	}
	shell32.NewProc("ShellExecuteW").Call(0,
		uintptr(unsafe.Pointer(u16("open"))),
		uintptr(unsafe.Pointer(u16(url))),
		0, 0, SW_SHOW)
}

// addTrayIcon 创建系统托盘图标
func addTrayIcon() {
	var nid NOTIFYICONDATA
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = uintptr(hwnd)
	nid.UID = 1
	nid.UFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP
	nid.UCallbackMessage = WM_TRAYICON
	hInst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	hIcon, _, _ := pLoadIconW.Call(hInst, uintptr(unsafe.Pointer(u16("APP"))))
	if hIcon == 0 {
		hIcon, _, _ = pLoadIconW.Call(0, IDI_APPLICATION)
	}
	nid.HIcon = hIcon
	copy(nid.SzTip[:], u16s("股票摸鱼看板"))
	pShellNotifyIcon.Call(NIM_ADD, uintptr(unsafe.Pointer(&nid)))
}

// removeTrayIcon 移除系统托盘图标
func removeTrayIcon() {
	var nid NOTIFYICONDATA
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = uintptr(hwnd)
	nid.UID = 1
	pShellNotifyIcon.Call(NIM_DELETE, uintptr(unsafe.Pointer(&nid)))
}

// showTrayNotification 显示系统托盘气泡通知
func showTrayNotification(title, message string, icon uint32) {
	var nid NOTIFYICONDATA
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = uintptr(hwnd)
	nid.UID = 1
	nid.UFlags = NIF_INFO
	nid.DwInfoFlags = icon
	copy(nid.SzInfoTitle[:], u16s(title))
	copy(nid.SzInfo[:], u16s(message))
	pShellNotifyIcon.Call(NIM_MODIFY, uintptr(unsafe.Pointer(&nid)))
}

// toggleWindowVisibility 切换窗口显示/隐藏
func toggleWindowVisibility() {
	if windowHidden {
		pShowWindow.Call(uintptr(hwnd), SW_SHOW)
		pSetForegroundWindow.Call(uintptr(hwnd))
		pInvalidateRect.Call(uintptr(hwnd), 0, 1)
		windowHidden = false
	} else {
		pShowWindow.Call(uintptr(hwnd), SW_HIDE)
		windowHidden = true
	}
}

// toggleClickThrough 切换鼠标穿透模式
func toggleClickThrough() {
	configMu.Lock()
	config.ClickThrough = !config.ClickThrough
	configMu.Unlock()
	updateWindowStyle()
	saveConfig()
}

// copyAllStocksToClipboard 将所有股票行情数据复制到剪贴板
func copyAllStocksToClipboard() {
	configMu.RLock()
	stocks := config.Stocks
	configMu.RUnlock()

	stockMu.RLock()
	defer stockMu.RUnlock()

	var sb strings.Builder
	for i, stock := range stocks {
		if i < len(stockData) && stockData[i].Name != "" {
			sb.WriteString(fmt.Sprintf("%s\t%s\t%.2f\t%.2f%%\n",
				stockData[i].Name, stock.Code, stockData[i].Price, stockData[i].ChangePct))
		} else {
			sb.WriteString(fmt.Sprintf("%s\t%s\t--\t--\n",
				stock.Name, stock.Code))
		}
	}

	text := sb.String()
	if text == "" {
		return
	}

	// 复制到剪贴板
	copyToClipboard(text)
}

// copyToClipboard 将文本复制到系统剪贴板
func copyToClipboard(text string) {
	// 转换为 UTF-16
	utf16Text, err := windows.UTF16FromString(text)
	if err != nil {
		return
	}
	bufSize := len(utf16Text) * 2

	// 分配全局内存
	hMem, _, _ := pGlobalAlloc.Call(GMEM_MOVEABLE, uintptr(bufSize))
	if hMem == 0 {
		return
	}

	// 锁定内存并复制数据
	pMem, _, _ := pGlobalLock.Call(hMem)
	if pMem == 0 {
		pGlobalUnlock.Call(hMem)
		return
	}
	copy((*[1 << 20]byte)(unsafe.Pointer(pMem))[:bufSize:bufSize], (*(*[1 << 20]byte)(unsafe.Pointer(&utf16Text[0])))[:bufSize:bufSize])
	pGlobalUnlock.Call(hMem)

	// 打开剪贴板
	ret, _, _ := pOpenClipboard.Call(uintptr(hwnd))
	if ret == 0 {
		return
	}
	defer pCloseClipboard.Call()

	// 清空剪贴板并设置数据
	pEmptyClipboard.Call()
	pSetClipboardData.Call(CF_UNICODETEXT, hMem)
}

// searchStocks 调用东方财富搜索API，返回匹配的股票列表
func searchStocks(keyword string) []StockSearchResult {
	if keyword == "" {
		return nil
	}
	url := fmt.Sprintf("https://searchapi.eastmoney.com/bussiness/Web/GetCMSSearchResult?type=8192&pageindex=1&pagesize=10&keyword=%s", keyword)
	reqFunc := func() (*http.Response, error) {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Referer", "https://www.eastmoney.com")
		req.Header.Set("User-Agent", "Mozilla/5.0")
		return httpClient.Do(req)
	}
	resp, err := fetchWithRetry(reqFunc, 1, 5*time.Second)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}
	// 解析JSON响应
	var result struct {
		IsSuccess bool `json:"IsSuccess"`
		Result    struct {
			Docs []struct {
				Code string `json:"Code"`
				Name string `json:"Name"`
				Type string `json:"Type"`
			} `json:"Docs"`
		} `json:"Result"`
	}
	if err := json.Unmarshal(body, &result); err != nil || !result.IsSuccess {
		return nil
	}
	var stocks []StockSearchResult
	for _, doc := range result.Result.Docs {
		// 只保留股票类型（Type=1为股票，Type=2为指数等）
		code := doc.Code
		// 东方财富返回的代码可能需要添加市场前缀
		if len(code) == 6 {
			// 判断市场：6开头为上海，其他为深圳
			if code[0] == '6' {
				code = "sh" + code
			} else {
				code = "sz" + code
			}
		}
		stocks = append(stocks, StockSearchResult{Code: code, Name: doc.Name})
	}
	return stocks
}

// showTrayMenu 显示托盘右键菜单
func showTrayMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	showText := "\u9690\u85cf\u4e3b\u7a97\u53e3" // 隐藏主窗口
	if windowHidden {
		showText = "\u663e\u793a\u4e3b\u7a97\u53e3" // 显示主窗口
	}
	pAppendMenuW.Call(menu, MF_STRING, MENU_TRAY_SHOW, uintptr(unsafe.Pointer(u16(showText))))
	pAppendMenuW.Call(menu, MF_SEPARATOR, 0, 0)
	pAppendMenuW.Call(menu, MF_STRING, MENU_TRAY_EXIT, uintptr(unsafe.Pointer(u16("\u9000\u51fa"))))
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(uintptr(hwnd))
	pTrackPopupMenu.Call(menu, TPM_RIGHTBUTTON|TPM_BOTTOMALIGN, uintptr(pt.X), uintptr(pt.Y), 0, uintptr(hwnd), 0)
	pDestroyMenu.Call(menu)
}

func wndProc(hwnd windows.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_TRAYICON:
		switch lParam {
		case WM_LBUTTONDBLCLK:
			toggleWindowVisibility()
		case WM_RBUTTONDOWN:
			showTrayMenu()
		}
		return 0
	case WM_NCCALCSIZE:
		// 让非客户区尺寸为零，消除白色边框（WS_THICKFRAME 拖拽缩放仍生效）
		return 0
	case WM_NCHITTEST:
		// 穿透模式下所有鼠标事件传递给下层窗口
		configMu.RLock()
		isClickThrough := config.ClickThrough
		configMu.RUnlock()
		if isClickThrough {
			return 4294967295 // HTTRANSPARENT (-1 as uint32)
		}
		// WM_NCCALCSIZE 清零后系统 resize 失效，手动检测边缘/角落
		var pt POINT
		pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		pScreenToClient.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&pt)))
		var rc RECT
		pGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
		edge := int32(6) // 边缘检测区域像素
		onLeft := pt.X >= 0 && pt.X < edge
		onRight := pt.X <= rc.Right && pt.X > rc.Right-edge
		onTop := pt.Y >= 0 && pt.Y < edge
		onBottom := pt.Y <= rc.Bottom && pt.Y > rc.Bottom-edge
		if onTop && onLeft {
			return HTTOPLEFT
		}
		if onTop && onRight {
			return HTTOPRIGHT
		}
		if onBottom && onLeft {
			return HTBOTTOMLEFT
		}
		if onBottom && onRight {
			return HTBOTTOMRIGHT
		}
		if onLeft {
			return HTLEFT
		}
		if onRight {
			return HTRIGHT
		}
		if onTop {
			return HTTOP
		}
		if onBottom {
			return HTBOTTOM
		}
		return 1 // HTCLIENT
	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := pBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
		pSetBkMode.Call(hdc, TRANSPARENT)
		var rc RECT
		pGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
		brush, _, _ := pCreateSolidBrush.Call(uintptr(rgb(22, 22, 38)))
		pFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), brush)
		pDeleteObject.Call(brush)
		configMu.RLock()
		colorMode := config.ColorMode
		configMu.RUnlock()
		// 使用全局缓存的字体对象
		font, fontSize := getFont()
		if font == 0 {
			pEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
			return 0
		}
		oldFont, _, _ := pSelectObject.Call(hdc, font)
		stockMu.RLock()
		stocks := make([]StockData, len(stockData))
		copy(stocks, stockData)
		fetchOK := lastFetchOK
		stockMu.RUnlock()
		lineH := int32(fontSize + 4) // 行高 = 字体 + 间距
		y := int32(10)
		// 休市提示（节假日/周末）
		if isMarketClosed() {
			pSetTextColor.Call(hdc, 0x0000CCFF) // 黄色
			drawStr(hdc, 10, y, "休市")
			y += lineH
		}
		// 网络错误提示
		if !fetchOK && len(stocks) > 0 {
			pSetTextColor.Call(hdc, 0x006666FF)
			drawStr(hdc, 10, y, "网络异常")
			y += lineH
		}
		for _, s := range stocks {
			color := uint32(0x00888888)
			sign := " "
			if s.ChangePct > 0 {
				sign = "+"
				if colorMode == "green_up" {
					color = 0x0000CC66 // 涨绿
				} else {
					color = 0x006666FF // 涨红
				}
			} else if s.ChangePct < 0 {
				if colorMode == "green_up" {
					color = 0x006666FF // 跌红
				} else {
					color = 0x0000CC66 // 跌绿
				}
			}
			pSetTextColor.Call(hdc, uintptr(color))
			nameX := int32(10)
			priceX := int32(10 + fontSize*8)  // 名称列宽约 8 个字符
			changeX := int32(10 + fontSize*14) // 涨跌幅列
			drawStr(hdc, nameX, y, s.Name)
			drawStr(hdc, priceX, y, fmt.Sprintf("%.3f", s.Price))
			drawStr(hdc, changeX, y, fmt.Sprintf("%s%.2f%%", sign, s.ChangePct))
			y += lineH
		}
		pSetTextColor.Call(hdc, 0x00555555)
		drawStr(hdc, 10, y+6, time.Now().Format("15:04:05"))
		// 恢复旧字体，不删除全局缓存的字体
		if oldFont != 0 {
			pSelectObject.Call(hdc, oldFont)
		}
		pEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
		return 0
	case WM_REFRESH_DONE:
		pInvalidateRect.Call(uintptr(hwnd), 0, 1)
		return 0
	case WM_LBUTTONDBLCLK:
		// 双击行情行打开对应网页
		yPos := int32(lParam >> 16) // 高16位是 y 坐标
		stockMu.RLock()
		n := len(stockData)
		fetchOK := lastFetchOK
		stockMu.RUnlock()
		configMu.RLock()
		fontSize := config.FontSize
		stocks := config.Stocks
		configMu.RUnlock()
		codes := make([]string, len(stocks))
		for i, s := range stocks {
			codes[i] = s.Code
		}
		// 起始 y=10，行高 = fontSize+4，如果网络异常则第一行是提示
		startY := int32(10)
		lineH := int32(fontSize + 4)
		if !fetchOK && n > 0 {
			startY += lineH
		}
		if n > 0 && yPos >= startY {
			row := int((yPos - startY) / lineH)
			if row >= 0 && row < len(codes) {
				go openStockURL(codes[row])
			}
		}
		return 0
	case WM_LBUTTONDOWN:
		pReleaseCapture.Call()
		pSendMessageW.Call(uintptr(hwnd), WM_NCLBUTTONDOWN, HTCAPTION, 0)
		return 0
	case WM_RBUTTONDOWN:
		showMenu()
		return 0
	case WM_COMMAND:
		switch uint32(wParam) & 0xFFFF {
		case MENU_EXIT, MENU_TRAY_EXIT:
			pDestroyWindow.Call(uintptr(hwnd))
		case MENU_TOPMOST:
			configMu.Lock()
			config.TopMost = !config.TopMost
			configMu.Unlock()
			updateWindowStyle()
			saveConfig()
		case MENU_OPACITY_SET:
			val := inputOpacity(hwnd)
			if val >= 0 {
				configMu.Lock()
				config.Opacity = val
				configMu.Unlock()
				updateWindowStyle()
				saveConfig()
			}
		case MENU_REFRESH:
			go refreshData()
		case MENU_SETTINGS:
			go openSettings()
		case MENU_SCALE_UP:
			configMu.Lock()
			config.FontSize = int(float64(config.FontSize) * 1.2)
			if config.FontSize > 48 {
				config.FontSize = 48
			}
			config.Width, config.Height = calcSize(len(config.Stocks), config.FontSize)
			w, h := config.Width, config.Height
			newFontSize := config.FontSize
			configMu.Unlock()
			initFont(newFontSize) // 重建字体
			pSetWindowPos.Call(uintptr(hwnd), 0, 0, 0, uintptr(w), uintptr(h), SWP_NOMOVE|SWP_NOZORDER|SWP_SHOWWINDOW)
			pInvalidateRect.Call(uintptr(hwnd), 0, 1)
			saveConfig()
		case MENU_SCALE_DOWN:
			configMu.Lock()
			config.FontSize = int(float64(config.FontSize) / 1.2)
			if config.FontSize < 10 {
				config.FontSize = 10
			}
			config.Width, config.Height = calcSize(len(config.Stocks), config.FontSize)
			w, h := config.Width, config.Height
			newFontSize := config.FontSize
			configMu.Unlock()
			initFont(newFontSize) // 重建字体
			pSetWindowPos.Call(uintptr(hwnd), 0, 0, 0, uintptr(w), uintptr(h), SWP_NOMOVE|SWP_NOZORDER|SWP_SHOWWINDOW)
			pInvalidateRect.Call(uintptr(hwnd), 0, 1)
			saveConfig()
		case MENU_COLOR_MODE:
			configMu.Lock()
			if config.ColorMode == "red_up" {
				config.ColorMode = "green_up"
			} else {
				config.ColorMode = "red_up"
			}
			configMu.Unlock()
			pInvalidateRect.Call(uintptr(hwnd), 0, 1)
			saveConfig()
		case MENU_FONT_SIZE:
			val := inputFontSize(hwnd)
			if val >= 0 {
				configMu.Lock()
				config.FontSize = val
				config.Width, config.Height = calcSize(len(config.Stocks), config.FontSize)
				w, h := config.Width, config.Height
				configMu.Unlock()
				initFont(val) // 重建字体
				pSetWindowPos.Call(uintptr(hwnd), 0, 0, 0, uintptr(w), uintptr(h), SWP_NOMOVE|SWP_NOZORDER|SWP_SHOWWINDOW)
				pInvalidateRect.Call(uintptr(hwnd), 0, 1)
				saveConfig()
			}
		case MENU_TRAY_SHOW:
			toggleWindowVisibility()
		case MENU_ABOUT:
			pMessageBoxW.Call(uintptr(hwnd),
				uintptr(unsafe.Pointer(u16("Stock Board v1.3\n作者: lunan\nhttps://github.com/wlunan/stock-board"))),
				uintptr(unsafe.Pointer(u16("关于"))), 0)
		case MENU_AUTO_START:
			configMu.Lock()
			config.AutoStart = !config.AutoStart
			err := setAutoStart(config.AutoStart)
			if err != nil {
				config.AutoStart = !config.AutoStart // 回滚
				configMu.Unlock()
				pMessageBoxW.Call(uintptr(hwnd),
					uintptr(unsafe.Pointer(u16("设置开机自启动失败: "+err.Error()))),
					uintptr(unsafe.Pointer(u16("错误"))), 0)
			} else {
				configMu.Unlock()
				saveConfig()
			}
		case MENU_CLICKTHROUGH:
			toggleClickThrough()
		case MENU_ADD_STOCK:
			go func() {
				code := searchStockDialog(hwnd)
				if code != "" {
					if addStock(code) {
						// 添加成功，刷新数据
						go refreshData()
					}
				}
			}()
		case MENU_COPY_CLIPBOARD:
			copyAllStocksToClipboard()
		}
		return 0
	case WM_HOTKEY:
		switch wParam {
		case HOTKEY_TOGGLE_ID:
			toggleWindowVisibility()
		case HOTKEY_PASSTHROUGH_ID:
			toggleClickThrough()
		}
		return 0
	case WM_EXITSIZEMOVE:
		// 拖拽/缩放结束，立即保存窗口位置和大小
		var rc RECT
		pGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
		configMu.Lock()
		config.PosX = int(rc.Left)
		config.PosY = int(rc.Top)
		config.Width = int(rc.Right - rc.Left)
		config.Height = int(rc.Bottom - rc.Top)
		configMu.Unlock()
		saveConfig()
		return 0
	case WM_DESTROY:
		unregisterGlobalHotkey(uintptr(hwnd))   // 注销全局快捷键
		unregisterPassthroughHotkey(uintptr(hwnd)) // 注销穿透快捷键
		releaseFont() // 释放全局字体对象
		removeTrayIcon()
		stopOnce.Do(func() { close(appDone) })
		var rc RECT
		pGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
		// 合并策略：以内存配置为基础，合并文件中可能的额外字段，再更新运行时状态
		configMu.Lock()
		config.PosX = int(rc.Left)
		config.PosY = int(rc.Top)
		config.Width = int(rc.Right - rc.Left)
		config.Height = int(rc.Bottom - rc.Top)
		// 尝试从文件读取用户可能在外部添加的新字段（如新股票）
		data, err := os.ReadFile(configPath)
		if err == nil {
			var fileCfg Config
			if json.Unmarshal(data, &fileCfg) == nil && len(fileCfg.Stocks) > 0 {
				// 如果文件中 Stocks 与内存不同，使用文件中的（用户可能在外部编辑器添加了股票）
				if len(fileCfg.Stocks) != len(config.Stocks) {
					config.Stocks = fileCfg.Stocks
				}
			}
		}
		configMu.Unlock()
		saveConfig()
		pPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := pDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return ret
}

func main() {
	runtime.LockOSThread()
	alertTriggered = make(map[string]bool)
	loadConfig()
	// 同步开机自启动状态：确保 config 与注册表一致
	configMu.RLock()
	autoStart := config.AutoStart
	configMu.RUnlock()
	registryHasAutoStart := isAutoStartEnabled()
	if autoStart && !registryHasAutoStart {
		// config 启用但注册表未注册 → 补注册
		setAutoStart(true)
	} else if !autoStart && registryHasAutoStart {
		// config 未启用但注册表有 → 清理
		setAutoStart(false)
	}
	className := u16("StockBoardV4")
	windowTitle := u16("Stock Board")
	hInst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		Style:         0x0008, // CS_DBLCLKS，启用双击消息
		LpfnWndProc:   windows.NewCallback(wndProc),
		HInstance:     windows.Handle(hInst),
		LpszClassName: className,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	configMu.RLock()
	exStyle := WS_EX_LAYERED | WS_EX_TOOLWINDOW
	if config.TopMost {
		exStyle |= WS_EX_TOPMOST
	}
 posX, posY := config.PosX, config.PosY
 winW, winH := config.Width, config.Height
 opacity := config.Opacity
	configMu.RUnlock()
	ret, _, _ := pCreateWindowExW.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windowTitle)),
		WS_POPUP|WS_VISIBLE|WS_THICKFRAME,
		uintptr(posX), uintptr(posY), uintptr(winW), uintptr(winH),
		0, 0, hInst, 0,
	)
	hwnd = windows.Handle(ret)
	pSetLayeredWindow.Call(uintptr(hwnd), 0, uintptr(opacity), LWA_ALPHA)
	pShowWindow.Call(uintptr(hwnd), SW_SHOW)
	pUpdateWindow.Call(uintptr(hwnd))
	addTrayIcon()

	// 注册全局快捷键
	configMu.RLock()
	hotkeyStr := config.HotkeyToggle
	passthroughStr := config.HotkeyPassthrough
	configMu.RUnlock()
	if hotkeyStr == "" {
		hotkeyStr = "Ctrl+Shift+H"
	}
	if passthroughStr == "" {
		passthroughStr = "Ctrl+Shift+T"
	}
	registerGlobalHotkey(uintptr(hwnd), hotkeyStr)
	registerPassthroughHotkey(uintptr(hwnd), passthroughStr)

	// 初始化全局字体对象
	configMu.RLock()
	fontSize := config.FontSize
	configMu.RUnlock()
	initFont(fontSize)
	go dataWorker()
	var msg MSG
	for {
		ret, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 {
			break
		}
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
