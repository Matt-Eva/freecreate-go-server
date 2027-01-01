package routes

import (
	"freecreate/internal/config"
	"freecreate/internal/web/web_api_handlers"
	"freecreate/internal/web/web_middleware"
	"freecreate/internal/web/web_page_handlers"
	"html/template"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/sessions"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/resend/resend-go/v2"
	"github.com/valkey-io/valkey-go"
)

func ConfigureWebRouter(router chi.Router, sessionStore *sessions.CookieStore, valkeyClient valkey.Client, pgCore *pgxpool.Pool, pgContentPools config.PgContentPools, pgCoreQueries config.PgCoreQueries, pgContentQueries config.PgContentQueries, resendClient *resend.Client) {

	router.Group(func(router chi.Router) {
		// ========= Router Configuration ========

		csrfMiddleware := web_middleware.GenereateCsrfMiddleware()
		router.Use(csrfMiddleware)

		fileServer := http.FileServer(http.Dir("internal/web/static"))
		cachedFileServer := web_middleware.CacheControlHandler(fileServer)

		router.Handle("/internal/web/static/*", http.StripPrefix("/internal/web/static/", cachedFileServer))

		templates := template.Must(template.ParseGlob("internal/web/templates/*html"))

		// ========= Example Page Handler ======

		router.Get("/example", web_page_handlers.ExamplePageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		// ========= Web Page Handlers =========

		// == Public Pages ==
		router.Get("/", web_page_handlers.HomePageHandler(templates, sessionStore, valkeyClient))

		router.Get("/login", web_page_handlers.LoginPageHandler(sessionStore, valkeyClient, templates))

		router.Get("/signup", web_page_handlers.SignupPageHandler(templates, sessionStore, valkeyClient))

		router.Get("/about", web_page_handlers.AboutPageHandler(templates, sessionStore, valkeyClient))

		router.Get("/donate", web_page_handlers.DonatePageHandler(templates, sessionStore, valkeyClient))

		router.Get("/search", web_page_handlers.SearchPageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/search/text", web_page_handlers.TextSearchPageHandler(templates, sessionStore, valkeyClient))

		router.Get("/browse", web_page_handlers.BrowsePageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/browse/{writing_type}", web_page_handlers.BrowsePageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/writing/{writing_uuid}", web_page_handlers.WritingPageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/writing/{writing_uuid}/chapter/{chapter_uuid}", web_page_handlers.ChapterPageHandler(templates, sessionStore, valkeyClient, pgCore, pgContentPools, pgCoreQueries, pgContentQueries))

		// == Personal Pages ==
		router.Get("/profile", web_page_handlers.ProfilePageHandler(sessionStore, valkeyClient, templates, pgCore, pgCoreQueries))

		router.Get("/profile/edit", web_page_handlers.EditProfilePageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/profile/edit/email", web_page_handlers.EditEmailPageHandler(templates, sessionStore, valkeyClient, resendClient))

		router.Get("/my-creator/{creator_uuid}", web_page_handlers.MyCreatorPageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/my-creator/{creator-uuid}/edit", web_page_handlers.EditMyCreatorPageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/write", web_page_handlers.WritePageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/my-writing", web_page_handlers.MyWritingsPageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/my-writing/{writing_uuid}", web_page_handlers.MyWritingPageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/my-writing/{writing_uuid}/stats", web_page_handlers.MyWritingStatsPageHandler(templates, sessionStore, valkeyClient))

		router.Get("/my-writing/{writing_uuid}/edit", web_page_handlers.EditWritingPageHandler(*templates, sessionStore, valkeyClient, pgCore, pgCoreQueries))

		router.Get("/my-writing/{writing_uuid}/my-chapter/{chapter_uuid}", web_page_handlers.MyChapterPageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries, pgContentPools, pgContentQueries))

		router.Get("/my-writing/{writing_uuid}/my-chapter/{chapter_uuid}/edit", web_page_handlers.EditChapterPageHandler(templates, sessionStore, valkeyClient, pgCore, pgCoreQueries, pgContentPools, pgContentQueries))

		router.Get("/my-library", web_page_handlers.MyLibraryPageHandler(templates))

		// ======== JSON Web API Routes =========

		router.Route("/web-api", func(r chi.Router) {

			r.Post("/example", web_api_handlers.ExampleHandler(sessionStore, valkeyClient))

			r.Post("/signup/request-otp", web_api_handlers.SignupRequestOtp(sessionStore, valkeyClient, resendClient, pgCoreQueries, pgCore))

			r.Post("/signup/submit-otp", web_api_handlers.SignupSubmitOtp(sessionStore, valkeyClient, pgCoreQueries, pgCore))

			r.Post("/login/request-otp", web_api_handlers.LoginRequestOtpHandler(sessionStore, valkeyClient, resendClient, pgCoreQueries, pgCore))

			r.Post("/login/submit-otp", web_api_handlers.LoginSubmitOtpHandler(sessionStore, valkeyClient, pgCoreQueries, pgCore))

			r.Delete("/logout", web_api_handlers.LogoutHandler(sessionStore, valkeyClient))

			r.Patch("/user/profile", web_api_handlers.UpdateUserInfoHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries))

			r.Delete("/user", web_api_handlers.DeleteUserHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries))

			r.Post("/creator", web_api_handlers.CreateCreatorHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries))

			r.Post("/writing", web_api_handlers.NewWritingHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries))

			r.Patch("/writing/{writing_uuid}", web_api_handlers.UpdateWritingHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries))

			r.Patch("/writing/{writing_uuid}/publish", web_api_handlers.PublishWritingHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries))

			r.Post("/chapter", web_api_handlers.CreateChapterHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries, pgContentPools, pgContentQueries))

			r.Patch("/chapter/{uuid}", web_api_handlers.UpdateChapterInfoHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries))

			r.Patch("/chapter/{uuid}/number", web_api_handlers.UpdateChapterNumberHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries))

			r.Patch("/chapter/{uuid}/publish", web_api_handlers.PublishChapterHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries))

			r.Get("/my-json-chapter-content/{chapter_uuid}/{chapter_content_db}", web_api_handlers.GetMyJsonChapterContent(sessionStore, valkeyClient, pgCore, pgCoreQueries, pgContentPools, pgContentQueries))

			r.Patch("/chapter-content/{chapter_uuid}/{chapter_content_db}", web_api_handlers.UpdateChapterContentHandler(sessionStore, valkeyClient, pgCore, pgCoreQueries, pgContentPools, pgContentQueries))
		})

	})
}
