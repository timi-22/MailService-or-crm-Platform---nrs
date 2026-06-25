// Package rabbitmq owns the raw amqp091 connection to RabbitMQ. It is the only
// place that dials the broker; every other package receives the opened *Client
// (usually through the sibling wrapper package). Mirrors the postgres/redis
// connection/wrapper split so the queue has one dial site and one seam.
//
// The EmailJob / AttachmentRef structs here are the WIRE format — the JSON
// envelope the dispatch publisher writes and the worker reads. Business code
// never imports them: the dispatch use-case speaks a domain-shaped
// contracts.EmailJob that the wrapper maps onto this wire form.
package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"email-service-app/infrastructure/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Client wraps an AMQP connection and channel plus the queue names it serves.
// conn/channel are swapped out on Reconnect, so they are guarded by mu: the worker
// pool publishes (normal sends and deferred-retry re-enqueues) concurrently while
// the supervisor may be re-dialling. declareMu separately serialises the
// synchronous QueueDeclare on the retry path, so two workers deferring at once
// can't interleave method replies on the shared channel.
type Client struct {
	mu        sync.RWMutex
	conn      *amqp.Connection
	channel   *amqp.Channel
	cfg       *config.RabbitMQConfig
	declareMu sync.Mutex
}

// EmailJob is the message payload published to RabbitMQ. The worker consumes
// these and performs the actual SMTP send. Field order/json tags are the wire
// contract — keep them byte-stable across producer and consumer.
type EmailJob struct {
	JobID      string `json:"job_id"`
	CampaignID string `json:"campaign_id"`
	EmailLogID string `json:"email_log_id"`
	// Recipient
	ToEmail string `json:"to_email"`
	ToName  string `json:"to_name"`
	// Recipient identity for the deliverability ledger (taxpayer/staff/consultant id
	// + which id space it is). Carried so the worker can attribute a failed address.
	RecipientID   string `json:"recipient_id,omitempty"`
	RecipientType string `json:"recipient_type,omitempty"`
	// Sender (snapshot of the SmtpCredential at dispatch time)
	FromEmail string `json:"from_email"`
	FromName  string `json:"from_name"`
	ReplyTo   string `json:"reply_to,omitempty"`
	// Content
	Subject   string `json:"subject"`
	HTMLBody  string `json:"html_body"`
	PlainBody string `json:"plain_body,omitempty"`
	// Provider selects the email transport: "smtp" (default) or "mailgun". Blank ==
	// smtp, so the field is omitempty and legacy jobs stay byte-identical on the wire.
	Provider string `json:"provider,omitempty"`
	// SMTP server details (serialised at dispatch time so the worker is stateless)
	SMTPServer   string `json:"smtp_server"`
	SMTPPort     int    `json:"smtp_port"`
	SMTPUsername string `json:"smtp_username"`
	SMTPPassword string `json:"smtp_password"`
	TLSMode      string `json:"tls_mode"`
	// Attachments (object-store references)
	Attachments []AttachmentRef `json:"attachments,omitempty"`
	// Metadata
	RetryCount int       `json:"retry_count"`
	MaxRetries int       `json:"max_retries"`
	CreatedAt  time.Time `json:"created_at"`
}

// AttachmentRef is a pointer to a file stored in the object store.
type AttachmentRef struct {
	FileID    string `json:"file_id"`
	Bucket    string `json:"bucket"`
	ObjectKey string `json:"object_key"`
	FileName  string `json:"filename"`
	Size      int64  `json:"size"`
}

// MessageJob is the WIRE payload for the NON-email channels (SMS, RCS), published
// to the message queue and consumed by the same worker on a second consumer. It is
// the sibling of EmailJob; field order/json tags are this queue's wire contract.
// The typed RCS body rides as a nested raw JSON object so this wire layer stays
// free of the domain models (the wrapper marshals the domain RCSMessage into it,
// and the worker unmarshals it back).
type MessageJob struct {
	JobID        string `json:"job_id"`
	CampaignID   string `json:"campaign_id"`
	MessageLogID string `json:"message_log_id"`
	UserID       string `json:"user_id"`

	Channel  string `json:"channel"`
	Provider string `json:"provider"`
	To       string `json:"to"`
	Sender   string `json:"sender,omitempty"`

	ContentType string          `json:"content_type"`
	Text        string          `json:"text,omitempty"`
	RCS         json.RawMessage `json:"rcs,omitempty"`

	RetryCount int       `json:"retry_count"`
	MaxRetries int       `json:"max_retries"`
	CreatedAt  time.Time `json:"created_at"`
}

// Open dials the broker and declares the email queue (with dead-letter routing)
// and its dead-letter queue. A failed dial is a hard error — the composition
// root treats the broker as a required dependency.
func Open(cfg *config.Configuration) (*Client, error) {
	c := &Client{cfg: &cfg.RabbitMQ}
	if err := c.connect(); err != nil {
		return nil, err
	}
	return c, nil
}

// connect (re)establishes the connection, channel, QoS and topology from c.cfg.
// It builds everything on local handles first and only swaps them into the Client
// (under the write lock) once fully set up, so a failed attempt never leaves the
// Client pointing at a half-open connection.
func (c *Client) connect() error {
	rc := c.cfg
	url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		rc.User, rc.Password, rc.Host, rc.Port, rc.VHost,
	)

	// Heartbeat keeps the TCP connection liveness-checked so a dead broker is
	// detected promptly instead of hanging on a half-open socket.
	heartbeat := rc.Heartbeat
	if heartbeat <= 0 {
		heartbeat = 10 * time.Second
	}
	conn, err := amqp.DialConfig(url, amqp.Config{Heartbeat: heartbeat})
	if err != nil {
		return fmt.Errorf("rabbitmq dial failed: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("rabbitmq channel failed: %w", err)
	}

	// Consumer prefetch (QoS): bound how many unacked messages the broker pushes
	// to a consumer so a single worker can't hoard the whole queue, giving
	// fair dispatch and back-pressure. 0 means unlimited (AMQP default).
	prefetch := rc.PrefetchCount
	if prefetch < 0 {
		prefetch = 0
	}
	if err := ch.Qos(prefetch, 0, false); err != nil {
		conn.Close()
		return fmt.Errorf("rabbitmq set qos failed: %w", err)
	}

	// Topology: dead-letter queue first, then the main queue routed to it.
	if _, err := ch.QueueDeclare(rc.DeadLetterQueue, true, false, false, false, nil); err != nil {
		conn.Close()
		return err
	}
	args := amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": rc.DeadLetterQueue,
	}
	if _, err := ch.QueueDeclare(rc.EmailQueue, true, false, false, false, args); err != nil {
		conn.Close()
		return err
	}
	// The SMS/RCS message queue is declared alongside the email queue (same DLQ
	// routing) so both runtimes can publish/consume it. Declaring is idempotent —
	// the api runtime only publishes here, the worker consumes.
	if _, err := ch.QueueDeclare(rc.MessageQueue, true, false, false, false, args); err != nil {
		conn.Close()
		return err
	}

	c.mu.Lock()
	c.conn = conn
	c.channel = ch
	c.mu.Unlock()
	return nil
}

// Reconnect re-establishes a dropped connection using exponential backoff
// (capped at 30s), returning once reconnected or when ctx is cancelled. The
// worker's consume supervisor calls this after the deliveries channel closes.
func (c *Client) Reconnect(ctx context.Context) error {
	backoff := time.Second
	const maxBackoff = 30 * time.Second
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := c.connect(); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
		if backoff < maxBackoff {
			backoff *= 2
		}
	}
}

// PublishEmailJob serialises a job and publishes it to the email queue as a
// persistent message keyed by the job id.
func (c *Client) PublishEmailJob(ctx context.Context, job *EmailJob) error {
	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal job: %w", err)
	}
	c.mu.RLock()
	ch := c.channel
	queue := c.cfg.EmailQueue
	c.mu.RUnlock()
	return publishPersistent(ctx, ch, queue, body, job.JobID)
}

// PublishEmailJobWithDelay re-enqueues a job for redelivery after `delay`, with the
// broker — not the worker process — owning the wait. It (idempotently) declares a
// per-delay "retry" holding queue that has no consumer: a published message sits
// there until its TTL elapses, then RabbitMQ dead-letters it (via the default
// exchange) back onto the main email queue, where a worker picks it up as a normal
// redelivery. One queue per distinct delay keeps each queue's x-message-ttl
// uniform, so the head message is always the next to expire — sidestepping the
// head-of-line blocking a single queue with per-message TTLs would suffer.
//
// Because the wait now lives on the broker rather than an in-process sleep, a
// worker restart mid-backoff can no longer drop the job, and a publish failure is
// returned to the caller (which keeps the original delivery unacked) instead of
// being silently swallowed.
func (c *Client) PublishEmailJobWithDelay(ctx context.Context, job *EmailJob, delay time.Duration) error {
	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal job: %w", err)
	}
	c.mu.RLock()
	ch := c.channel
	mainQueue := c.cfg.EmailQueue
	c.mu.RUnlock()

	retryQueue := fmt.Sprintf("%s.retry.%ds", mainQueue, int(delay.Seconds()))

	// QueueDeclare is a synchronous channel RPC; serialise it so concurrent
	// deferrals can't race each other's replies on the shared channel.
	c.declareMu.Lock()
	_, derr := ch.QueueDeclare(retryQueue, true, false, false, false, amqp.Table{
		"x-message-ttl":             int32(delay.Milliseconds()),
		"x-dead-letter-exchange":    "",        // default exchange
		"x-dead-letter-routing-key": mainQueue, // expired messages route back to the main queue
	})
	c.declareMu.Unlock()
	if derr != nil {
		return fmt.Errorf("declare retry queue %q: %w", retryQueue, derr)
	}

	return publishPersistent(ctx, ch, retryQueue, body, job.JobID)
}

// PublishMessageJob serialises an SMS/RCS job and publishes it to the message
// queue as a persistent message keyed by the job id. The sibling of
// PublishEmailJob for the non-email channels.
func (c *Client) PublishMessageJob(ctx context.Context, job *MessageJob) error {
	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal message job: %w", err)
	}
	c.mu.RLock()
	ch := c.channel
	queue := c.cfg.MessageQueue
	c.mu.RUnlock()
	return publishPersistent(ctx, ch, queue, body, job.JobID)
}

// PublishMessageJobWithDelay re-enqueues an SMS/RCS job for redelivery after
// `delay`, with the broker owning the wait — the message-queue analogue of
// PublishEmailJobWithDelay. Expired messages dead-letter back onto the main
// message queue for a normal redelivery.
func (c *Client) PublishMessageJobWithDelay(ctx context.Context, job *MessageJob, delay time.Duration) error {
	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal message job: %w", err)
	}
	c.mu.RLock()
	ch := c.channel
	mainQueue := c.cfg.MessageQueue
	c.mu.RUnlock()

	retryQueue := fmt.Sprintf("%s.retry.%ds", mainQueue, int(delay.Seconds()))

	c.declareMu.Lock()
	_, derr := ch.QueueDeclare(retryQueue, true, false, false, false, amqp.Table{
		"x-message-ttl":             int32(delay.Milliseconds()),
		"x-dead-letter-exchange":    "",        // default exchange
		"x-dead-letter-routing-key": mainQueue, // expired messages route back to the main queue
	})
	c.declareMu.Unlock()
	if derr != nil {
		return fmt.Errorf("declare retry queue %q: %w", retryQueue, derr)
	}

	return publishPersistent(ctx, ch, retryQueue, body, job.JobID)
}

// publishPersistent writes one durable JSON message to routingKey on the default
// exchange. The normal enqueue and the delayed-retry enqueue both funnel through
// here so the published envelope (persistent, json, message-id) stays identical.
func publishPersistent(ctx context.Context, ch *amqp.Channel, routingKey string, body []byte, messageID string) error {
	return ch.PublishWithContext(ctx,
		"",         // default exchange
		routingKey, // routing key = queue name
		false, false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
			Timestamp:    time.Now(),
			MessageId:    messageID,
		},
	)
}

// Consume returns a channel of manual-ack deliveries from the email queue. The
// channel closes when the broker connection drops; the worker's supervisor then
// calls Reconnect and Consume again.
func (c *Client) Consume() (<-chan amqp.Delivery, error) {
	c.mu.RLock()
	ch := c.channel
	queue := c.cfg.EmailQueue
	c.mu.RUnlock()
	return ch.Consume(
		queue,
		"",    // consumer tag (auto-generated)
		false, // manual ack
		false, false, false, nil,
	)
}

// ConsumeMessages returns a channel of manual-ack deliveries from the SMS/RCS
// message queue — the sibling of Consume for the non-email channels. The worker
// runs it on a second client so its consume/reconnect loop is independent of the
// email consumer's.
func (c *Client) ConsumeMessages() (<-chan amqp.Delivery, error) {
	c.mu.RLock()
	ch := c.channel
	queue := c.cfg.MessageQueue
	c.mu.RUnlock()
	return ch.Consume(
		queue,
		"",    // consumer tag (auto-generated)
		false, // manual ack
		false, false, false, nil,
	)
}

// Close shuts down the channel and connection.
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}
