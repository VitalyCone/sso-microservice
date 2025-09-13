package tests

import (
	"testing"
	"time"

	ssov1 "github.com/VitalyCone/protos/gen/go/sso"
	"github.com/VitalyCone/sso-microservice/tests/suite"
	"github.com/brianvoe/gofakeit/v6"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const(
	emptyAppId = 0
	appID = 1
	appSecret = "test-secret"
	passDefaultLen = 10
)

func TestRegisterLogin_Login_HappyPath(t *testing.T) {
    ctx, st := suite.New(t)
	email := gofakeit.Email()
	password := randomFakePassword()

	respRegister, err := st.AuthClient.Register(ctx,&ssov1.RegisterRequest{Email: email, Password: password})
	require.NoError(t, err)
	assert.NotEmpty(t, respRegister.GetUserId())

	respLogin, err := st.AuthClient.Login(ctx,&ssov1.LoginRequest{
		Email: email, 
		Password: password, 
		AppId: appID})
	require.NoError(t, err)

	loginTime := time.Now()
	
	token := respLogin.GetToken()
	require.NotEmpty(t, token)

	tokenParsed, err := jwt.Parse(token, func(token *jwt.Token)(interface{}, error){
		return []byte(appSecret), nil
	})
	tokenClaims, ok := tokenParsed.Claims.(jwt.MapClaims)
	assert.True(t, ok)
	assert.Equal(t, respRegister.GetUserId(), int64(tokenClaims["uid"].(float64)))
	assert.Equal(t, appID, int(tokenClaims["app_id"].(float64)))
	assert.Equal(t, email, tokenClaims["email"].(string))

	const deltaSecond = 1
	assert.InDelta(t, loginTime.Add(st.Cfg.TokenTtl).Unix(), tokenClaims["exp"].(float64), deltaSecond)
}

func randomFakePassword() string {
	return gofakeit.Password(true, true, true, true, false, passDefaultLen)
}