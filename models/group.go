package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type Group struct {
	ID        int64     `json:"id"`
	OwnerID   int64     `json:"ownerId"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`

	Owner   *User  `json:"owner,omitzero" model:"belongs_to,foreign_key=owner_id"`
	Members []User `json:"members,omitzero" model:"belongs_to_many"`
}

// ViewGroup hides groups from non-members as a 404, so group ids can't be probed.
func ViewGroup(group *Group) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		isMember, err := IsGroupMember(ctx, group, user)
		if err != nil {
			return err
		}
		if !isMember {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func DeleteGroup(group *Group) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == group.OwnerID)
	}
}

func InviteToGroup(group *Group) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == group.OwnerID)
	}
}

func IsGroupMember(ctx context.Context, group *Group, user *User) (bool, error) {
	return db.Table("group_user").WhereEq("group_id", group.ID).WhereEq("user_id", user.ID).Exists(ctx)
}
