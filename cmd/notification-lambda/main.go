package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/eic-project-demo/internal/events"
	"github.com/eic-project-demo/internal/models"
	"github.com/google/uuid"
)

// PaymentProcessedEvent represents the event that triggers the notification
type PaymentProcessedEvent struct {
	OrderID       string    `json:"order_id"`
	CustomerID    string    `json:"customer_id"`
	Amount        float64   `json:"amount"`
	Currency      string    `json:"currency"`
	PaymentMethod string    `json:"payment_method"`
	TransactionID string    `json:"transaction_id"`
	ProcessedAt   time.Time `json:"processed_at"`
}

// NotificationRequest represents the notification to be sent
type NotificationRequest struct {
	OrderID        string                 `json:"order_id"`
	CustomerID     string                 `json:"customer_id"`
	NotificationType string               `json:"notification_type"`
	Channel        string                 `json:"channel"`
	Subject        string                 `json:"subject"`
	Content        string                 `json:"content"`
	Metadata       map[string]interface{} `json:"metadata"`
}

// Response represents the Lambda response
type Response struct {
	StatusCode int               `json:"statusCode"`
	Body       string            `json:"body"`
	Headers    map[string]string `json:"headers"`
}

// Handler processes the payment processed event and sends notifications
func Handler(ctx context.Context, event events.Event) (*Response, error) {
	log.Printf("Processing event: %s", event.Type)

	// Parse the event data
	var paymentEvent PaymentProcessedEvent
	if err := event.GetData(&paymentEvent); err != nil {
		log.Printf("Failed to parse event data: %v", err)
		return createErrorResponse(400, "Invalid event data"), nil
	}

	// Validate the event
	if paymentEvent.OrderID == "" || paymentEvent.CustomerID == "" {
		log.Printf("Invalid payment event: missing required fields")
		return createErrorResponse(400, "Missing required fields"), nil
	}

	// Generate invoice (mock implementation)
	invoiceContent, err := generateInvoice(paymentEvent)
	if err != nil {
		log.Printf("Failed to generate invoice: %v", err)
		return createErrorResponse(500, "Failed to generate invoice"), nil
	}

	// Send email notification
	if err := sendEmailNotification(paymentEvent, invoiceContent); err != nil {
		log.Printf("Failed to send email notification: %v", err)
		return createErrorResponse(500, "Failed to send email notification"), nil
	}

	// Send SMS notification (optional)
	if shouldSendSMS(paymentEvent) {
		if err := sendSMSNotification(paymentEvent); err != nil {
			log.Printf("Failed to send SMS notification: %v", err)
			// Don't fail the entire process for SMS failures
		}
	}

	// Store notification record
	if err := storeNotificationRecord(paymentEvent, "email", "sent"); err != nil {
		log.Printf("Failed to store notification record: %v", err)
		// Don't fail the entire process for storage failures
	}

	// Publish notification sent event
	if err := publishNotificationEvent(paymentEvent, "email", "sent"); err != nil {
		log.Printf("Failed to publish notification event: %v", err)
		// Don't fail the entire process for event publishing failures
	}

	log.Printf("Successfully processed notification for order: %s", paymentEvent.OrderID)

	return &Response{
		StatusCode: 200,
		Body:       fmt.Sprintf("Notification sent successfully for order: %s", paymentEvent.OrderID),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}

// generateInvoice generates an invoice for the payment
func generateInvoice(payment PaymentProcessedEvent) (string, error) {
	// Mock invoice generation
	invoice := fmt.Sprintf(`
INVOICE

Order ID: %s
Customer ID: %s
Date: %s
Transaction ID: %s

Items:
- Payment processed via %s

Total Amount: %s %s

Thank you for your business!
	`,
		payment.OrderID,
		payment.CustomerID,
		payment.ProcessedAt.Format("2006-01-02 15:04:05"),
		payment.TransactionID,
		payment.PaymentMethod,
		payment.Currency,
		fmt.Sprintf("%.2f", payment.Amount),
	)

	return invoice, nil
}

// sendEmailNotification sends an email notification
func sendEmailNotification(payment PaymentProcessedEvent, invoiceContent string) error {
	// Mock email sending
	log.Printf("Sending email notification to customer %s for order %s", 
		payment.CustomerID, payment.OrderID)
	
	// In a real implementation, you would:
	// 1. Use AWS SES or another email service
	// 2. Format the email with proper HTML
	// 3. Handle email delivery status
	// 4. Implement retry logic
	
	// Simulate email sending delay
	time.Sleep(100 * time.Millisecond)
	
	log.Printf("Email notification sent successfully")
	return nil
}

// sendSMSNotification sends an SMS notification
func sendSMSNotification(payment PaymentProcessedEvent) error {
	// Mock SMS sending
	log.Printf("Sending SMS notification to customer %s for order %s", 
		payment.CustomerID, payment.OrderID)
	
	// In a real implementation, you would:
	// 1. Use AWS SNS or another SMS service
	// 2. Handle SMS delivery status
	// 3. Implement retry logic
	
	// Simulate SMS sending delay
	time.Sleep(50 * time.Millisecond)
	
	log.Printf("SMS notification sent successfully")
	return nil
}

// shouldSendSMS determines if SMS should be sent based on business rules
func shouldSendSMS(payment PaymentProcessedEvent) bool {
	// Mock business logic - send SMS for high-value orders
	return payment.Amount > 100.0
}

// storeNotificationRecord stores a record of the notification
func storeNotificationRecord(payment PaymentProcessedEvent, notificationType, status string) error {
	// Mock storage
	log.Printf("Storing notification record: type=%s, status=%s, order=%s", 
		notificationType, status, payment.OrderID)
	
	// In a real implementation, you would:
	// 1. Store in database (RDS/PostgreSQL)
	// 2. Store in S3 for audit purposes
	// 3. Handle storage errors and retries
	
	return nil
}

// publishNotificationEvent publishes a notification event
func publishNotificationEvent(payment PaymentProcessedEvent, notificationType, status string) error {
	// Mock event publishing
	log.Printf("Publishing notification event: type=%s, status=%s, order=%s", 
		notificationType, status, payment.OrderID)
	
	// In a real implementation, you would:
	// 1. Publish to SNS/SQS
	// 2. Publish to EventBridge
	// 3. Handle publishing errors and retries
	
	return nil
}

// createErrorResponse creates an error response
func createErrorResponse(statusCode int, message string) *Response {
	return &Response{
		StatusCode: statusCode,
		Body:       fmt.Sprintf(`{"error": "%s"}`, message),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}
}

// init initializes the Lambda function
func init() {
	// Set log format
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	
	// Log environment information
	log.Printf("Lambda function initialized")
	log.Printf("Environment: %s", getEnv("APP_ENV", "development"))
	log.Printf("Log level: %s", getEnv("LOG_LEVEL", "info"))
}

// getEnv gets an environment variable with a fallback
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	lambda.Start(Handler)
}
