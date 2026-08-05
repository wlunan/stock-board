package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DataSource 行情数据源接口，用于多源容灾。
type DataSource interface {
	Name() string
	Fetch(codes []string) map[string]StockData
}

// SinaDataSource 新浪财经数据源（主源）。
type SinaDataSource struct{}

func (s *SinaDataSource) Name() string { return "sina" }

func (s *SinaDataSource) Fetch(codes []string) map[string]StockData {
	return fetchSinaData(codes)
}

// TencentDataSource 腾讯财经数据源（备用源）。
// API: https://qt.gtimg.cn/q={codes}
// 返回格式: v_sh000001="1~上证指数~000001~3342.005~3348.230~3346.467~...~1.23~-6.225~-0.19%~...";
// 以 ~ 分隔，关键字段索引：[1]名称 [3]现价 [4]昨收 [32]涨跌幅(带%号)
type TencentDataSource struct {
	Client *http.Client
}

func (t *TencentDataSource) Name() string { return "tencent" }

func (t *TencentDataSource) Fetch(codes []string) map[string]StockData {
	result := make(map[string]StockData)
	if len(codes) == 0 {
		return result
	}
	// 腾讯 API 用逗号分隔代码，无需特殊前缀转换（sh/sz/hf 格式直接兼容）
	url := fmt.Sprintf("https://qt.gtimg.cn/q=%s", strings.Join(codes, ","))
	reqFunc := func() (*http.Response, error) {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Referer", "https://finance.qq.com")
		req.Header.Set("User-Agent", "Mozilla/5.0")
		return t.Client.Do(req)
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
	text := decodeSinaBody(body) // 复用 GBK 解码
	re := regexp.MustCompile(`v_(\w+)="(.+)"`)
	for _, line := range strings.Split(text, "\n") {
		matches := re.FindStringSubmatch(strings.TrimSpace(line))
		if len(matches) < 3 {
			continue
		}
		code := matches[1]
		fields := strings.Split(matches[2], "~")
		if len(fields) < 33 {
			continue
		}
		name := fields[1]
		price, _ := strconv.ParseFloat(fields[3], 64)
		prevClose, _ := strconv.ParseFloat(fields[4], 64)
		changePctStr := strings.TrimSuffix(fields[32], "%")
		changePct, _ := strconv.ParseFloat(changePctStr, 64)
		change := price - prevClose
		if price == 0 || prevClose == 0 {
			continue // 无效数据，跳过
		}
		result[code] = StockData{
			Name:      name,
			Price:     price,
			Change:    change,
			ChangePct: changePct,
		}
	}
	return result
}

// fetchWithFallback 先尝试主数据源，失败后切换到备用源。
func fetchWithFallback(primary, fallback DataSource, codes []string) map[string]StockData {
	data := primary.Fetch(codes)
	if len(data) > 0 {
		return data
	}
	// 主源失败，尝试备用源
	return fallback.Fetch(codes)
}
