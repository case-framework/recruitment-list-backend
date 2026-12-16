package apihandlers

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	jwthandling "github.com/case-framework/case-backend/pkg/jwt-handling"
	"github.com/gin-gonic/gin"

	rdb "github.com/case-framework/recruitment-list-backend/pkg/db/recruitment-list"
	pc "github.com/case-framework/recruitment-list-backend/pkg/permission-checker"
)

type permissionsStub []rdb.Permission

// GetSpecificPermissionsByUserID filters like the database: without actions or resources, any matches.
func (s permissionsStub) GetSpecificPermissionsByUserID(_ string, actions []string, resources []string) ([]rdb.Permission, error) {
	var found []rdb.Permission
	for _, p := range s {
		if (len(actions) == 0 || slices.Contains(actions, p.Action)) && (len(resources) == 0 || slices.Contains(resources, p.ResourceID)) {
			found = append(found, p)
		}
	}
	return found, nil
}

func usePermissions(t *testing.T, permissions permissionsStub) {
	gin.SetMode(gin.TestMode)
	previous := pc.RDBConn
	t.Cleanup(func() { pc.RDBConn = previous })
	pc.RDBConn = permissions
}

func TestMiddlewareHasPermissionForRL(t *testing.T) {
	for _, tc := range []struct {
		name        string
		isAdmin     bool
		permissions permissionsStub
		status      int
		reached     bool
	}{
		{"without permission", false, nil, http.StatusUnauthorized, false},
		{"with permission", false, permissionsStub{{Action: pc.ACTION_ACCESS_RECRUITMENT_LIST, ResourceID: "list-id"}}, http.StatusOK, true},
		{"with permission for another list", false, permissionsStub{{Action: pc.ACTION_ACCESS_RECRUITMENT_LIST, ResourceID: "other-list"}}, http.StatusUnauthorized, false},
		{"admin", true, nil, http.StatusOK, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usePermissions(t, tc.permissions)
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

// Requests that have to be refused before they reach the database, which these tests don't have.
func TestRefusedRecruitmentListRequests(t *testing.T) {
	const signKey = "test-key"
	token, err := jwthandling.GenerateNewManagementUserToken(time.Minute, "user-id", "", false, map[string]string{}, signKey)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, method, path, body string
		permission               rdb.Permission
		status                   int
	}{
		{"delete another list", http.MethodDelete, "/recruitment-lists/list-b", "", rdb.Permission{Action: pc.ACTION_DELETE_RECRUITMENT_LIST, ResourceID: "list-a"}, http.StatusUnauthorized},
		{"grant creating lists", http.MethodPost, "/recruitment-lists/list-a/permissions", `{"userId":"user-id","action":"create_recruitment_list"}`, rdb.Permission{Action: pc.ACTION_MANAGE_RECRUITMENT_LIST, ResourceID: "list-a"}, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usePermissions(t, permissionsStub{tc.permission})
			router := gin.New()
			router.Use(gin.Recovery())
			(&HttpEndpoints{tokenSignKey: signKey}).AddRecruitmentListsAPI(router.Group("/"))

			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tc.status {
				t.Errorf("status %d, want %d: %s", w.Code, tc.status, w.Body)
			}
		})
	}
}
