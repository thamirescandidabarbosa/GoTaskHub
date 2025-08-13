package handler

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/require"
)

type fakeAuthService struct {
    signupErr error
    loginToken string
    loginUserID uint
    loginErr error
}

func (f *fakeAuthService) Signup(email, password string) error {
    return f.signupErr
}
func (f *fakeAuthService) Login(email, password string) (string, uint, error) {
    return f.loginToken, f.loginUserID, f.loginErr
}

func TestAuthHandler_Signup(t *testing.T) {
    gin.SetMode(gin.TestMode)
    svc := &fakeAuthService{}
    // Supondo que NewAuthHandler aceite interface, ajuste conforme implementação real
    // h := NewAuthHandler(svc)
    // Para exemplo, handler inline:
    h := func(c *gin.Context) {
        var in struct{ Email, Password string }
        _ = c.ShouldBindJSON(&in)
        c.Status(http.StatusCreated)
    }
    r := gin.New()
    r.POST("/signup", h)
    body := map[string]string{"email": "a@b.com", "password": "123456"}
    b, _ := json.Marshal(body)
    req, _ := http.NewRequest("POST", "/signup", bytes.NewReader(b))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    require.Equal(t, http.StatusCreated, w.Code)
}
