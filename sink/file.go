package sink

import (
	"errors"

	"gopkg.in/natefinch/lumberjack.v2"
)

// FileParam 文件选项
type FileParam struct {
	Filename   string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool
	LocalTime  bool
}

func DefaultFileParam() FileParam {
	return FileParam{
		MaxSize:    30,
		MaxBackups: 100,
		MaxAge:     90,
		Compress:   true,
		LocalTime:  true,
	}
}

func (p *FileParam) SetDefault() {
	if p.MaxSize <= 0 {
		p.MaxSize = 30
	}
	if p.MaxBackups <= 0 {
		p.MaxBackups = 100
	}
	if p.MaxAge <= 0 {
		p.MaxAge = 90
	}
}

func (p *FileParam) Validate() error {
	if p.Filename == "" {
		return errors.New("file: filename required")
	}
	return nil
}

func NewFileLogger(opts FileParam) *lumberjack.Logger {
	return &lumberjack.Logger{
		Filename:   opts.Filename,
		MaxSize:    opts.MaxSize,
		MaxBackups: opts.MaxBackups,
		MaxAge:     opts.MaxAge,
		Compress:   opts.Compress,
		LocalTime:  opts.LocalTime,
	}
}


var _ Sinker = (*FileSink)(nil)
type FileSink struct {
	lj *lumberjack.Logger
}

func NewFileSink(p FileParam) *FileSink {
	lj := NewFileLogger(p)
	return &FileSink{lj: lj}
}

func (s *FileSink) Write(p []byte) (n int, err error) {
	return s.lj.Write(p)
}

func (s *FileSink) Sync() error {
	return nil
}

func (s *FileSink) Close() error {
	return s.lj.Close()
}

