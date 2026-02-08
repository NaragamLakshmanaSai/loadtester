package handlers

import (
	"net/http"

	"github.com/NaragamLakshmanaSai/traya/models"
	"github.com/NaragamLakshmanaSai/traya/services/tests/domain"
	"github.com/NaragamLakshmanaSai/traya/services/tests/models/db"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type TestsHandler struct {
	TestsDomain *domain.TestsDomain
}

func (handler *TestsHandler) CreateTest(ctx *gin.Context) {
	response := models.CommonResponse{}

	// fetch the fencing body
	var test db.Test
	err := ctx.ShouldBindBodyWith(&test, binding.JSON)
	if err != nil {
		response.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}

	// save the fencing
	testRes, err := handler.TestsDomain.CreateTest(ctx, test)
	if err != nil {
		response.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(ctx, http.StatusOK, "Success", testRes)
}

func (handler *TestsHandler) FetchTests(ctx *gin.Context) {
	response := models.CommonResponse{}

	// save the fencing
	tests, total, err := handler.TestsDomain.FetchTests(ctx)
	if err != nil {
		response.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(ctx, http.StatusOK, "Success", gin.H{
		"tests": tests,
		"total": total,
	})
}

func (handler *TestsHandler) FetchTestExecutions(ctx *gin.Context) {
	response := models.CommonResponse{}

	testIDParam := ctx.Param("testID")
	objectID, err := bson.ObjectIDFromHex(testIDParam)
	testExecutions, total, err := handler.TestsDomain.FetchTestExecutions(ctx, objectID)
	if err != nil {
		response.Failure(ctx, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(ctx, http.StatusOK, "Success", gin.H{
		"testExecutions": testExecutions,
		"total":          total,
	})
}
