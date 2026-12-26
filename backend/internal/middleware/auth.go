package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/rera/property-platform/backend/internal/dto"
	"github.com/rera/property-platform/backend/pkg/auth"
)

// AuthMiddleware validates bearer tokens and enforces role membership.
type AuthMiddleware struct {
	jwt *auth.JWTService
	// modules reads an employee's assigned admin modules. It is looked up on
	// every request, so a change takes effect at once, not at the next login.
	modules func(ctx context.Context, userID uint) ([]string, error)
}

// SetModuleSource tells the middleware where employees' modules are kept.
func (m *AuthMiddleware) SetModuleSource(fn func(ctx context.Context, userID uint) ([]string, error)) {
	m.modules = fn
}

// RequireModule allows an administrator, or an employee who has been given
// the module. Anyone else is refused. It must be chained after Require.
func (m *AuthMiddleware) RequireModule(module string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims := Claims(c)
			if claims == nil {
				return c.JSON(http.StatusUnauthorized, dto.NewErrorResponse("Authentication required", nil))
			}
			if HasRole(c, RoleAdmin) {
				return next(c)
			}
			if HasRole(c, RoleEmployee) && m.modules != nil {
				granted, err := m.modules(c.Request().Context(), claims.UserID)
				if err != nil {
					return c.JSON(http.StatusInternalServerError, dto.NewErrorResponse("Could not check your permissions", nil))
				}
				for _, g := range granted {
					if g == module {
						return next(c)
					}
				}
			}
			return c.JSON(http.StatusForbidden, dto.NewErrorResponse("Your account has not been given access to this section. Ask a NestSpace administrator.", nil))
		}
	}
}

func NewAuth(jwt *auth.JWTService) *AuthMiddleware {
	return &AuthMiddleware{jwt: jwt}
}

// Require rejects any request without a valid access token.
func (m *AuthMiddleware) Require(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		claims, err := m.parse(c)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, dto.NewErrorResponse("Authentication required", nil))
		}
		c.Set(ContextKeyClaims, claims)
		c.Set(ContextKeyUserID, claims.UserID)
		return next(c)
	}
}

// Optional attaches claims when a valid token is present but still allows
// anonymous access. Public property pages use it to personalise responses.
func (m *AuthMiddleware) Optional(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if claims, err := m.parse(c); err == nil {
			c.Set(ContextKeyClaims, claims)
			c.Set(ContextKeyUserID, claims.UserID)
		}
		return next(c)
	}
}

// RequireRole allows the request only if the caller holds one of the roles.
// It must be chained after Require.
func (m *AuthMiddleware) RequireRole(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			claims := Claims(c)
			if claims == nil {
				return c.JSON(http.StatusUnauthorized, dto.NewErrorResponse("Authentication required", nil))
			}
			for _, want := range roles {
				for _, got := range claims.Roles {
					if got == want {
						return next(c)
					}
				}
			}
			return c.JSON(http.StatusForbidden, dto.NewErrorResponse(roleMessage(roles), nil))
		}
	}
}

// roleMessage says why the caller was turned away and what to do about it.
func roleMessage(roles []string) string {
	for _, r := range roles {
		if r == RoleClient || r == RoleOwner || r == RoleBroker || r == RoleBuilder {
			return "This account cannot post properties. Posting needs an owner, broker or builder account: choose Post a property and turn on posting for your account, then try again."
		}
	}
	for _, r := range roles {
		if r == RoleCustomer {
			return "This page is for buyer and renter accounts."
		}
	}
	return "This page is for NestSpace administrators only."
}

func (m *AuthMiddleware) parse(c echo.Context) (*auth.Claims, error) {
	header := c.Request().Header.Get(echo.HeaderAuthorization)
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer"))
	if token == "" || token == header {
		// Fall back to a cookie so brochure links and sitemap crawls work from
		// the browser address bar.
		cookie, err := c.Cookie("access_token")
		if err != nil || cookie.Value == "" {
			return nil, echo.ErrUnauthorized
		}
		token = cookie.Value
	}
	return m.jwt.ValidateAccessToken(token)
}
