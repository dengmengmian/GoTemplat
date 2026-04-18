// module_builders.go provides builder functions that assemble each business module
// from shared infrastructure dependencies.
package bootstrap

import (
	authhandler "gotribe/internal/auth/handler"
	authrepo "gotribe/internal/auth/repository"
	authservice "gotribe/internal/auth/service"
	examplehandler "gotribe/internal/example/handler"
	examplerepo "gotribe/internal/example/repository"
	exampleservice "gotribe/internal/example/service"
	healthhandler "gotribe/internal/health/handler"
	healthservice "gotribe/internal/health/service"
	posthandler "gotribe/internal/post/handler"
	postrepo "gotribe/internal/post/repository"
	postservice "gotribe/internal/post/service"
	profilehandler "gotribe/internal/profile/handler"
	profilerepo "gotribe/internal/profile/repository"
	profileservice "gotribe/internal/profile/service"
	tagrepo "gotribe/internal/tag/repository"
	usereventhandler "gotribe/internal/user_event/handler"
	usereventrepo "gotribe/internal/user_event/repository"
	usereventservice "gotribe/internal/user_event/service"
)

// HealthModule 汇总 health 模块对外暴露的能力。
type HealthModule struct {
	Handler *healthhandler.Handler
}

// AuthModule 汇总 auth 模块对外暴露的能力。
type AuthModule struct {
	Handler *authhandler.Handler
}

// ProfileModule 汇总 profile 模块对外暴露的能力。
type ProfileModule struct {
	Service *profileservice.Service
	Handler *profilehandler.Handler
}

// PostModule 汇总 post 模块对外暴露的能力。
type PostModule struct {
	Service *postservice.Service
	Handler *posthandler.Handler
}

// ExampleModule 汇总 example 模块对外暴露的能力。
type ExampleModule struct {
	Handler *examplehandler.Handler
}

// UserEventModule 汇总 user_event 模块对外暴露的能力。
type UserEventModule struct {
	Handler *usereventhandler.Handler
}

// Modules 汇总全部业务模块依赖。
type Modules struct {
	Health    HealthModule
	Auth      AuthModule
	Profile   ProfileModule
	Post      PostModule
	Example   ExampleModule
	UserEvent UserEventModule
}

func buildModules(infra *Infra) *Modules {
	health := buildHealthModule(infra)
	auth := buildAuthModule(infra)
	profile := buildProfileModule(infra)
	post := buildPostModule(infra)
	example := buildExampleModule(infra, post.Service)
	userEvent := buildUserEventModule(infra)

	return &Modules{
		Health:    health,
		Auth:      auth,
		Profile:   profile,
		Post:      post,
		Example:   example,
		UserEvent: userEvent,
	}
}

func buildHealthModule(infra *Infra) HealthModule {
	service := healthservice.NewService(infra.DB, infra.Redis, infra.AppName)
	return HealthModule{
		Handler: healthhandler.NewHandler(service),
	}
}

func buildAuthModule(infra *Infra) AuthModule {
	userRepo := authrepo.NewUserAuthRepository(infra.Tx)
	service := authservice.NewService(userRepo, infra.AuthTokens, infra.JWT)
	return AuthModule{
		Handler: authhandler.NewHandler(service),
	}
}

func buildProfileModule(infra *Infra) ProfileModule {
	repo := profilerepo.NewRepository(infra.Tx)
	service := profileservice.NewService(repo, infra.Store, infra.AuthTokens, infra.Tx, infra.CacheTTL)
	return ProfileModule{
		Service: service,
		Handler: profilehandler.NewHandler(service),
	}
}

func buildPostModule(infra *Infra) PostModule {
	repo := postrepo.NewRepository(infra.Tx)
	tagRepository := tagrepo.NewRepository(infra.Tx)
	service := postservice.NewService(repo, tagRepository, infra.Store, infra.CacheTTL)
	return PostModule{
		Service: service,
		Handler: posthandler.NewHandler(service),
	}
}

func buildExampleModule(infra *Infra, posts exampleservice.PostSummaryReader) ExampleModule {
	repo := examplerepo.NewRepository(infra.Tx)
	service := exampleservice.NewService(repo, infra.Tx, posts)
	return ExampleModule{
		Handler: examplehandler.NewHandler(service),
	}
}

func buildUserEventModule(infra *Infra) UserEventModule {
	repo := usereventrepo.NewRepository(infra.Tx)
	service := usereventservice.NewService(repo)
	return UserEventModule{
		Handler: usereventhandler.NewHandler(service),
	}
}
