package controllers

import (
	"gin-cinema-management/database/connection"
	"gin-cinema-management/dto"
	"gin-cinema-management/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// POST /
func CreateBioskop(ctx *gin.Context) {
	var newBioskopDto dto.CreateBioskopReq

	err := ctx.ShouldBind(&newBioskopDto)
	if err != nil {
		log.Fatalln(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error",
		})
		return
	}

	// Validate inputs
	if newBioskopDto.Nama == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "'nama' cannot be empty",
		})
		return
	}
	if newBioskopDto.Lokasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "'lokasi' cannot be empty",
		})
		return
	}

	sqlCreateCinema := `INSERT INTO bioskops (nama, rating, lokasi) VALUES ($1, $2, $3) RETURNING id, nama, rating, lokasi, created_at, updated_at`
	params := []any{
		newBioskopDto.Nama,
		newBioskopDto.Rating,
		newBioskopDto.Lokasi,
	}

	var result models.Bioskop

	err = connection.DBconn.QueryRow(sqlCreateCinema, params...).Scan(
		&result.ID,
		&result.Nama,
		&result.Rating,
		&result.Lokasi,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed creating cinema",
		})
		// fmt.Println(err, newCinemaDto)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Success creating cinema",
		"data":    result,
	})
}
