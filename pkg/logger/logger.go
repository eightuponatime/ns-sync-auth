package logger

import (
	"log"
	"os"
)

var (
	InfoLogger  *log.Logger
	ErrorLogger *log.Logger
)

func init() {
	InfoLogger = log.New(os.Stdout, "[INFO] ", log.Ldate|log.Ltime|log.Lshortfile)
	ErrorLogger = log.New(os.Stderr, "[ERROR] ", log.Ldate|log.Ltime|log.Lshortfile)
}

func Info(msg string) {
	InfoLogger.Println(msg)
}

func Infof(format string, args ...interface{}) {
	InfoLogger.Printf(format, args...)
}

func Error(msg string) {
	ErrorLogger.Println(msg)
}

func Errorf(format string, args ...interface{}) {
	ErrorLogger.Printf(format, args...)
}
