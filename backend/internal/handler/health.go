package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Pinger checks that a dependency answers. *pgxpool.Pool satisfies it.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Health handles GET /healthz (liveness). It answers 200 while the process runs
// and never checks dependencies, so a database outage does not restart the app.
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// Ready handles GET /readyz (readiness). It tells a load balancer whether this
// instance can serve traffic right now, which needs a working database.
func Ready(db Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			writeProblem(c, http.StatusServiceUnavailable, CodeUnavailable, "database is unavailable")
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	}
}
