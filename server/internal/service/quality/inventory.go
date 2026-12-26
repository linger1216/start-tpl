package quality

import (
	"context"
	"encoding/json"
	"os/exec"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
)

// InventoryItem 是从仓库自动发现的一条实际测试用例。
type InventoryItem struct {
	Id        string `json:"id"`
	Category  string `json:"category"`
	Source    string `json:"source"`
	File      string `json:"file"`
	Name      string `json:"name"`
	Title     string `json:"title"`
	RunCount  int    `json:"runCount"`
	FailCount int    `json:"failCount"`
}

var inventoryCache struct {
	sync.Mutex
	at    time.Time
	items []InventoryItem
}

// loadQualityInventory 调用 Node 发现脚本列出仓库内全部测试用例；结果缓存 60 秒。
func loadQualityInventory() ([]InventoryItem, error) {
	inventoryCache.Lock()
	defer inventoryCache.Unlock()
	if inventoryCache.items != nil && time.Since(inventoryCache.at) < time.Minute {
		return inventoryCache.items, nil
	}
	root, err := resolveQualityRoot()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "scripts/quality/discover.mjs", "--json")
	cmd.Dir = root
	output, err := cmd.Output()
	if err != nil {
		return nil, gerror.Wrapf(err, "发现测试用例失败")
	}
	items := []InventoryItem{}
	if err = json.Unmarshal(output, &items); err != nil {
		return nil, gerror.Wrapf(err, "解析测试用例清单失败")
	}
	if items == nil {
		items = []InventoryItem{}
	}
	inventoryCache.items = items
	inventoryCache.at = time.Now()
	return items, nil
}
