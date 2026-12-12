package main

import (
	"fmt"
	"github.com/ashwinyue/monster/internal/pkg/client"
	"github.com/ashwinyue/monster/pkg/log"
)

type AuthSuccess struct {
}

func main() {
	url := "http://example.com/api"
	request := client.NewRequest()
	response, err := request.
		SetBody([]byte(`{"username":"testuser", "password":"testpass"}`)).
		SetResult(&AuthSuccess{}).
		Post(url)
	if err != nil {
		log.Errorf("request failed: %v\n", err)
	}

	fmt.Print(response)

	if response.StatusCode() >= 400 {
		fmt.Printf("server returned error status: %d\n", response.StatusCode())
	}

	//resp, err := client.R().
	//	SetBody(Article{
	//		Tags: []string{"new tag1", "new tag2"},
	//	}).
	//	SetAuthToken("C6A79608-782F-4ED0-A11D-BD82FAD829CD").
	//	SetError(&errorStruct). // Note the address of the error struct is passed here.
	//	Patch("https://myapp.com/articles/1234")
	//
	//if err != nil {
	//	fmt.Printf("request failed: %v\n", err)
	//} else if resp.IsError() { // Check whether this is an error response.
	//	fmt.Printf("error code: %d\n", errorStruct.Code)
	//	// Handle the error code as needed.
	//}

}
