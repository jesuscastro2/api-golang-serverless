package handlers

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func UploadFile(c *gin.Context) {

	file, err := c.FormFile("file")

	if err != nil {

		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "Archivo requerido",
			},
		)

		return
	}

	filename := filepath.Base(
		file.Filename,
	)

	path := "./uploads/" + filename

	if err := c.SaveUploadedFile(
		file,
		path,
	); err != nil {

		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)

		return
	}

	c.JSON(
		http.StatusOK,
		gin.H{
			"file": filename,
		},
	)
}
