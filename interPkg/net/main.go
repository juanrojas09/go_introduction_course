package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Data struct {
	Data    User    `json:"data"`
	Support Support `json:"support"`
}

const (
	base = "https://reqres.in/api/logout"
)

type User struct {
	Id        uint   `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Avatar    string `json:"avatar"`
}
type Support struct {
	Url  string `json:"url"`
	Text string `json:"text"`
}

type UserCreatedDto struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password,omitempty"`
}
type UserResponseDto struct {
	Id    string
	Token string
}

func main() {

	// resp, err := GetReqExampole("https://reqres.in/api/users/2")
	user, err := Post(base, nil)
	if err != nil {
		fmt.Println("error serializando json")
	}
	fmt.Println(string(user))

}

func GetReqExampole(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return body, err

}

func Get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	//crear cliente

	//puntero a la struct que esta dentro del http request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode > 299 {
		return nil, fmt.Errorf("status code %d", resp.StatusCode)
	}
	defer resp.Body.Close() // para que es eso?

	parsedResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return parsedResp, nil
}

func GetUser(userId string) (*User, error) {

	resp, err := Get(fmt.Sprintf("%s/%d", base, 2))
	if err != nil {
		fmt.Println(err)
	}

	//convertir bytes a string
	// fmt.Println(string(resp))

	var dataResponse Data

	if err := json.Unmarshal(resp, &dataResponse); err != nil {
		return nil, err
	}
	return &dataResponse.Data, err

}

func Post(url string, data interface{}) ([]byte, error) {
	b, err := json.Marshal(data)
	fmt.Println(string(b))
	if err != nil {
		fmt.Println(err)
	}

	var parsedReader io.Reader
	if data != nil {
		parsedReader = bytes.NewBuffer(b)
	} else {
		parsedReader = nil
	}
	req, err := http.NewRequest(http.MethodPost, url, parsedReader)
	if err != nil {
		fmt.Println(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", "reqres-free-v1")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err)

	}

	if resp.StatusCode > 299 {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}
	defer resp.Body.Close()

	parsedResp, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
	}

	return parsedResp, nil

}

func CreateUser(email string, user string) (*UserResponseDto, error) {
	url := fmt.Sprintf("%s", base)

	dto := UserCreatedDto{
		Email:    email,
		Username: user,
		Password: "123",
	}
	resp, err := Post(url, dto)
	fmt.Println(err)
	if err != nil {
		return nil, err
	}

	responseDto := UserResponseDto{}

	err = json.Unmarshal(resp, &responseDto)

	if err != nil {
		return nil, err
	}

	parsedResponse := &responseDto

	return parsedResponse, nil

}
