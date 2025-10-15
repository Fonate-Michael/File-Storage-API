package handlers

import (
	"app/db"
	"app/models"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetHealth(context *gin.Context) {

	context.IndentedJSON(http.StatusOK, gin.H{"health": "API is running with success you can try endpoints like /upload /files /files/:id"})

}

func UploadFile(context *gin.Context) {

	file, err := context.FormFile("file")
	if err != nil {
		context.IndentedJSON(http.StatusBadGateway, gin.H{"message": "Please upload a file ma boi"})
		return
	}
	originaleName := filepath.Base(file.Filename)
	id := uuid.New().String()
	ext := filepath.Ext(file.Filename)
	savedName := originaleName + "_" + id + ext
	savedPath := filepath.Join(os.Getenv("UPLOADS_DIR"), savedName)

	err = context.SaveUploadedFile(file, savedPath)
	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		os.Remove(savedPath)
		return
	}
	_, err = db.DB.Exec("INSERT INTO file_meta_data (id, file_name, storage_path) VALUES ($1, $2, $3)", id, originaleName, savedPath)
	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file meta data"})
		os.Remove(savedPath)
		return
	}

	context.IndentedJSON(http.StatusOK, gin.H{"file_meta_data": gin.H{
		"id":           id,
		"file_name":    originaleName,
		"storage_path": savedPath,
	},
	})
}

func GetFiles(context *gin.Context) {

	row, err := db.DB.Query("SELECT id, file_name, storage_path FROM file_meta_data")
	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch files"})
		return
	}

	var file []models.File

	for row.Next() {
		var f models.File
		err := row.Scan(&f.Id, &f.File_Name, &f.Storage_Path)

		if err != nil {
			context.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch files"})
			return
		}
		file = append(file, f)
	}
	context.IndentedJSON(http.StatusOK, gin.H{"files": file})
}

func DownloadFile(context *gin.Context) {
	id := context.Param("id")

	var filename, filepath string

	err := db.DB.QueryRow("SELECT file_name, storage_path FROM file_meta_data WHERE id=$1", id).Scan(&filename, &filepath)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch file meta data"})
		return
	}
	context.Header("Content-Disposition", "attachment "+filename)
	context.File(filepath)
}

func DeleteFile(context *gin.Context) {
	id := context.Param("id")

	var filename, filepath string

	err := db.DB.QueryRow("SELECT file_name, storage_path FROM file_meta_data WHERE id=$1", id).Scan(&filename, &filepath)

	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch file meta data"})
		return
	}

	os.Remove(filepath)
	_, err = db.DB.Exec("DELETE FROM file_meta_data WHERE id=$1", id)
	if err != nil {
		context.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete file meta data"})
		return
	}
	context.IndentedJSON(http.StatusOK, gin.H{"message": "File deleted successfully"})
}
