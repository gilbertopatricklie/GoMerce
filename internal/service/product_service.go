package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"strconv"
	"time"

	"gomerce/internal/cache"
	"gomerce/internal/model"
	"gomerce/internal/repository"
)

type ProductService struct {
	repo *repository.ProductRepository
	cache *cache.RedisCache
}

type productListCache struct {
	Items []model.Product 	`json:"items"`
	Total int64				`json:"total"`
}

func NewProductService(repo *repository.ProductRepository, redisCache *cache.RedisCache) *ProductService {
	return &ProductService{
		repo: repo,
		cache: redisCache,
	}
}

func (s *ProductService) Create(ctx context.Context, product *model.Product) error {
	err := s.repo.Create(ctx, product)

	if err != nil {
		return err
	}

	if err := s.InvalidateProductListCache(ctx); err != nil {
		slog.WarnContext(ctx, "Failed to invalidate product list cache after create", "error", err)
	}

	return nil
}

//Passes method result to repository / product_repository.go
func (s *ProductService) GetAll(ctx context.Context, filter model.ProductFilter) ([]model.Product, int64, error) {
    key := productListCacheKey(filter)

    var cached productListCache

    found, err := s.cache.Get(ctx, key, &cached)

    if err != nil {
        slog.WarnContext(ctx, "Redis cache read failed","error", err)
    } else if found {
        return cached.Items, cached.Total, nil
    }

    // 2. Cache miss: take data from db
    products, total, err := s.repo.GetAll(ctx, filter)
    if err != nil {
        return nil, 0, err
    }

    // 3. store query result to db for 120 sec
    cacheData := productListCache{
        Items: products,
        Total: total,
    }

    err = s.cache.Set(ctx, key, cacheData, 120*time.Second)

    if err != nil {
        slog.WarnContext(ctx, "Redis cache write failed", "error", err)
    }

    return products, total, nil
}

//Passes method result to repository / product_repository.go
func (s *ProductService) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	return s.repo.GetByID(ctx, id)
}

//Passes method result to repository / product_repository.go
func (s *ProductService) Update(ctx context.Context, product *model.Product) error {
	err :=  s.repo.Update(ctx, product)

	if err != nil {
		return err
	}

	if err := s.InvalidateProductListCache(ctx); err != nil {
		slog.WarnContext(ctx, "Failed to invalidate product list cache after update", "error", err)
	}

	return nil
}


//Passes method result to repository / product_repository.go
func (s *ProductService) Delete(ctx context.Context, id int64) error {
	err := s.repo.Delete(ctx, id)

	if err != nil {
		return err
	}

	if err := s.InvalidateProductListCache(ctx); err != nil {
		slog.WarnContext(ctx, "Failed to invalidate product list cache after delete", "error", err)
	}

	return nil
}

//helper function to create cache key
func productListCacheKey(filter model.ProductFilter) string {
	active := "all"

	if filter.IsActive != nil {
		active = strconv.FormatBool(*filter.IsActive)
	}

	keyData := struct {
		Page      int    `json:"page"`
        PerPage   int    `json:"per_page"`
        Search    string `json:"search"`
        SortBy    string `json:"sort_by"`
        SortOrder string `json:"sort_order"`
        IsActive  string `json:"is_active"`
	}{
		Page:      filter.Page,
        PerPage:   filter.PerPage,
        Search:    filter.Search,
        SortBy:    filter.SortBy,
        SortOrder: filter.SortOrder,
        IsActive:  active,
	}

	data, _ := json.Marshal(keyData)
	hash := sha256.Sum256(data)

	return "products:list:" + hex.EncodeToString(hash[:])
}

//Invalidate product list cache
func (s *ProductService) InvalidateProductListCache(ctx context.Context) error {
	return s.cache.InvalidateProductList(ctx)
}