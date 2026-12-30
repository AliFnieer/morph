package httpapi

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/AliFnieer/morph/internal/registry"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Config controls the HTTP API server.
type Config struct {
	Addr           string
	Version        string
	MaxUploadBytes int64
	ArtifactTTL    time.Duration
	TempDir        string
	Origins        []string
}

// Server exposes the morph conversion registry over HTTP.
type Server struct {
	engine    *gin.Engine
	store     *Store
	version   string
	addr      string
	tempDir   string
	maxUpload int64
	startedAt time.Time

	conversions []registry.Conversion
	formats     []formatInfo
	categories  []categorySummary
}

func New(cfg Config) (*Server, error) {
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	if cfg.Version == "" {
		cfg.Version = "dev"
	}
	if cfg.MaxUploadBytes <= 0 {
		cfg.MaxUploadBytes = 100 << 20
	}
	if cfg.ArtifactTTL <= 0 {
		cfg.ArtifactTTL = 30 * time.Minute
	}
	if cfg.TempDir == "" {
		cfg.TempDir = filepath.Join(os.TempDir(), "morph-api")
	}

	store, err := NewStore(cfg.TempDir, cfg.ArtifactTTL)
	if err != nil {
		return nil, err
	}

	s := &Server{
		store:       store,
		version:     cfg.Version,
		addr:        cfg.Addr,
		tempDir:     cfg.TempDir,
		maxUpload:   cfg.MaxUploadBytes,
		startedAt:   time.Now(),
		conversions: registry.Conversions(),
	}
	s.formats = buildFormats(s.conversions)
	s.categories = buildCategories(s.conversions)
	s.engine = s.routes(cfg.Origins)
	return s, nil
}

func (s *Server) Handler() http.Handler {
	return s.engine
}

// Run starts the HTTP server and shuts it down gracefully when ctx is
// cancelled.
func (s *Server) Run(ctx context.Context) error {
	httpServer := &http.Server{
		Addr:              s.addr,
		Handler:           s.engine,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	go s.cleanupLoop(ctx, time.Minute)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	}
}

func (s *Server) cleanupLoop(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.store.Cleanup()
		}
	}
}

func (s *Server) routes(origins []string) *gin.Engine {
	if len(origins) == 0 {
		origins = []string{"http://localhost:3000", "http://127.0.0.1:3000"}
	}

	corsConfig := cors.Config{
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"Content-Disposition", "X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}
	if len(origins) == 1 && origins[0] == "*" {
		corsConfig.AllowAllOrigins = true
	} else {
		corsConfig.AllowOrigins = origins
	}

	engine := gin.New()
	engine.MaxMultipartMemory = 8 << 20
	_ = engine.SetTrustedProxies(nil)
	engine.Use(gin.Logger(), gin.Recovery(), cors.New(corsConfig), securityHeaders(), requestID())
	engine.NoRoute(func(c *gin.Context) {
		fail(c, http.StatusNotFound, "not_found", "The requested endpoint does not exist.")
	})
	engine.NoMethod(func(c *gin.Context) {
		fail(c, http.StatusMethodNotAllowed, "method_not_allowed", "This HTTP method is not supported for the endpoint.")
	})

	api := engine.Group("/api/v1")
	{
		api.GET("/health", s.handleHealth)
		api.GET("/info", s.handleInfo)
		api.GET("/conversions", s.handleConversions)
		api.GET("/formats", s.handleFormats)
		api.POST("/convert", s.limitBody, s.handleConvert)
		api.GET("/download/:id", s.handleDownload)
	}

	engine.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"name":    "morph-api",
			"version": s.version,
			"docs":    "/api/v1/info",
			"health":  "/api/v1/health",
		})
	})

	return engine
}

func (s *Server) limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, s.maxUpload+(1<<20))
	c.Next()
}

func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Next()
	}
}

func requestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" || len(id) > 64 {
			id, _ = newID()
		}
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

type categorySummary struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type formatInfo struct {
	Ext        string   `json:"ext"`
	Sources    []string `json:"sources"`
	Targets    []string `json:"targets"`
	Categories []string `json:"categories"`
}

func buildCategories(conversions []registry.Conversion) []categorySummary {
	counts := make(map[string]int)
	for _, conversion := range conversions {
		counts[conversion.Category]++
	}
	out := make([]categorySummary, 0, len(counts))
	for name, count := range counts {
		out = append(out, categorySummary{Name: name, Count: count})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func buildFormats(conversions []registry.Conversion) []formatInfo {
	type sets struct {
		sources    map[string]struct{}
		targets    map[string]struct{}
		categories map[string]struct{}
	}
	index := make(map[string]*sets)

	get := func(ext string) *sets {
		if entry, ok := index[ext]; ok {
			return entry
		}
		entry := &sets{
			sources:    make(map[string]struct{}),
			targets:    make(map[string]struct{}),
			categories: make(map[string]struct{}),
		}
		index[ext] = entry
		return entry
	}

	for _, conversion := range conversions {
		source := get(conversion.From)
		source.targets[conversion.To] = struct{}{}
		source.categories[conversion.Category] = struct{}{}

		target := get(conversion.To)
		target.sources[conversion.From] = struct{}{}
		target.categories[conversion.Category] = struct{}{}
	}

	out := make([]formatInfo, 0, len(index))
	for ext, entry := range index {
		out = append(out, formatInfo{
			Ext:        ext,
			Sources:    sortedKeys(entry.sources),
			Targets:    sortedKeys(entry.targets),
			Categories: sortedKeys(entry.categories),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Ext < out[j].Ext })
	return out
}

func sortedKeys(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}
