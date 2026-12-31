package marketplace

import (
	"encoding/base64"
	"encoding/json/v2"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/web"

	"app/models"
)

const (
	discoveryPageSize     = 12
	cursorTimeLayout      = "2006-01-02 15:04:05"
	cursorTimeMicroLayout = "2006-01-02 15:04:05.999999"
)

var (
	allowedDiscoveryKeys = []string{
		"purpose",
		"category",
		"city",
		"area",
		"currency",
		"rental_period",
		"min_price",
		"max_price",
		"bedrooms",
		"bathrooms",
		"sort",
		"cursor",
	}
	positiveIntRe       = regexp.MustCompile(`^[1-9][0-9]{0,4}$`)
	cursorPriceUnitsRe  = regexp.MustCompile(`^[0-9]{1,17}$`)
	cursorPublishedAtRe = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,6})?$`)
)

type discoveryFilters struct {
	Purpose      string
	Category     string
	City         string
	Area         string
	Currency     string
	RentalPeriod string
	MinPrice     string
	MaxPrice     string
	MinPriceUnit int64
	MaxPriceUnit int64
	HasMinPrice  bool
	HasMaxPrice  bool
	Bedrooms     int32
	Bathrooms    int32
	HasBedrooms  bool
	HasBathrooms bool
	Sort         string
	CursorRaw    string
	Cursor       *decodedCursor
	CanonicalMap map[string]string
}

type decodedCursor struct {
	PointsToNext bool
	PublicID     uuid.UUID
	PublishedAt  time.Time
	PriceUnits   int64
}

type discoveryErrors struct {
	fields map[string][]string
	order  []string
}

func (e *discoveryErrors) add(field, message string) {
	if e.fields == nil {
		e.fields = map[string][]string{}
	}
	if _, exists := e.fields[field]; !exists {
		e.order = append(e.order, field)
	}
	e.fields[field] = append(e.fields[field], message)
}

func (e *discoveryErrors) hasAny() bool {
	return len(e.order) > 0
}

func (e *discoveryErrors) flat() []string {
	var out []string
	for _, field := range e.order {
		out = append(out, e.fields[field]...)
	}

	return out
}

func parseAndValidateDiscovery(r *web.Request) (discoveryFilters, *discoveryErrors) {
	var errs discoveryErrors
	raw := map[string]string{}
	query := r.URL.Query()

	for key, values := range query {
		baseKey := key
		isBracket := false
		if idx := strings.IndexByte(key, '['); idx >= 0 {
			baseKey = key[:idx]
			isBracket = true
		}
		if !slices.Contains(allowedDiscoveryKeys, baseKey) {
			continue
		}
		if isBracket || len(values) > 1 {
			errs.add(baseKey, "The "+strings.ReplaceAll(baseKey, "_", " ")+" field must be a single value.")
			continue
		}
		if trimmed := strings.TrimSpace(values[0]); trimmed != "" {
			raw[baseKey] = trimmed
		}
	}

	filters := discoveryFilters{
		Purpose:      raw["purpose"],
		Category:     raw["category"],
		City:         raw["city"],
		Area:         raw["area"],
		Currency:     raw["currency"],
		RentalPeriod: raw["rental_period"],
		MinPrice:     raw["min_price"],
		MaxPrice:     raw["max_price"],
		Sort:         raw["sort"],
		CursorRaw:    raw["cursor"],
		CanonicalMap: map[string]string{},
	}

	priceComparison := filters.MinPrice != "" || filters.MaxPrice != "" || filters.Sort == "price_asc" || filters.Sort == "price_desc"

	if filters.Purpose == "" {
		if priceComparison {
			errs.add("purpose", "The purpose field is required.")
		}
	} else if !slices.Contains(models.MarketplacePurposes, filters.Purpose) {
		errs.add("purpose", "The selected purpose is invalid.")
	}

	if filters.Category != "" && !slices.Contains(models.MarketplaceCategories, filters.Category) {
		errs.add("category", "The selected category is invalid.")
	}

	if utf8.RuneCountInString(filters.City) > 100 {
		errs.add("city", "The city field must not be greater than 100 characters.")
	}
	if utf8.RuneCountInString(filters.Area) > 100 {
		errs.add("area", "The area field must not be greater than 100 characters.")
	}

	if filters.Currency == "" {
		if priceComparison {
			errs.add("currency", "The currency field is required.")
		}
	} else if !slices.Contains(models.MarketplaceCurrencies, filters.Currency) {
		errs.add("currency", "The selected currency is invalid.")
	}

	if filters.Purpose == "sale" && filters.RentalPeriod != "" {
		errs.add("rental_period", "The rental period field is prohibited when purpose is sale.")
	} else if filters.RentalPeriod == "" {
		if priceComparison && filters.Purpose == "rent" {
			errs.add("rental_period", "The rental period field is required.")
		}
	} else if !slices.Contains(models.MarketplaceRentalPeriods, filters.RentalPeriod) {
		errs.add("rental_period", "The selected rental period is invalid.")
	}

	if filters.MinPrice != "" {
		units, err := models.ParsePriceUnits(filters.MinPrice)
		if err != nil {
			errs.add("min_price", "The min price field format is invalid.")
		} else {
			filters.MinPriceUnit = units
			filters.HasMinPrice = true
		}
	}
	if filters.MaxPrice != "" {
		units, err := models.ParsePriceUnits(filters.MaxPrice)
		if err != nil {
			errs.add("max_price", "The max price field format is invalid.")
		} else {
			filters.MaxPriceUnit = units
			filters.HasMaxPrice = true
		}
	}

	if v := raw["bedrooms"]; v != "" {
		n, ok := parseFilterCount(v)
		if !ok {
			errs.add("bedrooms", "The bedrooms field must be an integer between 1 and 65535.")
		} else {
			filters.Bedrooms = n
			filters.HasBedrooms = true
		}
	}
	if v := raw["bathrooms"]; v != "" {
		n, ok := parseFilterCount(v)
		if !ok {
			errs.add("bathrooms", "The bathrooms field must be an integer between 1 and 65535.")
		} else {
			filters.Bathrooms = n
			filters.HasBathrooms = true
		}
	}

	if filters.Sort != "" && filters.Sort != "newest" && filters.Sort != "price_asc" && filters.Sort != "price_desc" {
		errs.add("sort", "The selected sort is invalid.")
	}
	if utf8.RuneCountInString(filters.CursorRaw) > 1024 {
		errs.add("cursor", "The cursor field must not be greater than 1024 characters.")
	}

	if (raw["bedrooms"] != "" || raw["bathrooms"] != "") && filters.Category != "house" {
		errs.add("category", "Choose houses when filtering bedrooms or bathrooms.")
	}
	if !errs.hasAny() && filters.HasMinPrice && filters.HasMaxPrice && filters.MinPriceUnit > filters.MaxPriceUnit {
		errs.add("max_price", "The maximum price must be at least the minimum price.")
	}
	if !errs.hasAny() && filters.CursorRaw != "" {
		priceSort := filters.Sort == "price_asc" || filters.Sort == "price_desc"
		cursor, ok := decodeCursor(filters.CursorRaw, priceSort)
		if !ok {
			errs.add("cursor", "Invalid pagination cursor.")
		} else {
			filters.Cursor = cursor
		}
	}

	if errs.hasAny() {
		return filters, &errs
	}

	for _, key := range allowedDiscoveryKeys {
		if val := raw[key]; val != "" {
			filters.CanonicalMap[key] = val
		}
	}

	return filters, nil
}

func parseFilterCount(value string) (int32, bool) {
	if !positiveIntRe.MatchString(value) {
		return 0, false
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > 65535 {
		return 0, false
	}

	return int32(n), true
}

func decodeCursor(encoded string, priceSort bool) (*decodedCursor, bool) {
	decodedBytes, err := decodeCursorBase64(encoded)
	if err != nil {
		return nil, false
	}

	var payload map[string]any
	if err := json.Unmarshal(decodedBytes, &payload); err != nil || payload == nil {
		return nil, false
	}

	pointsToNext, ok := payload["_pointsToNextItems"].(bool)
	if !ok {
		return nil, false
	}
	publicIDStr, ok := payload["public_id"].(string)
	if !ok {
		return nil, false
	}
	publicID, err := uuid.Parse(publicIDStr)
	if err != nil {
		return nil, false
	}

	cursor := &decodedCursor{
		PointsToNext: pointsToNext,
		PublicID:     publicID,
	}
	if priceSort {
		rawUnits, exists := payload["sort_price_units"]
		if !exists {
			return nil, false
		}
		units, ok := parseCursorUnits(rawUnits)
		if !ok {
			return nil, false
		}
		cursor.PriceUnits = units
		return cursor, true
	}

	publishedStr, ok := payload["published_at"].(string)
	if !ok || !cursorPublishedAtRe.MatchString(publishedStr) {
		return nil, false
	}
	layout := cursorTimeLayout
	if strings.ContainsRune(publishedStr, '.') {
		layout = cursorTimeMicroLayout
	}
	ts, err := time.Parse(layout, publishedStr)
	if err != nil {
		return nil, false
	}
	cursor.PublishedAt = ts.UTC()

	return cursor, true
}

func decodeCursorBase64(encoded string) ([]byte, error) {
	normalized := strings.ReplaceAll(strings.ReplaceAll(encoded, "-", "+"), "_", "/")
	if rem := len(normalized) % 4; rem != 0 {
		normalized += strings.Repeat("=", 4-rem)
	}

	return base64.StdEncoding.DecodeString(normalized)
}

func parseCursorUnits(raw any) (int64, bool) {
	var text string
	switch v := raw.(type) {
	case string:
		text = v
	case float64:
		if v < 0 || v != float64(int64(v)) {
			return 0, false
		}
		text = strconv.FormatInt(int64(v), 10)
	default:
		return 0, false
	}
	if !cursorPriceUnitsRe.MatchString(text) {
		return 0, false
	}
	units, err := strconv.ParseInt(text, 10, 64)
	if err != nil || units < 0 {
		return 0, false
	}

	return units, true
}

func encodeCursor(row models.PublicListingRow, priceSort, pointsToNext bool) string {
	payload := map[string]any{
		"public_id":          row.PublicID.String(),
		"_pointsToNextItems": pointsToNext,
	}
	if priceSort {
		payload["sort_price_units"] = strconv.FormatInt(row.PriceUnits, 10)
	} else {
		ts := row.ApprovedAt.UTC()
		if ts.Nanosecond() == 0 {
			payload["published_at"] = ts.Format(cursorTimeLayout)
		} else {
			payload["published_at"] = ts.Format(cursorTimeMicroLayout)
		}
	}
	data, _ := json.Marshal(payload)

	return base64.RawURLEncoding.EncodeToString(data)
}

func buildCanonicalIndexPath(filters map[string]string) string {
	if len(filters) == 0 {
		return "/listings"
	}

	keys := make([]string, 0, len(filters))
	for k, v := range filters {
		if v != "" {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return "/listings"
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		encodedKey := strings.ReplaceAll(url.QueryEscape(k), "+", "%20")
		encodedVal := strings.ReplaceAll(url.QueryEscape(filters[k]), "+", "%20")
		parts = append(parts, encodedKey+"="+encodedVal)
	}

	return "/listings?" + strings.Join(parts, "&")
}
