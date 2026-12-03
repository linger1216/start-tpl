// Package captcha 封装 go-captcha 滑动验证码:生成、一次性校验、开关读取。
package captcha

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"github.com/wenlng/go-captcha-assets/resources/imagesv2"
	"github.com/wenlng/go-captcha-assets/resources/tiles"
	"github.com/wenlng/go-captcha/v2/slide"

	"stacktpl/server/internal/dao"
)

// ParaKey 是登录验证码开关的参数名;缺省视为开启。
const ParaKey = "login.captcha_enabled"

const ttl = 3 * time.Minute

// Info 是前端渲染滑块所需的数据;目标坐标不下发。
type Info struct {
	ID          string
	Image       string
	Thumb       string
	ThumbX      int
	ThumbY      int
	ThumbWidth  int
	ThumbHeight int
}

type entry struct {
	block   *slide.Block
	expires time.Time
}

var (
	once     sync.Once
	instance slide.Captcha
	initErr  error

	mu      sync.Mutex
	entries = make(map[string]entry)
	proofs  = make(map[string]time.Time)
)

const proofTTL = 5 * time.Minute

// IsEnabled 读取 login.captcha_enabled;参数缺失或读取失败时按开启处理。
func IsEnabled(ctx context.Context) bool {
	cols := dao.SysPara.Columns()
	value, err := dao.SysPara.Ctx(ctx).
		Where(cols.ParaKey, ParaKey).
		WhereNull(cols.DeletedAt).
		Value(cols.ParaValue)
	if err != nil || value.IsNil() || value.String() == "" {
		return true
	}
	switch value.String() {
	case "false", "0":
		return false
	default:
		return true
	}
}

// GenerateChallenge 生成一张滑动验证码并缓存目标坐标,返回前端渲染数据。
func GenerateChallenge() (*Info, error) {
	capt, err := ensureEnforcer()
	if err != nil {
		return nil, err
	}
	data, err := capt.Generate()
	if err != nil {
		return nil, err
	}
	block := data.GetData()
	if block == nil {
		return nil, errEmptyData
	}
	master, err := data.GetMasterImage().ToBase64()
	if err != nil {
		return nil, err
	}
	thumb, err := data.GetTileImage().ToBase64()
	if err != nil {
		return nil, err
	}
	id, err := randomEntryID()
	if err != nil {
		return nil, err
	}

	mu.Lock()
	purgeExpiredEntries()
	entries[id] = entry{block: block, expires: time.Now().Add(ttl)}
	mu.Unlock()

	return &Info{
		ID:          id,
		Image:       master,
		Thumb:       thumb,
		ThumbX:      block.DX,
		ThumbY:      block.DY,
		ThumbWidth:  block.Width,
		ThumbHeight: block.Height,
	}, nil
}

// VerifyAndConsume 校验用户滑动终点;无论对错都消费该验证码。
func VerifyAndConsume(id string, x, y int) bool {
	mu.Lock()
	item, ok := entries[id]
	delete(entries, id)
	mu.Unlock()
	if !ok || time.Now().After(item.expires) {
		return false
	}
	return slide.Validate(x, y, item.block.X, item.block.Y, 5)
}

// VerifyAndIssueProof 校验坐标并返回一次性凭证;无论对错都消费该验证码。
func VerifyAndIssueProof(id string, x, y int) (string, bool) {
	mu.Lock()
	item, ok := entries[id]
	delete(entries, id)
	mu.Unlock()
	if !ok || time.Now().After(item.expires) {
		return "", false
	}
	if !slide.Validate(x, y, item.block.X, item.block.Y, 5) {
		return "", false
	}
	token, err := randomEntryID()
	if err != nil {
		return "", false
	}
	mu.Lock()
	now := time.Now()
	for key, expires := range proofs {
		if now.After(expires) {
			delete(proofs, key)
		}
	}
	proofs[token] = now.Add(proofTTL)
	mu.Unlock()
	return token, true
}

// ConsumeProof 消费一次性验证凭证。
func ConsumeProof(token string) bool {
	if token == "" {
		return false
	}
	mu.Lock()
	expires, ok := proofs[token]
	delete(proofs, token)
	mu.Unlock()
	return ok && time.Now().Before(expires)
}

func ensureEnforcer() (slide.Captcha, error) {
	once.Do(func() {
		builder := slide.NewBuilder()
		images, err := imagesv2.GetImages()
		if err != nil {
			initErr = err
			return
		}
		graphs, err := tiles.GetTiles()
		if err != nil {
			initErr = err
			return
		}
		newGraphs := make([]*slide.GraphImage, 0, len(graphs))
		for _, graph := range graphs {
			newGraphs = append(newGraphs, &slide.GraphImage{
				OverlayImage: graph.OverlayImage,
				MaskImage:    graph.MaskImage,
				ShadowImage:  graph.ShadowImage,
			})
		}
		builder.SetResources(slide.WithGraphImages(newGraphs), slide.WithBackgrounds(images))
		instance = builder.Make()
	})
	return instance, initErr
}

func purgeExpiredEntries() {
	now := time.Now()
	for id, item := range entries {
		if now.After(item.expires) {
			delete(entries, id)
		}
	}
}

func randomEntryID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

var errEmptyData = errors.New("验证码生成失败")
