package middleware

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"aws-sam-gin/internal/dto"
	"aws-sam-gin/internal/repository"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	SmsAuthenticationWindow = 5 * time.Minute
	maxSignedSMSBodyBytes   = 1 << 20
)

var smsAPIKeyPattern = regexp.MustCompile(`^ak_[0-9A-Za-z]{24}$`)

type SmsNonceStore interface {
	Use(ctx context.Context, apiKey string, nonce string, expiration time.Duration) (bool, error)
}

func SmsAuthentication(
	credentials repository.SmsAuthenticationRepository,
	nonces SmsNonceStore,
	logger *zap.Logger,
) gin.HandlerFunc {
	return newSmsAuthentication(credentials, nonces, time.Now, logger)
}

func newSmsAuthentication(
	credentials repository.SmsAuthenticationRepository,
	nonces SmsNonceStore,
	now func() time.Time,
	logger *zap.Logger,
) gin.HandlerFunc {
	if logger == nil {
		logger = zap.NewNop()
	}

	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-Api-Key")
		timestampValue := c.GetHeader("X-Timestamp")
		nonce := c.GetHeader("X-Nonce")
		signature := c.GetHeader("X-Signature")

		timestamp, signatureBytes, ok := validateSmsAuthenticationHeaders(
			apiKey,
			timestampValue,
			nonce,
			signature,
			now(),
		)
		if !ok {
			abortSmsAuthentication(c, http.StatusUnauthorized, "unauthorized")
			return
		}

		body, err := readSignedSMSBody(c)
		if err != nil {
			status := http.StatusBadRequest
			var maxBytesError *http.MaxBytesError
			if errors.As(err, &maxBytesError) {
				status = http.StatusRequestEntityTooLarge
			}
			abortSmsAuthentication(c, status, "invalid request body")
			return
		}

		if credentials == nil {
			abortSmsAuthentication(c, http.StatusServiceUnavailable, "database unavailable")
			return
		}

		credential, err := credentials.GetCredentialByAPIKey(c.Request.Context(), apiKey)
		if err != nil {
			writeSmsAuthenticationRepositoryError(c, logger, err)
			return
		}
		if !credential.IsActive || credential.APIKey != apiKey || !validSmsSecretKey(credential.SecretKey) {
			abortSmsAuthentication(c, http.StatusUnauthorized, "unauthorized")
			return
		}

		expectedSignature := calculateSmsSignatureBytes(
			credential.SecretKey,
			c.Request.Method,
			c.Request.URL.Path,
			timestampValue,
			nonce,
			body,
		)
		if !hmac.Equal(signatureBytes, expectedSignature) {
			abortSmsAuthentication(c, http.StatusUnauthorized, "unauthorized")
			return
		}

		if nonces == nil {
			abortSmsAuthentication(c, http.StatusServiceUnavailable, "redis unavailable")
			return
		}

		expiration := time.Unix(timestamp, 0).Add(SmsAuthenticationWindow).Sub(now())
		expiration = ((expiration + time.Second - 1) / time.Second) * time.Second
		used, err := nonces.Use(c.Request.Context(), apiKey, nonce, expiration)
		if err != nil {
			logger.Error("store SMS authentication nonce", zap.Error(err))
			abortSmsAuthentication(c, http.StatusServiceUnavailable, "redis unavailable")
			return
		}
		if !used {
			abortSmsAuthentication(c, http.StatusUnauthorized, "unauthorized")
			return
		}

		c.Next()
	}
}

func CalculateSmsSignature(
	secretKey string,
	method string,
	path string,
	timestamp string,
	nonce string,
	body []byte,
) string {
	return hex.EncodeToString(calculateSmsSignatureBytes(secretKey, method, path, timestamp, nonce, body))
}

func calculateSmsSignatureBytes(
	secretKey string,
	method string,
	path string,
	timestamp string,
	nonce string,
	body []byte,
) []byte {
	bodyHash := sha256.Sum256(body)
	canonical := fmt.Sprintf(
		"%s\n%s\n%s\n%s\n%s",
		strings.ToUpper(method),
		path,
		timestamp,
		nonce,
		hex.EncodeToString(bodyHash[:]),
	)
	mac := hmac.New(sha256.New, []byte(secretKey))
	_, _ = mac.Write([]byte(canonical))
	return mac.Sum(nil)
}

func validateSmsAuthenticationHeaders(
	apiKey string,
	timestampValue string,
	nonce string,
	signature string,
	now time.Time,
) (int64, []byte, bool) {
	if !smsAPIKeyPattern.MatchString(apiKey) || nonce == "" || len(nonce) > 32 {
		return 0, nil, false
	}

	timestamp, err := strconv.ParseInt(timestampValue, 10, 64)
	if err != nil {
		return 0, nil, false
	}
	windowSeconds := int64(SmsAuthenticationWindow / time.Second)
	if timestamp <= now.Unix()-windowSeconds || timestamp > now.Unix()+windowSeconds {
		return 0, nil, false
	}

	signatureBytes, err := hex.DecodeString(signature)
	if err != nil || len(signatureBytes) != sha256.Size {
		return 0, nil, false
	}
	return timestamp, signatureBytes, true
}

func validSmsSecretKey(secretKey string) bool {
	return strings.HasPrefix(secretKey, "sk_") && len(secretKey) > len("sk_")
}

func readSignedSMSBody(c *gin.Context) ([]byte, error) {
	if c.Request.Body == nil {
		return nil, nil
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSignedSMSBodyBytes)
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, err
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}

func writeSmsAuthenticationRepositoryError(c *gin.Context, logger *zap.Logger, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		abortSmsAuthentication(c, http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, repository.ErrDatabaseUnavailable):
		abortSmsAuthentication(c, http.StatusServiceUnavailable, "database unavailable")
	default:
		logger.Error("authenticate SMS request", zap.Error(err))
		abortSmsAuthentication(c, http.StatusInternalServerError, "internal server error")
	}
}

func abortSmsAuthentication(c *gin.Context, status int, message string) {
	dto.Fail(c, status, 1, message)
	c.Abort()
}
