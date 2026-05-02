// pkg/storage/rabbitmq/rabbitmq.go

package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"email-service-app/pkg/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Client wraps an AMQP connection and channel.
type Client struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	cfg     *config.RabbitMQConfig
}

// EmailJob is the message payload published to RabbitMQ.
// Workers consume these jobs and send the actual email via SMTP.
type EmailJob struct {
	JobID        string `json:"job_id"`
	CampaignID   string `json:"campaign_id"`
	EmailLogID   string `json:"email_log_id"`
	// Recipient
	ToEmail      string `json:"to_email"`
	ToName       string `json:"to_name"`
	// Sender (from SmtpCredential at dispatch time)
	FromEmail    string `json:"from_email"`
	FromName     string `json:"from_name"`
	ReplyTo      string `json:"reply_to,omitempty"`
	// Content
	Subject      string `json:"subject"`
	HTMLBody     string `json:"html_body"`
	PlainBody    string `json:"plain_body,omitempty"`
	// SMTP server details (serialised at dispatch time so the worker is stateless)
	SMTPServer   string `json:"smtp_server"`
	SMTPPort     int    `json:"smtp_port"`
	SMTPUsername string `json:"smtp_username"`
	SMTPPassword string `json:"smtp_password"` // encrypted at rest; decrypted before publish
	TLSMode      string `json:"tls_mode"`
	// Attachments (MinIO references)
	Attachments  []AttachmentRef `json:"attachments,omitempty"`
	// Metadata
	RetryCount   int       `json:"retry_count"`
	MaxRetries   int       `json:"max_retries"`
	CreatedAt    time.Time `json:"created_at"`
}

// AttachmentRef is a pointer to a file stored in MinIO.
type AttachmentRef struct {
	FileID    string `json:"file_id"`
	Bucket    string `json:"bucket"`
	ObjectKey string `json:"object_key"`
	FileName  string `json:"filename"`
	Size      int64  `json:"size"`
}

// InitRabbitMQ creates a connection and declares the required queues.
func InitRabbitMQ() (*Client, error) {
	cfg := config.GetConfig()

	url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		cfg.RabbitMQ.User, cfg.RabbitMQ.Password,
		cfg.RabbitMQ.Host, cfg.RabbitMQ.Port, cfg.RabbitMQ.VHost,
	)

	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq dial failed: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("rabbitmq channel failed: %w", err)
	}

	client := &Client{conn: conn, channel: ch, cfg: &cfg.RabbitMQ}

	// Declare dead-letter queue first
	if err := client.declareQueue(cfg.RabbitMQ.DeadLetterQueue, nil); err != nil {
		return nil, err
	}

	// Declare main email queue with DLQ routing
	args := amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": cfg.RabbitMQ.DeadLetterQueue,
	}
	if err := client.declareQueue(cfg.RabbitMQ.EmailQueue, args); err != nil {
		return nil, err
	}

	return client, nil
}

func (c *Client) declareQueue(name string, args amqp.Table) error {
	_, err := c.channel.QueueDeclare(name, true, false, false, false, args)
	return err
}

// PublishEmailJob serialises a job and publishes it to the email queue.
func (c *Client) PublishEmailJob(ctx context.Context, job *EmailJob) error {
	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal job: %w", err)
	}

	return c.channel.PublishWithContext(ctx,
		"",                    // default exchange
		c.cfg.EmailQueue,      // routing key = queue name
		false, false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
			Timestamp:    time.Now(),
			MessageId:    job.JobID,
		},
	)
}

// Consume returns a channel of deliveries from the email queue.
func (c *Client) Consume() (<-chan amqp.Delivery, error) {
	return c.channel.Consume(
		c.cfg.EmailQueue,
		"",    // consumer tag (auto-generated)
		false, // manual ack
		false, false, false, nil,
	)
}

// Close shuts down the channel and connection.
func (c *Client) Close() {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}
