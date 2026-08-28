package example

import "github.com/gin-gonic/gin"

func SetupRouter() *gin.Engine {
	router := gin.Default()

	api := router.Group("/api/v1")

	api.GET("/health", healthCheck)

	users := api.Group("/users")

	users.GET("", getUsers)
	users.POST("", createUser)
	users.GET("/:id", getUser)
	users.DELETE("/:id", deleteUser)

	return router
}

type HealthResponse struct {
	Status string `json:"status"`
}

func healthCheck(c *gin.Context) {
	c.JSON(200, HealthResponse{Status: "ok"})
}

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type GetUsersResponse struct {
	Users []User `json:"users"`
}

func getUsers(c *gin.Context) {
	page := c.Query("page")

	if page == "" {
		page = "1"
	}
	c.JSON(200, GetUsersResponse{Users: []User{}})
}

type CreateUserRequest struct {
	Name string `json:"name" binding:"required"`
}

func createUser(c *gin.Context) {
	var req CreateUserRequest

	c.BindJSON(&req)

	c.JSON(201, User{ID: "1", Name: req.Name})
}

func getUser(c *gin.Context) {
	id := c.Param("id")

	token := c.GetHeader("Authorization")

	if token == "" {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	c.JSON(200, User{ID: id, Name: "John Doe"})
}

func deleteUser(c *gin.Context) {
	id := c.Param("id")

	c.JSON(204, gin.H{"message": "User " + id + " deleted"})
}
