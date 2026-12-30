package marketplace

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"slices"
	"sync"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

type PublicListing struct {
	Reference            string               `json:"reference"`
	URL                  string               `json:"url"`
	Title                string               `json:"title"`
	Description          string               `json:"description"`
	Purpose              string               `json:"purpose"`
	Category             string               `json:"category"`
	City                 string               `json:"city"`
	Area                 string               `json:"area"`
	Price                PublicListingPrice   `json:"price"`
	Bedrooms             *int16               `json:"bedrooms"`
	Bathrooms            *int16               `json:"bathrooms"`
	Size                 *numeric.Decimal     `json:"size"`
	SizeUnit             *string              `json:"size_unit"`
	Media                []PublicListingMedia `json:"media"`
	PublisherDisplayName *string              `json:"publisher_display_name"`
}

type PublicListingPrice struct {
	Amount       string  `json:"amount"`
	Currency     string  `json:"currency"`
	RentalPeriod *string `json:"rental_period"`
}

type PublicListingMedia struct {
	URL string `json:"url"`
	Alt string `json:"alt"`
}

type listingPagination struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
}

type marketplaceOptions struct {
	Currencies    []string `json:"currencies"`
	RentalPeriods []string `json:"rental_periods"`
}

func Home(r *web.Request) *web.Response {
	var rows []models.PublicListingRow
	err := models.PubliclyVisibleListingsQuery(date.Now(r)).
		OrderByDesc("listing_revisions.approved_at").
		OrderBy("listings.public_id").
		Limit(3).
		GetInto(r, &rows)
	if err != nil {
		return web.Fail(err)
	}

	listings := make([]PublicListing, 0, len(rows))
	for _, row := range rows {
		listings = append(listings, toPublicListing(row))
	}

	meta := pageMetadata{
		Title:       "Find a space. Make it yours.",
		Description: "Houses to call home. Land to build on. Explore houses and land for rent or sale with SeeSpace.",
		Canonical:   canonicalURL(r, "/"),
	}

	return renderPublicInertia(
		r,
		http.StatusOK,
		"marketplace/Home",
		"/",
		map[string]any{
			"listings": listings,
			"metadata": meta,
		},
		&meta,
		false,
	)
}

func Index(r *web.Request) *web.Response {
	filters, errs := parseAndValidateDiscovery(r)
	if errs != nil {
		if r.ExpectsJSON() && r.Header.Get(headerInertia) == "" {
			return web.JSON(map[string]any{
				"message": "Invalid search filters.",
				"errors":  errs.fields,
			}).
				WithStatus(http.StatusUnprocessableEntity).
				WithHeader("Cache-Control", noStoreHeader)
		}

		return renderPublicInvalidFilters(r, errs.flat())
	}

	query := models.PubliclyVisibleListingsQuery(date.Now(r))
	if filters.Purpose != "" {
		query = query.WhereEq("listing_revisions.purpose", filters.Purpose)
	}
	if filters.Category != "" {
		query = query.WhereEq("listing_revisions.category", filters.Category)
	}
	if filters.City != "" {
		query = query.WhereEq("listing_revisions.city", filters.City)
	}
	if filters.Area != "" {
		query = query.WhereEq("listing_revisions.area", filters.Area)
	}
	if filters.Currency != "" {
		query = query.WhereEq("listing_revisions.currency", filters.Currency)
	}
	if filters.RentalPeriod != "" {
		query = query.WhereEq("listing_revisions.rental_period", filters.RentalPeriod)
	}
	if filters.HasBedrooms {
		query = query.WhereGe("listing_revisions.bedrooms", filters.Bedrooms)
	}
	if filters.HasBathrooms {
		query = query.WhereGe("listing_revisions.bathrooms", filters.Bathrooms)
	}
	if filters.HasMinPrice {
		query = query.WhereGe("listing_revisions.price_units", filters.MinPriceUnit)
	}
	if filters.HasMaxPrice {
		query = query.WhereLe("listing_revisions.price_units", filters.MaxPriceUnit)
	}

	sortMode := filters.Sort
	if sortMode == "" {
		sortMode = "newest"
	}
	priceSort := sortMode == "price_asc" || sortMode == "price_desc"
	backwards := filters.Cursor != nil && !filters.Cursor.PointsToNext

	query = applyDiscoverySort(query, sortMode, filters.Cursor)
	query = query.Limit(discoveryPageSize + 1)

	var rows []models.PublicListingRow
	if err := query.GetInto(r, &rows); err != nil {
		return web.Fail(err)
	}

	hasExtra := len(rows) > discoveryPageSize
	if hasExtra {
		rows = rows[:discoveryPageSize]
	}
	if backwards {
		slices.Reverse(rows)
	}

	hasNext := hasExtra
	hasPrev := filters.Cursor != nil && len(rows) > 0
	if backwards {
		hasNext = len(rows) > 0
		hasPrev = hasExtra
	}

	var pagination listingPagination
	if hasNext && len(rows) > 0 {
		nextMap := maps.Clone(filters.CanonicalMap)
		nextMap["cursor"] = encodeCursor(rows[len(rows)-1], priceSort, true)
		nextPath := buildCanonicalIndexPath(nextMap)
		pagination.Next = &nextPath
	}
	if hasPrev && len(rows) > 0 {
		prevMap := maps.Clone(filters.CanonicalMap)
		prevMap["cursor"] = encodeCursor(rows[0], priceSort, false)
		prevPath := buildCanonicalIndexPath(prevMap)
		pagination.Previous = &prevPath
	}

	listings := make([]PublicListing, 0, len(rows))
	for _, row := range rows {
		listings = append(listings, toPublicListing(row))
	}

	path := buildCanonicalIndexPath(filters.CanonicalMap)
	meta := pageMetadata{
		Title:       "Houses and land for rent or sale",
		Description: "Find your next space. Browse houses and land by city and area.",
		Canonical:   canonicalURL(r, path),
	}

	currencies := slices.Clone(models.MarketplaceCurrencies)
	if currencies == nil {
		currencies = []string{}
	}
	periods := slices.Clone(models.MarketplaceRentalPeriods)
	if periods == nil {
		periods = []string{}
	}

	return renderPublicInertia(
		r,
		http.StatusOK,
		"marketplace/Index",
		path,
		map[string]any{
			"listings":   listings,
			"pagination": pagination,
			"filters":    filters.CanonicalMap,
			"options": marketplaceOptions{
				Currencies:    currencies,
				RentalPeriods: periods,
			},
			"metadata": meta,
		},
		&meta,
		false,
	)
}

func Show(r *web.Request) *web.Response {
	reference := r.PathValue("reference")
	refUUID, err := uuid.Parse(reference)
	if err != nil {
		return renderPublicNotFound(r)
	}

	var row models.PublicListingRow
	err = models.PubliclyVisibleListingsQuery(date.Now(r)).
		WhereEq("listings.public_id", refUUID).
		FirstInto(r, &row)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return renderPublicNotFound(r)
		}
		return web.Fail(err)
	}

	listing := toPublicListing(row)
	meta := pageMetadata{
		Title:       row.Title,
		Description: row.Category + " for " + row.Purpose + " in " + row.Area + ", " + row.City + ".",
		Canonical:   canonicalURL(r, listing.URL),
	}

	return renderPublicInertia(
		r,
		http.StatusOK,
		"marketplace/Show",
		listing.URL,
		map[string]any{
			"listing":  listing,
			"metadata": meta,
		},
		&meta,
		false,
	)
}

func Cover(r *web.Request) *web.Response {
	reference := r.PathValue("reference")
	image := r.PathValue("image")

	var row models.PublicListingRow
	err := models.PubliclyVisibleListingsQuery(date.Now(r)).
		WhereEq("listings.public_id", reference).
		WhereEq("listing_revisions.cover_image_id", image).
		FirstInto(r, &row)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if !row.HasCoverImage() {
		return web.Abort(http.StatusNotFound)
	}

	file, err := storage.Use("local").ReadStream(r, "listing-covers/"+image)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	var closeOnce sync.Once
	closeFile := func() {
		closeOnce.Do(func() {
			_ = file.Close()
		})
	}

	var sniff [512]byte
	n, err := io.ReadFull(file, sniff[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		closeFile()
		return web.Fail(err)
	}
	header := sniff[:n]
	mimeType := sniffCoverMIME(header)
	if mimeType == "" {
		closeFile()
		return web.Abort(http.StatusNotFound)
	}

	r.AfterResponse(closeFile)

	return web.Stream(func(w io.Writer) error {
		defer closeFile()
		if len(header) > 0 {
			if _, err := w.Write(header); err != nil {
				return err
			}
		}
		_, err := io.Copy(w, file)
		return err
	}).
		WithHeader("Content-Type", mimeType).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", noStoreHeader)
}

func Sitemap(r *web.Request) *web.Response {
	now := date.Now(r)
	base := canonicalURL(r, "")

	return web.Stream(func(w io.Writer) error {
		if _, err := io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`); err != nil {
			return err
		}

		var lastID int64
		for {
			var rows []models.PublicListingRow
			if err := models.PubliclyVisibleListingsQuery(now).
				WhereGt("listing_revisions.id", lastID).
				OrderBy("listing_revisions.id").
				Limit(500).
				GetInto(r, &rows); err != nil {
				return err
			}
			if len(rows) == 0 {
				break
			}
			for _, row := range rows {
				if _, err := io.WriteString(w, "<url><loc>"); err != nil {
					return err
				}
				if err := xml.EscapeText(w, []byte(base+"/listings/"+row.PublicID.String())); err != nil {
					return err
				}
				if _, err := io.WriteString(w, "</loc></url>"); err != nil {
					return err
				}
			}
			lastID = rows[len(rows)-1].ID
		}

		_, err := io.WriteString(w, "</urlset>")
		return err
	}).
		WithHeader("Content-Type", "application/xml").
		WithHeader("Cache-Control", noStoreHeader)
}

func toPublicListing(row models.PublicListingRow) PublicListing {
	ref := row.PublicID.String()
	urlPath := "/listings/" + ref
	var bedrooms, bathrooms *int16
	if row.Category == "house" {
		bedrooms = row.Bedrooms
		bathrooms = row.Bathrooms
	}
	media := []PublicListingMedia{}
	if row.HasCoverImage() {
		media = []PublicListingMedia{{
			URL: urlPath + "/cover/" + row.CoverImageID.String(),
			Alt: *row.CoverImageAlt,
		}}
	}

	return PublicListing{
		Reference:   ref,
		URL:         urlPath,
		Title:       row.Title,
		Description: row.Description,
		Purpose:     row.Purpose,
		Category:    row.Category,
		City:        row.City,
		Area:        row.Area,
		Price: PublicListingPrice{
			Amount:       models.FormatPriceAmount(row.PriceUnits),
			Currency:     row.Currency,
			RentalPeriod: row.RentalPeriod,
		},
		Bedrooms:             bedrooms,
		Bathrooms:            bathrooms,
		Size:                 row.Size,
		SizeUnit:             row.SizeUnit,
		Media:                media,
		PublisherDisplayName: row.PublisherDisplayName,
	}
}

func applyDiscoverySort(query *db.Query, sortMode string, cursor *decodedCursor) *db.Query {
	backwards := cursor != nil && !cursor.PointsToNext

	switch sortMode {
	case "price_asc":
		if cursor != nil {
			cmpOp, tieOp := ">", ">"
			if backwards {
				cmpOp, tieOp = "<", "<"
			}
			query = query.WhereGroup(func(q *db.Query) *db.Query {
				return q.Where("listing_revisions.price_units", cmpOp, cursor.PriceUnits).
					OrWhereGroup(func(q *db.Query) *db.Query {
						return q.WhereEq("listing_revisions.price_units", cursor.PriceUnits).
							Where("listings.public_id", tieOp, cursor.PublicID)
					})
			})
		}
		if backwards {
			return query.OrderByDesc("listing_revisions.price_units").OrderByDesc("listings.public_id")
		}
		return query.OrderBy("listing_revisions.price_units").OrderBy("listings.public_id")
	case "price_desc":
		if cursor != nil {
			cmpOp, tieOp := "<", ">"
			if backwards {
				cmpOp, tieOp = ">", "<"
			}
			query = query.WhereGroup(func(q *db.Query) *db.Query {
				return q.Where("listing_revisions.price_units", cmpOp, cursor.PriceUnits).
					OrWhereGroup(func(q *db.Query) *db.Query {
						return q.WhereEq("listing_revisions.price_units", cursor.PriceUnits).
							Where("listings.public_id", tieOp, cursor.PublicID)
					})
			})
		}
		if backwards {
			return query.OrderBy("listing_revisions.price_units").OrderByDesc("listings.public_id")
		}
		return query.OrderByDesc("listing_revisions.price_units").OrderBy("listings.public_id")
	default:
		if cursor != nil {
			cmpOp, tieOp := "<", ">"
			if backwards {
				cmpOp, tieOp = ">", "<"
			}
			query = query.WhereGroup(func(q *db.Query) *db.Query {
				return q.Where("listing_revisions.approved_at", cmpOp, cursor.PublishedAt).
					OrWhereGroup(func(q *db.Query) *db.Query {
						return q.WhereEq("listing_revisions.approved_at", cursor.PublishedAt).
							Where("listings.public_id", tieOp, cursor.PublicID)
					})
			})
		}
		if backwards {
			return query.OrderBy("listing_revisions.approved_at").OrderByDesc("listings.public_id")
		}
		return query.OrderByDesc("listing_revisions.approved_at").OrderBy("listings.public_id")
	}
}

func sniffCoverMIME(data []byte) string {
	if len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")) {
		return "image/webp"
	}
	detected := http.DetectContentType(data)
	if detected == "image/png" || detected == "image/webp" {
		return detected
	}

	return ""
}
