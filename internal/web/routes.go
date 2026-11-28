package web

import (
	"errors"
	"net/http"

	"c4015/internal/assets"
	"c4015/internal/auth"
	"c4015/internal/domain/posts"
	"c4015/internal/domain/users"
	"c4015/internal/handlers"
	"c4015/internal/httpkit"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
)

func Routes(postRepository *posts.PostRepository, userRepository *users.Repository, sessions *scs.SessionManager, baseURL string, listing handlers.ListingCache) http.Handler {
	sessions.ErrorFunc = httpkit.ServerErrorHTTP
	router := gin.New()
	// Local development connects directly; do not trust client-supplied proxy headers.
	if err := router.SetTrustedProxies(nil); err != nil {
		panic(err)
	}
	router.Use(panicRecovery(), loadSessionData(sessions, userRepository))
	router.HandleMethodNotAllowed = true
	router.NoRoute(httpkit.NotFound)

	authService := auth.NewService(userRepository, baseURL)
	accounts := handlers.NewAuthHandler(authService, sessions)
	posts := handlers.NewPostsHandler(handlers.PostsHandlerDependencies{
		Posts:    postRepository,
		Listing:  listing,
		Sessions: sessions,
	})

	guests := router.Group("", requireGuest())
	guests.GET("/register", accounts.ShowRegistration)
	guests.POST("/register", accounts.Register)
	guests.GET("/login", accounts.ShowLogin)
	guests.POST("/login", accounts.Authenticate)
	guests.GET("/forgot-password", accounts.ShowForgotPassword)
	guests.POST("/forgot-password", accounts.ForgotPassword)
	guests.GET("/reset-password/:token", accounts.ShowResetPassword)
	guests.POST("/reset-password/:token", accounts.ResetPassword)

	members := router.Group("", requireLogin())
	members.POST("/logout", accounts.Logout)
	members.GET("/account", accounts.ShowAccount)
	members.POST("/account/username", accounts.UpdateUsername)
	members.POST("/account/password", accounts.UpdatePassword)
	members.POST("/account/deactivate", accounts.Deactivate)
	members.POST("/account/verification", accounts.RequestVerification)
	members.GET("/posts/new", posts.Create)
	members.POST("/posts", posts.Store)
	members.GET("/posts/:id/edit", posts.Edit)
	members.POST("/posts/:id/edit", posts.Update)
	members.POST("/posts/:id/delete", posts.Delete)

	router.GET("/", posts.Index)
	router.GET("/posts", posts.Index)
	router.GET("/posts/:id", posts.Show)
	router.GET("/verify-email/:token", accounts.ShowVerificationResult)
	router.POST("/verify-email/:token", accounts.VerifyEmail)
	router.GET("/verification-result", accounts.ShowVerificationResult)
	router.GET("/form-error", accounts.ShowFormError)
	router.GET("/not-found", httpkit.NotFound)
	router.GET("/error", func(c *gin.Context) {
		httpkit.ServerError(c, errors.New("The request could not be completed. Please try again later."))
	})

	staticFS, err := assets.StaticFS()
	if err != nil {
		panic(err)
	}
	static := router.Group("", cacheStaticFiles())
	static.StaticFS("/static", http.FS(staticFS))
	static.StaticFileFS("/favicon.ico", "favicon.ico", http.FS(staticFS))

	// Keep the existing SCS/nosurf libraries around Gin's standard HTTP handler.
	// The body limit runs first, then sessions, CSRF, and the Gin middleware/routes.
	protected := csrfProtection(sessions)(router)
	sessionHandler := sessions.LoadAndSave(protected)
	return limitRequestBody(1024 * 1024)(sessionHandler)
}
