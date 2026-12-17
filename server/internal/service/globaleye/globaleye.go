// Package globaleye 对接中国电信 DSS 视频平台:登录、通道树与 HLS 地址。
package globaleye

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	authPath        = "/videoService/accounts/authorize"
	deviceTreePath  = "/videoService/devicesManager/deviceTree"
	realMonitorPath = "/videoService/realmonitor/uri"
	clientType      = "winpc"
	requestTimeout  = 10 * time.Second
	treeCacheTTL    = 5 * time.Minute
)

var deviceTreeTypeCodes = []string{"01", "01;1;ALL", "01;0;ALL;ALL"}
var streamSubTypes = []int{1, 0}

// Config 是平台连接配置。
type Config struct {
	Base      string
	Username  string
	Password  string
	VerifyTLS bool
}

// NodeRow 是平铺树行。
type NodeRow struct {
	Id       string         `json:"id"`
	ParentId *string        `json:"parentId"`
	Name     string         `json:"name"`
	Sort     int            `json:"sort"`
	Kind     string         `json:"kind"`
	Online   *bool          `json:"online"`
	Raw      map[string]any `json:"raw"`
}

// TreeNode 是接口返回的嵌套树节点。
type TreeNode struct {
	NodeRow
	Depth    int         `json:"depth"`
	Children []*TreeNode `json:"children"`
}

// StreamResult 是取流结果。
type StreamResult struct {
	URL           string  `json:"url"`
	HTTPPlayerURL *string `json:"httpPlayerUrl"`
}

type apiResult struct {
	Result int
	Msg    string
	Data   any
}

type authError struct{ message string }

func (e *authError) Error() string { return e.message }

// ErrUnknownAccount 表示请求的全球眼账户不在 GLOBALEYE_ACCOUNTS 配置中。
var ErrUnknownAccount = errors.New("未知的全球眼账户")

var (
	clientMu sync.Mutex
	clients  map[string]*Client
	accounts []string
)

// Client 是平台客户端(进程内单例)。
type Client struct {
	cfg        Config
	http       *http.Client
	mu         sync.Mutex
	token      string
	treeLoadMu sync.Mutex
	treeAt     time.Time
	tree       []NodeRow
}

// New 用显式配置创建客户端。
func New(cfg Config) *Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: !cfg.VerifyTLS}, //nolint:gosec // 平台常为自签证书,默认沿用旧行为
	}
	return &Client{cfg: cfg, http: &http.Client{Timeout: requestTimeout, Transport: transport}}
}

// Accounts 返回配置中的全球眼账户用户名,顺序与 GLOBALEYE_ACCOUNTS 一致。
func Accounts() ([]string, error) {
	clientMu.Lock()
	defer clientMu.Unlock()
	if err := loadClients(); err != nil {
		return nil, err
	}
	return append([]string(nil), accounts...), nil
}

// Get 返回指定账户的进程内客户端;account 为空时取第一个账户。
func Get(account string) (*Client, error) {
	clientMu.Lock()
	defer clientMu.Unlock()
	if err := loadClients(); err != nil {
		return nil, err
	}
	account = strings.TrimSpace(account)
	if account == "" {
		account = accounts[0]
	}
	item, ok := clients[account]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownAccount, account)
	}
	return item, nil
}

// loadClients 按配置创建各账户客户端;初始化失败不缓存,修正 env 后可重试。
func loadClients() error {
	if clients != nil {
		return nil
	}
	configs, err := readConfigs()
	if err != nil {
		return err
	}
	clients = make(map[string]*Client, len(configs))
	accounts = make([]string, 0, len(configs))
	for _, cfg := range configs {
		clients[cfg.Username] = New(cfg)
		accounts = append(accounts, cfg.Username)
	}
	return nil
}

func readConfigs() ([]Config, error) {
	raw := strings.TrimSpace(os.Getenv("GLOBALEYE_URL"))
	if raw == "" {
		return nil, errors.New("缺全球眼配置:请填写 GLOBALEYE_URL 与 GLOBALEYE_ACCOUNTS")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, errors.New("GLOBALEYE_URL 不是合法地址(应形如 https://host:port)")
	}
	base := u.Scheme + "://" + u.Host
	verifyTLS := strings.TrimSpace(os.Getenv("GLOBALEYE_VERIFY_TLS")) == "1"

	var pairs [][2]string
	if rawAccounts := strings.TrimSpace(os.Getenv("GLOBALEYE_ACCOUNTS")); rawAccounts != "" {
		for _, item := range strings.Split(rawAccounts, ",") {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			username, password, ok := strings.Cut(item, ":")
			username = strings.TrimSpace(username)
			if !ok || username == "" || password == "" {
				return nil, fmt.Errorf("GLOBALEYE_ACCOUNTS 项格式应为 用户名:密码,实际为 %q", item)
			}
			pairs = append(pairs, [2]string{username, password})
		}
	} else {
		username := strings.TrimSpace(os.Getenv("GLOBALEYE_USERNAME"))
		password := os.Getenv("GLOBALEYE_PASSWORD")
		if username != "" && password != "" {
			pairs = append(pairs, [2]string{username, password})
		}
	}
	if len(pairs) == 0 {
		return nil, errors.New("缺全球眼账户配置:请填写 GLOBALEYE_ACCOUNTS(用户名:密码,多个用逗号分隔) 或 GLOBALEYE_USERNAME / GLOBALEYE_PASSWORD")
	}
	seen := make(map[string]bool, len(pairs))
	configs := make([]Config, 0, len(pairs))
	for _, pair := range pairs {
		if seen[pair[0]] {
			return nil, fmt.Errorf("GLOBALEYE_ACCOUNTS 用户名重复: %s", pair[0])
		}
		seen[pair[0]] = true
		configs = append(configs, Config{
			Base: base, Username: pair[0], Password: pair[1], VerifyTLS: verifyTLS,
		})
	}
	return configs, nil
}

// Signature 计算平台登录签名(五次 MD5)。
func Signature(username, password, realm, randomKey string) string {
	signature := md5Hex(password)
	signature = md5Hex(username + signature)
	signature = md5Hex(signature)
	signature = md5Hex(username + ":" + realm + ":" + signature)
	return md5Hex(signature + ":" + randomKey)
}

func md5Hex(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

// Tree 返回通道树;refresh 绕过缓存并重新登录。
func (c *Client) Tree(ctx context.Context, refresh bool) ([]*TreeNode, error) {
	// 同一进程只允许一次树重建;refresh 与普通请求共享这把锁,但都会再看一次缓存。
	c.treeLoadMu.Lock()
	defer c.treeLoadMu.Unlock()
	c.mu.Lock()
	if refresh {
		c.token = ""
	}
	if !refresh && c.tree != nil && time.Since(c.treeAt) < treeCacheTTL {
		rows := c.tree
		c.mu.Unlock()
		return buildTree(rows), nil
	}
	c.mu.Unlock()

	rows, err := c.collectRows(ctx)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.tree = rows
	c.treeAt = time.Now()
	c.mu.Unlock()
	return buildTree(rows), nil
}

// StreamURL 返回通道 HLS 地址;scheme 为空时默认 HLS_HTTPS。
func (c *Client) StreamURL(ctx context.Context, channelID, scheme string) (*StreamResult, error) {
	if strings.TrimSpace(channelID) == "" {
		return nil, errors.New("缺少通道 ID")
	}
	if scheme == "" {
		scheme = "HLS_HTTPS"
	}
	if scheme != "HLS" && scheme != "HLS_HTTPS" {
		return nil, fmt.Errorf("不支持的取流协议: %s", scheme)
	}
	var streamURL string
	err := c.withAuth(ctx, func(token string) error {
		for _, subType := range streamSubTypes {
			for attempt := 0; attempt < 2; attempt++ {
				result, err := c.request(ctx, http.MethodGet, realMonitorPath, map[string]string{
					"channelId": channelID,
					"subType":   fmt.Sprintf("%d", subType),
					"scheme":    scheme,
				}, map[string]string{"X-Subject-Token": token}, nil)
				if err != nil {
					return err
				}
				streamURL = firstString(asRecord(result.Data)["url"])
				if streamURL != "" {
					return nil
				}
				time.Sleep(250 * time.Millisecond)
			}
		}
		return errors.New("平台暂未返回播放地址(通道可能正被占用或该码流不可用),请稍后重试")
	})
	if err != nil {
		return nil, err
	}
	var playerURL *string
	if value := strings.TrimSpace(os.Getenv("GLOBALEYE_HTTP_PLAYER_URL")); value != "" {
		playerURL = &value
	}
	return &StreamResult{URL: streamURL, HTTPPlayerURL: playerURL}, nil
}

func (c *Client) collectRows(ctx context.Context) ([]NodeRow, error) {
	var tree struct {
		orgs     []map[string]any
		devices  []map[string]any
		channels []map[string]any
	}
	err := c.withAuth(ctx, func(token string) error {
		seenOrg := map[string]bool{"": true}
		seenDevice := map[string]bool{}
		seenChannel := map[string]bool{}
		queue := []string{""}
		for len(queue) > 0 {
			orgID := queue[0]
			queue = queue[1:]
			for _, typeCode := range deviceTreeTypeCodes {
				items, err := c.deviceTreeItems(ctx, token, orgID, typeCode)
				if err != nil {
					return err
				}
				for _, item := range items {
					switch intValue(item["nodeType"]) {
					case 1:
						id := firstString(item["id"])
						if id != "" && !seenOrg[id] {
							seenOrg[id] = true
							tree.orgs = append(tree.orgs, item)
							queue = append(queue, id)
						}
					case 2:
						key := firstString(item["deviceCode"], item["id"])
						if key != "" && !seenDevice[key] {
							seenDevice[key] = true
							tree.devices = append(tree.devices, item)
						}
					case 3:
						key := firstString(item["channelId"], item["id"])
						if key != "" && !seenChannel[key] {
							seenChannel[key] = true
							tree.channels = append(tree.channels, item)
						}
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return toRows(tree.orgs, tree.devices, tree.channels), nil
}

func (c *Client) deviceTreeItems(ctx context.Context, token, nodeID, typeCode string) ([]map[string]any, error) {
	const pageSize = 1000
	var items []map[string]any
	for page := 1; ; page++ {
		result, err := c.request(ctx, http.MethodGet, deviceTreePath, map[string]string{
			"id": nodeID, "nodeType": "1", "typeCode": typeCode,
			"page": fmt.Sprintf("%d", page), "pageSize": fmt.Sprintf("%d", pageSize),
		}, map[string]string{"X-Subject-Token": token}, nil)
		if err != nil {
			return nil, err
		}
		results, _ := asRecord(result.Data)["results"].([]any)
		for _, item := range results {
			if record := asRecord(item); record != nil {
				items = append(items, record)
			}
		}
		if len(results) < pageSize {
			return items, nil
		}
	}
}

func (c *Client) withAuth(ctx context.Context, run func(token string) error) error {
	token, err := c.getToken(ctx)
	if err != nil {
		return err
	}
	err = run(token)
	var authErr *authError
	if errors.As(err, &authErr) {
		c.mu.Lock()
		c.token = ""
		c.mu.Unlock()
		if token, err = c.getToken(ctx); err != nil {
			return err
		}
		return run(token)
	}
	return err
}

func (c *Client) getToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	if c.token != "" {
		token := c.token
		c.mu.Unlock()
		return token, nil
	}
	c.mu.Unlock()
	token, err := c.authorize(ctx)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	c.token = token
	c.mu.Unlock()
	return token, nil
}

func (c *Client) authorize(ctx context.Context) (string, error) {
	first, err := c.request(ctx, http.MethodPost, authPath, nil, nil, map[string]any{
		"userName": c.cfg.Username, "clientType": clientType, "ipAddress": "127.0.0.1",
	})
	if err != nil {
		return "", err
	}
	data := asRecord(first.Data)
	realm := firstString(data["realm"])
	if realm == "" {
		return "", errors.New("全球眼登录失败(第一步)")
	}
	randomKey := firstString(data["randomKey"])
	second, err := c.request(ctx, http.MethodPost, authPath, nil, nil, map[string]any{
		"userName": c.cfg.Username, "signature": Signature(c.cfg.Username, c.cfg.Password, realm, randomKey),
		"randomKey": randomKey, "encryptType": data["encryptType"], "clientType": clientType, "ipAddress": "127.0.0.1",
	})
	if err != nil {
		return "", err
	}
	token := firstString(asRecord(second.Data)["token"])
	if token == "" {
		return "", errors.New("全球眼登录未返回 token")
	}
	return token, nil
}

func (c *Client) request(
	ctx context.Context,
	method, path string,
	params, headers map[string]string,
	body any,
) (*apiResult, error) {
	raw, err := c.rawRequest(ctx, method, path, params, headers, body)
	if err != nil {
		return nil, err
	}
	return interpret(raw)
}

func (c *Client) rawRequest(
	ctx context.Context,
	method, path string,
	params, headers map[string]string,
	body any,
) ([]byte, error) {
	target := c.cfg.Base + path
	if len(params) > 0 {
		values := url.Values{}
		for key, value := range params {
			values.Set(key, value)
		}
		target += "?" + values.Encode()
	}
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, err
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json;charset=UTF-8")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, err
	}
	return data, nil
}

func interpret(raw []byte) (*apiResult, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return &apiResult{}, nil
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("全球眼接口返回非 JSON:%s", truncate(string(raw), 200))
	}
	result := &apiResult{}
	if value, ok := payload["result"]; ok {
		_ = json.Unmarshal(value, &result.Result)
		if msg, ok := payload["msg"]; ok {
			_ = json.Unmarshal(msg, &result.Msg)
		}
		if data, ok := payload["data"]; ok {
			result.Data = decodeAny(data)
		}
	} else {
		result.Data = decodeAny(raw)
	}
	data := asRecord(result.Data)
	if code := intValue(data["code"]); code >= 400 {
		message := firstString(data["message"])
		if message == "" {
			message = fmt.Sprintf("全球眼接口返回 code=%d", code)
		}
		if code == 401 {
			return nil, &authError{message: message}
		}
		return nil, errors.New(message)
	}
	if result.Result != 0 {
		if result.Msg == "" {
			result.Msg = fmt.Sprintf("全球眼接口返回 result=%d", result.Result)
		}
		return nil, errors.New(result.Msg)
	}
	return result, nil
}

func decodeAny(raw json.RawMessage) any {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil
	}
	return value
}

func asRecord(value any) map[string]any {
	switch typed := value.(type) {
	case nil:
		return map[string]any{}
	case map[string]any:
		return typed
	case string:
		var parsed any
		if json.Unmarshal([]byte(typed), &parsed) == nil {
			return asRecord(parsed)
		}
	case float64:
		return map[string]any{"value": typed}
	}
	return map[string]any{}
}

func toRows(orgs, devices, channels []map[string]any) []NodeRow {
	rows := make([]NodeRow, 0, len(orgs)+len(devices)+len(channels))
	orgIDs := map[string]bool{}
	for _, org := range orgs {
		orgIDs[firstString(org["id"])] = true
	}
	sortIndex := 0
	for _, org := range orgs {
		id := firstString(org["id"])
		if id == "" {
			continue
		}
		var parent *string
		if value := firstString(org["parentId"]); value != "" && orgIDs[value] {
			parent = &value
		}
		name := firstString(org["name"], org["orgName"], id)
		rows = append(rows, NodeRow{Id: id, ParentId: parent, Name: name, Sort: sortIndex, Kind: "org", Raw: org})
		sortIndex++
	}
	for _, device := range devices {
		id := firstString(device["deviceCode"], device["id"])
		if id == "" {
			continue
		}
		parent := stringPtr(firstString(device["parentId"], device["orgCode"], device["orgId"]))
		name := firstString(device["name"], device["deviceName"], id)
		rows = append(rows, NodeRow{Id: id, ParentId: parent, Name: name, Sort: sortIndex, Kind: "device", Raw: device})
		sortIndex++
	}
	for _, channel := range channels {
		id := firstString(channel["channelId"], channel["id"])
		if id == "" {
			continue
		}
		parent := stringPtr(firstString(channel["deviceId"], channel["deviceCode"], channel["orgCode"], channel["parentId"]))
		name := firstString(channel["channelName"], channel["name"], id)
		online := (*bool)(nil)
		if value, ok := channel["isOnline"]; ok && value != nil {
			flag := onlineValue(value)
			online = &flag
		}
		rows = append(rows, NodeRow{
			Id: id, ParentId: parent, Name: name, Sort: sortIndex, Kind: "channel", Online: online, Raw: channel,
		})
		sortIndex++
	}
	return rows
}

func buildTree(rows []NodeRow) []*TreeNode {
	byID := make(map[string]*TreeNode, len(rows))
	order := make([]*TreeNode, 0, len(rows))
	for _, row := range rows {
		node := &TreeNode{NodeRow: row, Children: []*TreeNode{}}
		byID[row.Id] = node
		order = append(order, node)
	}
	sort.SliceStable(order, func(i, j int) bool {
		if order[i].Sort != order[j].Sort {
			return order[i].Sort < order[j].Sort
		}
		return order[i].Name < order[j].Name
	})
	roots := make([]*TreeNode, 0)
	for _, node := range order {
		if node.ParentId != nil {
			if parent := byID[*node.ParentId]; parent != nil {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		roots = append(roots, node)
	}
	var setDepth func(nodes []*TreeNode, depth int)
	setDepth = func(nodes []*TreeNode, depth int) {
		for _, node := range nodes {
			node.Depth = depth
			sort.SliceStable(node.Children, func(i, j int) bool {
				return node.Children[i].Sort < node.Children[j].Sort
			})
			setDepth(node.Children, depth+1)
		}
	}
	setDepth(roots, 0)
	return roots
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func firstString(values ...any) string {
	for _, value := range values {
		switch typed := value.(type) {
		case string:
			if typed != "" {
				return typed
			}
		case float64:
			return fmt.Sprintf("%.0f", typed)
		case int:
			return fmt.Sprintf("%d", typed)
		case json.Number:
			return typed.String()
		}
	}
	return ""
}

func intValue(value any) int {
	switch typed := value.(type) {
	case float64:
		return int(typed)
	case int:
		return typed
	case string:
		var out int
		_, _ = fmt.Sscanf(typed, "%d", &out)
		return out
	default:
		return 0
	}
}

func onlineValue(value any) bool {
	switch typed := value.(type) {
	case string:
		return typed == "1" || strings.EqualFold(typed, "true")
	case bool:
		return typed
	case float64:
		return typed != 0
	default:
		return false
	}
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}
