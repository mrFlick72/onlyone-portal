//go:build test

package rest

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/go-playground/assert/v2"
	"github.com/mrflick72/budget/budget-api/domain/tags"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/logging"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/middleware/security"
	"github.com/stretchr/testify/mock"
)

type CacheProviderMock struct {
	mock.Mock
}

func (m *CacheProviderMock) GetContext(ctx context.Context, key string) (string, bool) {
	args := m.Called(ctx, key)
	return args.String(0), args.Bool(1)
}

func (m *CacheProviderMock) SetContext(ctx context.Context, key string, value string) error {
	args := m.Called(ctx, key, value)
	return args.Error(0)
}

func (m *CacheProviderMock) EvictContext(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func userContextFor(userName string) context.Context {
	u := userName
	return context.WithValue(context.Background(), "user", security.User{UserName: &u})
}

func TestGetAllTagsReturnsCachedValueOnCacheHitWithoutCallingDelegate(t *testing.T) {
	ctx := userContextFor("A_USER")
	cacheKey := "search_tags_user_A_USER_scope_expense"
	cachedTags := []tags.SearchTag{{Key: "tagKey", Value: "tagValue"}}
	cachedJSON, _ := json.Marshal(cachedTags)

	cacheProviderMock := new(CacheProviderMock)
	cacheProviderMock.On("GetContext", ctx, cacheKey).Return(string(cachedJSON), true)

	delegateMock := new(tags.SearchTagRepositoryMock)

	repository := &RistrettoCachedSearchTagRepository{
		CacheProvider: cacheProviderMock,
		Delegate:      delegateMock,
		Scope:         "expense",
		logger:        logging.GetLoggerInstanceForComponentByType(&RistrettoCachedSearchTagRepository{}),
	}

	result, err := repository.GetAllTags(ctx)

	assert.Equal(t, nil, err)
	assert.Equal(t, cachedTags, result)
	cacheProviderMock.AssertExpectations(t)
	delegateMock.AssertNotCalled(t, "GetAllTags", mock.Anything)
	cacheProviderMock.AssertNotCalled(t, "Get", mock.Anything)
}

func TestGetAllTagsFetchesFromDelegateAndPopulatesCacheOnCacheMiss(t *testing.T) {
	ctx := userContextFor("A_USER")
	cacheKey := "search_tags_user_A_USER_scope_expense"
	fetchedTags := []tags.SearchTag{{Key: "tagKey", Value: "tagValue"}}
	fetchedJSON, _ := json.Marshal(fetchedTags)

	cacheProviderMock := new(CacheProviderMock)
	cacheProviderMock.On("GetContext", ctx, cacheKey).Return("", false)
	cacheProviderMock.On("SetContext", ctx, cacheKey, string(fetchedJSON)).Return(nil)

	delegateMock := new(tags.SearchTagRepositoryMock)
	delegateMock.On("GetAllTags", ctx).Return(fetchedTags, nil)

	repository := &RistrettoCachedSearchTagRepository{
		CacheProvider: cacheProviderMock,
		Delegate:      delegateMock,
		Scope:         "expense",
		logger:        logging.GetLoggerInstanceForComponentByType(&RistrettoCachedSearchTagRepository{}),
	}

	result, err := repository.GetAllTags(ctx)

	assert.Equal(t, nil, err)
	assert.Equal(t, fetchedTags, result)
	cacheProviderMock.AssertExpectations(t)
	delegateMock.AssertExpectations(t)
	cacheProviderMock.AssertNotCalled(t, "Get", mock.Anything)
	cacheProviderMock.AssertNotCalled(t, "Set", mock.Anything, mock.Anything)
}

func newCachedRepositoryForTest(cacheProvider *CacheProviderMock, delegate *tags.SearchTagRepositoryMock) *RistrettoCachedSearchTagRepository {
	return &RistrettoCachedSearchTagRepository{
		CacheProvider: cacheProvider,
		Delegate:      delegate,
		Scope:         "expense",
		logger:        logging.GetLoggerInstanceForComponentByType(&RistrettoCachedSearchTagRepository{}),
	}
}

func catalogJSON(searchTags []tags.SearchTag) string {
	data, _ := json.Marshal(searchTags)
	return string(data)
}

const (
	catalogCacheKey = "search_tags_user_A_USER_scope_expense"
	refetchCacheKey = "search_tags_refetched_on_miss_user_A_USER_scope_expense"
)

func TestGetTagByRefetchesTheCatalogWhenTheKeyIsMissingFromTheCachedOne(t *testing.T) {
	ctx := userContextFor("A_USER")
	staleCatalog := []tags.SearchTag{{Key: "other", Value: "otherValue"}}
	freshCatalog := []tags.SearchTag{{Key: "other", Value: "otherValue"}, {Key: "newTagKey", Value: "food"}}

	cacheProviderMock := new(CacheProviderMock)
	cacheProviderMock.On("GetContext", ctx, catalogCacheKey).Return(catalogJSON(staleCatalog), true)
	cacheProviderMock.On("GetContext", ctx, refetchCacheKey).Return("", false)
	cacheProviderMock.On("SetContext", ctx, catalogCacheKey, catalogJSON(freshCatalog)).Return(nil)
	cacheProviderMock.On("SetContext", ctx, refetchCacheKey, mock.Anything).Return(nil)

	delegateMock := new(tags.SearchTagRepositoryMock)
	delegateMock.On("GetAllTags", ctx).Return(freshCatalog, nil)

	result, err := newCachedRepositoryForTest(cacheProviderMock, delegateMock).GetTagBy(ctx, "newTagKey")

	assert.Equal(t, nil, err)
	assert.Equal(t, &tags.SearchTag{Key: "newTagKey", Value: "food"}, result)
	delegateMock.AssertNumberOfCalls(t, "GetAllTags", 1)
	cacheProviderMock.AssertExpectations(t)
}

func TestGetTagByReturnsUnknownSentinelWhenKeyIsMissingEvenFromTheRefetchedCatalog(t *testing.T) {
	ctx := userContextFor("A_USER")
	catalog := []tags.SearchTag{{Key: "other", Value: "otherValue"}}

	cacheProviderMock := new(CacheProviderMock)
	cacheProviderMock.On("GetContext", ctx, catalogCacheKey).Return(catalogJSON(catalog), true)
	cacheProviderMock.On("GetContext", ctx, refetchCacheKey).Return("", false)
	cacheProviderMock.On("SetContext", ctx, catalogCacheKey, catalogJSON(catalog)).Return(nil)
	cacheProviderMock.On("SetContext", ctx, refetchCacheKey, mock.Anything).Return(nil)

	delegateMock := new(tags.SearchTagRepositoryMock)
	delegateMock.On("GetAllTags", ctx).Return(catalog, nil)

	result, err := newCachedRepositoryForTest(cacheProviderMock, delegateMock).GetTagBy(ctx, "deletedTagKey")

	assert.Equal(t, nil, err)
	assert.Equal(t, &tags.SearchTag{Key: "UNKNOWN", Value: "UNKNOWN"}, result)
	delegateMock.AssertNumberOfCalls(t, "GetAllTags", 1)
}

func TestGetTagByDoesNotRefetchWhenTheCatalogWasRefetchedOnAMissMomentsAgo(t *testing.T) {
	ctx := userContextFor("A_USER")
	catalog := []tags.SearchTag{{Key: "other", Value: "otherValue"}}

	cacheProviderMock := new(CacheProviderMock)
	cacheProviderMock.On("GetContext", ctx, catalogCacheKey).Return(catalogJSON(catalog), true)
	cacheProviderMock.On("GetContext", ctx, refetchCacheKey).Return(time.Now().Format(time.RFC3339Nano), true)

	delegateMock := new(tags.SearchTagRepositoryMock)

	result, err := newCachedRepositoryForTest(cacheProviderMock, delegateMock).GetTagBy(ctx, "deletedTagKey")

	assert.Equal(t, nil, err)
	assert.Equal(t, &tags.SearchTag{Key: "UNKNOWN", Value: "UNKNOWN"}, result)
	delegateMock.AssertNotCalled(t, "GetAllTags", mock.Anything)
}

func TestGetTagByRefetchesAgainOnceThePreviousMissRefetchIsOlderThanTheInterval(t *testing.T) {
	ctx := userContextFor("A_USER")
	staleCatalog := []tags.SearchTag{{Key: "other", Value: "otherValue"}}
	freshCatalog := []tags.SearchTag{{Key: "newTagKey", Value: "food"}}

	cacheProviderMock := new(CacheProviderMock)
	cacheProviderMock.On("GetContext", ctx, catalogCacheKey).Return(catalogJSON(staleCatalog), true)
	cacheProviderMock.On("GetContext", ctx, refetchCacheKey).
		Return(time.Now().Add(-missRefetchInterval-time.Second).Format(time.RFC3339Nano), true)
	cacheProviderMock.On("SetContext", ctx, catalogCacheKey, catalogJSON(freshCatalog)).Return(nil)
	cacheProviderMock.On("SetContext", ctx, refetchCacheKey, mock.Anything).Return(nil)

	delegateMock := new(tags.SearchTagRepositoryMock)
	delegateMock.On("GetAllTags", ctx).Return(freshCatalog, nil)

	result, err := newCachedRepositoryForTest(cacheProviderMock, delegateMock).GetTagBy(ctx, "newTagKey")

	assert.Equal(t, nil, err)
	assert.Equal(t, &tags.SearchTag{Key: "newTagKey", Value: "food"}, result)
	delegateMock.AssertNumberOfCalls(t, "GetAllTags", 1)
}

func TestGetTagByFallsBackToUnknownSentinelWhenTheMissRefetchFails(t *testing.T) {
	ctx := userContextFor("A_USER")
	catalog := []tags.SearchTag{{Key: "other", Value: "otherValue"}}

	cacheProviderMock := new(CacheProviderMock)
	cacheProviderMock.On("GetContext", ctx, catalogCacheKey).Return(catalogJSON(catalog), true)
	cacheProviderMock.On("GetContext", ctx, refetchCacheKey).Return("", false)
	cacheProviderMock.On("SetContext", ctx, refetchCacheKey, mock.Anything).Return(nil)

	delegateMock := new(tags.SearchTagRepositoryMock)
	delegateMock.On("GetAllTags", ctx).Return([]tags.SearchTag(nil), errors.New("unexpected status code 503 from tag API"))

	result, err := newCachedRepositoryForTest(cacheProviderMock, delegateMock).GetTagBy(ctx, "newTagKey")

	assert.Equal(t, nil, err)
	assert.Equal(t, &tags.SearchTag{Key: "UNKNOWN", Value: "UNKNOWN"}, result)
	cacheProviderMock.AssertNotCalled(t, "SetContext", ctx, catalogCacheKey, mock.Anything)
}
