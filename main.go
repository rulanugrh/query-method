package main

import (
	"fmt"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type PaginateRequest struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
}

type serviceInit struct {
	db *gorm.DB
}
type featureService interface {
	queryMethod(ctx fiber.Ctx) error
	postMethod(ctx fiber.Ctx) error
	getMethod(ctx fiber.Ctx) error
}

func NewInitService(db *gorm.DB) featureService {
	return &serviceInit{
		db: db,
	}
}

func main() {
	db, err := initDB()
	if err != nil {
		log.Println(err.Error())
	}

	service := NewInitService(db)

	app := fiber.New()

	app.Query("/query", service.queryMethod)
	app.Get("/get", service.getMethod)
	app.Post("/post", service.postMethod)

	app.Listen(":3000")
}

func (s *serviceInit) queryMethod(ctx fiber.Ctx) error {
	var req PaginateRequest
	var res map[string]interface{}

	err := ctx.Bind().Body(&req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"code": 500,
			"msg":  err.Error(),
		})
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PerPage <= 0 {
		req.PerPage = 10
	}
	data := s.db.Table("orders").Scopes(paginate(req.Page, req.PerPage)).Find(&res)
	if data.RowsAffected == 0 {
		return ctx.Status(404).JSON(fiber.Map{
			"code": 404,
			"msg":  "Data is not having created by user",
		})
	}

	if data.Error != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"code": 400,
			"msg":  data.Error.Error(),
		})
	}

	return ctx.Status(200).JSON(fiber.Map{
		"metadata": fiber.Map{
			"code": 200,
			"msg":  "Success Get Data",
		},
		"paginate": fiber.Map{
			"page":     req.Page,
			"per_page": req.PerPage,
		},
		"data": res,
	})
}

func (s *serviceInit) postMethod(ctx fiber.Ctx) error {
	var req PaginateRequest
	var res map[string]interface{}

	err := ctx.Bind().Body(&req)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"code": 500,
			"msg":  err.Error(),
		})
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PerPage <= 0 {
		req.PerPage = 10
	}
	data := s.db.Table("orders").Scopes(paginate(req.Page, req.PerPage)).Find(&res)
	if data.RowsAffected == 0 {
		return ctx.Status(404).JSON(fiber.Map{
			"code": 404,
			"msg":  "Data is not having created by user",
		})
	}

	if data.Error != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"code": 400,
			"msg":  data.Error.Error(),
		})
	}

	return ctx.Status(200).JSON(fiber.Map{
		"metadata": fiber.Map{
			"code": 200,
			"msg":  "Success Get Data",
		},
		"paginate": fiber.Map{
			"page":     req.Page,
			"per_page": req.PerPage,
		},
		"data": res,
	})
}

func (s *serviceInit) getMethod(ctx fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page"))
	per_page, _ := strconv.Atoi(ctx.Query("per_page"))
	var res map[string]interface{}

	data := s.db.Table("orders").Scopes(paginate(page, per_page)).Find(&res)
	if data.RowsAffected == 0 {
		return ctx.Status(404).JSON(fiber.Map{
			"code": 404,
			"msg":  "Data is not having created by user",
		})
	}

	if data.Error != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"code": 400,
			"msg":  data.Error.Error(),
		})
	}

	return ctx.Status(200).JSON(fiber.Map{
		"metadata": fiber.Map{
			"code": 200,
			"msg":  "Success Get Data",
		},
		"paginate": fiber.Map{
			"page":     page,
			"per_page": per_page,
		},
		"data": res,
	})
}

func initDB() (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local", "root", "1", "127.0.0.1", "3306", "db_pea")
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Printf("Failed connect to db: %s", err.Error())
		return nil, err
	}

	return db, nil
}

func paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}
