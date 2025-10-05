package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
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

func orderHandler(w http.ResponseWriter, r *http.Request) {
	tr := otel.Tracer("order-service")

	
	ctx, span := tr.Start(r.Context(), "create-order")
	defer span.End()

	client := http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://localhost:8003/pay", nil)
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Payment failed", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)

	fmt.Fprintf(w, "Order created. Payment Service says: %s", string(body))
}

func main() {
	cleanup := initTracer()
	defer cleanup()

	http.Handle("/order", otelhttp.NewHandler(http.HandlerFunc(orderHandler), "order"))
	fmt.Println("Order Service running on :8002")
	log.Fatal(http.ListenAndServe(":8002", nil))
}


