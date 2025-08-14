package intermediate

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func fetch() (interface{}, error) {
	url := "https://jsonplaceholder.typicode.com/todos/2"
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	user, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	var data map[string]interface{}
	err = json.Unmarshal(user, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func Fetching() {
	user, err := fetch()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(user)
}
