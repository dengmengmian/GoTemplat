// Package tokenstore provides Redis-based refresh token session storage and rotation.
package tokenstore

// 本文件实现基于 Redis 的 refresh token 存储。

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"gotribe/internal/cache"
)

// RefreshSession 表示刷新令牌在缓存中的会话信息。
type RefreshSession struct {
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	ProjectID string `json:"project_id"`
}

// RedisStore 表示认证模块中的核心数据结构。
type RedisStore struct {
	client    *redis.Client
	keys      *cache.KeyBuilder
	ttl       time.Duration
	accessTTL time.Duration
}

var rotateRefreshTokenScript = redis.NewScript(`
if redis.call("EXISTS", KEYS[1]) == 0 then
  return 0
end
redis.call("DEL", KEYS[1])
redis.call("SREM", KEYS[2], KEYS[1])
redis.call("SET", KEYS[3], ARGV[1], "EX", ARGV[2])
redis.call("SADD", KEYS[4], KEYS[3])
redis.call("EXPIRE", KEYS[4], ARGV[2])
return 1
`)

// NewRedisStore 创建认证模块使用的 Redis 存储。
func NewRedisStore(client *redis.Client, keys *cache.KeyBuilder, ttl time.Duration, accessTTL time.Duration) *RedisStore {
	return &RedisStore{
		client:    client,
		keys:      keys,
		ttl:       ttl,
		accessTTL: accessTTL,
	}
}

// Save 保存刷新令牌会话并维护用户级索引。
func (s *RedisStore) Save(ctx context.Context, token string, session RefreshSession) error {
	body, err := json.Marshal(session)
	if err != nil {
		return err
	}
	tokenKey := s.keys.RefreshTokenKey(token)
	indexKey := s.keys.RefreshTokenIndexKey(session.ProjectID, session.UserID)
	pipe := s.client.TxPipeline()
	pipe.Set(ctx, tokenKey, body, s.ttl)
	pipe.SAdd(ctx, indexKey, tokenKey)
	pipe.Expire(ctx, indexKey, s.ttl)
	_, err = pipe.Exec(ctx)
	return err
}

// Get 读取刷新令牌对应的会话信息。
func (s *RedisStore) Get(ctx context.Context, token string) (RefreshSession, bool, error) {
	body, err := s.client.Get(ctx, s.keys.RefreshTokenKey(token)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return RefreshSession{}, false, nil
		}
		return RefreshSession{}, false, err
	}
	var session RefreshSession
	err = json.Unmarshal(body, &session)
	if err != nil {
		return RefreshSession{}, false, err
	}
	return session, true, nil
}

// Rotate 在旧刷新令牌仍有效时，原子地删除旧令牌并写入新令牌。
func (s *RedisStore) Rotate(ctx context.Context, oldToken string, oldSession RefreshSession, newToken string, newSession RefreshSession) (bool, error) {
	body, err := json.Marshal(newSession)
	if err != nil {
		return false, err
	}

	result, err := rotateRefreshTokenScript.Run(
		ctx,
		s.client,
		[]string{
			s.keys.RefreshTokenKey(oldToken),
			s.keys.RefreshTokenIndexKey(oldSession.ProjectID, oldSession.UserID),
			s.keys.RefreshTokenKey(newToken),
			s.keys.RefreshTokenIndexKey(newSession.ProjectID, newSession.UserID),
		},
		body,
		int(s.ttl.Seconds()),
	).Int64()
	if err != nil {
		return false, err
	}
	return result == 1, nil
}

// Delete 删除指定刷新令牌及其索引关系。
func (s *RedisStore) Delete(ctx context.Context, token string) error {
	tokenKey := s.keys.RefreshTokenKey(token)
	session, ok, err := s.Get(ctx, token)
	if err != nil {
		return err
	}
	pipe := s.client.TxPipeline()
	pipe.Del(ctx, tokenKey)
	if ok {
		pipe.SRem(ctx, s.keys.RefreshTokenIndexKey(session.ProjectID, session.UserID), tokenKey)
	}
	_, err = pipe.Exec(ctx)
	return err
}

// InvalidateUserSessions 撤销指定用户的 refresh token，并让此前签发的 access token 失效。
func (s *RedisStore) InvalidateUserSessions(ctx context.Context, projectID string, userID int64, invalidBefore time.Time) error {
	indexKey := s.keys.RefreshTokenIndexKey(projectID, userID)
	tokenKeys, err := s.client.SMembers(ctx, indexKey).Result()
	if err != nil && err != redis.Nil {
		return err
	}
	pipe := s.client.TxPipeline()
	if len(tokenKeys) > 0 {
		keys := make([]string, 0, len(tokenKeys))
		keys = append(keys, tokenKeys...)
		pipe.Del(ctx, keys...)
	}
	pipe.Del(ctx, indexKey)
	pipe.Set(ctx, s.keys.AccessTokenInvalidBeforeKey(projectID, userID), invalidBefore.UTC().Unix(), s.accessTTL)
	_, err = pipe.Exec(ctx)
	return err
}

// IsAccessTokenValid 判断访问令牌是否仍处于可用状态。
func (s *RedisStore) IsAccessTokenValid(ctx context.Context, projectID string, userID int64, issuedAt time.Time) (bool, error) {
	cutoff, err := s.client.Get(ctx, s.keys.AccessTokenInvalidBeforeKey(projectID, userID)).Int64()
	if err != nil {
		if err == redis.Nil {
			return true, nil
		}
		return false, err
	}
	return issuedAt.UTC().Unix() > cutoff, nil
}
