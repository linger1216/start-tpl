// Package databureau 对接数据局视频网关:点位列表与实时预览地址。
package databureau

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	defaultPreviewURL  = "https://mhcgmh.shmh.gov.cn/gpu/sip-server-service/api/v1/monitor/preview_url"
	defaultPlayBaseURL = "https://mhcgmh.shmh.gov.cn/gpu/spgxpt-service"
	requestTimeout     = 10 * time.Second
)

// ErrUnknownResource 表示请求的点位不在 DATA_BUREAU_RESOURCES 配置中。
var ErrUnknownResource = errors.New("未知的数据局点位")

// Resource 是数据局视频点位。
type Resource struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type config struct {
	previewURL  string
	playBaseURL string
	resources   []Resource
	resourceIds map[string]bool
}

// Resources 解析 DATA_BUREAU_RESOURCES(名称:编号,多个用逗号分隔),顺序与配置一致。
func Resources() ([]Resource, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	return append([]Resource(nil), cfg.resources...), nil
}

// PreviewURL 调用数据局网关取实时预览地址,并拼接网关播放前缀。
func PreviewURL(ctx context.Context, resourceID string) (string, error) {
	cfg, err := loadConfig()
	if err != nil {
		return "", err
	}
	resourceID = strings.TrimSpace(resourceID)
	if !cfg.resourceIds[resourceID] {
		return "", fmt.Errorf("%w: %s", ErrUnknownResource, resourceID)
	}
	body, err := json.Marshal(map[string][]string{"resourceIds": {resourceID}})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.previewURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: requestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求数据局取流接口失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("读取数据局取流响应失败: %w", err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("数据局取流接口 HTTP %d", resp.StatusCode)
	}
	var result struct {
		Code  int               `json:"code"`
		Msg   string            `json:"msg"`
		Datas map[string]string `json:"datas"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return "", fmt.Errorf("数据局取流接口返回非 JSON: %s", strings.TrimSpace(string(raw)))
	}
	if result.Code != 0 {
		msg := strings.TrimSpace(result.Msg)
		if msg == "" {
			msg = fmt.Sprintf("code=%d", result.Code)
		}
		return "", fmt.Errorf("数据局取流失败: %s", msg)
	}
	streamPath := strings.TrimSpace(result.Datas[resourceID])
	if streamPath == "" {
		return "", errors.New("数据局未返回播放地址")
	}
	if strings.HasPrefix(streamPath, "http://") || strings.HasPrefix(streamPath, "https://") {
		return streamPath, nil
	}
	return strings.TrimRight(cfg.playBaseURL, "/") + "/" + strings.TrimLeft(streamPath, "/"), nil
}

func loadConfig() (config, error) {
	previewURL := strings.TrimSpace(os.Getenv("DATA_BUREAU_PREVIEW_URL"))
	if previewURL == "" {
		previewURL = defaultPreviewURL
	}
	playBaseURL := strings.TrimSpace(os.Getenv("DATA_BUREAU_PLAY_BASE_URL"))
	if playBaseURL == "" {
		playBaseURL = defaultPlayBaseURL
	}
	for name, value := range map[string]string{
		"DATA_BUREAU_PREVIEW_URL":   previewURL,
		"DATA_BUREAU_PLAY_BASE_URL": playBaseURL,
	} {
		u, err := url.Parse(value)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return config{}, fmt.Errorf("%s 不是合法地址(应形如 https://host/path)", name)
		}
	}

	cfg := config{
		previewURL:  previewURL,
		playBaseURL: playBaseURL,
		resourceIds: map[string]bool{},
	}
	for _, item := range strings.Split(os.Getenv("DATA_BUREAU_RESOURCES"), ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		index := strings.LastIndex(item, ":")
		if index <= 0 || index == len(item)-1 {
			return config{}, fmt.Errorf("DATA_BUREAU_RESOURCES 项格式应为 名称:编号,实际为 %q", item)
		}
		name := strings.TrimSpace(item[:index])
		id := strings.TrimSpace(item[index+1:])
		if name == "" || id == "" {
			return config{}, fmt.Errorf("DATA_BUREAU_RESOURCES 项格式应为 名称:编号,实际为 %q", item)
		}
		if cfg.resourceIds[id] {
			return config{}, fmt.Errorf("DATA_BUREAU_RESOURCES 编号重复: %s", id)
		}
		cfg.resourceIds[id] = true
		cfg.resources = append(cfg.resources, Resource{Id: id, Name: name})
	}
	return cfg, nil
}
