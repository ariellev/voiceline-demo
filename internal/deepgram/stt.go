package deepgram

import (
	"context"
	"fmt"

	clientinterfacesv1 "github.com/deepgram/deepgram-go-sdk/pkg/client/interfaces/v1"
	listenrestv1 "github.com/deepgram/deepgram-go-sdk/pkg/client/listen/v1/rest"
	interfacesv1 "github.com/deepgram/deepgram-go-sdk/pkg/api/listen/v1/rest/interfaces"
)

type Client struct {
	apiKey string
	lang   string
}

func New(apiKey, lang string) *Client {
	return &Client{apiKey: apiKey, lang: lang}
}

func (c *Client) Transcribe(ctx context.Context, path string) (string, error) {
	if c.apiKey == "" {
		return "", fmt.Errorf("deepgram: API key not set")
	}

	dg := listenrestv1.New(c.apiKey, &clientinterfacesv1.ClientOptions{})
	if dg == nil {
		return "", fmt.Errorf("deepgram: failed to create client")
	}

	opts := &clientinterfacesv1.PreRecordedTranscriptionOptions{
		Model:       "nova-3",
		Punctuate:   true,
		SmartFormat: true,
		Language:    c.lang,
	}

	var resp interfacesv1.PreRecordedResponse
	if err := dg.DoFile(ctx, path, opts, &resp); err != nil {
		return "", fmt.Errorf("deepgram: %w", err)
	}

	ch := resp.Results.Channels
	if len(ch) == 0 || len(ch[0].Alternatives) == 0 {
		return "", fmt.Errorf("deepgram: empty response")
	}

	return ch[0].Alternatives[0].Transcript, nil
}
