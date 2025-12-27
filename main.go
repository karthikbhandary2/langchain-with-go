package main

import (
	"github.com/gin-gonic/gin"
	"github.com/karthikbhandary2/go-langchain/routes"
)

func main() {
	r := gin.Default()
	routes.GetVacationRouter(r)
	r.Run()
}
