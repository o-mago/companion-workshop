package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
	"google.golang.org/adk/v2/telemetry"
	"google.golang.org/genai"
)

var (
	agentRunner *runner.Runner
	tmpl        *template.Template
)

const (
	appName   = "companion"
	userID    = "inapp_user"
	sessionID = "default_session"
)

func initTelemetry(ctx context.Context) (func(), error) {
	projectID := os.Getenv("PROJECT_ID")
	if projectID == "" {
		return nil, errors.New("PROJECT_ID is not set")
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(appName),
		),
	)
	if err != nil {
		return nil, err
	}

	providers, err := telemetry.New(ctx,
		telemetry.WithOtelToCloud(true),
		telemetry.WithGcpResourceProject(projectID),
		telemetry.WithGcpQuotaProject(projectID),
		telemetry.WithResource(res),
	)
	if err != nil {
		return nil, err
	}
	providers.SetGlobalOtelProviders()

	return func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := providers.Shutdown(shutdownCtx); err != nil {
			log.Printf("failed to shutdown telemetry: %v", err)
		}
	}, nil
}

type chatRequest struct {
	Message string `json:"message"`
}

type chatResponse struct {
	Response string `json:"response"`
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if err := tmpl.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleChat(w http.ResponseWriter, r *http.Request) {
	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if agentRunner == nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(chatResponse{Response: req.Message})

		return
	}

	msg := genai.NewContentFromText(req.Message, genai.RoleUser)

	var sb strings.Builder
	for event, err := range agentRunner.Run(r.Context(), userID, sessionID, msg, agent.RunConfig{}) {
		if err != nil {
			log.Printf("run error: %v", err)
			http.Error(w, "agent error", http.StatusInternalServerError)
			return
		}
		if event != nil && event.IsFinalResponse() && event.Content != nil {
			for _, p := range event.Content.Parts {
				if p == nil || p.Thought {
					continue
				}
				sb.WriteString(p.Text)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chatResponse{Response: sb.String()})
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Graceful shutdown on SIGINT or SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdown, err := initTelemetry(ctx)
	if err != nil {
		log.Printf("tracing disabled (no Cloud Trace credentials / PROJECT_ID): %v", err)
		shutdown = func() {}
	}
	defer shutdown()

	rootAgent, err := newRootAgent(ctx)
	if err != nil {
		return fmt.Errorf("failed to create agent: %w", err)
	}

	if rootAgent != nil {
		sessionSvc := session.InMemoryService()

		agentRunner, err = runner.New(runner.Config{
			AppName:           appName,
			Agent:             rootAgent,
			SessionService:    sessionSvc,
			AutoCreateSession: true,
		})
		if err != nil {
			return fmt.Errorf("failed to create runner: %w", err)
		}
	}

	tmpl = template.Must(template.ParseFiles("templates/index.html"))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", handleIndex)
	mux.HandleFunc("POST /chat", handleChat)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// Graceful shutdown on SIGINT or SIGTERM
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("server shutdown error: %v", err)
		}
	}()

	log.Printf("Server listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
