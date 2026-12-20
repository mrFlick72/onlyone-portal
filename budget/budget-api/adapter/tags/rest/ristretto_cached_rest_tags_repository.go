package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dgraph-io/ristretto"
	"github.com/mrflick72/budget/budget-api/domain/tags"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/cache"
	inmemory "github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/cache/in_memory"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/logging"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/middleware/security"
)

type RistrettoCachedSearchTagRepository struct {
	CacheProvider cache.CacheProvider
	Delegate      tags.SearchTagRepository
	Scope         string
	logger        *logging.Logger
}

func NewRistrettoCachedSearchTagRepository(delegate tags.SearchTagRepository, scope string) tags.SearchTagRepository {
	logger := logging.GetLoggerInstanceForComponentByType(&RistrettoCachedSearchTagRepository{})
	cache, err := ristretto.NewCache(&ristretto.Config{
		NumCounters: 1e7,     // number of keys to track frequency of (10M).
		MaxCost:     1 << 30, // maximum cost of cache (1GB).
		BufferItems: 64,      // number of keys per Get buffer.
	})
	if err != nil {
		logger.LogErrorfFor("Error while creating Ristretto cache: %s", err)
		panic(err)
	}
	return &RistrettoCachedSearchTagRepository{
		CacheProvider: &inmemory.RistrettoCacheProvider{
			Cache: cache,
		},
		Delegate: delegate,
		Scope:    scope,
		logger:   logger,
	}
}

// missRefetchInterval bounds how often GetTagBy refetches a user's catalog
// because a key was missing from the cached one: often enough that a tag
// created moments ago resolves at once, rarely enough that expenses carrying
// genuinely deleted tags can't turn every read into a tag-api call.
const missRefetchInterval = 2 * time.Second

func (repository *RistrettoCachedSearchTagRepository) GetTagBy(ctx context.Context, key string) (*tags.SearchTag, error) {
	searchTags, err := repository.GetAllTags(ctx)
	if err != nil {
		return nil, err
	}
	if searchTag, found := findTag(searchTags, key); found {
		return searchTag, nil
	}

	// The cached catalog may predate a tag created since it was fetched, so
	// refetch it once before deciding the key is gone.
	if refetched, ok := repository.refetchOnMiss(ctx); ok {
		if searchTag, found := findTag(refetched, key); found {
			return searchTag, nil
		}
	}

	// key isn't in the catalog — most likely because the tag was deleted
	// (tag-api ADR 0008). Degrade to the UNKNOWN sentinel in place rather
	// than erroring; see
	// docs/adr/0003-deleted-tag-references-resolve-to-unknown-in-place.md.
	unknown := tags.UnknownSentinel()
	return &unknown, nil
}

func findTag(searchTags []tags.SearchTag, key string) (*tags.SearchTag, bool) {
	for _, searchTag := range searchTags {
		if searchTag.Key == key {
			return &searchTag, true
		}
	}
	return nil, false
}

// refetchOnMiss fetches the user's catalog from the delegate and caches it,
// unless a miss already triggered a refetch within missRefetchInterval. A
// failed refetch is logged and reported as not ok, so the caller keeps the
// cached catalog's answer.
func (repository *RistrettoCachedSearchTagRepository) refetchOnMiss(ctx context.Context) ([]tags.SearchTag, bool) {
	user, err := security.GetCurrentUser(ctx)
	if err != nil {
		repository.logger.LogErrorfFor("Error fetching current user: %s", err)
		return nil, false
	}
	markerKey := fmt.Sprintf("search_tags_refetched_on_miss_user_%s_scope_%s", *user.UserName, repository.Scope)
	if last, found := repository.CacheProvider.GetContext(ctx, markerKey); found {
		if at, err := time.Parse(time.RFC3339Nano, last); err == nil && time.Since(at) < missRefetchInterval {
			return nil, false
		}
	}
	repository.CacheProvider.SetContext(ctx, markerKey, time.Now().Format(time.RFC3339Nano))

	cacheKey := fmt.Sprintf("search_tags_user_%s_scope_%s", *user.UserName, repository.Scope)
	searchTags, err := repository.fetchFromDelegate(ctx, cacheKey, *user.UserName)
	if err != nil {
		return nil, false
	}
	return searchTags, true
}

func (repository *RistrettoCachedSearchTagRepository) GetAllTags(ctx context.Context) ([]tags.SearchTag, error) {
	user, err := security.GetCurrentUser(ctx)
	if err != nil {
		repository.logger.LogErrorfFor("Error fetching current user: %s", err)
		return nil, err
	}

	cacheKey := fmt.Sprintf("search_tags_user_%s_scope_%s", *user.UserName, repository.Scope)

	cachedSearchTags, found := repository.getFromTheCache(ctx, cacheKey)
	if found {
		return cachedSearchTags, nil
	}

	return repository.fetchFromDelegate(ctx, cacheKey, *user.UserName)
}

func (repository *RistrettoCachedSearchTagRepository) getFromTheCache(ctx context.Context, cacheKey string) ([]tags.SearchTag, bool) {
	if cachedValue, found := repository.CacheProvider.GetContext(ctx, cacheKey); found {
		repository.logger.LogDebugfFor("Cache hit for key: %s", cacheKey)
		var searchTags []tags.SearchTag
		err := json.Unmarshal([]byte(cachedValue), &searchTags)
		if err != nil {
			repository.logger.LogErrorfFor("Error un marshalling cached value for key: %s, error: %s", cacheKey, err)
			return nil, false
		}
		return searchTags, true
	}
	repository.logger.LogDebugfFor("Cache miss for key: %s", cacheKey)
	return nil, false
}

func (repository *RistrettoCachedSearchTagRepository) fetchFromDelegate(ctx context.Context, cacheKey, userName string) ([]tags.SearchTag, error) {
	repository.logger.LogDebugfFor("Cache miss for search tags, fetching from delegate for user: %s", userName)
	searchTags, err := repository.Delegate.GetAllTags(ctx)
	repository.logger.LogDebugfFor("Fetched search tags from delegate for user: %s, number of tags: %d", userName, len(searchTags))

	if err != nil {
		repository.logger.LogErrorfFor("Error fetching search tags from delegate: %s", err)
		return nil, err
	}
	repository.setToTheCache(ctx, cacheKey, searchTags)
	return searchTags, nil
}

func (repository *RistrettoCachedSearchTagRepository) setToTheCache(ctx context.Context, cacheKey string, searchTags []tags.SearchTag) {
	jsonData, err := json.Marshal(searchTags)
	if err != nil {
		repository.logger.LogErrorfFor("Error marshalling search tags for key: %s, error: %s", cacheKey, err)
		return
	}

	repository.CacheProvider.SetContext(ctx, cacheKey, string(jsonData))
	repository.logger.LogDebugfFor("Cache set for key: %s", cacheKey)
}
