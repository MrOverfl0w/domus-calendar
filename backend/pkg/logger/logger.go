package logger

import (
	"log"
	"os"
)

func New() *log.Logger {
	return log.New(os.Stdout, "[domus-calendar] ", log.LstdFlags|log.Lshortfile)
}
