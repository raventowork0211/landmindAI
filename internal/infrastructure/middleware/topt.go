package middleware

import (
	"bytes"
	"encoding/base64"
	"image/png"

	"github.com/pquerna/otp/totp"
)

// GenerateTOPT generate key and base64 image
func GenerateTOPT(issuer string, username string) (key string, image string, err error) {
	otpKey, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: username,
	})
	if err != nil {
		return "", "", err
	}
	var buf bytes.Buffer
	img, err := otpKey.Image(200, 200)
	if err != nil {
		return "", "", err
	}
	err = png.Encode(&buf, img)
	if err != nil {
		return "", "", err
	}
	imgStr := base64.StdEncoding.EncodeToString(buf.Bytes())
	return otpKey.String(), imgStr, nil
}

// GenerateTOPTWithPeriod generate key and base64 image in limit period
func GenerateTOPTWithPeriod(issuer string, username string) (key string, image string, err error) {
	otpKey, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: username,
		Period:      300,
	})
	if err != nil {
		return "", "", err
	}
	var buf bytes.Buffer
	img, err := otpKey.Image(200, 200)
	if err != nil {
		return "", "", err
	}
	err = png.Encode(&buf, img)
	if err != nil {
		return "", "", err
	}
	imgStr := base64.StdEncoding.EncodeToString(buf.Bytes())
	return otpKey.String(), imgStr, nil
}

func VerifyTOTP(otp string, secret string) bool {
	return totp.Validate(otp, secret)
}
