// Package storage 封装 MinIO:预签名、对象元信息与删除。
package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/minio/minio-go/v7/pkg/lifecycle"
)

const (
	defaultPutExpiry = 10 * time.Minute
	defaultGetExpiry = 5 * time.Minute
)

// Config 是 MinIO 连接与桶配置。
type Config struct {
	Endpoint      string
	Port          int
	UseSSL        bool
	AccessKey     string
	SecretKey     string
	BucketPublic  string
	BucketPrivate string
	PublicURL     string
}

// FromEnv 读取 MINIO_* 环境变量。
func FromEnv() (Config, error) {
	endpoint := strings.TrimSpace(os.Getenv("MINIO_ENDPOINT"))
	accessKey := strings.TrimSpace(os.Getenv("MINIO_ACCESS_KEY"))
	secretKey := os.Getenv("MINIO_SECRET_KEY")
	if endpoint == "" || accessKey == "" || secretKey == "" {
		return Config{}, errors.New("缺 MinIO 配置:请填写 MINIO_ENDPOINT / MINIO_ACCESS_KEY / MINIO_SECRET_KEY")
	}
	port := 9000
	if raw := strings.TrimSpace(os.Getenv("MINIO_PORT")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 || n > 65535 {
			return Config{}, fmt.Errorf("MINIO_PORT 无效: %q", raw)
		}
		port = n
	}
	return Config{
		Endpoint:      endpoint,
		Port:          port,
		UseSSL:        strings.EqualFold(strings.TrimSpace(os.Getenv("MINIO_USE_SSL")), "true"),
		AccessKey:     accessKey,
		SecretKey:     secretKey,
		BucketPublic:  envOr("MINIO_BUCKET_PUBLIC", "app-public"),
		BucketPrivate: envOr("MINIO_BUCKET_PRIVATE", "app-private"),
		PublicURL:     strings.TrimSpace(os.Getenv("MINIO_PUBLIC_URL")),
	}, nil
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

// BucketFor 把 public/private 映射到实际桶名。
func (c Config) BucketFor(kind string) string {
	if kind == "public" {
		return c.BucketPublic
	}
	return c.BucketPrivate
}

// IsPublicBucket 判断桶是否公开。
func (c Config) IsPublicBucket(bucket string) bool {
	return bucket == c.BucketPublic
}

// PublicURLOf 返回公开桶直链;私有桶返回空串。
func (c Config) PublicURLOf(bucket, objectKey string) string {
	if !c.IsPublicBucket(bucket) {
		return ""
	}
	base := strings.TrimRight(c.PublicURL, "/")
	if base == "" {
		scheme := "http"
		if c.UseSSL {
			scheme = "https"
		}
		base = fmt.Sprintf("%s://%s:%d", scheme, c.Endpoint, c.Port)
	}
	return base + "/" + url.PathEscape(bucket) + "/" + escapeObjectKey(objectKey)
}

func escapeObjectKey(objectKey string) string {
	parts := strings.Split(strings.TrimLeft(objectKey, "/"), "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return path.Join(parts...)
}

// ObjectKey 生成 {yyyy}/{MM}/{id}.{ext};ext 为空时不带点。
func ObjectKey(ext, id string, at time.Time) string {
	clean := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(ext, ".")))
	if clean != "" {
		clean = "." + clean
	}
	return fmt.Sprintf("%04d/%02d/%s%s", at.Year(), int(at.Month()), id, clean)
}

// Client 是进程内复用的 MinIO 客户端。
type Client struct {
	cfg  Config
	mini *minio.Client
}

var (
	clientOnce sync.Once
	client     *Client
	clientErr  error
)

// Get 返回进程内单例客户端。
func Get() (*Client, error) {
	clientOnce.Do(func() {
		cfg, err := FromEnv()
		if err != nil {
			clientErr = err
			return
		}
		mini, err := minio.New(fmt.Sprintf("%s:%d", cfg.Endpoint, cfg.Port), &minio.Options{
			Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
			Secure: cfg.UseSSL,
		})
		if err != nil {
			clientErr = err
			return
		}
		client = &Client{cfg: cfg, mini: mini}
	})
	return client, clientErr
}

// Config 返回客户端配置。
func (c *Client) Config() Config { return c.cfg }

// PutObject 由服务端直接写入对象（例如解析 Excel 时提取的内嵌图片）。
func (c *Client) PutObject(ctx context.Context, bucket, objectKey string, data []byte, contentType string) error {
	_, err := c.mini.PutObject(ctx, bucket, objectKey, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

// PresignPut 签发 PUT 地址。
func (c *Client) PresignPut(ctx context.Context, bucket, objectKey string) (string, int, error) {
	u, err := c.mini.PresignedPutObject(ctx, bucket, objectKey, defaultPutExpiry)
	if err != nil {
		return "", 0, err
	}
	return u.String(), int(defaultPutExpiry.Seconds()), nil
}

// PresignGet 签发 GET 地址;downloadName 非空时带 Content-Disposition。
func (c *Client) PresignGet(ctx context.Context, bucket, objectKey string, downloadName string) (string, error) {
	var params url.Values
	if downloadName != "" {
		ascii := downloadName
		for _, r := range ascii {
			if r < 0x20 || r > 0x7e || r == '"' {
				ext := path.Ext(downloadName)
				ascii = "download" + ext
				break
			}
		}
		params = url.Values{}
		params.Set("response-content-disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, ascii, url.PathEscape(downloadName)))
	}
	u, err := c.mini.PresignedGetObject(ctx, bucket, objectKey, defaultGetExpiry, params)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// ErrObjectTooLarge 表示对象超过调用方给定的大小上限。
var ErrObjectTooLarge = errors.New("对象超过大小上限")

// GetObject 读取对象字节;maxBytes 是允许的最大字节数。
func (c *Client) GetObject(ctx context.Context, bucket, objectKey string, maxBytes int64) ([]byte, error) {
	object, err := c.mini.GetObject(ctx, bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer object.Close()
	data, err := io.ReadAll(io.LimitReader(object, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrObjectTooLarge
	}
	return data, nil
}

// Stat 读取对象元信息;对象不存在返回 nil, nil。
func (c *Client) Stat(ctx context.Context, bucket, objectKey string) (*ObjectInfo, error) {
	info, err := c.mini.StatObject(ctx, bucket, objectKey, minio.StatObjectOptions{})
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	contentType := info.Metadata.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return &ObjectInfo{Size: info.Size, ContentType: contentType, ETag: info.ETag}, nil
}

// ObjectInfo 是对象存储返回的元信息。
type ObjectInfo struct {
	Size        int64
	ContentType string
	ETag        string
}

// Remove 删除对象;对象不存在视为成功。
func (c *Client) Remove(ctx context.Context, bucket, objectKey string) error {
	err := c.mini.RemoveObject(ctx, bucket, objectKey, minio.RemoveObjectOptions{})
	if err != nil && !isNotFound(err) {
		return err
	}
	return nil
}

func isNotFound(err error) bool {
	code := minio.ToErrorResponse(err).Code
	return code == "NotFound" || code == "NoSuchKey"
}

// EnsureBuckets 幂等初始化两个桶：公开桶只读策略、私有桶 tmp/ 1 天过期。
func (c *Client) EnsureBuckets(ctx context.Context) error {
	cfg := c.cfg
	for _, bucket := range []string{cfg.BucketPublic, cfg.BucketPrivate} {
		exists, err := c.mini.BucketExists(ctx, bucket)
		if err != nil {
			return err
		}
		if !exists {
			if err = c.mini.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
				return err
			}
		}
	}
	publicPolicy := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::` + cfg.BucketPublic + `/*"]}]}`
	if err := c.mini.SetBucketPolicy(ctx, cfg.BucketPublic, publicPolicy); err != nil {
		return err
	}
	config := lifecycle.NewConfiguration()
	rule := lifecycle.Rule{
		ID:     "tmp-1d",
		Status: "Enabled",
		RuleFilter: lifecycle.Filter{
			Prefix: "tmp/",
		},
		Expiration: lifecycle.Expiration{
			Days: lifecycle.ExpirationDays(1),
		},
	}
	config.Rules = []lifecycle.Rule{rule}
	return c.mini.SetBucketLifecycle(ctx, cfg.BucketPrivate, config)
}
