package integration

// 本文件验证 bootstrap 层能正确完成依赖装配。

import (
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func (s *IntegrationTestSuite) TestBootstrap_ProvidersNotNil() {
	assert.NotNil(s.T(), s.Providers)
	assert.NotNil(s.T(), s.Providers.Infra)
	assert.NotNil(s.T(), s.Providers.Modules)
	assert.NotNil(s.T(), s.Providers.Infra.DB)
	assert.NotNil(s.T(), s.Providers.Infra.Redis)
	assert.NotNil(s.T(), s.Providers.Infra.Tx)
	assert.NotNil(s.T(), s.Providers.Infra.JWT)
	assert.NotNil(s.T(), s.Providers.Modules.Profile.Service)
	assert.NotNil(s.T(), s.Providers.Modules.Health.Handler)
	assert.NotNil(s.T(), s.Providers.Modules.Auth.Handler)
	assert.NotNil(s.T(), s.Providers.Modules.Profile.Handler)
	assert.NotNil(s.T(), s.Providers.Modules.Post.Handler)
	assert.NotNil(s.T(), s.Providers.Modules.Example.Handler)
	assert.NotNil(s.T(), s.Providers.Modules.UserEvent.Handler)
}

func (s *IntegrationTestSuite) TestBootstrap_RouterNotNil() {
	assert.NotNil(s.T(), s.Router)
	_, ok := s.Router.(*gin.Engine)
	assert.True(s.T(), ok, "router should be *gin.Engine")
}
