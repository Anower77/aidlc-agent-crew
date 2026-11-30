package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

const (
	maxBodyBytes      = 1 << 20
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 90 * time.Second
	idleTimeout       = 120 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func New(log *slog.Logger, origins []string, messages echo.HandlerFunc) (*echo.Echo, error) {
	e := echo.New()
	e.Logger = log
	e.HTTPErrorHandler = HandleError(log)

	cors, err := middleware.CORSConfig{
		AllowOrigins: origins,
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderContentType, echo.HeaderAccept},
	}.ToMiddleware()
	if err != nil {
		return nil, err
	}

	e.Pre(cors, requestLog(log), middleware.RecoverWithConfig(middleware.RecoverConfig{
		DisablePrintStack: true,
	}), limitBody())
	e.GET("/health", health)
	if messages != nil {
		e.POST("/v1/messages", messages)
	}
	return e, nil
}

func health(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func Serve(ctx context.Context, e *echo.Echo, port string, log *slog.Logger) error {
	return serve(ctx, e, port, log, nil)
}

func serve(ctx context.Context, e *echo.Echo, port string, log *slog.Logger, onAddr func(net.Addr)) error {
	var current atomic.Pointer[http.Server]
	sc := echo.StartConfig{
		Address:          listenAddr(port),
		HideBanner:       true,
		GracefulTimeout:  shutdownTimeout,
		ListenerAddrFunc: onAddr,
		BeforeServeFunc: func(s *http.Server) error {
			s.ReadHeaderTimeout = readHeaderTimeout
			s.ReadTimeout = readTimeout
			s.WriteTimeout = writeTimeout
			s.IdleTimeout = idleTimeout
			s.MaxHeaderBytes = maxBodyBytes
			current.Store(s)
			return nil
		},
		OnShutdownError: func(err error) {
			log.Error("shutdown", "error", err.Error())
			if s := current.Load(); s != nil {
				_ = s.Close()
			}
		},
	}
	return sc.Start(ctx, e)
}

func listenAddr(port string) string {
	if strings.Contains(port, ":") {
		return port
	}
	return ":" + port
}

func requestLog(log *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			start := time.Now()
			id := newRequestID()
			c.Set("request_id", id)
			c.Response().Header().Set("X-Request-ID", id)
			err := next(c)
			_, status := echo.ResolveResponseStatus(c.Response(), err)
			log.Info("request",
				"request_id", id,
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"status", status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
			return err
		}
	}
}

func limitBody() echo.MiddlewareFunc {
	inner := middleware.BodyLimit(maxBodyBytes)
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			err := inner(next)(c)
			if err != nil && echo.StatusCode(err) == http.StatusRequestEntityTooLarge {
				return &statusError{
					status:  http.StatusBadRequest,
					code:    codeValidation,
					message: "request body is too large",
				}
			}
			return err
		}
	}
}

func newRequestID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(buf[:])
}
