package groups

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const inviteLifetime = 7 * 24 * time.Hour

type StoreGroup struct {
	Name string `json:"name"`
}

func (f *StoreGroup) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required,
			rule.Max(20),
			model.Unique[models.Group]().Where("owner_id", models.CurrentUser(r).ID),
		),
	), nil
}

type groupSummary struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	MemberCount int      `json:"memberCount"`
	Members     []string `json:"members"`
}

type groupHeader struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	userGroups, err := model.Related[models.Group](models.CurrentUser(r), "groups").
		WithQuery("members", orderMembers).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summaries := make([]groupSummary, 0, len(userGroups))
	for _, group := range userGroups {
		summaries = append(summaries, groupSummary{
			ID:          group.ID,
			Name:        group.Name,
			MemberCount: len(group.Members),
			Members:     usernamesOf(group.Members),
		})
	}

	return inertia.Render("Groups/Index", inertia.Props{"groups": summaries})
}

// Store creates the group with its owner as the first member.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreGroup]()
	if err != nil {
		return web.Fail(err)
	}

	group := models.Group{OwnerID: models.CurrentUser(r).ID, Name: form.Name}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &group); err != nil {
			return err
		}

		return model.Attach(ctx, &group, "members", group.OwnerID)
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("name", "The name has already been taken.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Group created.")

	return web.RedirectRoute("groups.show", "group", &group)
}

func Show(r *web.Request) *web.Response {
	group, err := model.Query[models.Group]().WithQuery("members", orderMembers).FromRoute(r, "group")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewGroup(&group)); err != nil {
		return web.Fail(err)
	}

	canInvite, err := auth.Can(r, models.InviteToGroup(&group))
	if err != nil {
		return web.Fail(err)
	}

	var inviteURL *string
	if canInvite {
		signedURL, err := urls.TemporarySignedRoute(r, "groups.join", inviteLifetime, "group", group.ID)
		if err != nil {
			return web.Fail(err)
		}
		inviteURL = &signedURL
	}

	return inertia.Render("Groups/Show", inertia.Props{
		"group":     groupHeader{ID: group.ID, Name: group.Name},
		"members":   usernamesOf(group.Members),
		"isOwner":   group.OwnerID == models.CurrentUser(r).ID,
		"inviteUrl": inviteURL,
	})
}

func Destroy(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.Group](r, "group")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewGroup(&group)); err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteGroup(&group)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &group); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf(`Group "%s" deleted.`, group.Name))

	return web.RedirectRoute("groups.index")
}

func orderMembers(query *model.Builder[models.User]) *model.Builder[models.User] {
	return query.OrderBy("username")
}

func usernamesOf(members []models.User) []string {
	usernames := make([]string, 0, len(members))
	for _, member := range members {
		usernames = append(usernames, member.Username)
	}

	return usernames
}
