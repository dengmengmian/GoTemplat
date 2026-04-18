// Package service implements post listing, detail retrieval, caching, and tag assembly logic.
package service

// 本文件实现帖子读取、缓存和标签组合的业务逻辑。

import (
	"context"
	"crypto/subtle"
	"strings"
	"time"

	"gotribe/internal/cache"
	"gotribe/internal/database"
	"gotribe/internal/errs"
	postdto "gotribe/internal/post/dto"
	postmodel "gotribe/internal/post/model"
	postrepo "gotribe/internal/post/repository"
	postview "gotribe/internal/post/view"
	tagmodel "gotribe/internal/tag/model"
	tagrepo "gotribe/internal/tag/repository"
)

// Service 负责封装文章相关的业务逻辑。
type Service struct {
	repo     *postrepo.Repository
	tags     *tagrepo.Repository
	cache    *cache.Store
	cacheTTL int
}

// NewService 创建文章服务实例。
func NewService(repo *postrepo.Repository, tags *tagrepo.Repository, cache *cache.Store, cacheTTL int) *Service {
	if cacheTTL <= 0 {
		cacheTTL = 5
	}
	return &Service{
		repo:     repo,
		tags:     tags,
		cache:    cache,
		cacheTTL: cacheTTL,
	}
}

// List 查询文章列表并附带标签和分页信息。
func (s *Service) List(ctx context.Context, projectID string, query postdto.ListQuery) ([]postdto.PostResponse, database.Pagination, error) {
	var tagIDs []int64
	var err error
	if tag := strings.TrimSpace(query.Tag); tag != "" {
		tagIDs, err = s.tags.FindIDsByKeyword(ctx, tag)
		if err != nil {
			return nil, database.Pagination{}, errs.Internal("find tags", err)
		}
		if len(tagIDs) == 0 {
			page, perPage := database.NormalizePagination(query.Page, query.PerPage)
			return []postdto.PostResponse{}, database.Pagination{Page: page, PerPage: perPage, Total: 0}, nil
		}
	}

	filter := postrepo.ListFilter{
		Page:        query.Page,
		PerPage:     query.PerPage,
		Keyword:     query.Keyword,
		Status:      query.Status,
		Type:        query.Type,
		DynamicType: query.DynamicType,
		TagIDs:      tagIDs,
	}

	posts, total, err := s.repo.List(ctx, projectID, filter)
	if err != nil {
		return nil, database.Pagination{}, errs.Internal("list posts", err)
	}

	tagsByPostID, err := s.loadTagsByPostID(ctx, posts)
	if err != nil {
		return nil, database.Pagination{}, errs.Internal("list post tags", err)
	}

	page, perPage := database.NormalizePagination(query.Page, query.PerPage)
	items := make([]postdto.PostResponse, 0, len(posts))
	for _, item := range posts {
		items = append(items, toPostResponse(item, tagsByPostID[item.ID], false))
	}
	return items, database.Pagination{Page: page, PerPage: perPage, Total: total}, nil
}

// Detail 查询文章详情，并在需要时校验访问密码。
func (s *Service) Detail(ctx context.Context, projectID, postID, password string) (*postdto.PostResponse, error) {
	cacheKey := s.cache.PostDetailKey(projectID, postID)
	var cached postdto.PostResponse
	if ok, err := s.cache.GetJSON(ctx, cacheKey, &cached); err == nil && ok {
		return &cached, nil
	}

	post, err := s.repo.GetByPostID(ctx, projectID, postID)
	if err != nil {
		return nil, errs.NotFound("post not found", err)
	}

	if post.IsPasswd != 0 && subtle.ConstantTimeCompare([]byte(post.Password), []byte(password)) != 1 {
		return nil, errs.Forbidden("post password is invalid")
	}

	tagsByPostID, err := s.loadTagsByPostID(ctx, []postmodel.Post{*post})
	if err != nil {
		return nil, errs.Internal("load post tags", err)
	}

	resp := toPostResponse(*post, tagsByPostID[post.ID], true)
	if post.IsPasswd == 0 {
		_ = s.cache.SetJSON(ctx, cacheKey, resp, time.Duration(s.cacheTTL)*time.Minute)
	}
	return &resp, nil
}

// GetSummaries 按业务文章 ID 集合返回供其他模块复用的文章摘要。
func (s *Service) GetSummaries(ctx context.Context, projectID string, postIDs []string) (map[string]postview.Summary, error) {
	items, err := s.repo.ListByPostIDs(ctx, projectID, postIDs)
	if err != nil {
		return nil, errs.Internal("list posts by ids", err)
	}

	result := make(map[string]postview.Summary, len(items))
	for _, item := range items {
		result[item.PostID] = postview.Summary{
			PostID: item.PostID,
			Title:  item.Title,
			Type:   item.Type,
			Status: item.Status,
		}
	}
	return result, nil
}

// loadTagsByPostID 按文章集合批量加载标签关系。
func (s *Service) loadTagsByPostID(ctx context.Context, posts []postmodel.Post) (map[int64][]tagmodel.Tag, error) {
	postIDs := make([]int64, 0, len(posts))
	for _, post := range posts {
		postIDs = append(postIDs, post.ID)
	}
	return s.tags.ListByPostIDs(ctx, postIDs)
}

// toPostResponse 将文章模型和标签信息组装为接口响应。
func toPostResponse(post postmodel.Post, tagModels []tagmodel.Tag, includeBody bool) postdto.PostResponse {
	tags := make([]postdto.TagResponse, 0, len(tagModels))
	for _, item := range tagModels {
		tags = append(tags, postdto.TagResponse{
			ID:    item.ID,
			Title: item.Title,
			Slug:  item.Slug,
			Color: item.Color,
		})
	}

	content := ""
	htmlContent := ""
	if includeBody {
		content = post.Content
		htmlContent = post.HTMLContent
	}
	return postdto.PostResponse{
		ID:           post.ID,
		PostID:       post.PostID,
		CategoryID:   post.CategoryID,
		ProjectID:    post.ProjectID,
		UserID:       post.UserID,
		Author:       post.Author,
		Title:        post.Title,
		Content:      content,
		HTMLContent:  htmlContent,
		Description:  post.Description,
		Icon:         post.Icon,
		View:         post.View,
		Type:         post.Type,
		Status:       post.Status,
		UnitPrice:    post.UnitPrice,
		Location:     post.Location,
		People:       post.People,
		Time:         toTimeString(post.Time),
		ShowTime:     toTimeString(post.ShowTime),
		DynamicType:  post.DynamicType,
		Sort:         post.Sort,
		EventStartAt: toTimeString(post.EventStartAt),
		EventEndAt:   toTimeString(post.EventEndAt),
		RegisterURL:  post.RegisterURL,
		Tags:         tags,
		CreatedAt:    post.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    post.UpdatedAt.Format(time.RFC3339),
	}
}

// toTimeString 将时间指针转换为统一输出格式的字符串。
func toTimeString(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339)
}
