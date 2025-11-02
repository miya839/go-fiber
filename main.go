package main

import (
	"log"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func handler(c *fiber.Ctx) error {

	name := c.Query("name")

	// 取得したデータをJSON形式でレスポンスとして返す
	if name == "" {
		return c.JSON(fiber.Map{
			"message": "Hello, fiber api server!",
		})
	} else {
		return c.JSON(fiber.Map{
			"message": fmt.Sprintf("Hello, %s", name),
		})
	}
}

func helloPathHandler(c *fiber.Ctx) error {
	// 1. パスパラメータの取得
	name := c.Params("name")

	// 抽出したIDが空でないか、または追加でバリデーションを行う
	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "name is missing",
			})
	}

	// 取得したパラメータを使ってJSONを返す
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": fmt.Sprintf("Hello, %s", name),
	})
}

// User構造体: クライアントから受け取るJSONデータに対応するGoの構造体
type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}


// userCreateHandler は新しいユーザーを作成するためのPOSTリクエストを処理します。
func userCreateHandler(c *fiber.Ctx) error {
	// 1. 構造体の定義
	user := new(User)

	// 2．リクエストボディのJSON/XML/Formデータを構造体 'user' にバインド
	if err := c.BodyParser(user); err != nil {
		// バインドエラー（例: 不正なJSON形式）が発生した場合
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "リクエストボディの形式が不正です。: " + err.Error(),
		})
	}

	// ここでデータベースにデータを保存するなどの実際の処理を行います
	log.Printf("Received new user: Name=%s, Email=%s", user.Name, user.Email)

	// 成功レスポンスを返す (ステータスコード 201 Created)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User successfully created!",
		"data":    user, // 受け取ったデータをそのまま返す
	})
}


// userModifyHandler はユーザーを更新するためのPUTリクエストを処理します。
func userModifyHandler(c *fiber.Ctx) error {
	// 1. 構造体の定義
	user := new(User)

	// 2．リクエストボディのJSON/XML/Formデータを構造体 'user' にバインド
	if err := c.BodyParser(user); err != nil {
		// バインドエラー（例: 不正なJSON形式）が発生した場合
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "リクエストボディの形式が不正です。: " + err.Error(),
		})
	}

	// ここでデータベースにデータを保存するなどの実際の処理を行います
	log.Printf("Received new user: Name=%s, Email=%s", user.Name, user.Email)

	// 成功レスポンスを返す (ステータスコード 201 Created)
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func main() {
	// Fiberアプリの新しいインスタンスを作成
	app := fiber.New()
	app.Use(logger.New(logger.Config{
    	Format: "[${ip}]:${port} ${status} - ${method} ${path} | ${body}\n",
	}))

	// --- ルーティングの定義 ---

	// 1. 基本的なテキストレスポンス (GET /)
	helloGroup := app.Group("/hello")
	helloGroup.Get("/", handler)
	helloGroup.Get("/:name", helloPathHandler)

	// 2. POSTリクエスト
	userGroup := app.Group("/users")
	userGroup.Post("/", userCreateHandler)
	userGroup.Put("/", userModifyHandler)

	// app.Listen()はエラーを返すので、log.Fatalでエラー処理を行う
	log.Fatal(app.Listen(":8080"))
}