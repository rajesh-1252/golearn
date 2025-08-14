// https://chatgpt.com/c/68935cdd-b2bc-8330-a500-cca1e0e5536f

package contexteg

import (
	"context"
	"fmt"
)

func Basic() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		<-ctx.Done()
		fmt.Println("cancelled", ctx.Err())
	}()
}
