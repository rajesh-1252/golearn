package interfaceeg

import "fmt"

type Logger interface {
	Log(message string)
}

type ConsoleLogger struct{}

func (l ConsoleLogger) Log(message string) {
	fmt.Println("console logger", message)
}

type FileLogger struct{}

func (f FileLogger) Log(message string) {
	fmt.Println("File logger", message)
}

type PaymentProcessor struct {
	logger Logger
}

func NewPaymentProccessor(logger Logger) *PaymentProcessor {
	return &PaymentProcessor{logger: logger}
}

func (p *PaymentProcessor) ProcessPayment(amount float64) {
	p.logger.Log(fmt.Sprintf("Processing payment $%.2f", amount))
}

func Di2() {
}
