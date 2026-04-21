package order

import (
	"errors"
	"net/http"

	"github.com/ZB-io/roost-sample-alcohol-api/internal/auth"
	"github.com/ZB-io/roost-sample-alcohol-api/pkg/errs"
	"github.com/gin-gonic/gin"
)

// Handler binds the order endpoints to Gin.
type Handler struct {
	svc    *Service
	issuer *auth.TokenIssuer
}

// NewHandler constructs a Handler.
func NewHandler(svc *Service, issuer *auth.TokenIssuer) *Handler {
	return &Handler{svc: svc, issuer: issuer}
}

// Register wires the HTTP routes. Call once during cmd/api startup.
func (h *Handler) Register(r *gin.Engine) {
	g := r.Group("/orders")
	g.Use(h.authMiddleware)
	g.POST("", h.Place)
	g.GET(":id", h.Get)
	g.POST(":id/cancel", h.Cancel)
}

// authMiddleware extracts the JWT and stashes claims in the context.
func (h *Handler) authMiddleware(c *gin.Context) {
	raw := c.GetHeader("Authorization")
	if len(raw) < 8 || raw[:7] != "Bearer " {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
		return
	}
	claims, err := h.issuer.Parse(raw[7:])
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}
	c.Set("claims", claims)
	c.Next()
}

// Place handles POST /orders.
func (h *Handler) Place(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)
	var req PlaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.IdempotencyKey = c.GetHeader("Idempotency-Key")

	ord, err := h.svc.Place(c.Request.Context(), claims.UserID, claims.Jurisdiction, req)
	if err != nil {
		h.renderError(c, err)
		return
	}
	c.JSON(http.StatusCreated, ord)
}

// Get handles GET /orders/{id}. Enforces the BOLA ownership gate.
func (h *Handler) Get(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)
	ord, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.renderError(c, err)
		return
	}
	if err := auth.AuthorizeOwnership(claims, ord.UserID); err != nil {
		// BOLA: masquerade as not-found so we don't leak existence.
		h.renderError(c, errs.ErrNotFound)
		return
	}
	c.JSON(http.StatusOK, ord)
}

// Cancel handles POST /orders/{id}/cancel.
func (h *Handler) Cancel(c *gin.Context) {
	claims := c.MustGet("claims").(*auth.Claims)
	ord, err := h.svc.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.renderError(c, err)
		return
	}
	if err := auth.AuthorizeOwnership(claims, ord.UserID); err != nil {
		h.renderError(c, err)
		return
	}
	if err := h.svc.Cancel(c.Request.Context(), ord.ID); err != nil {
		h.renderError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": ord.ID, "status": StatusCancelled})
}

// renderError maps sentinel errors to HTTP status codes.
//
// KNOWN DRIFT: api/openapi.yaml declares 409 Conflict for the
// idempotency-key collision case, but this handler returns 403 Forbidden
// for ErrConflict. Tracked in PAY-1284 — the APIContractAnalyzer should
// flag this as a drift-pin scenario.
func (h *Handler) renderError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, errs.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	case errors.Is(err, errs.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	case errors.Is(err, errs.ErrConflict):
		// DRIFT from openapi: should be 409.
		c.JSON(http.StatusForbidden, gin.H{"error": "conflict"})
	case errors.Is(err, errs.ErrAgeGate):
		c.JSON(http.StatusForbidden, gin.H{"error": "age gate"})
	case errors.Is(err, errs.ErrJurisdictionBlocked):
		c.JSON(http.StatusForbidden, gin.H{"error": "jurisdiction"})
	case errors.Is(err, errs.ErrRateLimited):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate limited"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
	}
}
