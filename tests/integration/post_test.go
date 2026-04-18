package integration

// 本文件验证帖子模块的公开读取接口。

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	postdto "gotribe/internal/post/dto"
)

// TestPost_List 验证文章列表接口能返回种子数据中的文章。
func (s *IntegrationTestSuite) TestPost_List() {
	w := s.doRequest(http.MethodGet, "/api/v1/posts?page=1&per_page=10", "", nil)
	require.Equal(s.T(), http.StatusOK, w.Code, "post list should return 200")

	var resp struct {
		Data []postdto.PostResponse `json:"data"`
		Meta any                    `json:"meta"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(s.T(), resp.Data, "post list should contain seeded posts")

	// 验证种子文章出现在列表中
	found := false
	for _, p := range resp.Data {
		if p.PostID == "post-test-1" || p.PostID == "post-test-2" {
			found = true
			break
		}
	}
	assert.True(s.T(), found, "seeded posts should appear in list")
}

// TestPost_Detail 验证文章详情接口能正确读取单篇文章。
func (s *IntegrationTestSuite) TestPost_Detail() {
	w := s.doRequest(http.MethodGet, "/api/v1/posts/post-test-1", "", nil)
	require.Equal(s.T(), http.StatusOK, w.Code, "post detail should return 200")

	var resp struct {
		Data postdto.PostResponse `json:"data"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), "post-test-1", resp.Data.PostID)
	assert.Equal(s.T(), "Test Post One", resp.Data.Title)
	assert.Equal(s.T(), s.TestUserID, resp.Data.UserID)
}

// TestPost_DetailNotFound 验证查询不存在的文章返回 404。
func (s *IntegrationTestSuite) TestPost_DetailNotFound() {
	w := s.doRequest(http.MethodGet, "/api/v1/posts/non-existent-post", "", nil)
	assert.Equal(s.T(), http.StatusNotFound, w.Code)
}

// TestPost_ListWithKeyword 验证列表接口支持关键字过滤。
func (s *IntegrationTestSuite) TestPost_ListWithKeyword() {
	w := s.doRequest(http.MethodGet, fmt.Sprintf("/api/v1/posts?keyword=%s&page=1&per_page=10", "One"), "", nil)
	require.Equal(s.T(), http.StatusOK, w.Code)

	var resp struct {
		Data []postdto.PostResponse `json:"data"`
		Meta any                    `json:"meta"`
	}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotEmpty(s.T(), resp.Data)
	assert.Equal(s.T(), "post-test-1", resp.Data[0].PostID)
}
