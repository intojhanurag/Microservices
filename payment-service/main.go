// payment-service/main.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"context"
	"time"
    "go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/jaeger"

	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)
func initTracer() func() {
	// Create Jaeger exporter
	exp, _ := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint("http://localhost:14268/api/traces")))

	// Create resource with service name
	res := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName("payment-service"),
	)

	// Create TracerProvider with resource
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(tp)

	return func() { _ = tp.Shutdown(context.Background()) }
}

func payHandler(w http.ResponseWriter, r *http.Request) {
	
	tr := otel.Tracer("payment-service")
	_, span := tr.Start(r.Context(), "process-payment")
	defer span.End()
	
	time.Sleep(500 * time.Millisecond)
	fmt.Fprintf(w, "Payment Successful")
}

func main() {
	cleanup := initTracer()
	defer cleanup()
	http.HandleFunc("/pay", payHandler)
	fmt.Println("Payment Service running on :8003")
	log.Fatal(http.ListenAndServe(":8003", nil))
}

