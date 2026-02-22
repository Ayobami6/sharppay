package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"

	"sharppay/internal/repository"
	"sharppay/internal/service"
	"sharppay/pkg/db"
	"sharppay/pkg/logger"

	"github.com/joho/godotenv"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Tool Arguments
type UserEmailArgs struct {
	Email string `json:"user_email"`
}

type TransactionStatusArgs struct {
	Email         string `json:"user_email"`
	TransactionID string `json:"transaction_id"`
}

// Services container
type Services struct {
	userRepo   repository.UserRepository
	walletServ service.WalletService
	txServ     service.TransactionService
}

func initServices() *Services {
	// Initialize logger for MCP (no stdout)
	file, _ := os.OpenFile("mcp.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.MessageKey = "message"
	encoderConfig.LevelKey = "level"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

	core := zapcore.NewCore(zapcore.NewJSONEncoder(encoderConfig), zapcore.AddSync(file), zap.InfoLevel)
	logger.Log = zap.New(core)

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		// logger.Log.Warn("No .env file found, using default values")
	}

	// Initialize database
	database := db.InitDB()
	// db.CreateSchema(database) // Ensure schema exists

	// Initialize Repositories
	userRepo := repository.NewUserRepository(database)
	walletRepo := repository.NewWalletRepository(database)
	txRepo := repository.NewTransactionRepository(database)

	// Initialize Services
	walletServ := service.NewWalletService(walletRepo, txRepo)
	txServ := service.NewTransactionService(walletRepo, txRepo)

	return &Services{
		userRepo:   userRepo,
		walletServ: walletServ,
		txServ:     txServ,
	}
}

func (s *Services) GetWalletBalance(ctx context.Context, req *mcp.CallToolRequest, args UserEmailArgs) (*mcp.CallToolResult, any, error) {
	user, err := s.userRepo.GetByEmail(ctx, args.Email)
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("User not found: %v", err)}},
		}, nil, nil
	}

	wallet, err := s.walletServ.GetWallet(ctx, user.ID)
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Error fetching wallet: %v", err)}},
		}, nil, nil
	}

	result := map[string]any{
		"email":          user.Email,
		"account_number": wallet.AccountNumber,
		"balance":        wallet.Balance,
	}
	jsonBytes, _ := json.Marshal(result)

	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(jsonBytes)}},
	}, nil, nil
}

func (s *Services) GetTransactionHistory(ctx context.Context, req *mcp.CallToolRequest, args UserEmailArgs) (*mcp.CallToolResult, any, error) {
	user, err := s.userRepo.GetByEmail(ctx, args.Email)
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("User not found: %v", err)}},
		}, nil, nil
	}

	history, err := s.txServ.GetHistory(ctx, user.ID, 0, 0, "", "")
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Error fetching history: %v", err)}},
		}, nil, nil
	}

	jsonBytes, _ := json.Marshal(history)
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(jsonBytes)}},
	}, nil, nil
}

func (s *Services) GetTransactionStatus(ctx context.Context, req *mcp.CallToolRequest, args TransactionStatusArgs) (*mcp.CallToolResult, any, error) {
	user, err := s.userRepo.GetByEmail(ctx, args.Email)
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("User not found: %v", err)}},
		}, nil, nil
	}

	txID, err := strconv.Atoi(args.TransactionID)
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: "Invalid transaction ID"}},
		}, nil, nil
	}

	tx, err := s.txServ.GetTransaction(ctx, user.ID, txID)
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Error fetching transaction: %v", err)}},
		}, nil, nil
	}

	jsonBytes, _ := json.Marshal(tx)
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(jsonBytes)}},
	}, nil, nil
}

func runServer() {
	services := initServices()
	ctx := context.Background()

	server := mcp.NewServer(&mcp.Implementation{Name: "sharppay-mcp", Version: "1.0.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "getwalletbalance",
		Description: "Get the current balance of a user's wallet using their email",
	}, services.GetWalletBalance)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gettransactionhistory",
		Description: "Get the transaction history of a user's wallet using their email",
	}, services.GetTransactionHistory)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gettransactionstatus",
		Description: "Get the status and details of a specific transaction for a user",
	}, services.GetTransactionStatus)

	// Use stdio transport and server.Run
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func runClient(toolName string, argsJSON string) {
	ctx := context.Background()

	// Parse arguments
	var args map[string]any
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		log.Fatalf("Invalid args JSON: %v", err)
	}

	// Use CommandTransport to connect to ourselves
	transport := &mcp.CommandTransport{
		Command: exec.Command("go", "run", "./cmd/mcp/main.go", "server"),
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "tester"}, nil)

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer session.Close()

	res, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      toolName,
		Arguments: args,
	})
	if err != nil {
		log.Fatalf("Call tool failed: %v", err)
	}

	if res.IsError {
		fmt.Printf("Error: %s\n", res.Content[0].(*mcp.TextContent).Text)
	} else {
		fmt.Printf("Result: %s\n", res.Content[0].(*mcp.TextContent).Text)
	}
}

func runSSEServer() {
	services := initServices()
	// ctx := context.Background()

	server := mcp.NewServer(&mcp.Implementation{Name: "sharppay-mcp", Version: "1.0.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "getwalletbalance",
		Description: "Get the current balance of a user's wallet using their email",
	}, services.GetWalletBalance)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gettransactionhistory",
		Description: "Get the transaction history of a user's wallet using their email",
	}, services.GetTransactionHistory)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "gettransactionstatus",
		Description: "Get the status and details of a specific transaction for a user",
	}, services.GetTransactionStatus)

	handler := mcp.NewSSEHandler(func(request *http.Request) *mcp.Server {
		return server
	}, nil)

	port := os.Getenv("MCP_PORT")
	if port == "" {
		port = "8081"
	}

	addr := fmt.Sprintf(":%s", port)
	fmt.Printf("MCP SSE Server listening on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: main [server|client|sse]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "server":
		runServer()
	case "sse":
		runSSEServer()
	case "client":
		if len(os.Args) < 4 {
			fmt.Println("Usage: main client [toolName] [argsJSON]")
			os.Exit(1)
		}
		runClient(os.Args[2], os.Args[3])
	default:
		fmt.Println("Invalid command")
		os.Exit(1)
	}
}
