package apihandlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	jwthandling "github.com/case-framework/case-backend/pkg/jwt-handling"
	"github.com/gin-gonic/gin"

	rdb "github.com/case-framework/recruitment-list-backend/pkg/db/recruitment-list"
	pc "github.com/case-framework/recruitment-list-backend/pkg/permission-checker"
)

type permissionsStub []rdb.Permission

func (s permissionsStub) GetSpecificPermissionsByUserID(string, []string, []string) ([]rdb.Permission, error) {
	return s, nil
}

func TestMiddlewareHasPermissionForRL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previous := pc.RDBConn
	t.Cleanup(func() { pc.RDBConn = previous })

	for _, tc := range []struct {
		name        string
		isAdmin     bool
		permissions permissionsStub
		status      int
		reached     bool
	}{
		{"without permission", false, nil, http.StatusUnauthorized, false},
		{"with permission", false, permissionsStub{{Action: pc.ACTION_ACCESS_RECRUITMENT_LIST}}, http.StatusOK, true},
		{"admin", true, nil, http.StatusOK, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pc.RDBConn = tc.permissions
			reached := false
			router := gin.New()
			router.Use(func(c *gin.Context) {
				c.Set("validatedToken", &jwthandling.ManagementUserClaims{IsAdmin: tc.isAdmin})
			})
			h := &HttpEndpoints{}
			router.GET("/:id", h.middlewareHasPermissionForRL(RequiredPermission{Actions: []string{pc.ACTION_ACCESS_RECRUITMENT_LIST}}), func(c *gin.Context) {
				reached = true
				c.Status(http.StatusOK)
			})

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/list-id", nil))

			if w.Code != tc.status || reached != tc.reached {
				t.Errorf("status %d, handler reached: %v; want %d, %v", w.Code, reached, tc.status, tc.reached)
			}
		})
	}
}
