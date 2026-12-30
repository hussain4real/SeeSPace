package models

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

var ErrInvalidPublisherDisplayName = errors.New("The name must be between 1 and 160 characters, contain a visible character, and contain no control characters.")

func ValidatePublisherDisplayName(name string) error {
	count := utf8.RuneCountInString(name)
	if count == 0 || count > 160 {
		return ErrInvalidPublisherDisplayName
	}

	hasVisible := false
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.C, r) {
			return ErrInvalidPublisherDisplayName
		}
		if !unicode.IsSpace(r) && !unicode.Is(unicode.Z, r) {
			hasVisible = true
		}
	}
	if !hasVisible {
		return ErrInvalidPublisherDisplayName
	}

	return nil
}

func HasActiveNameReviewGrant(ctx context.Context, actorID, publisherID int64) (bool, error) {
	publisher, err := ApprovedPublishersQuery(date.Now(ctx)).WhereEq("id", publisherID).First(ctx)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return false, nil
		}

		return false, err
	}
	if publisher.UserID != nil && *publisher.UserID == actorID {
		return false, nil
	}

	return db.Table("publisher_name_reviewers").
		WhereEq("publisher_id", publisherID).
		WhereEq("user_id", actorID).
		WhereNull("revoked_at").
		Exists(ctx)
}

func SubmitPublisherNameRequest(ctx context.Context, actor *User, name string) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		if _, err := LockUserForWrite(ctx, actor.ID); err != nil {
			return 0, fmt.Errorf("locking user %d for name request: %w", actor.ID, err)
		}

		now := date.Now(ctx)
		publisher, err := ApprovedPublishersQuery(now).
			WhereEq("user_id", actor.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return 0, err
		}

		if _, err := db.Table("publisher_name_requests").
			WhereEq("publisher_id", publisher.ID).
			WhereEq("status", "pending").
			Update(ctx, db.Values{
				"status":     "superseded",
				"decided_at": now,
			}); err != nil {
			return 0, fmt.Errorf("superseding pending name requests for publisher %d: %w", publisher.ID, err)
		}

		requestID, err := db.Table("publisher_name_requests").InsertGetID(ctx, db.Values{
			"publisher_id":  publisher.ID,
			"proposed_name": name,
			"status":        "pending",
			"created_at":    now,
		})
		if err != nil {
			return 0, fmt.Errorf("creating publisher name request: %w", err)
		}

		if err := insertPublisherAuditEvent(ctx, publisher.ID, actor.ID, "name_requested", &requestID); err != nil {
			return 0, err
		}

		return requestID, nil
	})
}

func ReviewPublisherNameRequest(ctx context.Context, actor *User, publisherID, requestID int64, decision string) (bool, error) {
	if decision != "approve" && decision != "reject" {
		return false, inputError("decision", "The selected decision is invalid.")
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		if _, err := LockUserForWrite(ctx, actor.ID); err != nil {
			return false, fmt.Errorf("locking reviewer %d: %w", actor.ID, err)
		}

		now := date.Now(ctx)
		publisher, err := ApprovedPublishersQuery(now).
			WhereEq("id", publisherID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return false, err
		}
		if publisher.UserID != nil && *publisher.UserID == actor.ID {
			return false, web.Errorf(http.StatusNotFound, "Not found.")
		}

		// Fail closed: no default grant, provisioning endpoint, or team inheritance...
		grantExists, err := db.Table("publisher_name_reviewers").
			WhereEq("publisher_id", publisherID).
			WhereEq("user_id", actor.ID).
			WhereNull("revoked_at").
			LockForUpdate().
			Exists(ctx)
		if err != nil {
			return false, err
		}
		if !grantExists {
			return false, web.Errorf(http.StatusNotFound, "Not found.")
		}

		type requestRow struct {
			ID           int64  `db:"id"`
			ProposedName string `db:"proposed_name"`
			Status       string `db:"status"`
		}
		var req requestRow
		if err := db.Table("publisher_name_requests").
			Select("id", "proposed_name", "status").
			WhereEq("publisher_id", publisherID).
			WhereEq("id", requestID).
			LockForUpdate().
			FirstInto(ctx, &req); err != nil {
			return false, err
		}
		if req.Status != "pending" {
			return false, nil
		}

		status := "rejected"
		event := "name_rejected"
		if decision == "approve" {
			status = "approved"
			event = "name_approved"
			// Direct table update is the sole path that bypasses Publisher.Updating...
			if _, err := db.Table("publishers").
				WhereEq("id", publisherID).
				Update(ctx, db.Values{
					"approved_display_name":    req.ProposedName,
					"display_name_approved_at": now,
				}); err != nil {
				return false, fmt.Errorf("approving display name for publisher %d: %w", publisherID, err)
			}
		}

		if _, err := db.Table("publisher_name_requests").
			WhereEq("id", requestID).
			Update(ctx, db.Values{
				"status":     status,
				"decided_at": now,
			}); err != nil {
			return false, fmt.Errorf("deciding name request %d: %w", requestID, err)
		}

		if err := insertPublisherAuditEvent(ctx, publisherID, actor.ID, event, &requestID); err != nil {
			return false, err
		}

		return true, nil
	})
}

func closePublisherAccount(ctx context.Context, actorID int64) error {
	publisher, err := model.Query[Publisher]().
		WhereEq("user_id", actorID).
		LockForUpdate().
		First(ctx)
	if err != nil {
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return nil
		}

		return fmt.Errorf("locking publisher for user %d: %w", actorID, err)
	}

	now := date.Now(ctx)
	assetIDs, err := db.Table("property_assets").
		WhereEq("publisher_id", publisher.ID).
		OrderBy("id").
		LockForUpdate().
		Pluck[int64](ctx, "id")
	if err != nil {
		return fmt.Errorf("locking property assets for publisher %d: %w", publisher.ID, err)
	}
	if len(assetIDs) > 0 {
		if _, err := db.Table("listings").
			WhereIn("property_asset_id", assetIDs).
			WhereNull("withdrawn_at").
			Update(ctx, db.Values{"withdrawn_at": now}); err != nil {
			return fmt.Errorf("withdrawing listings for publisher %d: %w", publisher.ID, err)
		}
	}

	if _, err := db.Table("publishers").
		WhereEq("id", publisher.ID).
		WhereNull("revoked_at").
		Update(ctx, db.Values{"revoked_at": now}); err != nil {
		return fmt.Errorf("revoking publisher %d: %w", publisher.ID, err)
	}

	if _, err := db.Table("publisher_name_requests").
		WhereEq("publisher_id", publisher.ID).
		WhereEq("status", "pending").
		Update(ctx, db.Values{
			"status":     "cancelled",
			"decided_at": now,
		}); err != nil {
		return fmt.Errorf("cancelling name requests for publisher %d: %w", publisher.ID, err)
	}

	return insertPublisherAuditEvent(ctx, publisher.ID, actorID, "account_closed", nil)
}

func insertPublisherAuditEvent(ctx context.Context, publisherID, actorID int64, event string, requestID *int64) error {
	if err := db.Table("publisher_audit_events").Insert(ctx, db.Values{
		"publisher_id":    publisherID,
		"actor_id":        actorID,
		"event":           event,
		"name_request_id": requestID,
		"created_at":      date.Now(ctx),
	}); err != nil {
		return fmt.Errorf("recording publisher audit event %q: %w", event, err)
	}

	return nil
}
