package common

import (
	"fmt"
	"os"
	"time"
)

const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	Gray    = "\033[90m"
	Bold    = "\033[1m"
	BrightRed   = "\033[91m"
	BrightGreen = "\033[92m"
	BrightYellow = "\033[93m"
	BrightBlue  = "\033[94m"
	BrightMagenta = "\033[95m"
	BrightCyan = "\033[96m"
	Underline = "\033[4m"
)

var (
	colors = map[string]string{
		"INFO":    "\033[1m" + BrightCyan,
		"WARN":    "\033[1m" + BrightYellow,
		"ERROR":   "\033[1m" + BrightRed,
		"DEBUG":   Gray,
		"ELECTION": "\033[1m" + BrightMagenta,
		"REPL":    "\033[1m" + BrightGreen,
		"CATCHUP": "\033[1m" + Blue,
		"RPC":    "\033[1m" + Cyan,
	}
)

type Logger struct {
	nodeID    string
	enableFmt bool
}

func NewLogger(nodeID string) *Logger {
	return &Logger{
		nodeID:    nodeID,
		enableFmt: os.Getenv("NO_COLOR") == "",
	}
}

func (l *Logger) format(level, msg string) string {
	ts := time.Now().Format("06-01-02 15:04:05.000")
	tag := ""
	if l.nodeID != "" {
		tag = fmt.Sprintf("[%s]", l.nodeID)
	}
	clr := colors[level]
	if !l.enableFmt {
		clr = ""
		ts = ""
	}
	return fmt.Sprintf("%s%s %s%s %s%s", ts, tag, clr, level, Reset, msg)
}

func (l *Logger) Printf(level, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	out := l.format(level, msg)
	fmt.Println(out)
}

func (l *Logger) Infof(format string, args ...interface{})  { l.Printf("INFO", format, args...) }
func (l *Logger) Warnf(format string, args ...interface{})   { l.Printf("WARN", format, args...) }
func (l *Logger) Errorf(format string, args ...interface{})  { l.Printf("ERROR", format, args...) }
func (l *Logger) Debugf(format string, args ...interface{})  { l.Printf("DEBUG", format, args...) }
func (l *Logger) Electf(format string, args ...interface{})  { l.Printf("ELECTION", format, args...) }
func (l *Logger) Replf(format string, args ...interface{})   { l.Printf("REPL", format, args...) }
func (l *Logger) Catchupf(format string, args ...interface{}) { l.Printf("CATCHUP", format, args...) }
func (l *Logger) Rpcf(format string, args ...interface{})    { l.Printf("RPC", format, args...) }