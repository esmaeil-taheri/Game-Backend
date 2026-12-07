package middleware

import (
	"fmt"
	"gameauth_v2/entity"
	"gameauth_v2/pkg/claim"
	"gameauth_v2/pkg/errmsg"
	"gameauth_v2/service/authorizationservice"
	"net/http"

	"github.com/labstack/echo/v4"
)

func AccessCheck(service authorizationservice.Service,
	permissions ...entity.PermissionTitle) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) (err error) {
			claims := claim.GetClaimsFromEchoContext(c)
			isAllowed, err := service.CheckAccess(claims.UserID, claims.Role, permissions...)
			if err != nil {
				// TODO - log unexpected error
				fmt.Println("access control err", isAllowed, err)
				return c.JSON(http.StatusInternalServerError, echo.Map{
					"message": errmsg.ErrorMsgSomeThingWentWrong,
				})
			}

			if !isAllowed {
				fmt.Println("access control !isAllowed", isAllowed, err)
				return c.JSON(http.StatusForbidden, echo.Map{
					"message": errmsg.ErrorMsgUserNotAllowed,
				})
			}

			return next(c)
		}
	}
}
