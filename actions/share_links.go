package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrShareLinkUnavailable = errors.New("share link is not available")

func CreateShareLink(ctx context.Context, gameID, createdByUserID, scope string, expiresAt *time.Time) (*models.GameShareLink, string, error) {
	if scope != models.ShareScopeJoin && scope != models.ShareScopeWatch {
		return nil, "", fmt.Errorf("invalid share link scope %q", scope)
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, "", err
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	link := models.GameShareLink{
		GameID:          gameID,
		CreatedByUserID: &createdByUserID,
		TokenHash:       HashShareToken(token),
		Scope:           scope,
		ExpiresAt:       expiresAt,
	}
	if err := model.Create(ctx, &link); err != nil {
		return nil, "", err
	}

	return &link, token, nil
}

func RevokeShareLink(ctx context.Context, gameID, linkID string) error {
	link, err := model.Query[models.GameShareLink]().
		WhereEq("game_id", gameID).
		WhereEq("id", linkID).
		First(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx).UTC()
	link.RevokedAt = &now
	return model.Save(ctx, &link)
}

func ResolveShareLink(ctx context.Context, token string) (*models.GameShareLink, error) {
	if token == "" {
		return nil, ErrShareLinkUnavailable
	}
	link, err := model.Query[models.GameShareLink]().
		WhereEq("token_hash", HashShareToken(token)).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, ErrShareLinkUnavailable
		}
		return nil, err
	}
	now := date.Now(ctx).UTC()
	if link.RevokedAt != nil || (link.ExpiresAt != nil && !link.ExpiresAt.After(now)) {
		return nil, ErrShareLinkUnavailable
	}
	return &link, nil
}

func ActiveShareLinks(ctx context.Context, gameID string) ([]models.GameShareLink, error) {
	links, err := model.Query[models.GameShareLink]().
		WhereEq("game_id", gameID).
		WhereNull("revoked_at").
		OrderByDesc("created_at").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx).UTC()
	active := make([]models.GameShareLink, 0, len(links))
	for _, link := range links {
		if link.ExpiresAt != nil && !link.ExpiresAt.After(now) {
			continue
		}
		active = append(active, link)
	}
	return active, nil
}

func HashShareToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
