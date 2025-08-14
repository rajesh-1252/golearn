package errorhandling

// https://chatgpt.com/c/6888f60a-2594-8000-9fee-87c77bf12146
// %w = "wrap" the error
import (
	"errors"
	"fmt"
)

// type error interface {
// 	Error() string
// }

type MyError struct {
	Code int
	Msg  string
}

type CustomError struct {
	StatusCode int
	Msg        string
}

func (c *CustomError) Error() string {
	return ""
}

func throwCustomError() error {
	return fmt.Errorf("wrapped %w", &CustomError{StatusCode: 404, Msg: "not found"})
}

func (e MyError) Error() string {
	return fmt.Sprintf("error %d: %s", e.Code, e.Msg)
}

var errNotFound = errors.New("NOT FOUND")

func ReturnNotFoundError() error {
	return fmt.Errorf("this is the not found error %w", errNotFound)
}

func ErrorHandling() {
	fmt.Println("this is ")

	err := errors.New("something went wrong")
	fmt.Println(err)

	myerror := MyError{Code: 404, Msg: "not found"}
	val := myerror.Error()
	fmt.Println("val", val)

	returnVal := ReturnNotFoundError()

	fmt.Println(errors.Is(returnVal, errNotFound), "fasdf")
	// error.As ex

	err1 := throwCustomError()

	var ce *CustomError
	if errors.As(err1, &ce) {
		fmt.Println("error matched")
	}
}
