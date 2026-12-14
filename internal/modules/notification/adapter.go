package notification

import (
	"context"

	"github.com/Lucifer07/modular/internal/modules/notification/internal/service"
)

type contractAdapter struct {
	svc *service.Service
}

func newContractAdapter(svc *service.Service) Contract {
	return &contractAdapter{svc: svc}
}

func (a *contractAdapter) Send(ctx context.Context, recipient, subject, body string) (*MessageDTO, error) {
	m, err := a.svc.Send(ctx, recipient, subject, body)
	if err != nil {
		return nil, err
	}
	return &MessageDTO{ID: m.ID, Recipient: m.Recipient, Subject: m.Subject, Body: m.Body}, nil
}

func (a *contractAdapter) List(ctx context.Context) ([]*MessageDTO, error) {
	list, err := a.svc.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*MessageDTO, 0, len(list))
	for _, m := range list {
		out = append(out, &MessageDTO{ID: m.ID, Recipient: m.Recipient, Subject: m.Subject, Body: m.Body})
	}
	return out, nil
}
