package integration

// 本文件验证 example 模块的完整 CRUD 链路，所有操作均真实写入/读取 PostgreSQL 和 Redis。

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/stretchr/testify/assert"

	exampledto "gotribe/internal/example/dto"
)

// TestExampleFullLifecycle 走通 example 模块的创建→列表→详情→更新→删除全流程。
func (s *IntegrationTestSuite) TestExampleFullLifecycle() {
	// ---------- 1. 创建 ----------
	createBody := fmt.Sprintf(`{
		"name": "Integration Test Example",
		"description": "Created by integration test suite",
		"primary_post_id": "post-test-1",
		"post_ids": ["post-test-1", "post-test-2"]
	}`)
	w := s.doRequest(http.MethodPost, "/api/v1/examples", s.TestToken, []byte(createBody))
	s.Require().Equal(http.StatusCreated, w.Code, "create example should return 201, body: %s", w.Body.String())

	var createResp struct {
		Data exampledto.ExampleResponse `json:"data"`
	}
	s.Require().NoError(json.Unmarshal(w.Body.Bytes(), &createResp))
	created := createResp.Data
	s.Require().NotEmpty(created.ExampleID)
	assert.Equal(s.T(), "Integration Test Example", created.Name)
	assert.Equal(s.T(), "Created by integration test suite", created.Description)
	assert.Equal(s.T(), int16(1), created.Status) // 默认状态
	assert.Equal(s.T(), s.TestUserID, created.Owner.UserID)
	assert.Len(s.T(), created.Posts, 2)
	assert.Equal(s.T(), "post-test-1", created.PrimaryPost.PostID)

	exampleID := created.ExampleID

	// ---------- 2. 列表查询 ----------
	w = s.doRequest(http.MethodGet, "/api/v1/examples?page=1&per_page=10", s.TestToken, nil)
	s.Require().Equal(http.StatusOK, w.Code, "list examples should return 200")

	var listResp struct {
		Data []exampledto.ExampleResponse `json:"data"`
		Meta any                          `json:"meta"`
	}
	s.Require().NoError(json.Unmarshal(w.Body.Bytes(), &listResp))
	s.Require().NotEmpty(listResp.Data)
	found := false
	for _, item := range listResp.Data {
		if item.ExampleID == exampleID {
			found = true
			break
		}
	}
	assert.True(s.T(), found, "created example should appear in list")

	// ---------- 3. 详情查询 ----------
	w = s.doRequest(http.MethodGet, fmt.Sprintf("/api/v1/examples/%s", exampleID), s.TestToken, nil)
	s.Require().Equal(http.StatusOK, w.Code, "get example detail should return 200")

	var detailResp struct {
		Data exampledto.ExampleResponse `json:"data"`
	}
	s.Require().NoError(json.Unmarshal(w.Body.Bytes(), &detailResp))
	assert.Equal(s.T(), exampleID, detailResp.Data.ExampleID)
	assert.Equal(s.T(), "Integration Test Example", detailResp.Data.Name)

	// ---------- 4. 更新 ----------
	updateBody := fmt.Sprintf(`{
		"name": "Updated Integration Example",
		"status": 0
	}`)
	w = s.doRequest(http.MethodPatch, fmt.Sprintf("/api/v1/examples/%s", exampleID), s.TestToken, []byte(updateBody))
	s.Require().Equal(http.StatusOK, w.Code, "update example should return 200, body: %s", w.Body.String())

	var updateResp struct {
		Data exampledto.ExampleResponse `json:"data"`
	}
	s.Require().NoError(json.Unmarshal(w.Body.Bytes(), &updateResp))
	assert.Equal(s.T(), "Updated Integration Example", updateResp.Data.Name)
	assert.Equal(s.T(), int16(0), updateResp.Data.Status)

	// ---------- 5. 删除 ----------
	w = s.doRequest(http.MethodDelete, fmt.Sprintf("/api/v1/examples/%s", exampleID), s.TestToken, nil)
	s.Require().Equal(http.StatusNoContent, w.Code, "delete example should return 204")

	// ---------- 6. 删除后再次查询应返回 404 ----------
	w = s.doRequest(http.MethodGet, fmt.Sprintf("/api/v1/examples/%s", exampleID), s.TestToken, nil)
	s.Require().Equal(http.StatusNotFound, w.Code, "query deleted example should return 404")
}

// TestExampleCreateValidation 验证参数校验失败时返回 400。
func (s *IntegrationTestSuite) TestExampleCreateValidation() {
	// name 为空
	invalidBody := `{"name":"","primary_post_id":"post-test-1","post_ids":["post-test-1"]}`
	w := s.doRequest(http.MethodPost, "/api/v1/examples", s.TestToken, []byte(invalidBody))
	assert.Equal(s.T(), http.StatusBadRequest, w.Code)

	// post_ids 为空数组
	invalidBody = `{"name":"Test","primary_post_id":"post-test-1","post_ids":[]}`
	w = s.doRequest(http.MethodPost, "/api/v1/examples", s.TestToken, []byte(invalidBody))
	assert.Equal(s.T(), http.StatusBadRequest, w.Code)
}

// TestExampleCreate_UnknownPostID 验证使用不存在的 post_id 时返回 404。
func (s *IntegrationTestSuite) TestExampleCreate_UnknownPostID() {
	body := `{"name":"Test","primary_post_id":"non-existent-post","post_ids":["non-existent-post"]}`
	w := s.doRequest(http.MethodPost, "/api/v1/examples", s.TestToken, []byte(body))
	assert.Equal(s.T(), http.StatusNotFound, w.Code)
}

// TestExampleUnauthorized 验证未携带 Token 时返回 401。
func (s *IntegrationTestSuite) TestExampleUnauthorized() {
	w := s.doRequest(http.MethodGet, "/api/v1/examples", "", nil)
	assert.Equal(s.T(), http.StatusUnauthorized, w.Code)
}
