package handler

import (
	"database/sql"
	"substack-pki/service-koperasi/internal/repository"

	"github.com/gin-gonic/gin"
)

type KoperasiHandler interface {
	HandleAllowanceTransfer(c *gin.Context)
	HandleMemberDetail(c *gin.Context)
}

type server struct {
	memberRepository repository.MemberRepository
}

var donaUrl = "http://localhost:9000"

func NewServer(db *sql.DB) KoperasiHandler {
	return &server{
		memberRepository: repository.NewMemberRepository(db),
	}
}
