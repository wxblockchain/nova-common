package logger

//
//import (
//	"context"
//	"github.com/sirupsen/logrus"
//	"path/filepath"
//	"runtime"
//	"strconv"
//	"strings"
//	"sync"
//)
//
//type logrusLogger struct {
//	entry *logrus.Entry
//}
//
//var once sync.Once
//var ll *logrus.Logger
//
//// NewLogrus 创建一个logrus logger
//// level: 日志级别
//// reportCaller: 是否打印代码行
//// disableHTMLEscape: 是否禁用HTML转义
//func NewLogrus(level string, reportCaller, disableHTMLEscape bool) Logger {
//	once.Do(func() {
//		ll = logrus.New()
//		var formatter logrus.Formatter = &logrus.JSONFormatter{
//			TimestampFormat:   "2006-01-02 15:04:05",
//			DisableHTMLEscape: disableHTMLEscape,
//			CallerPrettyfier: func(f *runtime.Frame) (string, string) {
//				function := f.Function
//				skip := 7
//				if strings.HasSuffix(function, "f") {
//					skip = 8
//				}
//				if pc, file, line, ok := runtime.Caller(skip); ok {
//					if fn := runtime.FuncForPC(pc); fn != nil {
//						return fn.Name(),
//							filepath.Base(file) + ":" + strconv.Itoa(line)
//					}
//				}
//				return f.Function, filepath.Base(f.File) + ":" + strconv.Itoa(f.Line)
//			},
//		}
//
//		ll.SetFormatter(formatter)
//
//		//打印代码行
//		ll.SetReportCaller(reportCaller)
//		lvl, _ := logrus.ParseLevel(level)
//
//		ll.SetLevel(lvl)
//	})
//
//	return &logrusLogger{
//		entry: logrus.NewEntry(ll),
//	}
//}
//
//func (l *logrusLogger) WithContext(ctx context.Context) Logger {
//	return &logrusLogger{
//		entry: l.entry.WithContext(ctx),
//	}
//}
//
//func (l *logrusLogger) WithField(key string, value interface{}) Logger {
//	entry := l.entry.WithField(key, value)
//	return &logrusLogger{
//		entry: entry,
//	}
//}
//
//func (l *logrusLogger) WithFields(fields map[string]interface{}) Logger {
//	entry := l.entry.WithFields(fields)
//	return &logrusLogger{
//		entry: entry,
//	}
//}
//
//func (l *logrusLogger) WithError(err error) Logger {
//	entry := l.entry.WithError(err)
//	return &logrusLogger{
//		entry: entry,
//	}
//}
//
//func (l *logrusLogger) Debugf(format string, args ...interface{}) {
//	l.entry.Debugf(format, args...)
//}
//
//func (l *logrusLogger) Infof(format string, args ...interface{}) {
//	l.entry.Infof(format, args...)
//}
//
//func (l *logrusLogger) Printf(format string, args ...interface{}) {
//	l.entry.Printf(format, args...)
//}
//
//func (l *logrusLogger) Warnf(format string, args ...interface{}) {
//	l.entry.Warnf(format, args...)
//}
//
//func (l *logrusLogger) Warningf(format string, args ...interface{}) {
//	l.entry.Warningf(format, args...)
//}
//
//func (l *logrusLogger) Errorf(format string, args ...interface{}) {
//	l.entry.Errorf(format, args...)
//}
//
//func (l *logrusLogger) Fatalf(format string, args ...interface{}) {
//	l.entry.Fatalf(format, args...)
//}
//
//func (l *logrusLogger) Panicf(format string, args ...interface{}) {
//	l.entry.Panicf(format, args...)
//}
//
//func (l *logrusLogger) Debug(args ...interface{}) {
//	l.entry.Debug(args...)
//}
//
//func (l *logrusLogger) Info(args ...interface{}) {
//	l.entry.Info(args...)
//}
//
//func (l *logrusLogger) Print(args ...interface{}) {
//	l.entry.Print(args...)
//}
//
//func (l *logrusLogger) Warn(args ...interface{}) {
//	l.entry.Warn(args...)
//}
//
//func (l *logrusLogger) Warning(args ...interface{}) {
//	l.entry.Warning(args...)
//}
//
//func (l *logrusLogger) Error(args ...interface{}) {
//	l.entry.Error(args...)
//}
//
//func (l *logrusLogger) Fatal(args ...interface{}) {
//	l.entry.Fatal(args...)
//}
//
//func (l *logrusLogger) Panic(args ...interface{}) {
//	l.entry.Panic(args...)
//}
//
//func (l *logrusLogger) Debugln(args ...interface{}) {
//	l.entry.Debugln(args...)
//}
//
//func (l *logrusLogger) Infoln(args ...interface{}) {
//	l.entry.Infoln(args...)
//}
//
//func (l *logrusLogger) Println(args ...interface{}) {
//	l.entry.Println(args...)
//}
//
//func (l *logrusLogger) Warnln(args ...interface{}) {
//	l.entry.Warnln(args...)
//}
//
//func (l *logrusLogger) Warningln(args ...interface{}) {
//	l.entry.Warningln(args...)
//}
//
//func (l *logrusLogger) Errorln(args ...interface{}) {
//	l.entry.Errorln(args...)
//}
//
//func (l *logrusLogger) Fatalln(args ...interface{}) {
//	l.entry.Fatalln(args...)
//}
//
//func (l *logrusLogger) Panicln(args ...interface{}) {
//	l.entry.Panicln(args...)
//}
