package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"

	"app/handlers/marketplace"
	"app/handlers/prototype"
	"app/handlers/publisher"
)

func registerMarketplaceRoutes(route *routing.Router, _ *config.Config) {
	route.Get("/", marketplace.Home).Name("home").Without(inertia.Middleware{})
	route.Get("/listings", marketplace.Index).Name("marketplace.index").Without(inertia.Middleware{})
	route.Get("/listings/{reference}", marketplace.Show).Name("marketplace.show").Without(inertia.Middleware{})
	route.Get("/listings/{reference}/cover/{image}", marketplace.Cover).
		Name("marketplace.cover").
		Where("reference", routing.UUID).
		Where("image", routing.UUID)
	route.Get("/sitemap.xml", marketplace.Sitemap).Name("marketplace.sitemap")

	route.Get("/design-prototype", prototype.Show).Name("prototype.index")

	route.Prefix("/publisher").
		Name("publisher.").
		Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).
		Group(func(pub *routing.Router) {
			pub.Get("/display-name", publisher.ShowDisplayName).Name("display-name")
			pub.Get("/{publisher}/display-name/review", publisher.ShowReviewDisplayName).
				Name("display-name.review").
				Where("publisher", routing.Number)
			pub.Post("/name-requests", publisher.StoreNameRequest).Name("name-requests.store")
			pub.Post("/{publisher}/name-requests/{nameRequest}/review", publisher.ReviewNameRequest).
				Name("name-requests.review").
				Where("publisher", routing.Number).
				Where("nameRequest", routing.Number)
			pub.Post("/assets", publisher.StoreAsset).Name("assets.store")
			pub.Post("/assets/{asset}/listings", publisher.StoreListing).
				Name("listings.store").
				Where("asset", routing.Number)
			pub.Get("/listings/{listing}", publisher.ShowListing).
				Name("listings.show").
				Where("listing", routing.Number)
			pub.Post("/listings/{listing}/revisions", publisher.StoreRevision).
				Name("listings.update").
				Where("listing", routing.Number)
			pub.Delete("/listings/{listing}/publication", publisher.WithdrawListing).
				Name("listings.withdraw").
				Where("listing", routing.Number)
			pub.Delete("/assets/{asset}/mandates/{mandate}", publisher.RevokeMandate).
				Name("mandates.destroy").
				Where("asset", routing.Number).
				Where("mandate", routing.Number)
		})
}
