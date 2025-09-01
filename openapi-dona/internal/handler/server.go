package service

import (
	"database/sql"
	"substack-pki/openapi-dona/internal/repository"

	"github.com/gin-gonic/gin"
)

type DonaHandler interface {
	HandleInitPartner(c *gin.Context)
	HandleInitMember(c *gin.Context)
	HandleDetailMember(c *gin.Context)
	HandleTopup(c *gin.Context)
	HandleValidateSignature(c *gin.Context)
}

type server struct {
	DB          *sql.DB
	partnerRepo repository.PartnerRepository
	memberRepo  repository.MemberRepository
	topupRepo   repository.TopupRepository
}

func NewServer(db *sql.DB) DonaHandler {
	return &server{
		DB:          db,
		partnerRepo: repository.NewPartnerRepository(db),
		memberRepo:  repository.NewMemberRepository(db),
		topupRepo:   repository.NewTopupRepository(db),
	}
}
