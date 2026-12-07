package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"github.com/tovrleaf/openkata/internal/assets"
	"github.com/tovrleaf/openkata/web/static"
)

// bucketAPI is the part of the S3 client the site uses, so tests can supply a
// fake bucket.
type bucketAPI interface {
	GetObject(ctx context.Context, in *s3.GetObjectInput, opts ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	ListObjectsV2(ctx context.Context, in *s3.ListObjectsV2Input, opts ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
}

var (
	s3Client bucketAPI
	dbClient *dynamodb.Client
	bucket   string
	table    string
)

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/static/") {
			line, _ := json.Marshal(struct {
				Req  string `json:"req"`
				Path string `json:"path"`
				UA   string `json:"ua"`
			}{"page", r.URL.Path, r.UserAgent()})
			log.Printf("%s", line)
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	bucket = os.Getenv("OPENKATA_BUCKET")
	if bucket == "" {
		bucket = "openkata-artifacts"
	}
	table = os.Getenv("OPENKATA_TABLE")
	if table == "" {
		table = "openkata-downloads"
	}

	// Init AWS clients
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "aws config: %v\n", err)
	} else {
		s3Client = s3.NewFromConfig(cfg)
		dbClient = dynamodb.NewFromConfig(cfg)
	}

	mux := http.NewServeMux()

	// Static files: embedded in prod, filesystem in dev
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		assets.Default, err = assets.NewEmbedded(static.FS)
		if err != nil {
			log.Fatalf("static files: %v", err)
		}
	} else {
		assets.Default = assets.NewLive(os.DirFS("web/static"))
	}
	mux.Handle("/static/", http.StripPrefix("/static/", assets.Default))

	// Routes
	mux.HandleFunc("/", handleHome)
	mux.HandleFunc("/versions.json", handleVersionsJSON)
	mux.HandleFunc("/catalog/", handleCatalog)
	mux.HandleFunc("/skills/", handleSkills)
	mux.HandleFunc("/rules/", handleRules)
	mux.HandleFunc("/profiles/", handleProfiles)
	mux.HandleFunc("/getting-started/", handleGettingStarted)
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		mux.HandleFunc("/design-system/", handleDesignSystem)
		mux.HandleFunc("/stats/", handleStats)
		mux.HandleFunc("/stats/detail", handleStatsDetail)
	}
	mux.HandleFunc("/docs/", docsHandler(docsSiteLoader(os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "")))
	inLambda := os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != ""
	mux.HandleFunc("/changelog/", changelogHandler(changelogLoader(inLambda), inLambda))

	handler := serverTiming(requestLogger(withSharedIndex(mux)))

	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		lambda.Start(httpadapter.NewV2(handler).ProxyWithContext)
		return
	}

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	fmt.Printf("Open Kata web server listening on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}
