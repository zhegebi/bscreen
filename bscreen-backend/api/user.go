package api

import (
	"bscreen-backend/errcode"
	"bscreen-backend/model"
	"bscreen-backend/utils"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Handler struct {
	db     *gorm.DB
	secret []byte
	ttl    time.Duration
}

func NewUserHandler(db *gorm.DB, secret []byte, ttl time.Duration) *Handler {
	return &Handler{db: db, secret: secret, ttl: ttl}
}

// uniform error format {"error":{"code":"...","message":"..."}}
func fail(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

type registerRequest struct {
	// binding tag is implemented by Gin, it will check automatically when calling ShouldBindJSON
	Username string `json:"username" binding:"required,min=2,max=32"`
	Password string `json:"password" binding:"required,min=6"`
}

func (h *Handler) RegisterRoutes(api *gin.RouterGroup) {
	api.POST("/register", h.Register)
	api.POST("/login", h.Login)

	// api below can be used only after authorized
	authorized := api.Group("", h.Auth())
	authorized.GET("/me", h.Me)
}

func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	// ShouldBindJSON parses request body JSON into req and check according to the binding tag
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, errcode.InvalidParams, "用户名或密码长度不符合要求")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	if n := utf8.RuneCountInString(req.Username); n < 2 || n > 32 {
		fail(c, 400, errcode.InvalidParams, "用户名或密码长度不符合要求")
		return
	}

	// restrictions in binding tag is character number,
	// but bcrypt restricts byte number (72 Bytes)
	if len([]byte(req.Password)) > 72 {
		fail(c, 400, errcode.InvalidParams, "用户名或密码长度不符合要求")
		return
	}

	// hash the password, bcrypt will generate different hash even the same password every time
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("register: hash password failed", "username", req.Username, "error", err)
		fail(c, 500, errcode.Internal, "服务器内部错误，请稍后重试")
		return
	}

	const maxRoomCodeAttempts = 5
	for attempt := 0; attempt < maxRoomCodeAttempts; attempt++ {
		code, err := utils.GenerateRoomCode()
		if err != nil {
			slog.Error("register: generate personal room code failed", "username", req.Username, "error", err)
			fail(c, 500, errcode.Internal, "服务器内部错误，请稍后重试")
			return
		}

		user := model.User{
			Username:         req.Username,
			PasswordHash:     string(hash),
			DisplayName:      req.Username,
			PersonalRoomCode: code,
		}

		// Create inserts value, ID and CreatedAt will be filled automatically
		err = h.db.Create(&user).Error
		if err == nil {
			// pass the user struct to frontend in the response body
			c.JSON(201, user)
			return
		}
		if !errors.Is(err, gorm.ErrDuplicatedKey) {
			slog.Error("register: create user failed", "username", req.Username, "error", err)
			fail(c, 500, errcode.Internal, "服务器内部错误，请稍后重试")
			return
		}

		// A duplicate key is caused by either username or personal room code.
		// If the username is not taken, the code collided and we retry with a new one.
		var count int64
		if err := h.db.Model(&model.User{}).Where("username = ?", req.Username).Count(&count).Error; err != nil {
			slog.Error("register: query user failed", "username", req.Username, "error", err)
			fail(c, 500, errcode.Internal, "服务器内部错误，请稍后重试")
			return
		}
		if count > 0 {
			fail(c, 409, errcode.UsernameTaken, "用户名已存在")
			return
		}
	}

	slog.Error("register: generate unique personal room code failed", "username", req.Username)
	fail(c, 500, errcode.Internal, "服务器内部错误，请稍后重试")
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, errcode.InvalidParams, "请填写用户名和密码")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	var user model.User
	// use '?' to pass the param, and gorm will prevent SQL injection risk
	err := h.db.Where("username = ?", req.Username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(c, 401, errcode.InvalidCredentials, "用户名或密码错误")
			return
		}
		// other database error
		slog.Error("login: query user failed", "username", req.Username, "error", err)
		fail(c, 500, errcode.Internal, "服务器内部错误，请稍后重试")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		fail(c, 401, errcode.InvalidCredentials, "用户名或密码错误")
		return
	}

	// sign token
	token, err := utils.SignJWT(user.ID, h.secret, h.ttl)
	if err != nil {
		slog.Error("login: sign token failed", "username", req.Username, "user_id", user.ID, "error", err)
		fail(c, 500, errcode.Internal, "服务器内部错误，请稍后重试")
		return
	}

	// pass token and user struct to frontend
	c.JSON(200, gin.H{"token": token, "user": user})
}

func (h *Handler) Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		const prefix = "Bearer "
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, prefix) {
			fail(c, 401, errcode.Unauthorized, "请登录")
			c.Abort() // abort the request, and stop the chain execution
			return
		}

		claims, err := utils.ParseJWT(strings.TrimPrefix(header, prefix), h.secret)
		if err != nil {
			fail(c, 401, errcode.Unauthorized, "登录过期，请重新登录")
			c.Abort()
			return
		}

		// Store userID in the context, and use it in c.GetUint("userID") later
		c.Set("userID", claims.UserID)
		c.Next()
	}
}

func (h *Handler) Me(c *gin.Context) {
	userID := c.GetUint("userID")

	var user model.User
	// First is equivalent to WHERE id = ?
	if err := h.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(c, 401, errcode.Unauthorized, "用户不存在，请重新登录")
			return
		}
		// other database error
		slog.Error("me: query user failed", "user_id", userID, "error", err)
		fail(c, 500, errcode.Internal, "服务器内部错误，请稍后重试")
		return
	}

	c.JSON(200, user)
}
