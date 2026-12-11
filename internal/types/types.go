package types

import (
	"cartero/internal/components"
	"cartero/internal/config"
	"cartero/internal/storage"
	strutils "cartero/internal/utils/string"
	"context"
	"log/slog"
	"net/url"
	"sync"
	"time"
)

const scoreKey = "_score"

type Item struct {
	ID              string
	Title           string
	URL             *url.URL
	Content         any
	Metadata        map[string]any
	Source          string
	Route           string
	TextContent     *Article
	MatchedKeywords string
	Timestamp       time.Time
	Embedding       []float32 `json:"-"`
	EmbeddingModel  string
	mu              sync.RWMutex
}

type Article struct {
	Text        string
	Image       string
	Description string
}

func (i *Item) GetID() string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.ID
}

func (i *Item) GetSource() string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return strutils.Readable(i.Source)
}

func (i *Item) GetContent() any {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.Content
}

func (i *Item) GetTimestamp() time.Time {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.Timestamp
}

func (i *Item) GetArticle() *Article {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.TextContent
}

func (i *Item) ModifyContent(content any) {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.Content = content
}

func (i *Item) AddMetadata(key string, value any) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.Metadata == nil {
		i.Metadata = make(map[string]any)
	}
	i.Metadata[key] = value
}

func (i *Item) SetArticle(article *Article) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.TextContent = article
}

func (i *Item) GetTitle() string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.Title
}

func (i *Item) SetTitle(title string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Title = title
}

func (i *Item) GetURL() *url.URL {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.URL
}

func (i *Item) SetURL(u *url.URL) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.URL = u
}

func (i *Item) GetMatchedKeywords() string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.MatchedKeywords
}

func (i *Item) SetMatchedKeywords(keywords string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.MatchedKeywords = keywords
}

func (i *Item) metaString(key string) string {
	if i.Metadata == nil {
		return ""
	}
	if v, ok := i.Metadata[key].(string); ok {
		return v
	}
	return ""
}

func (i *Item) GetLink() *url.URL {
	i.mu.RLock()
	defer i.mu.RUnlock()

	if i.URL != nil {
		return i.URL
	}
	if l, err := url.Parse(i.metaString("link")); err == nil {
		return l
	}
	return &url.URL{}
}

func (i *Item) GetDescription() string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.metaString("description")
}

func (i *Item) GetFeedContent() string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	if i.TextContent != nil && i.TextContent.Text != "" {
		return i.TextContent.Text
	}
	return i.metaString("summary")
}

func (i *Item) GetAuthor() string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.metaString("author")
}

func (i *Item) GetImageURL() string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	if i.TextContent != nil {
		return i.TextContent.Image
	}
	return ""
}

func (i *Item) GetCommentsURL() string {
	i.mu.RLock()
	defer i.mu.RUnlock()

	return i.metaString("comments")
}

func (i *Item) SetEmbedding(model string, v []float32) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.EmbeddingModel = model
	i.Embedding = v
}

func (i *Item) GetEmbedding() (string, []float32) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.EmbeddingModel, i.Embedding
}

func (i *Item) SetScore(s float64) {
	i.AddMetadata(scoreKey, s)
}

func (i *Item) GetScore() float64 {
	if v, ok := i.Metadata[scoreKey].(float64); ok {
		return v
	}
	return 0
}

type PublishResult struct {
	Success  bool
	Error    error
	Metadata map[string]any
}

type Source interface {
	Name() string
	Initialize(ctx context.Context) error
	Fetch(ctx context.Context, state StateAccessor) ([]*Item, error)
	Shutdown(ctx context.Context) error
}

type Target interface {
	Name() string
	Initialize(ctx context.Context) error
	Publish(ctx context.Context, item *Item) (*PublishResult, error)
	Shutdown(ctx context.Context) error
}

type Queue interface {
	Close() error
}

type Blocklist interface {
	Blocked(ctx context.Context, u *url.URL) bool
}

type Rejected interface {
	Add(ctx context.Context, id string) error
	Has(ctx context.Context, id string) (bool, error)
}

type StateAccessor interface {
	GetConfig() *config.Config
	GetStorage() storage.StorageInterface
	GetRegistry() *components.Registry
	GetLogger() *slog.Logger
	GetPipeline() any
	GetQueue() Queue
	GetBlocklist() Blocklist
	GetRejected() Rejected
}
