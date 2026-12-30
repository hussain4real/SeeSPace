package publisher

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/session"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type pendingNameRequest struct {
	ID           int64  `db:"id" json:"id"`
	ProposedName string `db:"proposed_name" json:"proposed_name"`
}

type storeNameRequestForm struct {
	ProposedName string `json:"proposed_name"`
}

func (f *storeNameRequestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProposedName, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if err := models.ValidatePublisherDisplayName(field.String()); err != nil {
				return field.Fail(err.Error())
			}
			return nil
		})),
	)
}

type reviewNameRequestForm struct {
	Decision string `json:"decision"`
}

func (f *reviewNameRequestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In("approve", "reject")),
	)
}

func ShowDisplayName(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	pub, err := models.ApprovedPublishersQuery(date.Now(r)).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		return handlePublisherErr(err)
	}

	return renderDisplayNamePage(r, pub, false)
}

func ShowReviewDisplayName(r *web.Request) *web.Response {
	publisherID, ok := parseID(r.PathValue("publisher"))
	if !ok {
		return notFoundJSON()
	}

	user := models.CurrentUser(r)
	allowed, err := models.HasActiveNameReviewGrant(r, user.ID, publisherID)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return notFoundJSON()
	}

	pub, err := models.ApprovedPublishersQuery(date.Now(r)).
		WhereEq("id", publisherID).
		First(r)
	if err != nil {
		return handlePublisherErr(err)
	}

	return renderDisplayNamePage(r, pub, true)
}

func StoreNameRequest(r *web.Request) *web.Response {
	form, err := r.Validate[storeNameRequestForm]()
	if err != nil {
		return web.Fail(err)
	}

	name := strings.TrimSpace(form.ProposedName)
	if name == "" {
		return web.Invalid("proposed_name", models.ErrInvalidPublisherDisplayName.Error())
	}

	requestID, err := models.SubmitPublisherNameRequest(r, models.CurrentUser(r), name)
	if err != nil {
		return handlePublisherErr(err)
	}

	if r.ExpectsJSON() {
		return web.Created(map[string]any{"request_id": requestID})
	}

	return web.RedirectRoute("publisher.display-name")
}

func ReviewNameRequest(r *web.Request) *web.Response {
	publisherID, ok := parseID(r.PathValue("publisher"))
	if !ok {
		return notFoundJSON()
	}
	nameRequestID, ok := parseID(r.PathValue("nameRequest"))
	if !ok {
		return notFoundJSON()
	}

	form, err := r.Validate[reviewNameRequestForm]()
	if err != nil {
		return web.Fail(err)
	}

	reviewed, err := models.ReviewPublisherNameRequest(r, models.CurrentUser(r), publisherID, nameRequestID, form.Decision)
	if err != nil {
		return handlePublisherErr(err)
	}

	if !reviewed {
		if r.ExpectsJSON() {
			return web.JSON(map[string]string{"message": "This name request is no longer pending."}).
				WithStatus(http.StatusConflict).
				WithHeader("Cache-Control", "no-store, private")
		}
		var errs validation.Errors
		errs.Add("decision", "This request has changed. Review the current proposal before deciding.")
		r.Session().FlashErrors(session.DefaultBag, errs)
		return web.RedirectRoute("publisher.display-name.review", publisherID)
	}

	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"reviewed": true})
	}

	return web.RedirectRoute("publisher.display-name.review", publisherID)
}

func renderDisplayNamePage(r *web.Request, pub models.Publisher, review bool) *web.Response {
	var pendingRow pendingNameRequest
	var pending *pendingNameRequest
	err := db.Table("publisher_name_requests").
		Select("id", "proposed_name").
		WhereEq("publisher_id", pub.ID).
		WhereEq("status", "pending").
		OrderByDesc("id").
		FirstInto(r, &pendingRow)
	if err == nil {
		pending = &pendingRow
	} else if _, ok := errors.AsType[*db.NotFoundError](err); !ok {
		return web.Fail(err)
	}

	return inertia.Render("publisher/DisplayName", inertia.Props{
		"publisherId":  pub.ID,
		"approvedName": pub.ApprovedDisplayName,
		"pending":      pending,
		"review":       review,
	}).WithHeader("Cache-Control", "no-store, private")
}

func parseID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}

	return id, true
}

func handlePublisherErr(err error) *web.Response {
	if _, ok := errors.AsType[*db.NotFoundError](err); ok {
		return notFoundJSON()
	}
	if web.StatusOf(err) == http.StatusNotFound {
		return notFoundJSON()
	}

	return web.Fail(err)
}

func notFoundJSON() *web.Response {
	return web.JSON(map[string]string{"message": "Not found."}).
		WithStatus(http.StatusNotFound).
		WithHeader("Cache-Control", "no-store, private")
}
