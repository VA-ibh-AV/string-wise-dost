package notifier

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	webpush "github.com/SherClockHolmes/webpush-go"
)

// WebPush sends alerts through the browsers' push services, signed with
// the server's VAPID keys (DOST_VAPID_PUBLIC and DOST_VAPID_PRIVATE).
type WebPush struct {
	PublicKey  string
	PrivateKey string
	Subject    string // a URL or mailto: the push service can contact
}

// GenerateKeys makes a new VAPID key pair (the `dost vapid` command).
func GenerateKeys() (private, public string, err error) {
	return webpush.GenerateVAPIDKeys()
}

func (w WebPush) Send(ctx context.Context, sub Subscription, payload []byte) (bool, error) {
	resp, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		Subscriber:      w.Subject,
		VAPIDPublicKey:  w.PublicKey,
		VAPIDPrivateKey: w.PrivateKey,
		TTL:             24 * 60 * 60,
		Urgency:         webpush.UrgencyHigh,
	})
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return true, nil // unsubscribed or expired
	case resp.StatusCode >= 400:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return false, fmt.Errorf("push service: %d %s", resp.StatusCode, bytes.TrimSpace(body))
	}
	return false, nil
}
