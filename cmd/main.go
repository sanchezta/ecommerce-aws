package main

import (
	"context"
	// "fmt"
	"os"
	// "strings"

	"github.com/aws/aws-lambda-go/events"
	lambda "github.com/aws/aws-lambda-go/lambda"
	"github.com/sanchezta/ecommerce-aws/internal/aws"
)


func main (){
	lambda.Start(ExecuteLambda)
}


func ExecuteLambda (ctx context.Context, request events.APIGatewayV2HTTPRequest) (*events.APIGatewayProxyResponse, error){

	aws.InitAws()

}


 
func ValidateParameter() (bool, string) {
	requiredVars := []string{
		"SecretName",
		"UserPoolId",
		"Region",
		"UrlPrefix",
	}

	for _, v := range requiredVars {
		if _, exists := os.LookupEnv(v); !exists {
			return false, v
		}
	}

	return true, ""
}