package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func groupPath(group models.Group) string {
	return fmt.Sprintf("/groups/%d", group.ID)
}

func groupForm(name string) url.Values {
	return url.Values{"name": {name}}
}

// invitePath reads the invite link from the owner's group page, as the path and signed query a request needs.
func invitePath(t *testing.T, client *laraveltest.Client, owner models.User, group models.Group) string {
	t.Helper()

	inviteURL := client.ActingAs(&owner).Get(groupPath(group)).Prop[string]("inviteUrl")
	parsed, err := url.Parse(inviteURL)
	if err != nil {
		t.Fatal(err)
	}

	return parsed.RequestURI()
}

func TestTheGroupsPageListsOnlyTheUsersGroups(t *testing.T) {
	client := tests.New(t)
	anna := client.Create(factories.User, func(user *models.User) { user.Username = "anna" })
	ben := client.Create(factories.User, func(user *models.User) { user.Username = "ben" })
	office := client.Create(factories.Group.For("owner", ben), func(group *models.Group) { group.Name = "Office" })
	fans := client.Create(factories.Group.For("owner", anna), func(group *models.Group) { group.Name = "Fans" })
	client.Create(factories.Group, func(group *models.Group) { group.Name = "Strangers" })
	joinGroup(t, client, office, anna)

	client.ActingAs(&anna).Get("/groups").
		AssertOK().
		AssertInertia("Groups/Index").
		AssertProp("groups", []map[string]any{
			{"id": fans.ID, "name": "Fans", "memberCount": 1, "members": []string{"anna"}},
			{"id": office.ID, "name": "Office", "memberCount": 2, "members": []string{"anna", "ben"}},
		})
}

func TestAUserInNoGroupsSeesAnEmptyList(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/groups").AssertProp("groups", []any{})
}

func TestCreatingAGroupMakesTheUserItsOwnerAndFirstMember(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	response := client.ActingAs(&user).Post("/groups", groupForm("Eurovision fans"))

	client.AssertDatabaseHas("groups", db.Values{"owner_id": user.ID, "name": "Eurovision fans"})
	group, err := model.Query[models.Group]().WhereEq("name", "Eurovision fans").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	response.AssertRedirect(groupPath(group)).AssertFlash("toast", "Group created.")
	client.AssertDatabaseHas("group_user", db.Values{"group_id": group.ID, "user_id": user.ID})
}

func TestCreatingAGroupRejectsAnInvalidName(t *testing.T) {
	cases := []struct {
		rule string
		name string
	}{
		{"an empty name", ""},
		{"a blank name", "   "},
		{"a name over 20 characters", strings.Repeat("a", 21)},
	}

	for _, testCase := range cases {
		t.Run(testCase.rule, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)

			client.ActingAs(&user).From("/groups").Post("/groups", groupForm(testCase.name)).
				AssertRedirectBackWithErrors("name")

			client.AssertDatabaseEmpty("groups")
		})
	}
}

func TestGroupNamesAreUniquePerOwner(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	otherOwner := client.Create(factories.User)
	client.Create(factories.Group.For("owner", owner), func(group *models.Group) { group.Name = "Fans" })

	client.ActingAs(&owner).From("/groups").Post("/groups", groupForm("Fans")).AssertRedirectBackWithErrors("name")
	client.ActingAs(&otherOwner).From("/groups").Post("/groups", groupForm("Fans")).AssertInertia("Groups/Show")

	client.AssertDatabaseCount("groups", 2)
}

func TestMembersCanSeeAGroupAndOthersGetANotFound(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(user *models.User) { user.Username = "anna" })
	member := client.Create(factories.User, func(user *models.User) { user.Username = "ben" })
	stranger := client.Create(factories.User)
	group := client.Create(factories.Group.For("owner", owner), func(group *models.Group) { group.Name = "Fans" })
	joinGroup(t, client, group, member)

	client.ActingAs(&member).Get(groupPath(group)).
		AssertOK().
		AssertInertia("Groups/Show").
		AssertProp("group", map[string]any{"id": group.ID, "name": "Fans"}).
		AssertProp("members", []string{"anna", "ben"}).
		AssertProp("isOwner", false).
		AssertProp("inviteUrl", nil)

	client.ActingAs(&stranger).Get(groupPath(group)).AssertNotFound()
	client.ActingAs(&stranger).Get("/groups/999999").AssertNotFound()
}

func TestOnlyTheOwnersPageHasTheInviteLink(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	group := client.Create(factories.Group.For("owner", owner))

	client.ActingAs(&owner).Get(groupPath(group)).AssertProp("isOwner", true)
	path := invitePath(t, client, owner, group)

	if !strings.HasPrefix(path, groupPath(group)+"/join?") || !strings.Contains(path, "signature=") || !strings.Contains(path, "expires=") {
		t.Errorf("want a signed, expiring join link, got %s", path)
	}
}

func TestTheOwnerCanDeleteAGroup(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	group := client.Create(factories.Group.For("owner", owner), func(group *models.Group) { group.Name = "Fans" })

	client.ActingAs(&owner).Delete(groupPath(group)).
		AssertRedirect("/groups").
		AssertFlash("toast", `Group "Fans" deleted.`)

	client.AssertDatabaseMissing("groups", db.Values{"id": group.ID})
	client.AssertDatabaseEmpty("group_user")
}

func TestOnlyTheOwnerCanDeleteAGroup(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	member := client.Create(factories.User)
	stranger := client.Create(factories.User)
	group := client.Create(factories.Group.For("owner", owner))
	joinGroup(t, client, group, member)

	client.ActingAs(&member).Delete(groupPath(group)).AssertForbidden()
	client.ActingAs(&stranger).Delete(groupPath(group)).AssertNotFound()

	client.AssertDatabaseHas("groups", db.Values{"id": group.ID})
}

func TestAnInviteShowsTheJoinPageAndJoiningAddsTheUserOnce(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	invitee := client.Create(factories.User)
	group := client.Create(factories.Group.For("owner", owner), func(group *models.Group) { group.Name = "Fans" })
	path := invitePath(t, client, owner, group)

	client.ActingAs(&invitee).Get(path).
		AssertOK().
		AssertInertia("Groups/Join").
		AssertProp("group", map[string]any{"id": group.ID, "name": "Fans"}).
		AssertProp("isMember", false)

	client.ActingAs(&invitee).Post(path, nil).AssertRedirect(groupPath(group)).AssertFlash("toast", "You've joined the group.")
	client.ActingAs(&invitee).Post(path, nil).AssertRedirect(groupPath(group))

	client.AssertDatabaseCount("group_user", 2)
	client.AssertDatabaseHas("group_user", db.Values{"group_id": group.ID, "user_id": invitee.ID})
	client.ActingAs(&invitee).Get(path).AssertProp("isMember", true)
}

func TestATamperedOrExpiredInviteIsForbidden(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	invitee := client.Create(factories.User)
	group := client.Create(factories.Group.For("owner", owner))
	otherGroup := client.Create(factories.Group.For("owner", owner))
	path := invitePath(t, client, owner, group)

	client.ActingAs(&invitee).Get(strings.Replace(path, groupPath(group), groupPath(otherGroup), 1)).AssertForbidden()
	client.ActingAs(&invitee).Get(path+"0").AssertForbidden().AssertProp("error.message", "Invalid signature.")
	client.ActingAs(&invitee).Get(groupPath(group) + "/join").AssertForbidden()

	client.Travel(7*24*time.Hour - time.Minute)
	client.ActingAs(&invitee).Get(path).AssertOK()
	client.Travel(2 * time.Minute)
	client.ActingAs(&invitee).Get(path).AssertForbidden().AssertProp("error.message", "This link has expired.")
	client.ActingAs(&invitee).Post(path, nil).AssertForbidden()

	client.AssertDatabaseMissing("group_user", db.Values{"user_id": invitee.ID})
}

func TestAGuestOpeningAnInviteLandsBackOnTheJoinPageAfterLoggingIn(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	invitee := client.Create(factories.User)
	group := client.Create(factories.Group.For("owner", owner))
	path := invitePath(t, client, owner, group)

	guest := client.NewBrowser()
	guest.Get(path).AssertRedirect("/login")
	guest.Post("/login", url.Values{"username": {invitee.Username}, "password": {"password"}}).
		AssertRedirectContains(groupPath(group) + "/join?")
	guest.Get(path).AssertOK().AssertInertia("Groups/Join")
}
