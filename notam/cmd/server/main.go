package main

import (
	"context"
	"log"
	"os"

	"notam/internal/handlers"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()
	e.HideBanner = true

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Static files - in production these are served from embedded FS
	e.Static("/public", "public")

	// Routes
	e.GET("/", handlers.Home)
	e.GET("/api/hello", handlers.Hello)
	e.POST("/api/notam", handlers.SampleNotam)

	// Lambda vs local
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" || os.Getenv("AWS_EXECUTION_ENV") != "" {
		log.Println("Running in AWS Lambda")
		lambda.Start(adaptEchoToLambda(e))
	} else {
		log.Println("Starting local dev server on :8080")
		e.Logger.Fatal(e.Start(":8080"))
	}
}

// adaptEchoToLambda is a minimal adapter. For production, use:
// go get github.com/awslabs/aws-lambda-go-api-proxy/echo
func adaptEchoToLambda(e *echo.Echo) func(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return func(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		// This is a placeholder. Real implementation uses echoadapter.New(e)
		return events.APIGatewayProxyResponse{
			StatusCode: 200,
			Headers:    map[string]string{"Content-Type": "text/html; charset=utf-8"},
			Body:       `<h1>NOTAM Explorer</h1><p>Lambda ready. Add aws-lambda-go-api-proxy for full routing.</p>`,
		}, nil
	}
}