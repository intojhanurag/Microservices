package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/jaeger"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	
)


func initTracer() func() {
	exp, _ := jaeger.New(jaeger.WithCollectorEndpoint(
		jaeger.WithEndpoint("http://localhost:14268/api/traces"),
	))
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp))
	otel.SetTracerProvider(tp)
	return func() { _ = tp.Shutdown(context.Background()) }
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	
	tr := otel.Tracer("user-service")
	ctx, span := tr.Start(r.Context(), "login")
	defer span.End()

	
	fmt.Fprintf(w, "User logged in successfully")

	
	span.SetAttributes()
	_ = ctx 
}

func main() {
	cleanup := initTracer()
	defer cleanup()

	http.HandleFunc("/login", loginHandler)
	fmt.Println("User Service running on :8001")
	log.Fatal(http.ListenAndServe(":8001", nil))
}


