package utils

import (
	"LedgerDuck/config"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var logger *zap.Logger

// InitLogger 初始化日志配置
func InitLogger() {
	cfg := config.GetConfig()

	// 日志输出路径（确保目录存在）
	logDir := cfg.Log.Dir
	if err := os.MkdirAll(logDir, 0755); err != nil {
		panic("创建日志目录失败: " + err.Error())
	}
	logFile := filepath.Join(logDir, "moneybook.log")

	// 日志切割配置（lumberjack负责）
	writeSyncer := zapcore.AddSync(&lumberjack.Logger{
		Filename:   logFile,            // 日志文件路径
		MaxSize:    cfg.Log.MaxSize,    // 单文件最大尺寸（MB）
		MaxBackups: cfg.Log.MaxBackups, // 最大备份数
		MaxAge:     cfg.Log.MaxAge,     // 最大保存天数
		Compress:   cfg.Log.Compress,   // 是否压缩备份文件
	})

	// 日志级别（Debug < Info < Warn < Error）
	var level zapcore.Level
	switch cfg.Log.Level {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	default:
		level = zapcore.InfoLevel
	}

	// 编码器配置（控制台和文件输出格式）
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder, // 级别大写（INFO, ERROR）
		EncodeTime:     customTimeEncoder,           // 自定义时间格式
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder, // 短路径调用者（如util/logger.go:45）
	}

	// 构建核心（文件输出+级别过滤）
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig), // JSON格式输出
		writeSyncer,
		level,
	)

	// 开发环境额外输出到控制台（人类可读格式）
	if cfg.App.Env == "dev" {
		consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)
		core = zapcore.NewTee(
			core,
			zapcore.NewCore(consoleEncoder, zapcore.Lock(os.Stdout), level),
		)
	}

	// 构建logger（包含调用者信息和堆栈跟踪）
	logger = zap.New(core,
		zap.AddCaller(),                       // 显示调用者文件名和行号
		zap.AddStacktrace(zapcore.ErrorLevel), // Error级别以上显示堆栈
	)
}

// 自定义时间格式（2006-01-02 15:04:05）
func customTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006-01-02 15:04:05"))
}

// 以下为对外暴露的日志方法

func Debug(msg string, fields ...zap.Field) {
	logger.Debug(msg, fields...)
}

func Info(msg string, fields ...zap.Field) {
	logger.Info(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	logger.Warn(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	logger.Error(msg, fields...)
}

func Panic(msg string, fields ...zap.Field) {
	logger.Panic(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
	logger.Fatal(msg, fields...)
}
