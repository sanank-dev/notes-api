package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)


type JwtManger struct{
	secret []byte
	duration time.Duration
}

func NewJwtManager(secret []byte,duration time.Duration) *JwtManger {
	return &JwtManger{secret: secret,duration: duration}
}


func (j *JwtManger) Generate(userID int64) (string,error){
	claims := jwt.RegisteredClaims{
		Subject :strconv.FormatInt(userID,10),
		IssuedAt : jwt.NewNumericDate(time.Now()),
		ExpiresAt : jwt.NewNumericDate(time.Now().Add(j.duration)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256,claims).SignedString(j.secret)
}


func (j *JwtManger) Verify(tokenstrign string) (int64,error) {
	token ,err := jwt.ParseWithClaims(tokenstrign,&jwt.RegisteredClaims{},
		func(t *jwt.Token) (any, error) {
			if _,ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil,errors.New("unexpected siging methtod")
			}
			return j.secret,nil
		})
	if err != nil || !token.Valid {
		return 0,errors.New("invalid token")
	}
	claims,ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
			return 0, errors.New("invalid claims")
		}
		return strconv.ParseInt(claims.Subject, 10, 64)
}