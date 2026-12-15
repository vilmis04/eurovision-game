// Package memberships joins a group through its signed invite link.
package memberships

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type invitedGroup struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Create(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.Group](r, "group")
	if err != nil {
		return web.Fail(err)
	}

	isMember, err := models.IsGroupMember(r, &group, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Groups/Join", inertia.Props{
		"group":    invitedGroup{ID: group.ID, Name: group.Name},
		"isMember": isMember,
	})
}

// Store ignores a repeated join, so opening an invite twice is harmless.
func Store(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.Group](r, "group")
	if err != nil {
		return web.Fail(err)
	}

	_, err = db.Table("group_user").InsertOrIgnore(r, db.Values{
		"group_id":   group.ID,
		"user_id":    models.CurrentUser(r).ID,
		"created_at": date.Now(r),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "You've joined the group.")

	return web.RedirectRoute("groups.show", "group", &group)
}
