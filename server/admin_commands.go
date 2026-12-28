package server

import (
	"context"
	"errors"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/config"
	"github.com/EdwinRincon/browersfc-api/domain"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence"
	"github.com/EdwinRincon/browersfc-api/pkg/orm"
	"gorm.io/gorm"
)

// InviteAdmin returns an invitation link for the administrator with the given email. It
// creates the account if needed, and gives the admin role to an existing one. It is how the
// first administrator gets access, and how the club recovers it if everybody loses theirs.
func InviteAdmin(ctx context.Context, db *gorm.DB, web config.Web, email string) (string, error) {
	role, err := persistence.NewRoleRepository(db).GetRoleByName(ctx, domain.RoleAdmin)
	if err != nil {
		return "", err
	}
	if role == nil {
		return "", errors.New("the admin role does not exist")
	}

	users := domainservice.NewUserDomainService(persistence.NewUserRepository(db))
	user, err := users.GetUserByUsername(ctx, email)
	switch {
	case errors.Is(err, domain.ErrRecordNotFound):
		user, err = users.CreateUser(ctx, &domain.User{Name: "Admin", LastName: "Browers", Username: email, RoleID: role.ID})
	case err == nil && user.RoleID != role.ID:
		user.RoleID = role.ID
		user, err = users.UpdateUser(ctx, user.ID, user)
	}
	if err != nil {
		return "", fmt.Errorf("prepare the administrator: %w", err)
	}

	passkeys := domainservice.NewPasskeyDomainService(persistence.NewUserRepository(db), persistence.NewPasskeyRepository(db),
		persistence.NewInvitationRepository(db), persistence.NewAuthChallengeRepository(db), nil)
	token, _, err := passkeys.CreateInvitation(ctx, user.ID)
	if err != nil {
		return "", err
	}
	return web.InvitationURL(token), nil
}

// RunInviteAdmin prints an invitation link for an administrator.
func RunInviteAdmin(ctx context.Context, email string) error {
	web, err := config.GetWeb()
	if err != nil {
		return err
	}
	db, err := orm.GetDBInstance()
	if err != nil {
		return err
	}
	link, err := InviteAdmin(ctx, db, web, email)
	if err != nil {
		return err
	}
	// Printed, not logged: the link gives access to the account
	fmt.Printf("\nInvitation link. It works once, for 24 hours. Do not share it:\n\n%s\n\n", link)
	return nil
}

// RunRemoveLegacyAccounts reports the accounts from the Google login, and deletes them if confirmed.
func RunRemoveLegacyAccounts(confirmed bool) error {
	db, err := orm.GetDBInstance()
	if err != nil {
		return err
	}
	found, err := orm.CountLegacyAccounts(db)
	if err != nil {
		return err
	}
	fmt.Printf("\nLegacy accounts: %d users, %d roles, %d players linked to a user.\n", found.Users, found.Roles, found.LinkedPlayers)
	if !confirmed {
		fmt.Print("Nothing was deleted. Make a backup and add -confirm to delete them permanently. The players stay.\n\n")
		return nil
	}
	if err := orm.RemoveLegacyAccounts(db); err != nil {
		return err
	}
	fmt.Print("Deleted.\n\n")
	return nil
}
