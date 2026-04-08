package handler

import (
	"strconv"

	"github.com/JordanMarcelino/go-gin-starter/internal/constant"
	"github.com/JordanMarcelino/go-gin-starter/internal/file/service"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/utils/ginutils"
	"github.com/gin-gonic/gin"
)

type FileHandler struct {
	fileService service.FileService
}

func NewFileHandler(fileService service.FileService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
	}
}

func (h *FileHandler) UploadFile(ctx *gin.Context) {
	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.Error(err)
		return
	}

	userID := h.getUserID(ctx)
	response, err := h.fileService.UploadFile(ctx.Request.Context(), userID, file)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseCreated(ctx, response)
}

func (h *FileHandler) ListFiles(ctx *gin.Context) {
	userID := h.getUserID(ctx)
	files, err := h.fileService.ListFiles(ctx.Request.Context(), userID)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseOK(ctx, files)
}

func (h *FileHandler) GetFileByID(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}

	file, err := h.fileService.GetFileByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.Error(err)
		return
	}

	// Serve the file
	ctx.File(file.Path)
}

func (h *FileHandler) DownloadFile(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}

	file, err := h.fileService.GetFileByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.Error(err)
		return
	}

	// Set download headers
	ctx.Header("Content-Disposition", "attachment; filename="+file.Name)
	ctx.Header("Content-Type", file.MimeType)
	ctx.File(file.Path)
}

func (h *FileHandler) getUserID(ctx *gin.Context) int64 {
	if id, exists := ctx.Get(constant.CTX_USER_ID); exists {
		if userID, ok := id.(int64); ok {
			return userID
		}
	}
	return 0
}
