package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Subhrakanti2025/golang-olx-api/internal/httpx"
	"github.com/Subhrakanti2025/golang-olx-api/internal/middleware"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var dummyPass = []byte("$2a$10$/AR6owbmAbuud/uTpaRrke/17m5M.ih9BxYAISN/7x/./WXlMu5AC")

type User struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	CreatedAt string `json:"created_at"`
}
type dbStructForAuth struct {
	db        *sql.DB
	logger    *slog.Logger
	secretKey string
}

func NewDbConstructorForAuth(db *sql.DB, logger *slog.Logger, secretKey string) *dbStructForAuth {
	return &dbStructForAuth{
		db:        db,
		logger:    logger,
		secretKey: secretKey,
	}
}

func (db dbStructForAuth) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.GetRequestId(ctx)

	var user UserStruct
	var userResponse UserInsertResponse

	err := json.NewDecoder(r.Body).Decode(&user)

	if err != nil {
		db.logger.Error("error", "request id", requestId, "error", err)
		httpx.Error(w, http.StatusBadRequest, "Invalid JSON", httpx.BadRequest())
	}

	validateError := user.AuthValidate()
	if validateError != nil {
		var authValidateErr *AuthValidatorErr
		errors.As(validateError, &authValidateErr)
		db.logger.Error("error", "request id", requestId, "error", validateError)
		httpx.ValidatorError(w, http.StatusBadRequest, validateError.Error(), httpx.BadRequest(), authValidateErr.Field)
		return
	}

	password := []byte(user.Password)
	encrpPass, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	if err != nil {
		db.logger.Error("Error", "request id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Internal server error", httpx.InternalServerError())
		return
	}

	rows := db.db.QueryRowContext(ctx, `INSERT INTO users (name,email,password) VALUES ($1,$2,$3) RETURNING id`, user.Name, user.Email, encrpPass)

	scanErr := rows.Scan(&userResponse.Id)

	// make it correct letter have a bug
	if scanErr != nil {
		var pgErr *pgconn.PgError
		errors.As(scanErr, &pgErr)
		db.logger.Error("error", "request id", requestId, "error", scanErr)
		// we will do give more specific error letter
		if pgErr.Code == "23505" {
			httpx.Error(w, http.StatusConflict, "Duplicate email entry", httpx.StatusConflict())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "Internal server error", httpx.InternalServerError())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(&userResponse)
}

func (db dbStructForAuth) SignIn(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.GetRequestId(ctx)
	// log:=db.logger.with("request_id",requestId)
	var userInfo SigninRequest
	var scanUserInfo User
	errorParse := json.NewDecoder(r.Body).Decode(&userInfo)
	if errorParse != nil {
		db.logger.Error("error", "request id", requestId, "error", errorParse)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
	}

	signInValidateErr := userInfo.SignInValidate()
	if signInValidateErr != nil {
		var authValidateErr AuthValidatorErr

		errors.As(signInValidateErr, &authValidateErr)
		db.logger.Error("error", "request id", requestId, "signInValidateErr", signInValidateErr)
		httpx.ValidatorError(w, http.StatusBadGateway, signInValidateErr.Error(), httpx.BadRequest(), authValidateErr.Field)
	}

	row := db.db.QueryRowContext(ctx, `SELECT id, email, password FROM users WHERE email = $1`, userInfo.Email)
	ScanErr := row.Scan(&scanUserInfo.Id, &scanUserInfo.Email, &scanUserInfo.Password)

	if ScanErr != nil {
		if errors.Is(ScanErr, sql.ErrNoRows) {
			bcrypt.CompareHashAndPassword(dummyPass, []byte(userInfo.Password))
			db.logger.Error("error", "request id", requestId, "error", ScanErr)
			httpx.Error(w, http.StatusUnauthorized, "Email or Password is not correct", httpx.Unauthorized())
			return
		}
		db.logger.Error("error", "request id", requestId, "error", ScanErr)
		httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
		return
	}
	passErr := bcrypt.CompareHashAndPassword([]byte(scanUserInfo.Password), []byte(userInfo.Password))
	if passErr != nil {
		db.logger.Error("error", "request id", requestId, "error", passErr)
		httpx.Error(w, http.StatusUnauthorized, "Email or Password is not correct", httpx.Unauthorized())
		return
	}

	expireTime := 15 * time.Minute
	claim := jwt.RegisteredClaims{
		Subject:   scanUserInfo.Id,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expireTime)),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claim,
	)

	signStr, err := token.SignedString([]byte(db.secretKey))
	if err != nil {
		db.logger.Error("error", "request id", requestId, "error", err)
		httpx.Error(w, http.StatusInternalServerError, "Internal Server Error", httpx.InternalServerError())
		return
	}

	response := SignInResponse{
		Token:     signStr,
		CreatedAt: time.Now(),
	}
	w.Header().Set("Content-Type", "application-json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(&response)
}
