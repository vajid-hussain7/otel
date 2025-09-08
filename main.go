package main

import (
	"context"
	"log"
	"os"
	"prometheus/dao"
	"prometheus/db"
	"prometheus/handler"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/log/global"
	otelLog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

func main() {
	// handler.CpuTemp.Set(65.3)
	db, err := db.InitDB()
	if err != nil {
		panic(err)
	}

	dao.DB = db

	tp, err := InitOtel()
	if err != nil {
		panic(err)
	}

	otelLogger, err := InitOtelLogger()
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			panic(err)
		}

		if err := otelLogger.Shutdown(context.Background()); err != nil {
			panic(err)
		}
	}()

	router := gin.Default()

	router.Use(otelgin.Middleware(os.Getenv("serviceName")))

	handler.InitRoutes(router)

	router.Run(":4000")
}

func InitOtel() (*sdktrace.TracerProvider, error) {
	exporter, err := otlptracehttp.New(
		context.Background(),
		otlptracehttp.WithEndpoint(os.Getenv("collectorURL")),
		otlptracehttp.WithInsecure())
	if err != nil {
		return nil, err
	}

	log.Println(os.Getenv("collectorURL"))

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(os.Getenv("serviceName")),
		)),
	)

	otel.SetTracerProvider(tp)

	return tp, nil
}

func InitOtelLogger() (*otelLog.LoggerProvider, error) {
	exporter, err := otlploghttp.New(
		context.Background(),
		otlploghttp.WithEndpoint(os.Getenv("collectorURL")),
		otlploghttp.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	logProvider := otelLog.NewLoggerProvider(
		otelLog.WithProcessor(
			otelLog.NewBatchProcessor(exporter),
		),
		otelLog.WithResource(
			resource.NewWithAttributes(
				semconv.SchemaURL,
				semconv.ServiceNameKey.String(os.Getenv("serviceName")),
			),
		),
	)

	global.SetLoggerProvider(logProvider)

	return logProvider, nil
}
