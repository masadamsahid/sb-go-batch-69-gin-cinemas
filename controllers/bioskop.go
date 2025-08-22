package controllers

import (
	"database/sql"
	"fmt"
	"gin-cinema-management/database/connection"
	"gin-cinema-management/dto"
	"gin-cinema-management/models"
	"log"
	"net/http"
	"strconv"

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
	if newBioskopDto.Rating < 0 || newBioskopDto.Rating > 10 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "'rating' must be between 0 to 10",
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

// GET /
func GetAllBioskop(ctx *gin.Context) {
	queryGetBioskops := `SELECT id, nama, rating, lokasi, created_at, updated_at FROM bioskops ORDER BY id`
	var bioskops []models.Bioskop
	rows, err := connection.DBconn.Query(queryGetBioskops)
	if err != nil {
		fmt.Println(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed retrieving bioskops",
		})
		return
	}

	defer rows.Close()
	for rows.Next() {
		var bioskop models.Bioskop
		if err = rows.Scan(
			&bioskop.ID,
			&bioskop.Nama,
			&bioskop.Rating,
			&bioskop.Lokasi,
			&bioskop.CreatedAt,
			&bioskop.UpdatedAt,
		); err != nil {
			fmt.Println(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Failed retrieving bioskops",
			})
			return
		}
		bioskops = append(bioskops, bioskop)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Success retrieving bioskops",
		"data":    bioskops,
	})
}

// GET /:id
func GetBioskopByID(ctx *gin.Context) {
	strId := ctx.Param("id")
	id, err := strconv.Atoi(strId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid bioskop ID",
		})
		return
	}

	queryGetBioskopByID := `SELECT id, nama, rating, lokasi, created_at, updated_at FROM bioskops WHERE id = $1`

	var bioskop models.Bioskop
	if err := connection.DBconn.QueryRow(queryGetBioskopByID, id).Scan(&bioskop.ID, &bioskop.Nama, &bioskop.Rating, &bioskop.Lokasi, &bioskop.CreatedAt, &bioskop.UpdatedAt); err != nil {
		fmt.Println(err)
		status := http.StatusInternalServerError
		msg := "Failed retrieving bioskop"

		if err.Error() == sql.ErrNoRows.Error() {
			status = http.StatusNotFound
			msg = "Bioskop not found"
		}

		ctx.JSON(status, gin.H{
			"message": msg,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Success retrieving bioskop",
		"data":    bioskop,
	})
}

// PUT /:id
func UpdateBioskopByID(ctx *gin.Context) {
	var updateBioskopDto dto.UpdateBioskopReq

	err := ctx.ShouldBind(&updateBioskopDto)
	if err != nil {
		log.Fatalln(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error",
		})
		return
	}

	// Validate inputs
	if updateBioskopDto.Nama == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "'nama' cannot be empty",
		})
		return
	}
	if updateBioskopDto.Lokasi == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "'lokasi' cannot be empty",
		})
		return
	}
	if updateBioskopDto.Rating < 0 || updateBioskopDto.Rating > 10 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "'rating' must be between 0 to 10",
		})
		return
	}

	strId := ctx.Param("id")
	id, err := strconv.Atoi(strId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid bioskop ID",
		})
		return
	}

	sqlUpdateBioskopByID := `
UPDATE bioskops
SET
  nama = $2,
  rating = $3,
  lokasi = $4,
  updated_at = NOW()
WHERE
  id = $1
RETURNING
  id,
  nama,
  rating,
  lokasi,
  created_at,
  updated_at
`

	var updatedBioskop models.Bioskop
	row := connection.DBconn.QueryRow(sqlUpdateBioskopByID, id, updateBioskopDto.Nama, updateBioskopDto.Rating, updateBioskopDto.Lokasi)
	if err = row.Scan(&updatedBioskop.ID, &updatedBioskop.Nama, &updatedBioskop.Rating, &updatedBioskop.Lokasi, &updatedBioskop.CreatedAt, &updatedBioskop.UpdatedAt); err != nil {
		fmt.Println(err)
		status := http.StatusInternalServerError
		msg := "Failed updating bioskop"

		if err.Error() == sql.ErrNoRows.Error() {
			status = http.StatusNotFound
			msg = "Bioskop not found"
		}

		ctx.JSON(status, gin.H{
			"message": msg,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Success updating bioskop",
		"data":    updatedBioskop,
	})

}

// DELEET /:d
func DeleteBioskopByID(ctx *gin.Context) {
	strId := ctx.Param("id")
	id, err := strconv.Atoi(strId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid bioskop ID",
		})
		return
	}

	var deletedBioskop models.Bioskop
	sqlDeleteBioskopById := `DELETE FROM bioskops WHERE id = $1 RETURNING id`
	if err := connection.DBconn.QueryRow(sqlDeleteBioskopById, id).Scan(&deletedBioskop.ID); err != nil {
		fmt.Println(err)
		status := http.StatusInternalServerError
		msg := "Failed deleting bioskop"

		if err.Error() == sql.ErrNoRows.Error() {
			status = http.StatusNotFound
			msg = "Bioskop not found"
		}

		ctx.JSON(status, gin.H{
			"message": msg,
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Success deleting bioskop",
	})
}
