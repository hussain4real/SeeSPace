package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var ListingRevision = factory.New(func(_ *factory.Faker) models.ListingRevision {
	return models.ListingRevision{
		Title:        "Courtyard house",
		Description:  "A bright home with a shaded courtyard.",
		Purpose:      "rent",
		Category:     "house",
		City:         "Test City",
		Area:         "Test Area",
		PriceUnits:   1250000,
		Currency:     "NGN",
		RentalPeriod: new("month"),
		Bedrooms:     new(int16(2)),
		Bathrooms:    new(int16(1)),
	}
}).For(Listing)
