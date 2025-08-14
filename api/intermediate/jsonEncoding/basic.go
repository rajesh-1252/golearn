package jsonencoding

import (
	"encoding/json"
	"fmt"
	"log"
)

// marshal = go to json
// unmarshal = json to go

type User struct {
	Name     string `json:"name"`
	Age      int    `json:"age"`
	Email    string `json:"email"`
	password string `json:"-"`
}

func Marshal() {
	user1 := User{"rajesh", 25, "rajesh@gmail.com", "hello"}
	data, err := json.Marshal(user1)
	if err != nil {
		log.Fatal("error")
	}
	fmt.Println(string(data))
}

func Unmarshal() {
	jsonStr := `{"name":"Madhan","age":25,"email":"madhan@example.com"}`
	var user2 User
	err := json.Unmarshal([]byte(jsonStr), &user2)
	if err != nil {
		log.Fatal("error while unmarshalling")
	}
	fmt.Println(user2.Name, user2.Age, user2.Email)
}

func DynamicJSON() {
	jsonStr := `{"name":"Madhan","age":25,"email":"madhan@example.com"}`
	var user map[string]any
	_ = json.Unmarshal([]byte(jsonStr), &user)
	fmt.Println(user["name"])
	fmt.Println(user["age"].(float64))
}
