package fakeproviders

import (
	"bytes"
	"context"
	"io"
)

type AIProvider struct {
	GenerateFunc func(context.Context, string) (string, error)
	Inputs       []string
}

func (provider *AIProvider) Generate(ctx context.Context, input string) (string, error) {
	provider.Inputs = append(provider.Inputs, input)
	if provider.GenerateFunc == nil {
		return "", nil
	}
	return provider.GenerateFunc(ctx, input)
}

type MailMessage struct {
	Recipient string
	Subject   string
	Body      string
}

type MailProvider struct {
	SendFunc func(context.Context, MailMessage) error
	Messages []MailMessage
}

func (provider *MailProvider) Send(ctx context.Context, message MailMessage) error {
	provider.Messages = append(provider.Messages, message)
	if provider.SendFunc == nil {
		return nil
	}
	return provider.SendFunc(ctx, message)
}

type StoredObject struct {
	Body []byte
	Key  string
}

type ObjectStorage struct {
	PutFunc func(context.Context, string, io.Reader) error
	Objects []StoredObject
}

func (storage *ObjectStorage) Put(ctx context.Context, key string, body io.Reader) error {
	payload, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	storage.Objects = append(storage.Objects, StoredObject{Body: payload, Key: key})
	if storage.PutFunc == nil {
		return nil
	}
	return storage.PutFunc(ctx, key, bytes.NewReader(payload))
}

type MalwareScanner struct {
	ScanFunc func(context.Context, io.Reader) (bool, error)
	Scans    int
}

func (scanner *MalwareScanner) Scan(ctx context.Context, body io.Reader) (bool, error) {
	scanner.Scans++
	if scanner.ScanFunc == nil {
		return true, nil
	}
	return scanner.ScanFunc(ctx, body)
}
