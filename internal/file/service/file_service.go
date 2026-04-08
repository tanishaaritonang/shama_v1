package service

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/JordanMarcelino/go-gin-starter/internal/dto"
	"github.com/JordanMarcelino/go-gin-starter/internal/entity"
	"github.com/JordanMarcelino/go-gin-starter/internal/file/repository"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/httperror"
)

type FileService interface {
	UploadFile(ctx context.Context, userID int64, fileHeader *multipart.FileHeader) (*dto.FileResponse, error)
	ListFiles(ctx context.Context, userID int64) ([]dto.FileResponse, error)
	GetFileByID(ctx context.Context, id int64) (*entity.File, error)
}

type fileService struct {
	fileRepo repository.FileRepository
	uploadDir string
}

func NewFileService(fileRepo repository.FileRepository, uploadDir string) FileService {
	// Create upload directory if it doesn't exist
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		panic(fmt.Sprintf("failed to create upload directory: %v", err))
	}
	
	return &fileService{
		fileRepo:  fileRepo,
		uploadDir: uploadDir,
	}
}

func (s *fileService) UploadFile(ctx context.Context, userID int64, fileHeader *multipart.FileHeader) (*dto.FileResponse, error) {
	// Open uploaded file
	file, err := fileHeader.Open()
	if err != nil {
		return nil, httperror.NewServerError()
	}
	defer file.Close()

	// Generate unique filename
	filename := fmt.Sprintf("%d_%s", userID, fileHeader.Filename)
	filePath := filepath.Join(s.uploadDir, filename)

	// Create destination file
	destFile, err := os.Create(filePath)
	if err != nil {
		return nil, httperror.NewServerError()
	}
	defer destFile.Close()

	// Copy content
	_, err = io.Copy(destFile, file)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	// Save to database
	entityFile := &entity.File{
		Name:     fileHeader.Filename,
		Path:     filePath,
		Size:     fileHeader.Size,
		MimeType: fileHeader.Header.Get("Content-Type"),
		UserID:   userID,
	}

	createdFile, err := s.fileRepo.CreateFile(ctx, entityFile)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	return &dto.FileResponse{
		ID:       createdFile.ID,
		Name:     createdFile.Name,
		Size:     createdFile.Size,
		MimeType: createdFile.MimeType,
	}, nil
}

func (s *fileService) ListFiles(ctx context.Context, userID int64) ([]dto.FileResponse, error) {
	files, err := s.fileRepo.ListFiles(ctx, userID)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	var responses []dto.FileResponse
	for _, f := range files {
		responses = append(responses, dto.FileResponse{
			ID:       f.ID,
			Name:     f.Name,
			Size:     f.Size,
			MimeType: f.MimeType,
		})
	}

	return responses, nil
}

func (s *fileService) GetFileByID(ctx context.Context, id int64) (*entity.File, error) {
	file, err := s.fileRepo.GetFileByID(ctx, id)
	if err != nil {
		return nil, httperror.NewServerError()
	}
	return file, nil
}
