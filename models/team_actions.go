package models

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func CreateTeam(ctx context.Context, user *User, name string, isPersonal bool) (Team, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (Team, error) {
		lockedUser, err := LockUserForWrite(ctx, user.ID)
		if err != nil {
			return Team{}, fmt.Errorf("locking user %d to create team: %w", user.ID, err)
		}

		team := Team{
			Name:       name,
			IsPersonal: isPersonal,
		}
		if err := model.Create(ctx, &team); err != nil {
			return Team{}, fmt.Errorf("creating team: %w", err)
		}

		membership := Membership{
			TeamID: team.ID,
			UserID: lockedUser.ID,
			Role:   TeamRoleOwner,
		}
		if err := model.Create(ctx, &membership); err != nil {
			return Team{}, fmt.Errorf("creating owner membership for team %d: %w", team.ID, err)
		}

		if _, err := lockedUser.SwitchTeam(ctx, team); err != nil {
			return Team{}, err
		}
		user.CurrentTeamID = lockedUser.CurrentTeamID
		user.CurrentTeam = lockedUser.CurrentTeam

		return team, nil
	})
}

// DeleteTeam enforces lock ordering (users -> team -> memberships) and rejects
// concurrent membership or current_team_id drift before soft-deleting...
func DeleteTeam(ctx context.Context, actor *User, team Team, confirmName string) error {
	currentIDs, err := db.Table("users").
		WhereEq("current_team_id", team.ID).
		Pluck[int64](ctx, "id")
	if err != nil {
		return fmt.Errorf("collecting users currently on team %d: %w", team.ID, err)
	}
	memberIDs, err := db.Table("team_members").
		WhereEq("team_id", team.ID).
		Pluck[int64](ctx, "user_id")
	if err != nil {
		return fmt.Errorf("collecting members on team %d: %w", team.ID, err)
	}

	affectedIDs := uniqueSortedIDs(append(append(currentIDs, memberIDs...), actor.ID))

	return db.Transaction(ctx, func(ctx context.Context) error {
		affectedUsers, err := model.Query[User]().
			WhereIn("id", affectedIDs).
			OrderBy("id").
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return fmt.Errorf("locking affected users for team %d deletion: %w", team.ID, err)
		}

		lockedTeam, err := ActiveTeamsQuery().
			WhereEq("id", team.ID).
			LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}

		memberships, err := model.Query[Membership]().
			WhereEq("team_id", lockedTeam.ID).
			OrderBy("id").
			LockForUpdate().
			Get(ctx)
		if err != nil {
			return fmt.Errorf("locking memberships for team %d: %w", lockedTeam.ID, err)
		}

		lockedActor, ok := findUserByID(affectedUsers, actor.ID)
		if !ok {
			return auth.Deny("")
		}
		if err := CanDeleteTeam(&lockedTeam)(ctx, &lockedActor); err != nil {
			return err
		}
		if confirmName != lockedTeam.Name {
			return inputError("name", "The team name does not match.")
		}

		// Never acquire a newly discovered user lock after the team lock...
		lockedUserSet := make(map[int64]struct{}, len(affectedUsers))
		for _, u := range affectedUsers {
			lockedUserSet[u.ID] = struct{}{}
		}
		freshCurrentIDs, err := db.Table("users").
			WhereEq("current_team_id", lockedTeam.ID).
			Pluck[int64](ctx, "id")
		if err != nil {
			return fmt.Errorf("rechecking users on team %d: %w", lockedTeam.ID, err)
		}
		for _, m := range memberships {
			if _, exists := lockedUserSet[m.UserID]; !exists {
				return inputError("name", "Team membership changed. Please review the team and try again.")
			}
		}
		for _, id := range freshCurrentIDs {
			if _, exists := lockedUserSet[id]; !exists {
				return inputError("name", "Team membership changed. Please review the team and try again.")
			}
		}

		for i := range affectedUsers {
			u := &affectedUsers[i]
			if !u.IsCurrentTeam(lockedTeam) {
				continue
			}

			var fallback *Team
			if u.ID == actor.ID {
				fallback, err = u.FallbackTeam(ctx, &lockedTeam.ID)
			} else {
				fallback, err = u.PersonalTeam(ctx)
			}
			if err != nil {
				return err
			}
			if fallback != nil {
				if _, err := u.SwitchTeam(ctx, *fallback); err != nil {
					return err
				}
				if u.ID == actor.ID {
					actor.CurrentTeamID = u.CurrentTeamID
					actor.CurrentTeam = u.CurrentTeam
				}
			}
		}

		if _, err := db.Table("team_invitations").WhereEq("team_id", lockedTeam.ID).Delete(ctx); err != nil {
			return fmt.Errorf("deleting invitations for team %d: %w", lockedTeam.ID, err)
		}
		if _, err := db.Table("team_members").WhereEq("team_id", lockedTeam.ID).Delete(ctx); err != nil {
			return fmt.Errorf("deleting memberships for team %d: %w", lockedTeam.ID, err)
		}

		return model.Update(ctx, &lockedTeam, db.Values{"deleted_at": date.Now(ctx)})
	})
}

// DeleteAccount verifies sole-owner constraints across active teams, closes any
// linked publisher account preserving audit history, and deletes the user...
func DeleteAccount(ctx context.Context, user *User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		lockedUser, err := LockUserForWrite(ctx, user.ID)
		if err != nil {
			return fmt.Errorf("locking user %d for account deletion: %w", user.ID, err)
		}

		teamIDs, err := db.Table("team_members").
			WhereEq("user_id", lockedUser.ID).
			OrderBy("team_id").
			Pluck[int64](ctx, "team_id")
		if err != nil {
			return fmt.Errorf("collecting team memberships for user %d: %w", lockedUser.ID, err)
		}

		if len(teamIDs) > 0 {
			teams, err := ActiveTeamsQuery().
				WhereIn("id", uniqueSortedIDs(teamIDs)).
				OrderBy("id").
				LockForUpdate().
				Get(ctx)
			if err != nil {
				return fmt.Errorf("locking teams for user %d account deletion: %w", lockedUser.ID, err)
			}

			for _, team := range teams {
				memberships, err := model.Query[Membership]().
					WhereEq("team_id", team.ID).
					OrderBy("id").
					LockForUpdate().
					Get(ctx)
				if err != nil {
					return fmt.Errorf("locking memberships for team %d: %w", team.ID, err)
				}

				var actorMembership *Membership
				hasOtherOwner := false
				otherCount := 0
				for i := range memberships {
					m := &memberships[i]
					if m.UserID == lockedUser.ID {
						actorMembership = m
						continue
					}
					otherCount++
					if m.Role == TeamRoleOwner {
						hasOtherOwner = true
					}
				}
				if actorMembership == nil || actorMembership.Role != TeamRoleOwner || hasOtherOwner {
					continue
				}
				if team.IsPersonal && otherCount == 0 {
					continue
				}

				if team.IsPersonal {
					return inputError("account", fmt.Sprintf(
						"Your personal team \"%s\" has other members and you are its only owner. Resolve its ownership before deleting your account. Personal teams cannot be closed here.",
						team.Name,
					))
				}

				return inputError("account", fmt.Sprintf(
					"You are the only owner of \"%s\". Transfer ownership or explicitly close this team in Team settings before deleting your account. Ownership transfer is not yet available here.",
					team.Name,
				))
			}
		}

		if err := closePublisherAccount(ctx, lockedUser.ID); err != nil {
			return err
		}

		return model.Delete(ctx, &lockedUser)
	})
}

func uniqueSortedIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	sorted := slices.Clone(ids)
	slices.Sort(sorted)

	return slices.Compact(sorted)
}

func findUserByID(users []User, id int64) (User, bool) {
	for _, u := range users {
		if u.ID == id {
			return u, true
		}
	}

	return User{}, false
}

func inputError(field, message string) error {
	return &web.InputError{
		Fields: validation.Errors{
			{Field: field, Messages: []string{message}},
		},
	}
}
